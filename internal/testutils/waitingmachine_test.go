package testutils_test

import (
	"testing"
	"testing/synctest"

	"github.com/littekge/gmach/internal/testutils"
)

func TestCorrectExecution(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := testutils.NewWaitingMachine()
		w.Initialize()
		done := make(chan struct{})
		go func() {
			w.Execute()
			close(done)
		}()

		synctest.Wait()

		select {
		case <-done:
			t.Errorf("WaitingMachine reports done before Finish() called.")
		default:

		}
		w.Finish()
		<-done
		w.Terminate()
		if !w.Verify() {
			t.Errorf("Verification result was incorrect for correct execution.")
		}
	})
}
