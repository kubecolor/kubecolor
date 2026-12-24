package printer

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/kubecolor/kubecolor/testutil"
)

func TestVersionPrinter_fail(t *testing.T) {
	var logBuf bytes.Buffer
	testutil.SetTestLogger(t, &logBuf)

	var outBuf bytes.Buffer
	printer := VersionPrinter{}
	printer.Print(testutil.DummyReader{ReadFunc: func(b []byte) (int, error) { return 0, errors.New("test") }}, &outBuf)

	testutil.Equal(t, "", outBuf.String(), "output")
	testutil.Equal(t, "level=ERROR msg=\"Failed to print version output.\" error=test\n", logBuf.String(), "logs")
}

func TestVersionInjectorPrinters_noObject(t *testing.T) {
	tests := []struct {
		name    string
		printer Printer
		input   string
	}{
		{name: "yaml empty", printer: &VersionYAMLInjectorPrinter{}, input: ""},
		{name: "yaml null", printer: &VersionYAMLInjectorPrinter{}, input: "null\n"},
		{name: "json empty", printer: &VersionJSONInjectorPrinter{}, input: ""},
		{name: "json null", printer: &VersionJSONInjectorPrinter{}, input: "null\n"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var outBuf bytes.Buffer
			tc.printer.Print(strings.NewReader(tc.input), &outBuf)
			testutil.Equal(t, tc.input, outBuf.String(), "output")
		})
	}
}
