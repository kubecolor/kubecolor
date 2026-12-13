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

	// Buffer the lines so we can write them to the io.Writer all at once
	var lineBuffer bytes.Buffer
	var keyIndex int

	for scanner.Scan() {
		token := scanner.Token()

		switch token.Kind {
		case logscan.KindKey:
			var color color.Color
			if len(p.Theme.Logs.Key) > 0 {
				color = p.Theme.Logs.Key[keyIndex%len(p.Theme.Logs.Key)]
			}
			lineBuffer.WriteString(color.Render(token.Text))
			keyIndex++
		case logscan.KindValue:
			lineBuffer.WriteString(ColorDataValue(token.Text, p.Theme).Render(token.Text))
		case logscan.KindQuote:
			lineBuffer.WriteString(p.Theme.Logs.QuotedString.Render(token.Text))

		case logscan.KindDate:
			lineBuffer.WriteString(p.Theme.Logs.Date.Render(token.Text))
		case logscan.KindGUID:
			lineBuffer.WriteString(p.Theme.Logs.GUID.Render(token.Text))
		case logscan.KindSourceRef:
			lineBuffer.WriteString(p.Theme.Logs.SourceRef.Render(token.Text))

		case logscan.KindSeverityTrace:
			lineBuffer.WriteString(p.Theme.Logs.Severity.Trace.Render(token.Text))
		case logscan.KindSeverityDebug:
			lineBuffer.WriteString(p.Theme.Logs.Severity.Debug.Render(token.Text))
		case logscan.KindSeverityInfo:
			lineBuffer.WriteString(p.Theme.Logs.Severity.Info.Render(token.Text))
		case logscan.KindSeverityWarn:
			lineBuffer.WriteString(p.Theme.Logs.Severity.Warn.Render(token.Text))
		case logscan.KindSeverityError:
			lineBuffer.WriteString(p.Theme.Logs.Severity.Error.Render(token.Text))
		case logscan.KindSeverityFatal:
			lineBuffer.WriteString(p.Theme.Logs.Severity.Fatal.Render(token.Text))
		case logscan.KindSeverityPanic:
			lineBuffer.WriteString(p.Theme.Logs.Severity.Panic.Render(token.Text))

		case logscan.KindPartial:
			lineBuffer.WriteString(token.Text)
			_, _ = lineBuffer.WriteTo(w)
			lineBuffer.Reset()

		case logscan.KindNewline:
			lineBuffer.WriteByte('\n')
			lineBuffer.WriteTo(w)
			lineBuffer.Reset()
			keyIndex = 0

		default:
			if c, ok := TryColorDataValue(token.Text, p.Theme); ok {
				lineBuffer.WriteString(c.Render(token.Text))
			} else {
				lineBuffer.WriteString(token.Text)
			}
		}
	}
	if err := scanner.Err(); err != nil {
		slog.Error("Failed to print log output.", "error", err)
	}
}
