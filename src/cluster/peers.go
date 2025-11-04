package cluster

type PeerPicker interface {
	PickPeer(key string) (peer PeerClient, ok bool)
}
type PeerClient interface {
	Get(key string) ([]byte, error)
	Set(key string, value []byte) error
	Del(key string) ([]byte, error)
}
