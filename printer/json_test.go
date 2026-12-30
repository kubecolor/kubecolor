package printer

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/kubecolor/kubecolor/config/testconfig"
	"github.com/kubecolor/kubecolor/testutil"
)

func TestJSONPrinter_fail(t *testing.T) {
	var logBuf bytes.Buffer
	testutil.SetTestLogger(t, &logBuf)

	var outBuf bytes.Buffer
	printer := JSONPrinter{Theme: testconfig.NullTheme}
	printer.Print(testutil.DummyReader{ReadFunc: func(b []byte) (int, error) { return 0, errors.New("test") }}, &outBuf)

	testutil.Equal(t, "", outBuf.String(), "output")
	testutil.Equal(t, "level=ERROR msg=\"Failed to print JSON output.\" error=test\n", logBuf.String(), "logs")
}

func TestJSONPrinter_arrayValueWithColonSpace(t *testing.T) {
	theme := testconfig.DarkTheme
	printer := JSONPrinter{Theme: theme}
	var outBuf bytes.Buffer
	printer.Print(strings.NewReader(`{
    "command": [
        "echo hello: world",
        "\"a: b\": c"
    ],
    "k\"e: y": "v"
}
`), &outBuf)

	want := "{\n" +
		`    "` + ColorDataKey(4, 4, theme.Data.Key).Render("command") + `": [` + "\n" +
		`        "` + theme.Data.String.Render("echo hello: world") + `",` + "\n" +
		`        "` + theme.Data.String.Render(`\"a: b\": c`) + `"` + "\n" +
		"    ],\n" +
		`    "` + ColorDataKey(4, 4, theme.Data.Key).Render(`k\"e: y`) + `": "` + theme.Data.String.Render("v") + `"` + "\n" +
		"}\n"
	testutil.Equal(t, want, outBuf.String(), "JSON array values containing \": \"")
}
