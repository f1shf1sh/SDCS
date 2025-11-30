package transport

import (
	"encoding/json"
	"fmt"
	"log"
	"sdcs/cache"
	"sdcs/util"
	"strings"

	"github.com/valyala/fasthttp"
)

func handlePost(ctx *fasthttp.RequestCtx, group *cache.Group) {
	contentType := string(ctx.Request.Header.Peek("Content-Type"))
	body := ctx.PostBody()

	switch contentType {
	case "application/json":
		var data map[string]interface{}
		if err := json.Unmarshal(body, &data); err != nil {
			ctx.SetStatusCode(fasthttp.StatusBadRequest)
			ctx.SetBodyString("invalid JSON")
			return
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

func handleGet(ctx *fasthttp.RequestCtx, group *cache.Group) {
	key := strings.TrimPrefix(string(ctx.Path()), "/")
	if key == "" {
		ctx.SetStatusCode(fasthttp.StatusBadRequest)
		ctx.SetBodyString("key required in path")
		return
	}

	encode_byte, err := group.Get(key)
	if err != nil {
		ctx.SetStatusCode(fasthttp.StatusNotFound)
		ctx.SetBodyString(fmt.Sprintf("GET /%s Failed: %v", key, err))
		return
	}

	ctx.Response.Header.Set("Content-Type", "application/json")
	decoded, err := util.Decode(encode_byte.B)
	if err != nil {
		// 解码失败
		ctx.SetStatusCode(fasthttp.StatusBadRequest)
		ctx.SetBodyString("Decode json Failed")
		return
	}
	json, _ := util.EncodeKV(key, decoded)
	ctx.SetBody(json)
}

func handleDelete(ctx *fasthttp.RequestCtx, group *cache.Group) {
	// DELETE
	key := strings.TrimPrefix(string(ctx.Path()), "/")
	if key == "" {
		ctx.SetStatusCode(fasthttp.StatusBadRequest)
		ctx.SetBodyString("key required in path")
		return
	}
	success, err := group.Del(key)
	if err != nil {
		ctx.SetStatusCode(fasthttp.StatusOK)
		ctx.SetBody(success.B)
	} else {
		ctx.SetStatusCode(fasthttp.StatusOK)
		ctx.SetBody(success.B)
	}
}
