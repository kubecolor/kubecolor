package printer

import (
	"testing"
	"time"

	"github.com/kubecolor/kubecolor/config"
	"github.com/kubecolor/kubecolor/config/color"
	"github.com/kubecolor/kubecolor/config/testconfig"
)

func Test_colorSingleStatus(t *testing.T) {
	theme := &config.Theme{}
	theme.Status.Error = color.MustParse("red")
	theme.Status.Warning = color.MustParse("yellow")
	theme.Status.Success = color.MustParse("green")

	tests := []struct {
		status string
		want   color.Color
		ok     bool
	}{
		// keywords
		{"FailedMount", theme.Status.Error, true},
		{"Init:PreStartHookError", theme.Status.Error, true},
		{"InvalidSelector", theme.Status.Error, true},
		{"NetworkNotReady", theme.Status.Error, true},
		{"SchedulingDisabled", theme.Status.Warning, true},
		{"ProbeWarning", theme.Status.Warning, true},
		{"MemoryPressure", theme.Status.Warning, true},
		{"KubeletHasInsufficientPID", theme.Status.Warning, true},
		{"ContainersReady", theme.Status.Success, true},
		// exact names without keywords
		{"Lost", theme.Status.Error, true},
		{"NotReady", theme.Status.Error, true},
		{"NodeNotReady", theme.Status.Warning, true},
		{"Unschedulable", theme.Status.Error, true},
		{"Succeeded", theme.Status.Success, true},
		{"KubeletHasNoDiskPressure", theme.Status.Success, true},
		{"Degraded", theme.Status.Error, true},
		{"Progressing", theme.Status.Warning, true},
		{"Healthy", theme.Status.Success, true},
		// Elastic-style health
		{"green", theme.Status.Success, true},
		{"yellow", theme.Status.Warning, true},
		{"red", theme.Status.Error, true},
		{"error", theme.Status.Error, true},
		{"ready", theme.Status.Success, true},
		// not statuses
		{"<invalid>", theme.Data.Null, true},
		{"nginx", color.Color{}, false},
	}
	for _, tc := range tests {
		t.Run(tc.status, func(t *testing.T) {
			got, ok := colorSingleStatus(tc.status, theme)
			if ok != tc.ok {
				t.Fatalf("ok: want %t, got %t", tc.ok, ok)
			}
			if want := tc.want.Render(tc.status); got != want {
				t.Errorf("want %q, got %q", want, got)
			}
		})
	}
}

func Test_ColorDuration(t *testing.T) {
	// Distinct colors so overflow (data.duration) is never confused with a
	// gradient color (data.durationFresh).
	theme := &config.Theme{
		Data: config.ThemeData{
			DurationFresh: color.MustParseSlice("green/yellow/red"),
			Duration:      color.MustParse("cyan"), // overflow / fallback color
		},
	}

	tests := []struct {
		name       string
		thresholds config.DurationSlice
		age        time.Duration
		expected   string
	}{
		{"empty thresholds -> overflow", config.DurationSlice{}, 30 * time.Minute, "cyan"},

		{"single threshold, below -> first color", config.MustParseDurationSlice("1h"), 30 * time.Minute, "green"},
		{"single threshold, at/above -> overflow", config.MustParseDurationSlice("1h"), 2 * time.Hour, "cyan"},

		{"three thresholds, bucket 0", config.MustParseDurationSlice("1h/6h/1d"), 30 * time.Minute, "green"},
		{"three thresholds, bucket 1", config.MustParseDurationSlice("1h/6h/1d"), 3 * time.Hour, "yellow"},
		{"three thresholds, bucket 2", config.MustParseDurationSlice("1h/6h/1d"), 12 * time.Hour, "red"},
		{"three thresholds, overflow", config.MustParseDurationSlice("1h/6h/1d"), 48 * time.Hour, "cyan"},

		{"more thresholds than colors -> surplus bucket uses overflow", config.MustParseDurationSlice("1h/6h/1d/7d"), 48 * time.Hour, "cyan"},

		{"more colors than thresholds -> extras ignored, overflow above", config.MustParseDurationSlice("1h"), 2 * time.Hour, "cyan"},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := ColorDuration(tt.age, tt.thresholds, theme)
			if got.String() != tt.expected {
				t.Errorf("fail: got: %q, expected: %q", got, tt.expected)
			}
		})
	}
}

// When theme.data.duration is unset, overflow ages must behave differently
// depending on whether thresholds are configured:
//   - no thresholds  -> noop color, so table column cycling still applies
//   - thresholds set -> the first table column color, so it reads as a normal
//     column instead of the arbitrary cycled color for the age column's index
func Test_ColorDuration_unsetOverflow(t *testing.T) {
	theme := &config.Theme{
		Table: config.ThemeTable{
			Columns: color.MustParseSlice("white/cyan/magenta"),
		},
		Data: config.ThemeData{
			DurationFresh: color.MustParseSlice("green/yellow"),
			// Duration intentionally left unset (noop)
		},
	}

	noThresholds := ColorDuration(48*time.Hour, config.DurationSlice{}, theme)
	if !noThresholds.IsNoop() {
		t.Errorf("no thresholds: expected noop color (allow cycling), got %q", noThresholds)
	}

	withThresholds := ColorDuration(48*time.Hour, config.MustParseDurationSlice("1h/24h"), theme)
	if withThresholds.String() != "white" {
		t.Errorf("with thresholds: expected first table column color, got %q", withThresholds)
	}
}

func Test_getColorByKeyIndent(t *testing.T) {
	tests := []struct {
		name             string
		theme            *config.Theme
		indent           int
		basicIndentWidth int
		expected         string
	}{
		{"dark depth: 1", testconfig.DarkTheme, 2, 2, "cyan"},
		{"light depth: 1", testconfig.LightTheme, 2, 2, "blue"},
		{"dark depth: 2", testconfig.DarkTheme, 4, 2, "hicyan"},
		{"light depth: 2", testconfig.LightTheme, 4, 2, "hiblue"},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := ColorDataKey(tt.indent, tt.basicIndentWidth, tt.theme.Base.Key)
			if got.String() != tt.expected {
				t.Errorf("fail: got: %q, expected: %q", got, tt.expected)
			}
		})
	}
}

func Test_getColorByValueType(t *testing.T) {
	tests := []struct {
		name     string
		theme    *config.Theme
		val      string
		expected string
	}{
		{"dark null", testconfig.DarkTheme, "null", "gray:italic"},
		{"light null", testconfig.LightTheme, "<none>", "gray:italic"},

		{"dark true", testconfig.DarkTheme, "true", "green"},
		{"light true", testconfig.LightTheme, "true", "green"},

		{"dark false", testconfig.DarkTheme, "false", "red"},
		{"light false", testconfig.LightTheme, "false", "red"},

		{"dark number", testconfig.DarkTheme, "123", "magenta"},
		{"light number", testconfig.LightTheme, "456", "magenta"},
		{"decimal without leading digit", testconfig.DarkTheme, ".5", "magenta"},
		{"decimal without trailing digit", testconfig.DarkTheme, "5.", "magenta"},

		{"dark string", testconfig.DarkTheme, "aaa", "hiyellow"},
		{"light string", testconfig.LightTheme, "12345a", "yellow"},
		{"decimal point without digits", testconfig.DarkTheme, ".", "hiyellow"},
		{"signed decimal point without digits", testconfig.DarkTheme, "-.", "hiyellow"},

		// Kubernetes quantities: a number, then a binary (Ki, Mi, ...) or
		// decimal (n, u, m, k, M, ...) suffix
		{"quantity milli", testconfig.DarkTheme, "250m", "magenta"},
		{"quantity mebi", testconfig.DarkTheme, "64Mi", "magenta"},
		{"quantity kibi", testconfig.DarkTheme, "2036900Ki", "magenta"},
		{"quantity signed kibi", testconfig.DarkTheme, "+1Ki", "magenta"},
		{"quantity nano", testconfig.DarkTheme, "125346n", "magenta"},
		{"quantity micro", testconfig.DarkTheme, "500u", "magenta"},
		{"suffix without a number", testconfig.DarkTheme, "Gi", "hiyellow"},
		{"milli without a number", testconfig.DarkTheme, "m", "hiyellow"},
		{"lowercase kibi is no suffix", testconfig.DarkTheme, "1ki", "hiyellow"},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := ColorDataValue(tt.val, tt.theme)
			if got.String() != tt.expected {
				t.Errorf("fail: got: %v, expected: %v", got, tt.expected)
			}
		})
	}
}

func Test_findIndent(t *testing.T) {
	tests := []struct {
		line     string
		expected int
	}{
		{"no indent", 0},
		{"  2 indent", 2},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.line, func(t *testing.T) {
			t.Parallel()
			got := findIndent(tt.line)
			if got != tt.expected {
				t.Errorf("fail: got: %v, expected: %v", got, tt.expected)
			}
		})
	}
}

func Test_isAllUpper(t *testing.T) {
	tests := []struct {
		line     string
		expected bool
	}{
		{"NAME", true},
		{"NAME   READY   STATUS   RESTARTS   AGE", true},
		{"  NAMESPACE   NAME", true},
		{"NAME   CPU(cores)", false},
		{"nginx-dnmv5   1/1   Running", false},
		{"Name", false},
		{"*.*   []   []   [*]", false},
		// no letters at all, so these are data rows and not headers
		{"", false},
		{"3", false},
		{"3   10", false},
		{"1/1   0", false},
	}
	for _, tt := range tests {
		t.Run(tt.line, func(t *testing.T) {
			t.Parallel()
			got := isAllUpper(tt.line)
			if got != tt.expected {
				t.Errorf("fail: got: %v, expected: %v", got, tt.expected)
			}
		})
	}
}
