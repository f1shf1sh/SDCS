package transport

import (
	"fmt"
	"log"
	"net/http"
	"sdcs/cache"
	"sdcs/cluster"
	"strings"
	"sync"
)

var ENABLE_LOG = "true"

const (
	defaultBasePath = "/"
	defaultReplicas = 50
)

type HTTPool struct {
	self        string // IP:Port
	basePath    string // default route
	mutex       sync.Mutex
	peers       *cluster.Map
	httpClients map[string]*httpClient // such as http://host/ is key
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

func (p *HTTPool) Set(peers ...string) {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	p.peers = cluster.New(defaultReplicas, nil)
	p.peers.Add(peers...)
	p.httpClients = make(map[string]*httpClient, len(peers))

	for _, peer := range peers {
		p.httpClients[peer] = &httpClient{
			baseURL: peer + p.basePath,
		}
	}
}

func (p *HTTPool) PickPeer(key string) (cluster.PeerClient, bool) {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	if peer := p.peers.Get(key); peer != "" && peer != p.self {
		p.Log("Pick peer %s", peer)
		return p.httpClients[peer], true
	}

	return nil, false
}

func (p *HTTPool) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !strings.HasPrefix(r.URL.Path, p.basePath) {
		panic("HTTPPool serving unexpected path: " + r.URL.Path)
	}
	p.Log("%s %s", r.Method, r.URL.Path)
	group := cache.GetGroup("SlowDB")

	switch r.Method {
	case http.MethodPost:
		// POST
		handlePost(w, r, group)
	case http.MethodGet:
		// GET
		handleGet(w, r, group)
	case http.MethodDelete:
		// DELETE
		handleDelete(w, r, group)
	}
}
