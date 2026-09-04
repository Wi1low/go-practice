package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/Wi1low/go-practice/logc"
)

func main() {
	// var walk filepath.WalkDirFunc
	// walk = func(path string, d fs.DirEntry, err error) error {

	// }
	// err := filepath.WalkDir(".", walk)

	// if err != nil {
	// 	fmt.Println(err)
	// 	return
	// }
	lp := logc.NewLogParser()
	defer lp.Close()

	lp.Run(".")
}

func walk(path string, d fs.DirEntry, err error) error {
	if err != nil {
		fmt.Println(err)
		return nil
	}

	if d.IsDir() {
		return nil
	}
	name := d.Name()
	if filepath.Ext(name) != ".log" {
		return nil
	}
	info, err := d.Info()
	if err != nil {
		return err
	}
	fmt.Printf("log path: %s, info: %v\n", path, info)

	dir, file := filepath.Split(path)

	log, err := fs.ReadFile(os.DirFS(dir), file)
	if err != nil {
		return err
	}
	fmt.Println(string(log))
	return nil
}
