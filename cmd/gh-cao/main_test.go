package main

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/githubnext/gh-cao/internal/cli"
)

func TestReportError(t *testing.T) {
	for _, tt := range []struct {
		name string
		err  error
		code int
		text string
	}{
		{"success", nil, 0, ""},
		{"input failure", errors.New("invalid argument"), 1, "error: invalid argument\n"},
		{"validation failure", &cli.ExitError{Code: 1}, 1, ""},
		{"incomplete validation", &cli.ExitError{Code: 2}, 2, ""},
		{"interrupted command", &cli.ExitError{Code: 130}, 130, ""},
		{"terminated command", &cli.ExitError{Code: 143}, 143, ""},
		{"canceled", context.Canceled, 130, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var stderr bytes.Buffer
			if got := reportError(tt.err, &stderr); got != tt.code || stderr.String() != tt.text {
				t.Fatalf("status = %d, stderr = %q; want %d, %q", got, stderr.String(), tt.code, tt.text)
			}
		})
	}
}

func TestReportErrorStyled(t *testing.T) {
	var stderr bytes.Buffer
	if got := reportErrorStyled(errors.New("invalid argument"), &stderr, true); got != 1 {
		t.Fatalf("status = %d, want 1", got)
	}
	if want := "\x1b[1;31m✗ invalid argument\x1b[0m\n"; stderr.String() != want {
		t.Fatalf("stderr = %q, want %q", stderr.String(), want)
	}
}
