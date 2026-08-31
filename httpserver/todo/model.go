package todo

import "time"

type Todo struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Done      bool      `json:"done"`
	CreatedAt time.Time `json:"created_at"`
}

func NewTodo(id int, title string, done bool) *Todo {
	return &Todo{
		ID:        id,
		Title:     title,
		Done:      done,
		CreatedAt: time.Now(),
	}
}
