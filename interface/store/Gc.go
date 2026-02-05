package store

import "time"

// startGC 后台清理逻辑
func (s *Store) startGC(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-s.stopGC:
			return
		case <-ticker.C:
			// 遍历所有分片
			for _, shard := range s.shards {
				shard.Lock()
				now := time.Now().UnixNano()
				for key, item := range shard.items {
					// 如果过期
					if item.Expiration > 0 && now > item.Expiration {
						delete(shard.items, key)
						// 【重要】GC 删除的操作也必须持久化
						// 否则重启后，这个过期 Key 会因为 AOF 里没有 DELETE 记录而复活
						if s.writeCallback != nil {
							s.writeCallback("DELETE", key, nil, 0)
						}
					}
				}
				shard.Unlock()
			}
		}
	}
}
