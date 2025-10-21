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
)

type Config struct {
	Addresses []string `json:"nodes"`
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

func startCacheServer(addr string, addrs []string, group *cache.Group) {
	peers := transport.NewHTTPool(addr)
	peers.Set(addrs...)
	group.RegisterPeers(peers)
	log.Println("cache is running at", addr)
	log.Fatal(http.ListenAndServe(addr[7:], peers))
}

func main() {
	port := flag.Int("port", 8001, "server listening port")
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

	var addr string
	for _, a := range config.Addresses {
		if a[len(a)-5:] == fmt.Sprintf(":%d", *port) {
			addr = a
			break
		}
	}

	if addr == "" {
		log.Fatalf("address for port %d not found in config", *port)
	}

	startCacheServer(addr, config.Addresses, group)
}
