package printer

import (
	"bufio"
	"fmt"
	"io"
	"log/slog"
	"strings"

	"github.com/kubecolor/kubecolor/config"
	"github.com/kubecolor/kubecolor/internal/bytesutil"
	"github.com/kubecolor/kubecolor/internal/stringutil"
)

// YAMLPrinter is used on "kubectl get -o yaml" output
type YAMLPrinter struct {
	Theme                *config.Theme
	stringQuote          string // opening quote of a quoted string that continues on the next line
	plainScalarMinIndent int    // minimum indent for a continuation (only the trimmed text is colored)
	blockScalarIndent    int    // offset where coloring starts (extra indentation is part of the value)
	nextLineSetsIndent   bool
}

// ensures it implements the interface
var _ Printer = &YAMLPrinter{}

// Print implements [Printer.Print]
func (p *YAMLPrinter) Print(r io.Reader, w io.Writer) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(nil, bytesutil.MaxLineLength)
	for scanner.Scan() {
		line := scanner.Text()
		p.printLineAsYAMLFormat(line, w)
	}
	if err := scanner.Err(); err != nil {
		slog.Error("Failed to print YAML output.", "error", err)
	}
}

func (p *YAMLPrinter) printLineAsYAMLFormat(line string, w io.Writer) {
	indentLen := findIndent(line) // can be 0
	indent := line[:indentLen]
	trimmedLine := line[indentLen:]

	if p.nextLineSetsIndent || p.blockScalarIndent > 0 {
		// blank lines inside a block scalar are part of the string,
		// and are commonly written without any indentation
		if trimmedLine == "" {
			fmt.Fprintf(w, "%s\n", line)
			return
		}
	}

	if p.nextLineSetsIndent {
		p.blockScalarIndent = indentLen
		p.nextLineSetsIndent = false
	}

	if p.blockScalarIndent > 0 {
		if indentLen >= p.blockScalarIndent {
			fmt.Fprintf(w, "%s%s\n", line[:p.blockScalarIndent], p.Theme.Data.String.Render(line[p.blockScalarIndent:]))
			return
		} else {
			p.blockScalarIndent = 0
		}
	}

	if p.stringQuote != "" {
		// key: 'the operators''
		//   choice'
		if trimmedLine == "" {
			fmt.Fprintf(w, "%s\n", line)
			return
		}
		if isQuoteClosed(trimmedLine, p.stringQuote) {
			fmt.Fprintf(w, "%s%s%s\n", indent, p.Theme.Data.String.Render(trimmedLine[:len(trimmedLine)-1]), p.stringQuote)
			p.stringQuote = ""
		} else {
			fmt.Fprintf(w, "%s%s\n", indent, p.Theme.Data.String.Render(trimmedLine))
		}
		return
	}

	if p.plainScalarMinIndent > 0 {
		// key: the answer is
		//   42
		if trimmedLine == "" {
			fmt.Fprintf(w, "%s\n", line)
			return
		}
		if indentLen >= p.plainScalarMinIndent && !strings.HasPrefix(trimmedLine, "#") {
			fmt.Fprintf(w, "%s%s\n", indent, p.Theme.Data.String.Render(trimmedLine))
			if hasInlineYAMLComment(trimmedLine) {
				p.plainScalarMinIndent = 0
			}
			return
		}
		p.plainScalarMinIndent = 0
	}

	if item, ok := strings.CutPrefix(trimmedLine, "- "); ok {
		// - |
		//   multiline string
		if header, num, ok := p.colorizeBlockScalarHeader(item); ok {
			fmt.Fprintf(w, "%s- %s\n", indent, header)
			p.startBlockScalar(indentLen, num)
			return
		}
	}

	if colon := yamlKeyColon(trimmedLine); colon >= 0 {
		if colon == len(trimmedLine)-1 {
			// key:
			fmt.Fprintf(w, "%s%s\n", indent, p.colorizeYAMLKey(trimmedLine, indentLen, 2))
			return
		}

		key, val := trimmedLine[:colon], trimmedLine[colon+2:]
		// key: |
		//   multiline string
		if header, num, ok := p.colorizeBlockScalarHeader(val); ok {
			fmt.Fprintf(w, "%s%s: %s\n", indent, p.colorizeYAMLKey(key, indentLen, 2), header)
			// the indentation indicator is relative to the key, which
			// comes after any leading "- " sequence indicators
			p.startBlockScalar(indentLen+countLeadingSequenceIndicators(key)*2, num)
			return
		}

		if quote, afterQuote, ok := stringutil.CutPrefixAny(val, "\"", "'"); ok && !isQuoteClosed(afterQuote, quote) {
			// key: "value
			// (missing final quote)
			fmt.Fprintf(w, "%s%s: %s%s\n", indent, p.colorizeYAMLKey(key, indentLen, 2), quote, p.Theme.Data.String.Render(afterQuote))
			p.stringQuote = quote
			return
		}

		// key: value
		fmt.Fprintf(w, "%s%s: %s\n", indent, p.colorizeYAMLKey(key, indentLen, 2), p.colorizeYAMLValue(val))
		if !strings.HasPrefix(key, "#") && canStartPlainMultiline(val) {
			// - key: first line
			//     second line
			//   other: value
			p.plainScalarMinIndent = indentLen + countLeadingSequenceIndicators(key)*2 + 1
		}
		return
	}

	if n := countLeadingSequenceIndicators(trimmedLine); n > 0 {
		prefix, item := trimmedLine[:n*2], trimmedLine[n*2:]
		if quote, afterQuote, ok := stringutil.CutPrefixAny(item, "\"", "'"); ok && !isQuoteClosed(afterQuote, quote) {
			// - "first line
			//   second line"
			fmt.Fprintf(w, "%s%s%s%s\n", indent, prefix, quote, p.Theme.Data.String.Render(afterQuote))
			p.stringQuote = quote
			return
		}
		if canStartPlainMultiline(item) {
			// - - first line
			//     second line
			p.plainScalarMinIndent = indentLen + (n-1)*2 + 1
		}
	}

	fmt.Fprintf(w, "%s%s\n", indent, p.colorizeYAMLValue(trimmedLine))
}

// yamlKeyColon returns the index of the mapping separator, or -1 if there
// isn't one. In a sequence, - 'a: b' is a string but - 'a: b': c is a mapping.
func yamlKeyColon(line string) int {
	start := countLeadingSequenceIndicators(line) * 2
	quote, _, quoted := stringutil.CutPrefixAny(line[start:], "\"", "'")
	if quoted {
		start++
	}
	for i := start; i < len(line); i++ {
		if line[i] != ':' || (i+1 < len(line) && line[i+1] != ' ') {
			continue
		}
		if !quoted || isQuoteClosed(strings.TrimRight(line[start:i], " \t"), quote) {
			return i
		}
	}
	return -1
}

// colorizeBlockScalarHeader parses a block scalar header, such as "|", ">-",
// "|2", ">+4" or "|2-". The indentation and chomping indicators may come in
// either order. It returns the colorized header and the indentation
// indicator, which is 0 when omitted.
func (p *YAMLPrinter) colorizeBlockScalarHeader(s string) (header string, indent int, ok bool) {
	if s == "" || (s[0] != '|' && s[0] != '>') {
		return "", 0, false
	}
	isChomp := func(s string) bool { return s != "" && (s[0] == '-' || s[0] == '+') }
	isIndent := func(s string) bool { return s != "" && s[0] >= '1' && s[0] <= '9' }

	before, rest := s[:1], s[1:]
	if isChomp(rest) {
		before, rest = s[:2], rest[1:]
	}
	var num, after string
	if isIndent(rest) {
		num, rest = rest[:1], rest[1:]
		if len(before) == 1 && isChomp(rest) {
			after, rest = rest[:1], rest[1:]
		}
	}
	if rest != "" {
		return "", 0, false
	}
	if num == "" {
		return before, 0, true
	}
	return before + p.colorizeYAMLValue(num) + after, int(num[0] - '0'), true
}

func (p *YAMLPrinter) startBlockScalar(parentIndent, indentIndicator int) {
	if indentIndicator == 0 {
		p.nextLineSetsIndent = true
		return
	}
	p.blockScalarIndent = parentIndent + indentIndicator
}

func countLeadingSequenceIndicators(key string) int {
	var n int
	for {
		after, ok := strings.CutPrefix(key, "- ")
		if !ok {
			return n
		}
		key = after
		n++
	}
}

func (p *YAMLPrinter) colorizeYAMLKey(key string, indentCnt, basicWidth int) string {
	hasColon := strings.HasSuffix(key, ":")
	hasLeadingDash := strings.HasPrefix(key, "- ")
	key = strings.TrimSuffix(key, ":")
	key = strings.TrimPrefix(key, "- ")

	format := "%s"
	if hasColon {
		format += ":"
	}

	if hasLeadingDash {
		format = "- " + format
		indentCnt += 2
	}

	return fmt.Sprintf(format, ColorDataKey(indentCnt, basicWidth, p.Theme.Data.Key).Render(key))
}

func (p *YAMLPrinter) colorizeYAMLValue(value string) string {
	switch value {
	case "{}", "- {}", "[]", "- []":
		return value
	}

	value, hasLeadingDash := strings.CutPrefix(value, "- ")
	quote, unquotedValue, isDoubleQuoted := stringutil.CutSurroundingAny(value, "\"'")
	color := ColorDataValue(value, p.Theme)

	switch {
	case hasLeadingDash && isDoubleQuoted:
		return fmt.Sprintf(`- %c%s%c`, quote, color.Render(unquotedValue), quote)
	case hasLeadingDash:
		return fmt.Sprintf(`- %s`, color.Render(value))
	case isDoubleQuoted:
		return fmt.Sprintf(`%c%s%c`, quote, color.Render(unquotedValue), quote)
	default:
		return color.Render(value)
	}
}

// isQuoteClosed reports whether s ends with the closing quote. A single quote
// escaped by doubling it, or a double quote escaped with a backslash, does not
// close the string.
func isQuoteClosed(s, quote string) bool {
	rest, ok := strings.CutSuffix(s, quote)
	if !ok {
		return false
	}
	escape := `\`
	if quote == "'" {
		escape = "'"
	}
	return (len(rest)-len(strings.TrimRight(rest, escape)))%2 == 0
}

// canStartPlainMultiline reports whether val can begin an unquoted YAML
// plain scalar that continues onto subsequent more-indented lines.
func canStartPlainMultiline(val string) bool {
	val = strings.TrimLeft(val, " \t")
	if val == "" {
		return false
	}
	switch val[0] {
	case '#', '"', '\'', '{', '}', '[', ']', '|', '>', '&', '*', '!', '%', '@', '`', ',':
		return false
	case '-', '?', ':':
		if len(val) == 1 || val[1] == ' ' || val[1] == '\t' {
			return false
		}
	}
	return !hasInlineYAMLComment(val)
}

func hasInlineYAMLComment(s string) bool {
	return strings.Contains(s, " #") || strings.Contains(s, "\t#")
}
