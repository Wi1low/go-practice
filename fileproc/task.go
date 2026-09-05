package fileproc

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"
	"unicode"
	"unicode/utf8"
)

type FileTask interface {
	Process(path string, info fs.FileInfo) (Result, error)
}
type Result struct {
	Path    string
	Summary string
	Err     error
}

type LineCountTask struct {
	lines int
	words int
	chars int
}

func (lct LineCountTask) Process(path string, info fs.FileInfo) (Result, error) {
	// fullpath := filepath.Join(path, info.Name())
	var result Result
	result.Path = path
	// dir, _ := filepath.Split(path)
	fmt.Println("prev read")
	file, err := os.ReadFile(path)
	fmt.Println("after read")
	if err != nil {
		result.Err = err
		return result, nil
	}

	if lct.IsBinaryFile(file) {
		result.Err = errors.New("cur file is binary file")
		return result, nil
	}

	br := bytes.NewReader(file)
	scanner := bufio.NewScanner(br)
	for scanner.Scan() {
		// count chars
		lct.chars += utf8.RuneCountInString(scanner.Text())
		// count words
		lct.words += len(strings.FieldsFunc(scanner.Text(), func(r rune) bool {
			return !unicode.IsLetter(r)
		}))
		lct.lines++
	}
	if scanner.Err() != nil {
		result.Err = scanner.Err()
		return result, scanner.Err()
	}
	result.Summary = fmt.Sprintf("lines=%d words=%d chars=%d", lct.lines, lct.words, lct.chars)
	return result, nil
}

func (lct LineCountTask) IsBinaryFile(b []byte) bool {
	if len(b) < 512 {
		return false
	}
	b = b[:512]
	for _, v := range b {
		if v == 0 {
			return true
		}
	}
	return false
}

type HashTask struct {
}

func (ht HashTask) Process(path string, info fs.FileInfo) (Result, error) {
	var result Result
	result.Path = path

	// dir, _ := filepath.Split(path)
	file, err := os.ReadFile(path)
	if err != nil {
		result.Err = err
		return result, nil
	}

	h := sha256.New()
	io.Copy(h, bytes.NewReader(file))

	hs := hex.EncodeToString(h.Sum(nil))
	result.Summary = fmt.Sprintf("sha256=%s", hs[:16])
	return result, nil
}
