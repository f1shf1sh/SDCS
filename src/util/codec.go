package util

import (
	"encoding/json"
	"fmt"
)

// TypedValue 用于封装任意类型的数据
type TypedValue struct {
	Type  string      `json:"type"`
	Value interface{} `json:"value"`
}

// Encode 将 interface{} 转换为 JSON 格式（包含类型信息）
func Encode(value interface{}) ([]byte, error) {
	t := TypedValue{}

	switch v := value.(type) {
	case string:
		t.Type = "string"
		t.Value = v
	case int, int32, int64:
		t.Type = "int"
		t.Value = v
	case float32, float64:
		t.Type = "float"
		t.Value = v
	case bool:
		t.Type = "bool"
		t.Value = v
	default:
		t.Type = "json"
		t.Value = v
	}

	return json.Marshal(t)
}

// Decode 将 JSON 还原成原始类型
func Decode(data []byte) (interface{}, error) {
	var t TypedValue
	err := json.Unmarshal(data, &t)
	if err != nil {
		return nil, fmt.Errorf("decode json failed: %v", err)
	}

	switch t.Type {
	case "string":
		return t.Value.(string), nil
	case "int":
		return int(t.Value.(float64)), nil
	case "float":
		return t.Value.(float64), nil
	case "bool":
		return t.Value.(bool), nil
	case "json":
		return t.Value, nil
	default:
		return t.Value, fmt.Errorf("nil")
	}
}

func EncodeKV(key string, value interface{}) ([]byte, error) {
	data := map[string]interface{}{
		key: value,
	}
	return json.Marshal(data)
}
