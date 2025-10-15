package cluster

import (
	cachepb "sdcs/api/proto"
)

type PeerPicker interface {
	PickPeer(key string) (peer PeerGetter, ok bool)
}

type PeerGetter interface {
	// Get(group string, key string) ([]byte, error)
	Get(in *cachepb.GetRequest, out *cachepb.GetResponse) error
}
