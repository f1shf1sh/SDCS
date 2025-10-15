package transport

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	cachepb "sdcs/api/proto"
	"sdcs/cache"
	"sdcs/cluster"
	"strings"
	"sync"

	"google.golang.org/protobuf/proto"
)

const (
	defaultBasePath = "/"
	defaultReplicas = 50
)

type HTTPool struct {
	self        string // IP:Port
	basePath    string // default route
	mutex       sync.Mutex
	peers       *cluster.Map
	httpGetters map[string]*httpGetter // such as http://host/ is key
}

func NewHTTPool(self string) *HTTPool {
	return &HTTPool{
		self:     self,
		basePath: defaultBasePath,
	}
}

// 服务段日志记录
func (p *HTTPool) Log(format string, v ...interface{}) {
	log.Printf("[Server %s] %s", p.self, fmt.Sprintf(format, v...))
}

func (p *HTTPool) Set(peers ...string) {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	p.peers = cluster.New(defaultReplicas, nil)
	p.peers.Add(peers...)
	p.httpGetters = make(map[string]*httpGetter, len(peers))

	for _, peer := range peers {
		p.httpGetters[peer] = &httpGetter{
			baseURL: peer + p.basePath,
		}
	}
}

func (p *HTTPool) PickPeer(key string) (cluster.PeerGetter, bool) {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	if peer := p.peers.Get(key); peer != "" && peer != p.self {
		p.Log("Pick peer %s", peer)
		return p.httpGetters[peer], true
	}

	return nil, false
}

func (p *HTTPool) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !strings.HasPrefix(r.URL.Path, p.basePath) {
		panic("HTTPPool serving unexpected path: " + r.URL.Path)
	}
	p.Log("%s %s", r.Method, r.URL.Path)

	group := cache.GetGroup("uestc")

	switch r.Method {
	case http.MethodPost:
		var data map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
			http.Error(w, "invalid JSON", http.StatusBadRequest)
		}

		// 输出日志
		for key, value := range data {
			err := group.Set(key, value)
			if err != nil {
				http.Error(w, "[Group.Set] fail to Set(%v, %t) %v", http.StatusBadGateway)
			}
			p.Log("[Group(uestc).Set] Set(%v, %t) Success", key, value)
		}

		// 响应客户端
		fmt.Fprintf(w, "Received JSON: %+v", data)
	case http.MethodGet:
		// GET /{key}
		key := strings.TrimPrefix(r.URL.Path, "/")
		if key == "" {
			http.Error(w, "key required in path", http.StatusBadRequest)
			return
		}

		value, err := group.Get(key)
		if err != nil {
			http.Error(w, fmt.Sprintf("[Group.Get] Get(%s) Failed: %v", key, err), http.StatusBadGateway)
			return
		}

		bv := value.ByteSlice()
		if len(bv) == 0 {
			http.Error(w, fmt.Sprintf("[Group.Get] Get(%s) not found value", key), http.StatusNotFound)
			return
		}

		resp := map[string]string{
			key: string(value.ByteSlice()),
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)

	case http.MethodDelete:
	}
}

type httpGetter struct {
	baseURL string
}

func (h *httpGetter) Get(in *cachepb.GetRequest, out *cachepb.GetResponse) error {
	u := fmt.Sprintf("%v%v",
		h.baseURL,
		url.QueryEscape(in.GetKey()))

	res, err := http.Get(u)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("server returned: %v", res.StatusCode)
	}

	bytes, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}

	if err = proto.Unmarshal(bytes, out); err != nil {
		return fmt.Errorf("decoding response body: %v", err)
	}

	return nil
}
