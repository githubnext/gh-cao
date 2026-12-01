package cli

import (
	"errors"
	"io"
	"os"

	ghterm "github.com/cli/go-gh/v2/pkg/term"
	"golang.org/x/term"
)

type terminalPalette struct {
	styled bool
}

type terminalPresentableError interface {
	error
	terminalMessage(bool) string
}

func newTerminalPalette(styled bool) terminalPalette {
	return terminalPalette{styled: styled}
}

func (palette terminalPalette) wrap(code, value string) string {
	if !palette.styled {
		return value
	}
	return "\x1b[" + code + "m" + value + "\x1b[0m"
}

func (palette terminalPalette) bold(value string) string {
	return palette.wrap("1", value)
}

func (palette terminalPalette) accent(value string) string {
	return palette.wrap("1;36", value)
}

func (palette terminalPalette) command(value string) string {
	return palette.wrap("36", value)
}

func (palette terminalPalette) success(value string) string {
	return palette.wrap("1;32", value)
}

func (palette terminalPalette) failure(value string) string {
	return palette.wrap("1;31", value)
}

func (palette terminalPalette) dim(value string) string {
	return palette.wrap("2", value)
}

func TerminalColorEnabled(writer io.Writer) bool {
	output, ok := writer.(*os.File)
	return ok && term.IsTerminal(int(output.Fd())) &&
		os.Getenv("NO_COLOR") == "" && os.Getenv("ACCESSIBLE") == "" && os.Getenv("CI") == "" &&
		ghterm.FromEnv().IsColorEnabled()
}

func FormatTerminalError(err error, styled bool) string {
	var presentable terminalPresentableError
	if errors.As(err, &presentable) {
		return presentable.terminalMessage(styled)
	}
	if styled {
		return newTerminalPalette(true).failure("✗ " + err.Error())
	}
	return "error: " + err.Error()
}
