package printer

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/gookit/color"
	"github.com/kubecolor/kubecolor/config/testconfig"
	"github.com/kubecolor/kubecolor/testutil"
)

func TestDescribePrinter_fail(t *testing.T) {
	var logBuf bytes.Buffer
	testutil.SetTestLogger(t, &logBuf)

	var outBuf bytes.Buffer
	printer := DescribePrinter{}
	printer.Print(testutil.DummyReader{ReadFunc: func(b []byte) (int, error) { return 0, errors.New("test") }}, &outBuf)

	testutil.Equal(t, "", outBuf.String(), "output")
	testutil.Equal(t, "level=ERROR msg=\"Failed to print describe output.\" error=test\n", logBuf.String(), "logs")
}

func TestDescribePrinter_keepsValueSpacing(t *testing.T) {
	// Example from describing a ConfigMap that contains a TOML file
	input := "app.toml:\n" +
		"----\n" +
		"[server]\n" +
		"  host = \"0.0.0.0\"\n" +
		"  port = 8080\n" +
		"  empty = \n"

	var outBuf bytes.Buffer
	printer := DescribePrinter{TablePrinter: NewTablePrinter(false, testconfig.DarkTheme, nil)}
	printer.Print(strings.NewReader(input), &outBuf)

	testutil.Equal(t, input, color.ClearCode(outBuf.String()), "output")
}
