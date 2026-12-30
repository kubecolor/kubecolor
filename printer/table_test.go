package printer

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/kubecolor/kubecolor/config/testconfig"
	"github.com/kubecolor/kubecolor/testutil"
)

func TestTablePrinter_fail(t *testing.T) {
	var logBuf bytes.Buffer
	testutil.SetTestLogger(t, &logBuf)

	var outBuf bytes.Buffer
	printer := TablePrinter{Theme: testconfig.NullTheme}
	printer.Print(testutil.DummyReader{ReadFunc: func(b []byte) (int, error) { return 0, errors.New("test") }}, &outBuf)

	testutil.Equal(t, "", outBuf.String(), "output")
	testutil.Equal(t, "level=ERROR msg=\"Failed to print table output.\" error=test\n", logBuf.String(), "logs")
}

func TestTablePrinter_shortWhitespaceLine(t *testing.T) {
	// The blank line starts a new table, where the first column is at index 4,
	// but the whitespace-only line is shorter than that.
	input := "NAME   SCRIPT\nrun    #!/bin/sh\n\n  \n    echo hi\n"

	var outBuf bytes.Buffer
	printer := NewTablePrinter(true, testconfig.NullTheme, nil)
	printer.Print(strings.NewReader(input), &outBuf)

	testutil.Equal(t, input, outBuf.String(), "output")
}
