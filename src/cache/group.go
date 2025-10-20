package cache

import (
	"encoding/json"
	"fmt"
	"log"
	cachepb "sdcs/api/proto"
	"sdcs/cluster"
	"sdcs/db"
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
		return fmt.Errorf("[Group.Set] key is none")
	}

	if value == nil {
		return fmt.Errorf("[Group.Set] value is nil")
	}

	if g.peers != nil {
		// 查找Key所在的节点
		if peer, ok := g.peers.PickPeer(key); ok {
			// 如果节点存在，判断是否是自己的节点
			return g.setToPeer(peer, key, value)
		}
	}

	return g.setLocally(key, value)
}

func (g *Group) Del(key string) error {
	if key == "" {
		return fmt.Errorf("[Group.Del] key is none")
	}
	if g.peers != nil {
		if peer, ok := g.peers.PickPeer(key); ok {
			return g.delToPeer(peer, key)
		}
	}

	return g.delLocally(key)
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
			log.Printf("[cache] Failed to get from peer %v", err)
		}
	}

	return g.getLocally(key)
}

func (g *Group) getFromPeer(peer cluster.PeerClient, key string) (ByteView, error) {
	req := &cachepb.GetRequest{
		Key: key,
	}
	res := &cachepb.GetResponse{}
	err := peer.Get(req, res)
	if err != nil {
		return ByteView{}, err
	}
	return ByteView{b: res.Value}, nil
}

func (g *Group) delToPeer(peer cluster.PeerClient, key string) error {
	req := &cachepb.DelRequest{
		Key: key,
	}
	res := &cachepb.DelResponse{}
	err := peer.Del(req, res)
	if err != nil {
		return err
	}
	return nil
}

func (g *Group) delLocally(key string) error {
	// 如果可以从缓存删除，说明一定在内存
	if g.mainCache.Del(key) {
		delete(db.SlowDB, key)
		return nil
	}

	if _, ok := db.SlowDB[key]; ok {
		delete(db.SlowDB, key)
		return nil
	}
	return fmt.Errorf("SlowDB[key] is NULL")
}

func (g *Group) setToPeer(peer cluster.PeerClient, key string, value interface{}) error {
	b, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("failed to marshal value: %v", err)
	}
	req := &cachepb.SetRequest{
		Key:   key,
		Value: b,
	}

	res := &cachepb.SetResponse{}
	err = peer.Set(req, res)

	if err != nil {
		return fmt.Errorf("[Group.Set] failed to set to peer: %v", err)
	}
	return nil
}

func (g *Group) setLocally(key string, value interface{}) error {
	var data []byte

	switch v := value.(type) {
	case string:
		data = []byte(v)
	case []byte:
		data = v
	case int, int32, int64, float32, float64, bool:
		data = []byte(fmt.Sprintf("%v", v))
	default:
		// 复杂类型（map、struct等）序列化为 JSON
		b, err := json.Marshal(v)
		if err != nil {
			return fmt.Errorf("failed to serialize value: %v", err)
		}
		data = b
	}
	db.SlowDB[key] = data
	return nil
}
