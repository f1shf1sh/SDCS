package transport

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	cachepb "sdcs/api/proto"

	"google.golang.org/protobuf/proto"
)

type httpClient struct {
	baseURL string
}

func (h *httpClient) Get(in *cachepb.GetRequest, out *cachepb.GetResponse) error {
	u := fmt.Sprintf("%v%v", h.baseURL, url.QueryEscape(in.GetKey()))

	resp, err := http.Get(u)
	if err != nil {
		log.Printf("[httpClient.Get] err: %v", err)
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("server returned: %v", resp.StatusCode)
	}

	body, _ := io.ReadAll(resp.Body)
	out.Value = body
	return nil
}

func (h *httpClient) Set(in *cachepb.SetRequest, out *cachepb.SetResponse) error {
	// 序列化请求
	data, err := proto.Marshal(in)
	if err != nil {
		out.Success = []byte("Marshal Data Failed")
		return fmt.Errorf("failed to marshal request: %v", err)
	}

	// 发送 POST 请求
	res, err := http.Post(h.baseURL, "application/octet-stream", bytes.NewReader(data))
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		out.Success = []byte("[rpc] POST Data Failed")
		return fmt.Errorf("server returned: %v", res.StatusCode)
	}

	return nil
}

func (h *httpClient) Del(in *cachepb.DelRequest, out *cachepb.DelResponse) error {
	u := fmt.Sprintf("%v%v", h.baseURL, url.QueryEscape(in.GetKey()))

	client := &http.Client{}

	req, err := http.NewRequest(http.MethodDelete, u, nil)
	if err != nil {
		return err
	}

	resp, err := client.Do(req)
	if err != nil {
		return err
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	if bytes.Equal(bodyBytes, []byte("0")) {
		return fmt.Errorf("")
	}
	return nil
}
