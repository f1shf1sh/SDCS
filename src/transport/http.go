package transport

import (
	"bytes"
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
	log.Printf("[Server %s] %s", p.self, fmt.Sprintf(format, v...))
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

	group := cache.GetGroup("uestc")

	switch r.Method {
	case http.MethodPost:
		contentType := r.Header.Get("Content-Type")
		body, _ := io.ReadAll(r.Body)
		if contentType == "application/octet-stream" {
			req := &cachepb.SetRequest{}
			err := proto.Unmarshal(body, req)
			if err != nil {
				p.Log("protobuf Unmarshal fail")
			}

			err = group.Set(req.Key, req.Value)
			if err != nil {
				http.Error(w, "[Group.Set] fail to Set(%v, %t) %v", http.StatusBadGateway)
				return
			}
			return
		}

		var data map[string]interface{}
		if err := json.Unmarshal(body, &data); err != nil {
			http.Error(w, "invalid JSON", http.StatusBadRequest)
		}

		// 输出日志
		for key, value := range data {
			err := group.Set(key, value)
			if err != nil {
				p.Log("%v", err)
				return
			}
			p.Log("[Group(uestc).Set] Set(%v, %t) Success\n", key, value)
		}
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

		// 如果返回值为空
		bv := value.ByteSlice()
		if len(bv) == 0 {
			http.Error(w, fmt.Sprintf("[Group.Get] Get(%s) not found value", key), http.StatusNotFound)
			return
		}

		// resp := map[string]string{
		// 	key: string(bv),
		// }
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(bv)
		return

	case http.MethodDelete:
		return
	}
}

type httpClient struct {
	self    string
	baseURL string
}

func (h *httpClient) Get(in *cachepb.GetRequest, out *cachepb.GetResponse) error {
	u := fmt.Sprintf("%v%v",
		h.baseURL,
		url.QueryEscape(in.GetKey()))

	res, err := http.Get(u)
	if err != nil {
		log.Printf("[httpClient.Get] err: %v", err)
		return err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("server returned: %v", res.StatusCode)
	}

	body, _ := io.ReadAll(res.Body)
	out.Value = body

	return nil
}

func (h *httpClient) Set(in *cachepb.SetRequest, out *cachepb.SetResponse) error {
	// 序列化请求
	data, err := proto.Marshal(in)
	if err != nil {
		out.Success = false
		return fmt.Errorf("failed to marshal request: %v", err)
	}

	// 发送 POST 请求
	res, err := http.Post(h.baseURL, "application/octet-stream", bytes.NewReader(data))
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		out.Success = false
		return fmt.Errorf("server returned: %v", res.StatusCode)
	}

	// 读取响应
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}

	if err := proto.Unmarshal(body, out); err != nil {
		return fmt.Errorf("failed to unmarshal response: %v", err)
	}

	return nil
}
