package db

// byte保存TypedValue json序列化数据
var SlowDB map[string][]byte

func init() {
	SlowDB = make(map[string][]byte)
}
