package todo

import (
	"context"
	"sync"
)

type TodoRepo struct {
	rwlock sync.RWMutex
	todos  map[int]Todo
	id     int
}

func NewTodoRepo() *TodoRepo {
	return &TodoRepo{
		todos: make(map[int]Todo, 64),
		id:    1,
	}
}

func (t *TodoRepo) Create(ctx context.Context, title string) Todo {
	t.rwlock.Lock()
	defer t.rwlock.Unlock()

	todo := NewTodo(t.id, title, false)
	t.todos[t.id] = *todo
	t.id++

	return *todo
}
func (t *TodoRepo) Get(ctx context.Context, id int) (Todo, bool) {
	t.rwlock.RLock()
	defer t.rwlock.RUnlock()

	todo, ok := t.todos[id]
	if !ok {
		return Todo{}, false
	}
	return todo, true
}
func (t *TodoRepo) Update(ctx context.Context, id int, title string, done bool) (Todo, bool) {
	todo, ok := t.Get(ctx, id)
	if !ok {
		return Todo{}, false
	}
	todo.Title = title
	todo.Done = done
	t.todos[id] = todo

	return todo, true
}
func (t *TodoRepo) Delete(ctx context.Context, id int) bool {
	_, ok := t.Get(ctx, id)
	if !ok {
		return false
	}
	delete(t.todos, id)
	return true
}
func (t *TodoRepo) List(ctx context.Context) []Todo {
	result := make([]Todo, 0, len(t.todos))
	for _, v := range t.todos {
		result = append(result, v)
	}
	return result
}
