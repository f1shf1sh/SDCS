package cluster

import (
	cachepb "sdcs/api/proto"
)

type PeerPicker interface {
	PickPeer(key string) (peer PeerClient, ok bool)
}

type PeerClient interface {
	Get(in *cachepb.GetRequest, out *cachepb.GetResponse) error
	Set(in *cachepb.SetRequest, out *cachepb.SetResponse) error
	Del(in *cachepb.DelRequest, out *cachepb.DelResponse) error
}
