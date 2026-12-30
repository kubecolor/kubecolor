package printer

import (
	"fmt"
	"io"
	"log/slog"
	"strings"

	"github.com/kubecolor/kubecolor/config/color"
	"github.com/kubecolor/kubecolor/internal/linescanner"
)

// VerbPrinter is used in change commands like "kubectl apply" output:
//
//	$ kubectl apply
//	deployment.apps/foo unchanged
//	deployment.apps/bar created
//	deployment.apps/quux configured
//
// But it is also used to colorize commands like:
//
// - kubectl autoscale
// - kubectl certificate
// - kubectl cordon
// - kubectl create
// - kubectl delete
// - kubectl drain
// - kubectl expose
// - kubectl patch
// - kubectl replace
// - kubectl set
// - kubectl taint
// - kubectl uncordon
type VerbPrinter struct {
	// VerbColor is used for verbs at the end of the line (followed by optional "dry-run"), e.g:
	// 	 pod/nginx-28729634-nh2vc evicted
	// 	 pod "nginx-28729634-nh2vc" deleted (dry run)
	VerbColor map[string]color.Color

	// PrefixVerbColor is used for verbs that are prefixes instead of suffixes, e.g:
	// 	 evicting pod nginx/nginx-28729634-nh2vc
	PrefixVerbColor map[string]color.Color

	// DryRunColor is used on the "(dry run)" or "(server dry run)" suffix of a line.
	DryRunColor color.Color

	// FallbackColor is used when no verbs has matched on the output line.
	FallbackColor color.Color
}

// ensures it implements the interface
var _ Printer = &VerbPrinter{}

const (
	dryRunClientSuffix = "(dry run)"
	dryRunServerSuffix = "(server dry run)"
)

// Print implements [Printer.Print]
func (p *VerbPrinter) Print(r io.Reader, w io.Writer) {
	scanner := linescanner.New(r)
	for scanner.Scan() {
		line := scanner.Text()
		if scanner.IsPartial() {
			// e.g the confirmation prompt from "kubectl delete --interactive"
			_, _ = fmt.Fprint(w, line)
			continue
		}
		// A continued line is colored as a line of its own, as it's usually the
		// output after the user has answered a prompt, e.g:
		//	Do you want to continue? (y/n): pod "nginx" deleted
		//	                                ^^^^^^^^^^^^^^^^^^^
		if line == "" {
			fmt.Fprintln(w, line)
			continue
		}

		colored, isColored := p.colorizeVerb(line)
		if isColored {
			colored = p.colorizeDryRun(colored)
		} else {
			colored = p.FallbackColor.Render(line)
		}

		fmt.Fprintln(w, colored)
	}
	if err := scanner.Err(); err != nil {
		slog.Error("Failed to print verbs output.", "error", err)
	}
}

func (p *VerbPrinter) colorizeVerb(line string) (string, bool) {
	type Match struct {
		Before, Verb, After string
		Color               color.Color
	}
	var anyMatch bool
	var match Match

	for verb, color := range p.VerbColor {
		idx := strings.LastIndex(line, verb)
		if idx == -1 || idx == 0 {
			// don't colorize first word
			continue
		}
		before := line[:idx]
		after := line[idx+len(verb):]

		if !strings.HasSuffix(before, " ") {
			// must be after a space
			continue
		}

		if !anyMatch || len(verb) > len(match.Verb) {
			match = Match{Before: before, Verb: verb, After: after, Color: color}
			anyMatch = true
		}
	}

	if anyMatch {
		line = fmt.Sprintf("%s%s%s", match.Before, match.Color.Render(match.Verb), match.After)
	}

	for verbPrefix, color := range p.PrefixVerbColor {
		after, ok := strings.CutPrefix(line, verbPrefix)
		if !ok {
			continue
		}

		if !strings.HasPrefix(after, " ") {
			// must be before a space
			continue
		}

		return color.Render(verbPrefix) + after, true
	}

	return line, anyMatch
}

func (p *VerbPrinter) colorizeDryRun(line string) string {
	if before, ok := strings.CutSuffix(line, dryRunClientSuffix); ok {
		return before + p.DryRunColor.Render(dryRunClientSuffix)
	}
	if before, ok := strings.CutSuffix(line, dryRunServerSuffix); ok {
		return before + p.DryRunColor.Render(dryRunServerSuffix)
	}
	return line
}
