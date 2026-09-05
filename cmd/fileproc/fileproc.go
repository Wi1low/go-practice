package main

import (
	"context"
	"fmt"

	"github.com/Wi1low/go-practice/fileproc"
)

func main() {
	p := fileproc.NewProcessor(4)
	p.AddTask(fileproc.LineCountTask{}, fileproc.HashTask{})
	p.ExcludeDirs(".git", "node_modules")
	p.ExcludeExts(".log")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	results, err := p.Process(ctx, ".")
	if err != nil {
		fmt.Println(err)
		return
	}
	for _, v := range results {
		if v.Err != nil {
			fmt.Printf("%s has error: %s", v.Path, v.Err.Error())
		}
		fmt.Printf("summary of %s is %s\n", v.Path, v.Summary)
	}
}
