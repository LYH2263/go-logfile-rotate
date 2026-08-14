package main

import (
	"os"
	"path/filepath"

	"github.com/LYH2263/go-logfile-rotate/internal/logx"
)

func main() {
	dir := os.TempDir()
	l := logx.New(filepath.Join(dir, "app.log"))
	_ = l.Info("hello")
	_ = l.Info("world")
}
