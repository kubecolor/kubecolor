package printer

import (
	"testing"

	"github.com/kubecolor/kubecolor/config/testconfig"
)

func TestStderrPrinter_partialLineIsPrintedRightAway(t *testing.T) {
	theme := testconfig.DarkTheme
	testPartialLineIsPrintedRightAway(t, &StderrPrinter{Theme: theme},
		"error: denied\n",
		theme.Stderr.Error.Render("error: denied")+"\n")
}
