package transport

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"sdcs/cache"
	"sdcs/util"
	"strings"
)

func handlePost(w http.ResponseWriter, r *http.Request, group *cache.Group) {
	contentType := r.Header.Get("Content-Type")
	body, _ := io.ReadAll(r.Body)

	switch contentType {
	case "application/json":
		var data map[string]interface{}
		if err := json.Unmarshal(body, &data); err != nil {
			http.Error(w, "invalid JSON", http.StatusBadRequest)
		}

		for key, value := range data {
			data, _ := util.Encode(value)
			err := group.Set(key, data)
			if err != nil {
				log.Println(err)
				return
			}
		}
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
		// 解码失败
		http.Error(w, "Decode json Failed", http.StatusBadRequest)
		return
	}
	// 解码成功：说明是本地原始数据
	json, _ := util.EncodeKV(key, decoded)
	w.Write(json)
}

func handleDelete(w http.ResponseWriter, r *http.Request, group *cache.Group) {
	// DELETE
	key := strings.TrimPrefix(r.URL.Path, "/")
	if key == "" {
		http.Error(w, "key required in path", http.StatusBadRequest)
		return
	}
	success, err := group.Del(key)
	if err != nil {
		w.WriteHeader(http.StatusOK)
		w.Write(success.B)
	} else {
		w.WriteHeader(http.StatusOK)
		w.Write(success.B)
	}
}
