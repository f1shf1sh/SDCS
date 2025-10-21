package transport

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	cachepb "sdcs/api/proto"
	"sdcs/cache"
	"sdcs/util"
	"strings"

	"google.golang.org/protobuf/proto"
)

func handlePost(w http.ResponseWriter, r *http.Request, group *cache.Group) {
	contentType := r.Header.Get("Content-Type")
	body, _ := io.ReadAll(r.Body)

	switch contentType {
	case "application/octet-stream":
		req := &cachepb.SetRequest{}
		err := proto.Unmarshal(body, req)
		if err != nil {
			log.Fatal("protobuf Unmarshal fail")
		}

		// rpc传过来的数据已经被Encode编码
		err = group.Set(req.Key, req.Value)
		if err != nil {
			http.Error(w, "[Group.Set] fail to Set(%v, %t) %v", http.StatusBadGateway)
		}

	case "application/json":
		var data map[string]interface{}
		if err := json.Unmarshal(body, &data); err != nil {
			http.Error(w, "invalid JSON", http.StatusBadRequest)
		}

		// 输出日志
		for key, value := range data {
			data, _ := util.Encode(value)
			err := group.Set(key, data)
			if err != nil {
				return
			}
		}

	default:
		return
	}

}

func handleGet(w http.ResponseWriter, r *http.Request, group *cache.Group) {
	key := strings.TrimPrefix(r.URL.Path, "/")
	if key == "" {
		http.Error(w, "key required in path", http.StatusBadRequest)
		return
	}

	encode_byte, err := group.Get(key)
	if err != nil {
		http.Error(w, fmt.Sprintf("GET /%s Failed: %v", key, err), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	decoded, err := util.Decode(encode_byte.B)
	if err != nil {
		// 解码失败：说明是本地节点，直接返回json
		w.Write(encode_byte.B)
	} else {
		// 解码成功：说明是本地原始数据
		json, _ := util.EncodeKV(key, decoded)
		w.Write(json)
	}
}

func handleDelete(w http.ResponseWriter, r *http.Request, group *cache.Group) {
	// DELETE
	key := strings.TrimPrefix(r.URL.Path, "/")
	if key == "" {
		http.Error(w, "key required in path", http.StatusBadRequest)
		return
	}
	err := group.Del(key)
	if err != nil {
		w.Write([]byte("0"))
	} else {
		w.Write([]byte("1"))
	}
}
