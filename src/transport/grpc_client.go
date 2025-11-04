package transport

import (
	"context"
	cachepb "sdcs/api/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type GRPCClient struct {
	conn   *grpc.ClientConn
	client cachepb.CacheServiceClient
}

func NewGRPCClient(addr string) (*GRPCClient, error) {
	clientConn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}

	client := cachepb.NewCacheServiceClient(clientConn)
	return &GRPCClient{conn: clientConn, client: client}, nil
}

func (c *GRPCClient) Set(key string, value []byte) error {
	_, err := c.client.Set(context.Background(), &cachepb.SetRequest{Key: key, Value: value})
	return err
}

func (c *GRPCClient) Get(key string) ([]byte, error) {
	res, err := c.client.Get(context.Background(), &cachepb.GetRequest{Key: key})
	if err != nil {
		return nil, err
	}
	return res.Value, nil
}

func (c *GRPCClient) Del(key string) ([]byte, error) {
	res, err := c.client.Del(context.Background(), &cachepb.DelRequest{Key: key})
	if err != nil {
		return []byte("0"), err
	}

	return res.Success, nil
}
