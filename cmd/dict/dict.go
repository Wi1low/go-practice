package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Wi1low/go-practice/dict"
)

func main() {
	// flag.Usage = func() {
	// 	w := tabwriter.NewWriter(os.Stderr, 0, 0, 2, ' ', 0)
	// 	fmt.Fprintln(w, "Usage of "+os.Args[0]+":")
	// 	fmt.Fprintln(w, "\nOptions:")
	// 	// 使用 \t 分隔列，writer 会自动对齐
	// 	fmt.Fprintln(w, "  add\tstring")
	// 	w.Flush()
	// }
	flag.Parse()

	if len(os.Args) < 2 {
		fmt.Println("expected 'serve' or 'migrate' subcommand")
		os.Exit(1)
	}
	jsonstore, err := dict.NewJSONStore(filepath.Join(".", "data", "dict.json"))
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Printf("%+v", os.Args)
	switch os.Args[1] {
	case "add":
		addCmd(os.Args[2:], jsonstore)
	case "get":
		getCmd(os.Args[2:], jsonstore)
	case "delete":
		deleteCmd(os.Args[2:], jsonstore)
	case "list":
		listCmd(jsonstore)
		// migrateCmd(os.Args[2:])
	default:
		fmt.Printf("unknown subcommand: %s\n", os.Args[1])
		os.Exit(1)
	}
}

func addCmd(args []string, jstore *dict.JSONStore) {
	addflag := flag.NewFlagSet("add", flag.ExitOnError)
	word := addflag.String("word", "", "word")
	translation := addflag.String("translation", "", "translation")
	partofspeech := addflag.String("partofspeech", "", "partofspeech")
	difficulty := addflag.Int("difficulty", 0, "difficulty")
	examples := addflag.String("example", "", "common-separated examples, e.g: 'hello world','hello'")
	addflag.Parse(args)

	entry := dict.NewEntry(*word, *translation, dict.StringToPOS(*partofspeech), strings.Split(*examples, ","), *difficulty)
	err := entry.Validate()
	if err != nil {
		fmt.Println(err)
		return
	}
	if err := jstore.Add(*entry); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("\nAdded: %s ->%s (%s, difficulty %d)\n", entry.Word, entry.Translation, entry.PartOfSpeech, entry.Difficulty)
}

func getCmd(args []string, jstore *dict.JSONStore) {
	getflag := flag.NewFlagSet("get", flag.ExitOnError)
	word := getflag.String("word", "", "word")
	getflag.Parse(args)

	entry, err := jstore.Get(*word)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Printf("\n%s -> %s\n", entry.Word, entry.Translation)
	fmt.Printf("\tPart of speech: %s\n", entry.PartOfSpeech)
	fmt.Printf("\tDifficulty: %d/5\n", entry.Difficulty)

	fmt.Printf("\tExamples:\n")
	for _, v := range entry.Examples {
		fmt.Printf("\t\t- %s\n", v)
	}
}
func listCmd(jstore *dict.JSONStore) {
	entrys, err := jstore.List()
	if err != nil {
		fmt.Println(err)
		return
	}

	for _, v := range entrys {
		fmt.Printf("\n%s\t -> %s \t (%s, %s%s)",
			v.Word,
			v.Translation,
			v.PartOfSpeech,
			strings.Repeat("●", v.Difficulty),
			strings.Repeat("○", 5-v.Difficulty))
	}
}

func deleteCmd(args []string, jstore *dict.JSONStore) {
	getflag := flag.NewFlagSet("delete", flag.ExitOnError)
	word := getflag.String("word", "", "word")
	getflag.Parse(args)

	err := jstore.Delete(*word)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("\nDeleted: %s", *word)
}
