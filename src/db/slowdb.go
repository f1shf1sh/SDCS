package db

var SlowDB map[string][]byte

func init() {
	SlowDB = make(map[string][]byte)
}
