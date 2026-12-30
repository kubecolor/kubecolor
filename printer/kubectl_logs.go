package printer

import (
	"bytes"
	"io"
	"log/slog"

	"github.com/kubecolor/kubecolor/config"
	"github.com/kubecolor/kubecolor/config/color"
	"github.com/kubecolor/kubecolor/scanner/logscan"
)

// LogsPrinter is used in "kubectl logs" output:
type LogsPrinter struct {
	Theme *config.Theme
}

// ensures it implements the interface
var _ Printer = &LogsPrinter{}

// Print implements [Printer.Print]
func (p *LogsPrinter) Print(r io.Reader, w io.Writer) {
	scanner := logscan.NewScanner(r)
	lw := logsLineWriter{theme: p.Theme}

	for scanner.Scan() {
		token := scanner.Token()
		lw.writeToken(token)
		if token.Kind == logscan.KindPartial || token.Kind == logscan.KindNewline {
			lw.flush(w)
		}
	}
	if err := scanner.Err(); err != nil {
		slog.Error("Failed to print log output.", "error", err)
	}
}

// logsLineWriter colors [logscan.Token] values, and buffers them so
// each line can be written to the [io.Writer] all at once.
type logsLineWriter struct {
	theme    *config.Theme
	buf      bytes.Buffer
	keyIndex int
}

// writeLine writes a single complete line (without the trailing newline)
// followed by a newline, and then flushes it.
func (lw *logsLineWriter) writeLine(w io.Writer, tokenizer *logscan.Tokenizer, line []byte) {
	for _, token := range tokenizer.Tokenize(line) {
		lw.writeToken(token)
	}
	lw.writeToken(logscan.Token{Kind: logscan.KindNewline, Text: "\n"})
	lw.flush(w)
}

func (lw *logsLineWriter) flush(w io.Writer) {
	_, _ = lw.buf.WriteTo(w)
	lw.buf.Reset()
}

func (lw *logsLineWriter) writeToken(token logscan.Token) {
	theme := lw.theme
	switch token.Kind {
	case logscan.KindKey:
		var color color.Color
		if len(theme.Logs.Key) > 0 {
			color = theme.Logs.Key[lw.keyIndex%len(theme.Logs.Key)]
		}
		lw.buf.WriteString(color.Render(token.Text))
		lw.keyIndex++
	case logscan.KindValue:
		lw.buf.WriteString(ColorDataValue(token.Text, theme).Render(token.Text))
	case logscan.KindQuote:
		lw.buf.WriteString(theme.Logs.QuotedString.Render(token.Text))

	case logscan.KindDate:
		lw.buf.WriteString(theme.Logs.Date.Render(token.Text))
	case logscan.KindGUID:
		lw.buf.WriteString(theme.Logs.GUID.Render(token.Text))
	case logscan.KindSourceRef:
		lw.buf.WriteString(theme.Logs.SourceRef.Render(token.Text))

	case logscan.KindSeverityTrace:
		lw.buf.WriteString(theme.Logs.Severity.Trace.Render(token.Text))
	case logscan.KindSeverityDebug:
		lw.buf.WriteString(theme.Logs.Severity.Debug.Render(token.Text))
	case logscan.KindSeverityInfo:
		lw.buf.WriteString(theme.Logs.Severity.Info.Render(token.Text))
	case logscan.KindSeverityWarn:
		lw.buf.WriteString(theme.Logs.Severity.Warn.Render(token.Text))
	case logscan.KindSeverityError:
		lw.buf.WriteString(theme.Logs.Severity.Error.Render(token.Text))
	case logscan.KindSeverityFatal:
		lw.buf.WriteString(theme.Logs.Severity.Fatal.Render(token.Text))
	case logscan.KindSeverityPanic:
		lw.buf.WriteString(theme.Logs.Severity.Panic.Render(token.Text))

	case logscan.KindPartial:
		lw.buf.WriteString(token.Text)

	case logscan.KindNewline:
		lw.buf.WriteByte('\n')
		lw.keyIndex = 0

	default:
		if c, ok := TryColorDataValue(token.Text, theme); ok {
			lw.buf.WriteString(c.Render(token.Text))
		} else {
			lw.buf.WriteString(token.Text)
		}
	}
}
