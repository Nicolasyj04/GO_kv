package aof

import (
	"bufio"
	"encoding/json"
	"os"
	"sync"
	"time"
)

// 定义操作类型常量
const (
	OpSet    = "SET"
	OpDelete = "DELETE"
)

type Command struct {
	Op    string `json:"op"` // 新增：操作类型
	Key   string `json:"key"`
	Value []byte `json:"val,omitempty"` // 删除操作可以省略 value
	TTL   int64  `json:"ttl,omitempty"`
}

type AOF struct {
	file *os.File
	mu   sync.Mutex
}

func NewAOF(filename string) (*AOF, error) {
	f, err := os.OpenFile(filename, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		return nil, err
	}
	return &AOF{file: f}, nil
}

// Write 方法签名已更新：增加了 op 参数 (共 4 个参数)
func (a *AOF) Write(op string, key string, value []byte, ttl time.Duration) {
	cmd := Command{
		Op:    op, // 记录是 SET 还是 DELETE
		Key:   key,
		Value: value,
		TTL:   int64(ttl),
	}

	data, _ := json.Marshal(cmd)

	a.mu.Lock()
	a.file.Write(data)
	a.file.WriteString("\n")
	a.mu.Unlock()
}

func (a *AOF) Close() error {
	return a.file.Close()
}

// Read 方法的回调函数签名也需要匹配 (4 个参数)
func (a *AOF) Read(callback func(op string, key string, val []byte, ttl time.Duration)) error {
	f, err := os.Open(a.file.Name())
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		var cmd Command
		if err := json.Unmarshal(scanner.Bytes(), &cmd); err != nil {
			continue
		}
		// 将读取到的 Op 传给回调
		callback(cmd.Op, cmd.Key, cmd.Value, time.Duration(cmd.TTL))
	}
	return nil
}
