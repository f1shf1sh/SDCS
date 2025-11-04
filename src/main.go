package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"sdcs/cache"
	"sdcs/db"
	"sdcs/transport"
	"strings"
	"time"
)

type Node struct {
	HTTPAddr string `json:"http_addr"`
	GRPCAddr string `json:"grpc_addr"`
}

type Config struct {
	Nodes []Node `json:"nodes"`
}

func loadConfig(path string) (*Config, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	data, err := io.ReadAll(file)
	if err != nil {
		return nil, err
	}
	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, err
	}
	return &config, nil
}

func startHTTPServer(addr string, nodes []Node, group *cache.Group) {
	pool := transport.NewHTTPool(addr)

	// build map[httpAddr]grpcAddr and initialize hash ring
	m := make(map[string]string)
	for _, node := range nodes {
		if node.HTTPAddr == "" {
			continue
		}
		m[node.HTTPAddr] = node.GRPCAddr
	}

	// register peers (HTTP address used as the hash key)
	pool.SetPeers(m)
	group.RegisterPeers(pool)

	log.Println("[HTTP] Server running on", addr)
	host := strings.TrimPrefix(strings.TrimPrefix(addr, "http://"), "https://")
	srv := &http.Server{
		Addr:         host,
		Handler:      pool,
		IdleTimeout:  60 * time.Second,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
	}
	log.Fatal(srv.ListenAndServe())
}

func main() {
	port := flag.Int("port", 9527, "server listening port")
	configPath := flag.String("config", "", "path to JSON config file")
	flag.Parse()

	if *configPath == "" {
		log.Fatal("config file path must be provided")
	}

	config, err := loadConfig(*configPath)
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	group := cache.NewGroup("SlowDB", 2<<10, cache.GetterFunc(
		func(key string) ([]byte, error) {
			data, ok := db.SlowDB[key]
			if !ok {
				return nil, fmt.Errorf("[KEY] %q not found", key)
			}
			return data, nil
		}))

	// locate current node by matching HTTP addr suffix with the provided port
	var httpAddr, grpcAddr string
	wantSuffix := fmt.Sprintf(":%d", *port)
	for _, node := range config.Nodes {
		if strings.HasSuffix(node.HTTPAddr, wantSuffix) {
			httpAddr = node.HTTPAddr
			grpcAddr = node.GRPCAddr
			break
		}
	}

	if httpAddr == "" || grpcAddr == "" {
		log.Fatalf("node with port %d not found in config", *port)
	}

	// start servers
	go startHTTPServer(httpAddr, config.Nodes, group)

	go func() {
		transport.StartGRPCServer(grpcAddr, group)
	}()

	select {}
}
