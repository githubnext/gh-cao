package logging

import (
	"log"
	"os"
	"path"
	"strings"
)

type Logger struct {
	logger  *log.Logger
	enabled bool
}

func New(namespace string) *Logger {
	debug := os.Getenv("DEBUG")
	if debug == "" && os.Getenv("ACTIONS_RUNNER_DEBUG") == "true" {
		debug = "*"
	}
	enabled := false
	for _, entry := range strings.Split(debug, ",") {
		pattern := strings.TrimSpace(entry)
		exclude := strings.HasPrefix(pattern, "-")
		if exclude {
			pattern = strings.TrimPrefix(pattern, "-")
		}
		match, err := path.Match(pattern, namespace)
		if err == nil && match {
			if exclude {
				enabled = false
				break
			}
			enabled = true
		}
	}
	return &Logger{logger: log.New(os.Stderr, namespace+" ", 0), enabled: enabled}
}

func (l *Logger) Print(args ...any) {
	if l.enabled {
		l.logger.Print(args...)
	}
}

func (l *Logger) Printf(format string, args ...any) {
	if l.enabled {
		l.logger.Printf(format, args...)
	}
}
