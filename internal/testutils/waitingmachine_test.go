package testutils_test

import (
	"testing"

	"github.com/littekge/gmach/internal/testutils"
)

func TestWait(t *testing.T) {
	w := testutils.NewWaitingMachine()
	w.Initialize()
	go w.Execute()
	w.Finish()
	w.Wait()
	w.Terminate()
	if !w.Verify() {
		t.Errorf("Verification result was incorrect for correct execution.")
	}
}
