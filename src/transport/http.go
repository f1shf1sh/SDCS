package transport

import (
	"fmt"
	"log"
	"sdcs/cache"
	"sdcs/cluster"
	"strings"
	"sync"

	"github.com/valyala/fasthttp"
)

var ENABLE_LOG = "true"

const (
	defaultBasePath = "/"
	defaultReplicas = 50
)

type HTTPool struct {
	self        string                 // IP:Port
	basePath    string                 // default route
	peers       *cluster.Map           // HTTP地址
	grpcPeers   map[string]string      // HTTP地址 -> gRPC地址
	grpcClients map[string]*GRPCClient // HTTP地址 -> gRPC连接
	mutex       sync.RWMutex
}

func NewHTTPool(self string) *HTTPool {
	return &HTTPool{
		self:     self,
		basePath: defaultBasePath,
	}
}

// 服务段日志记录
func (p *HTTPool) Log(format string, v ...interface{}) {
	if ENABLE_LOG == "true" {
		log.Printf("[Server %s] %s", p.self, fmt.Sprintf(format, v...))
	}
}

func (p *HTTPool) SetPeers(nodes map[string]string) {
	// nodes: HTTP -> gRPC
	p.mutex.Lock()
	defer p.mutex.Unlock()

	p.grpcPeers = nodes

	// ensure peers hash ring exists
	if p.peers == nil {
		p.peers = cluster.New(defaultReplicas, nil)
	}

	// ensure grpcClients map exists
	if p.grpcClients == nil {
		p.grpcClients = make(map[string]*GRPCClient)
	}

	var httpAddrs []string
	for httpAddr := range nodes {
		httpAddrs = append(httpAddrs, httpAddr)
	}
	// use HTTP addresses as hash keys
	p.peers.HashAdd(httpAddrs...)
}

// 延迟创建 gRPC 客户端（懒加载）
func (p *HTTPool) getGRPCClient(httpAddr string) (*GRPCClient, error) {
	p.mutex.RLock()
	client, ok := p.grpcClients[httpAddr]
	p.mutex.RUnlock()
	if ok {
		return client, nil
	}

	// 如果不存在，创建
	p.mutex.Lock()
	defer p.mutex.Unlock()

	grpcAddr := p.grpcPeers[httpAddr]
	newClient, err := NewGRPCClient(grpcAddr)
	if err != nil {
		return nil, err
	}
	p.grpcClients[httpAddr] = newClient
	return newClient, nil
}

func (p *HTTPool) PickPeer(key string) (cluster.PeerClient, bool) {
	peer := p.peers.HashGet(key)
	if peer == "" || peer == p.self {
		return nil, false
	}

	cli, err := p.getGRPCClient(peer)
	if err != nil {
		log.Printf("failed to connect to %s: %v", peer, err)
		return nil, false
	}
	// log.Printf("[PickPeer]\n\tkey:%s\n\thttpAddr:%s\n\tgrpcAddr:%s", key, peer, p.grpcPeers[peer])
	return cli, true // 👈 强制转接口类型

}

func (p *HTTPool) ServeFastHTTP(ctx *fasthttp.RequestCtx) {
	if !strings.HasPrefix(string(ctx.Path()), p.basePath) {
		panic("HTTPPool serving unexpected path: " + string(ctx.Path()))
	}
	p.Log("%s %s", string(ctx.Method()), string(ctx.Path()))
	group := cache.GetGroup("SlowDB")

	switch string(ctx.Method()) {
	case "POST":
		// POST
		handlePost(ctx, group)
	case "GET":
		// GET
		handleGet(ctx, group)
	case "DELETE":
		// DELETE
		handleDelete(ctx, group)
	}
}
