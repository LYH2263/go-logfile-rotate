package logx_test

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/LYH2263/go-logfile-rotate/internal/logx"
)

func TestMultiLineNoDeadlock(t *testing.T) {
	p := filepath.Join(t.TempDir(), "a.log")
	l := logx.New(p)
	defer l.Close()
	done := make(chan error, 1)
	go func() { done <- l.Infof("a", "b", "c") }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("deadlock on multi-line write")
	}
}
