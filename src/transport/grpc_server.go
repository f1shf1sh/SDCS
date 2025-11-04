package transport

import (
	"context"
	"log"
	"net"
	cachepb "sdcs/api/proto"
	"sdcs/cache"

	"google.golang.org/grpc"
)

type CacheServer struct {
	cachepb.UnimplementedCacheServiceServer
	group *cache.Group
}

func NewCacheServer(g *cache.Group) *CacheServer {
	return &CacheServer{group: g}
}

func (s *CacheServer) Get(ctx context.Context, req *cachepb.GetRequest) (*cachepb.GetResponse, error) {
	val, err := s.group.Get(req.Key)
	if err != nil {
		return nil, err
	}
	return &cachepb.GetResponse{Value: val.ByteSlice()}, nil
}

func (s *CacheServer) Set(ctx context.Context, req *cachepb.SetRequest) (*cachepb.SetResponse, error) {
	err := s.group.Set(req.Key, req.Value)
	return &cachepb.SetResponse{Success: []byte("0")}, err
}

func (s *CacheServer) Del(ctx context.Context, req *cachepb.DelRequest) (*cachepb.DelResponse, error) {
	success, err := s.group.Del(req.Key)
	return &cachepb.DelResponse{Success: success.B}, err
}

// 启动 gRPC Server
func StartGRPCServer(addr string, g *cache.Group) {
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	s := grpc.NewServer()
	cachepb.RegisterCacheServiceServer(s, NewCacheServer(g))
	log.Printf("[gRPC] Server running on %v", addr)
	s.Serve(lis)
}
