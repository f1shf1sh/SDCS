package cache

import (
	"encoding/json"
	"fmt"
	"log"
	cachepb "sdcs/api/proto"
	"sdcs/cluster"
	"sync"
)

type Getter interface {
	Get(key string) ([]byte, error)
	// Get(key string) (interface{}, error)
}

type GetterFunc func(key string) ([]byte, error)

func (f GetterFunc) Get(key string) ([]byte, error) {
	return f(key)
}

type Group struct {
	name      string
	getter    Getter
	mainCache Cache
	peers     cluster.PeerPicker
}

var (
	mutex  sync.Mutex
	groups = make(map[string]*Group)
)

func NewGroup(name string, cacheBytes int64, getter Getter) *Group {
	if getter == nil {
		panic("nil Getter")
	}
	mutex.Lock()
	defer mutex.Unlock()

	g := &Group{
		name:   name,
		getter: getter,
		mainCache: Cache{
			cacheBytes: cacheBytes,
		},
	}

	groups[name] = g

	return g
}

func GetGroup(name string) *Group {
	mutex.Lock()
	defer mutex.Unlock()

	g := groups[name]

	return g
}

func (g *Group) Get(key string) (ByteView, error) {
	if key == "" {
		return ByteView{}, fmt.Errorf("[Group.Get]key is nil")
	}

	if v, ok := g.mainCache.Get(key); ok {
		log.Println("[cache] hit")
		return v, nil
	}

	return g.load(key)
}

func (g *Group) Set(key string, value interface{}) error {
	if key == "" {
		return fmt.Errorf("[Group.Set] key is nil")
	}

	if value == nil {
		return fmt.Errorf("[Group.Set] value is nil")
	}

	var data []byte

	switch v := value.(type) {
	case []byte:
		data = cloneBytes(v)
	case string:
		data = []byte(v)
	default:
		b, err := json.Marshal(v)
		if err != nil {
			return fmt.Errorf("[Group.Set] fail to set value %v", err)
		}
		data = b
	}

	bv := ByteView{b: data}
	g.popGroup(key, bv)

	return nil
}

func (g *Group) RegisterPeers(peers cluster.PeerPicker) {
	if g.peers != nil {
		panic("RegisterPeers called more than once")
	}
	g.peers = peers
}

func (g *Group) popGroup(key string, value ByteView) {
	g.mainCache.Add(key, value)
}

func (g *Group) getLocally(key string) (ByteView, error) {
	bytes, err := g.getter.Get(key)
	if err != nil {
		return ByteView{}, err
	}

	value := ByteView{b: cloneBytes(bytes)}
	g.popGroup(key, value)

	return value, nil
}

// If it is cached on other nodes, get it from other nodes
func (g *Group) load(key string) (value ByteView, err error) {
	if g.peers != nil {
		if peer, ok := g.peers.PickPeer(key); ok {
			if b, err := g.getFromPeer(peer, key); err == nil {
				return b, nil
			}
			log.Println("[cache] Failed to get from peer", err)
		}
	}

	return g.getLocally(key)
}

func (g *Group) getFromPeer(peer cluster.PeerGetter, key string) (ByteView, error) {
	req := &cachepb.GetRequest{
		Key: key,
	}
	res := &cachepb.GetResponse{}
	err := peer.Get(req, res)
	if err != nil {
		return ByteView{}, nil
	}
	return ByteView{b: res.Value}, nil
}
