package printer

import (
	"io"
	"testing"
	"time"

	"github.com/kubecolor/kubecolor/testutil"
)

// reusable test used for multiple printers
func testPartialLineIsPrintedRightAway(t *testing.T, printer Printer) {
	t.Helper()
	inR, inW := io.Pipe()
	outR, outW := io.Pipe()
	defer testutil.Close(t, inR)
	go func() {
		printer.Print(inR, outW)
		testutil.Close(t, outW)
	}()

	go testutil.Write(t, inW, []byte("Username: "))

	readCh := make(chan string)
	go func() {
		buf := make([]byte, 64)
		n, _ := outR.Read(buf)
		readCh <- string(buf[:n])
	}()
	select {
	case got := <-readCh:
		testutil.Equal(t, "Username: ", got, "partial output")
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for partial line to be printed")
	}

	go func() {
		testutil.Write(t, inW, []byte("bob\n"))
		testutil.Close(t, inW)
	}()
	rest, err := io.ReadAll(outR)
	if err != nil {
		t.Fatalf("failed to read output: %s", err)
	}
	testutil.Equal(t, "bob\n", string(rest), "rest of output")
}
