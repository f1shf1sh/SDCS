package server

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sdcs/cache"
	"strings"
)

const defaultBasePath = "/"

type HTTPool struct {
	self     string
	basePath string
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

func (p *HTTPool) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !strings.HasPrefix(r.URL.Path, p.basePath) {
		panic("HTTPPool serving unexpected path: " + r.URL.Path)
	}
	p.Log("%s %s", r.Method, r.URL.Path)

	if r.Method == http.MethodPost {
		var data map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
			http.Error(w, "invalid JSON", http.StatusBadRequest)
		}

		// 输出日志
		for name, value := range data {
			p.Log("Received: %s = %v", name, value)
			group := cache.GetGroup(name)
			if group == nil {
				cache.NewGroup(name, 2<<10, nil)
			}
		}

		// 响应客户端
		fmt.Fprintf(w, "Received JSON: %+v", data)
		return
	}
}
