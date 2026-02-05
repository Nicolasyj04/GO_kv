package httpserver

import (
	"GO_learn/interface/store" // 引用 store 包
	"io"
	"net/http"
)

type Server struct {
	store *store.Store
}

func NewServer(s *store.Store) *Server {
	return &Server{store: s}
}

// HandleSet 处理 SET 请求
func (s *Server) HandleSet(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	key := r.URL.Query().Get("key")
	if key == "" {
		http.Error(w, "Key is required", http.StatusBadRequest)
		return
	}

	val, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Failed to read body", http.StatusInternalServerError)
		return
	}

	// 这里暂时不处理 TTL，默认 0
	s.store.Set(key, val, 0)
	w.Write([]byte("OK"))
}

// HandleGet 处理 GET 请求
func (s *Server) HandleGet(w http.ResponseWriter, r *http.Request) {
	key := r.URL.Query().Get("key")
	if val, ok := s.store.Get(key); ok {
		w.Write(val)
	} else {
		http.Error(w, "Not Found", http.StatusNotFound)
	}
}

// HandleDelete 处理 DELETE 请求 (新增)
func (s *Server) HandleDelete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete && r.Method != http.MethodPost {
		// 允许 POST 以方便某些不支持 DELETE 的客户端测试
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	key := r.URL.Query().Get("key")
	s.store.Delete(key)
	w.Write([]byte("OK"))
}

// RegisterRoutes 注册路由
func (s *Server) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/set", s.HandleSet)
	mux.HandleFunc("/get", s.HandleGet)
	mux.HandleFunc("/delete", s.HandleDelete)
}
