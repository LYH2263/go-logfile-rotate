package logx

import "github.com/LYH2263/go-logfile-rotate/internal/rotate"

type Logger struct{ W *rotate.Writer }

func New(path string) *Logger {
	w, err := rotate.Open(path)
	if err != nil {
		panic(err)
	}
	return &Logger{W: w}
}

func (l *Logger) Close() error { return l.W.Close() }

func (l *Logger) Info(msg string) error {
	return l.W.WriteLines([]string{"INFO " + msg})
}

func (l *Logger) Infof(msgs ...string) error {
	lines := make([]string, len(msgs))
	for i, m := range msgs {
		lines[i] = "INFO " + m
	}
	return l.W.WriteLines(lines)
}
