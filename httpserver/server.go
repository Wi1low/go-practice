package httpserver

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	_ "net/http/pprof"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/Wi1low/go-practice/httpserver/todo"
)

func Run() {
	repo := todo.NewTodoRepo()
	mux := http.NewServeMux()
	mux.Handle("/api/todos", defaultHandler(func(w http.ResponseWriter, r *http.Request) {

		switch r.Method {
		// 获取所有 todo
		case http.MethodGet:
			// Get logical
			list := repo.List(r.Context())
			data, err := json.Marshal(&list)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			w.Write(data)
		// 创建todo
		case http.MethodPost:
			var req struct {
				Title string `json:"title"`
			}
			err := json.NewDecoder(r.Body).Decode(&req)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			todo := repo.Create(r.Context(), req.Title)
			// marshal must not be nil
			data, err := json.Marshal(&todo)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			w.Write(data)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	mux.Handle("/api/todos/{id}", defaultHandler(func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if id == "" {
			http.Error(w, "path error", http.StatusBadRequest)
		}
		iid, err := strconv.Atoi(id)
		if err != nil {
			http.Error(w, "path error", http.StatusBadRequest)
			return
		}

		switch r.Method {
		case http.MethodGet:
			todo, ok := repo.Get(r.Context(), iid)
			if !ok {
				http.Error(w, "no data", http.StatusBadRequest)
				w.Write([]byte("no data"))
				return
			}
			data, err := json.Marshal(&todo)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			w.Write(data)
			// 获取单个todo
		case http.MethodPut:
			var req struct {
				Title string `json:"title,omitempty"`
				Done  bool   `json:"done,omitempty"`
			}
			json.NewDecoder(r.Body).Decode(&req)
			_, ok := repo.Get(r.Context(), iid)
			if !ok {
				http.Error(w, "no data", http.StatusBadRequest)
				w.Write([]byte("no data"))
				return
			}
			todo, ok := repo.Update(r.Context(), iid, req.Title, req.Done)
			if !ok {
				http.Error(w, "no data", http.StatusBadRequest)
				return
			}
			data, err := json.Marshal(&todo)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			w.Write(data)
			// 更新todo
		case http.MethodDelete:
			if ok := repo.Delete(r.Context(), iid); !ok {
				http.Error(w, "no data", http.StatusBadRequest)
				return
			}
			// 删除todo
			w.Write([]byte("delete ok"))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))

	server := http.Server{
		Handler: mux,
		Addr:    ":8080",
	}

	go func() {
		// 在内部端口或 localhost 上暴露
		log.Println(http.ListenAndServe("localhost:6060", nil))
	}()
	
	go func() {

		sign := make(chan os.Signal, 1)

		signal.Notify(sign, os.Interrupt, syscall.SIGTERM)

		<-sign
		fmt.Println("Server has been interrupted, and now start cleaning process")

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		server.Shutdown(ctx)
		fmt.Println("server shutdown")
	}()

	fmt.Println("Server starting...")
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}

	// fmt.Println("Server started!!!")
}

func defaultHandler(handler http.HandlerFunc) http.Handler {
	return Chain(handler,
		RecoverMiddleware,
		LoggingMiddleware,
		CORSMiddleware,
		JSONContentTypeMiddleware,
	)
}
