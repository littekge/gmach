package routine

import (
	"testing"
	"testing/synctest"

	"github.com/littekge/gmach/internal/testutils"
)

func TestNew(t *testing.T) {
	m := testutils.NewStandardMachine()
	r := New(&m)
	if r.Done() {
		t.Errorf("New routine incorrectly reports state as done.")
	}
}

func TestRun(t *testing.T) {
	m := testutils.NewStandardMachine()
	r := New(&m)
	r.Run()
	if !m.Verify() {
		t.Errorf("Routine fails to correctly run machine.")
	}
}

func TestWait(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := testutils.NewWaitingMachine()
		r := New(&w)
		go r.Run()
		synctest.Wait()
		waited := make(chan struct{})
		go func() {
			defer close(waited)
			r.Wait()
		}()
		synctest.Wait()
		select {
		case <-waited:
			t.Errorf("Routine did not wait despite unfinished execution.")
		default:
			w.Finish()
		}
	})
}

func TestDone(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := testutils.NewWaitingMachine()
		r := New(&w)
		go r.Run()
		synctest.Wait()
		if r.Done() {
			t.Errorf("Routine incorrectly reports completion.")
		}
		w.Finish()
		synctest.Wait()
		if !r.Done() {
			t.Errorf("Finished routine incorrectly reports activity.")
		}
	})
}

func TestWaitComplete(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := testutils.NewWaitingMachine()
		r := New(&w)
		go r.Run()
		synctest.Wait()
		waited := make(chan struct{})
		go func() {
			defer close(waited)
			r.Wait()
		}()
		synctest.Wait()
		w.Finish()
		synctest.Wait()
		select {
		case <-waited:
			return
		default:
			t.Errorf("Completed routine waited")
		}
	})
}
