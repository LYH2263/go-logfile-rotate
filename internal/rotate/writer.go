package rotate

import (
	"os"
	"sync"
)

type Writer struct {
	mu sync.Mutex
	f  *os.File
}

func Open(path string) (*Writer, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return nil, err
	}
	return &Writer{f: f}, nil
}

func (w *Writer) Close() error { return w.f.Close() }

func (w *Writer) WriteLines(lines []string) error {
	w.mu.Lock()
	defer w.mu.Unlock() // 整批写入期间持锁，defer 仅在函数返回时执行一次
	for _, line := range lines {
		if _, err := w.f.WriteString(line + "\n"); err != nil {
			return err
		}
	}
	return nil
}

