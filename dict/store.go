package dict

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
	"sync"
)

type Store interface {
	Add(entry Entry) error
	Get(word string) (Entry, error)
	Delete(word string) error
	List() ([]Entry, error)
}

var ErrWordExists = errors.New("Word already exists")
var ErrWordNotFound = errors.New("Word not found")

type JSONStore struct {
	entrys map[string]Entry
	path   string
	mu     sync.RWMutex
}

func NewJSONStore(path string) (*JSONStore, error) {
	_, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Println("given path is invaild path")
			return nil, err
		}
		log.Fatal("path has error", err)
		return nil, err
	}

	jstore := &JSONStore{
		entrys: make(map[string]Entry, 16),
		path:   path,
	}
	err = jstore.load()
	if err != nil {
		return nil, err
	}
	return jstore, nil
}
func (es *JSONStore) Get(word string) (Entry, error) {
	es.mu.RLock()
	e, ok := es.entrys[strings.ToLower(word)]
	if !ok {
		return Entry{}, fmt.Errorf("word %q not found: %w", word, ErrWordNotFound)
	}
	es.mu.RUnlock()
	return e, nil
}
func (es *JSONStore) List() ([]Entry, error) {
	es.mu.RLock()
	entrys := es.toArray()
	es.mu.RUnlock()

	return entrys, nil
}
func (es *JSONStore) Add(entry Entry) error {
	e, ok := es.entrys[strings.ToLower(entry.Word)]

	if ok {
		return fmt.Errorf("word %q already exists: %w", e.Word, ErrWordExists)
	}

	es.mu.Lock()
	es.entrys[strings.ToLower(entry.Word)] = entry
	err := es.writeToFile()
	if err != nil {
		es.mu.Unlock()
		return err
	}

	es.mu.Unlock()
	fmt.Printf("Added: %s -> %s (%s, %d)",
		entry.Word,
		entry.Translation,
		entry.PartOfSpeech,
		entry.Difficulty,
	)
	return nil
}
func (es *JSONStore) Delete(word string) error {
	_, ok := es.entrys[strings.ToLower(word)]
	if !ok {
		return fmt.Errorf("word %q not found: %w", word, ErrWordNotFound)
	}

	es.mu.Lock()
	delete(es.entrys, strings.ToLower(word))
	err := es.writeToFile()
	if err != nil {
		return err
	}
	es.mu.Unlock()

	return nil
}

func (es *JSONStore) toArray() []Entry {
	entrys := make([]Entry, 0, len(es.entrys))
	for _, v := range es.entrys {
		entrys = append(entrys, v)
	}
	return entrys
}

func (es *JSONStore) load() error {
	data, err := os.ReadFile(es.path)
	if err != nil {
		return err
	}
	var entrys []Entry
	err = json.Unmarshal(data, &entrys)
	if err != nil {
		return err
	}
	for _, v := range entrys {
		es.entrys[v.Word] = v
	}
	return nil
}
func (es *JSONStore) writeToFile() error {
	jsonfile, err := os.OpenFile(es.path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer jsonfile.Close()

	entrys, err := json.MarshalIndent(es.toArray(), "", "  ")
	if err != nil {
		return err
	}
	jsonfile.Write([]byte(entrys))

	return nil
}
