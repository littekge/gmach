package routine

import (
	"testing"

	"github.com/littekge/gmach/internal/testutils"
)

func TestNew(t *testing.T) {
	m := testutils.NewStandardMachine()
	r := New(&m)
	if r.Done() {
		t.Errorf("New routine reports state as done.")
	}
}

func TestRun(t *testing.T) {
	m := testutils.NewStandardMachine()
	r := New(&m)
	r.Run()
	if !m.Verify() {
		t.Errorf("Routine does not correctly run machine.")
	}
}

func TestDone(t *testing.T) {
	w := testutils.NewWaitingMachine()
	r := New(&w)
	go r.Run()
}

func TestWait(t *testing.T) {
}

func TestWaitComplete(t *testing.T) {
}
