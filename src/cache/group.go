package cache

import (
	"fmt"
	"sdcs/cluster"
	"sdcs/db"
	"sdcs/util"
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
	peers     cluster.PeerPicker // interface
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
func (g *Group) RegisterPeers(peers cluster.PeerPicker) {
	if g.peers != nil {
		panic("RegisterPeers called more than once")
	}
	g.peers = peers
}

func (g *Group) Get(key string) (util.ByteView, error) {
	if g.peers != nil {
		// 查找Key所在的节点
		if peer, ok := g.peers.PickPeer(key); ok {
			return g.getFromPeer(peer, key)
		}
	}

	return g.getLocally(key)
}

func (g *Group) getFromPeer(peer cluster.PeerClient, key string) (util.ByteView, error) {
	value, err := peer.Get(key)
	if err != nil {
		return util.ByteView{}, err
	}
	return util.ByteView{B: value}, nil
}

func (g *Group) getLocally(key string) (util.ByteView, error) {
	bytes, err := g.getter.Get(key)
	if err != nil {
		return util.ByteView{}, err
	}

	value := util.ByteView{B: util.CloneBytes(bytes)}
	g.mainCache.Add(key, value)

	return value, nil
}

func (g *Group) Del(key string) (util.ByteView, error) {
	if g.peers != nil {
		if peer, ok := g.peers.PickPeer(key); ok {
			return g.delToPeer(peer, key)
		}
	}

	return g.delLocally(key)
}

func (g *Group) delToPeer(peer cluster.PeerClient, key string) (util.ByteView, error) {
	success, err := peer.Del(key)
	if err != nil {
		return util.ByteView{B: success}, err
	}
	return util.ByteView{B: success}, nil
}

func (g *Group) delLocally(key string) (util.ByteView, error) {
	// 如果可以从缓存删除，说明一定在内存
	if g.mainCache.Del(key) {
		delete(db.SlowDB, key)
		return util.ByteView{B: []byte("1")}, nil
	}

	if _, ok := db.SlowDB[key]; ok {
		delete(db.SlowDB, key)
		return util.ByteView{B: []byte("1")}, nil
	}

	return util.ByteView{B: []byte("0")}, fmt.Errorf("SlowDB[key] is NULL")
}

func (g *Group) Set(key string, data []byte) error {
	if key == "" {
		return fmt.Errorf("[Group.Set] key is none")
	}

	if g.peers != nil {
		// 查找Key所在的节点
		if peer, ok := g.peers.PickPeer(key); ok {
			return g.setToPeer(peer, key, data)
		}
	}

	return g.setLocally(key, data)
}

func (g *Group) setToPeer(peer cluster.PeerClient, key string, data []byte) error {
	err := peer.Set(key, data)
	if err != nil {
		return err
	}
	return nil
}

func (g *Group) setLocally(key string, data []byte) error {
	db.SlowDB[key] = data
	value := util.ByteView{B: util.CloneBytes(data)}
	g.mainCache.Add(key, value)

	return nil
}
