package printer

import (
	"fmt"
	"io"
	"strings"

	"github.com/kubecolor/kubecolor/config"
	"github.com/kubecolor/kubecolor/internal/linescanner"
	"github.com/kubecolor/kubecolor/scanner/logscan"
)

// StderrPrinter is a used on stderr input.
type StderrPrinter struct {
	Theme *config.Theme
}

// ensures it implements the interface
var _ Printer = &StderrPrinter{}

// Print implements [Printer.Print]
func (p *StderrPrinter) Print(r io.Reader, w io.Writer) {
	scanner := linescanner.New(r)

	var tokenizer logscan.Tokenizer
	lw := logsLineWriter{theme: p.Theme}

	for scanner.Scan() {
		line := scanner.Text()
		if scanner.IsPartial() {
			// e.g "Username: " prompt from a kubectl auth exec plugin
			_, _ = fmt.Fprint(w, line)
			continue
		}
		// Intentionally not checking scanner.IsContinued, as it's usually the
		// output after the user has answered a prompt.
		if s, ok := p.formatLine(line); ok {
			fmt.Fprintln(w, s)
			continue
		}

		lw.writeLine(w, &tokenizer, scanner.Bytes())
	}
	_ = scanner.Err() // special case: ignore any "pipe closed" and similar errors
}

func (p *StderrPrinter) formatLine(line string) (string, bool) {
	if strings.HasPrefix(strings.ToLower(line), "error") {
		return p.Theme.Stderr.Error.Render(line), true
	}

	if after, ok := strings.CutPrefix(line, "No resources found"); ok {
		if after == "" {
			return p.Theme.Stderr.NoneFound.Render(line), true
		}
		if afterIn, ok := strings.CutPrefix(after, " in "); ok {
			if ns, ok := strings.CutSuffix(afterIn, " namespace."); ok {
				return p.Theme.Stderr.NoneFound.Render(fmt.Sprintf(
					"No resources found in %s namespace.",
					p.Theme.Stderr.NoneFoundNamespace.Render(ns),
				)), true
			}
		}
	}

	return "", false
}
