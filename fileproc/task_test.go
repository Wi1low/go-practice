package fileproc

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLineCountTask(t *testing.T) {
	tpath := t.TempDir()
	fname := "line.txt"
	fullpath := filepath.Join(tpath, fname)

	// .call()
	content := []byte(`
	Go calls the given function.call() in a new goroutine.

The first call to Go must happen before a Wait. `)

	assert.Nil(t, os.WriteFile(fullpath, content, 0755))

	info, err := os.Stat(fullpath)
	assert.Nil(t, err)

	lct := LineCountTask{}
	result, err := lct.Process(fullpath, info)
	assert.Nil(t, err)

	t.Logf("%+v", result)
}
func TestHashTask(t *testing.T) {
	tpath := t.TempDir()
	fname := "line.txt"
	fullpath := filepath.Join(tpath, fname)

	content := []byte(`
	Go calls the given function in a new goroutine.

The first call to Go must happen before a Wait. xixi.`)

	assert.Nil(t, os.WriteFile(fullpath, content, 0755))

	info, err := os.Stat(fullpath)
	assert.Nil(t, err)

	lct := HashTask{}
	result, err := lct.Process(fullpath, info)
	assert.Nil(t, err)

	t.Logf("%+v", result)
}
