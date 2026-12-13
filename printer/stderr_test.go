package printer

import (
	"testing"

	"github.com/kubecolor/kubecolor/config/testconfig"
)

func TestStderrPrinter_partialLineIsPrintedRightAway(t *testing.T) {
	testPartialLineIsPrintedRightAway(t, &StderrPrinter{Theme: testconfig.NullTheme})
}
