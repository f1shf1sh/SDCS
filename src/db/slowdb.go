package db

/*
使用全局字典模拟数据库，用于保存和查询数据
*/

var SlowDB map[string][]byte

func init() {
	SlowDB = make(map[string][]byte)
}
