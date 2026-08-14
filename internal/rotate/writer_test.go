package rotate_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/LYH2263/go-logfile-rotate/internal/rotate"
)

func TestWriteLines(t *testing.T) {
	p := filepath.Join(t.TempDir(), "w.log")
	w, err := rotate.Open(p)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	done := make(chan error, 1)
	go func() { done <- w.WriteLines([]string{"1", "2"}) }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timeout")
	}
	b, _ := os.ReadFile(p)
	if len(b) == 0 {
		t.Fatal("empty")
	}
}
