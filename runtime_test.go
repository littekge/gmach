package gmach_test

import (
	"testing"

	"github.com/littekge/gmach"
	"github.com/littekge/gmach/internal/testutils"
)

func TestRuntime(t *testing.T) {
	r := gmach.NewRuntime()
	m := testutils.NewStandardMachine()
	r.RegisterMachine(&m)
	if err := r.Start(); err != nil {
		t.Error(err)
	}
	correct := m.Verify()
	if !correct {
		t.Errorf("Verification result was incorrect.")
	}
}

func TestUnregistered(t *testing.T) {
	r := gmach.NewRuntime()
	err := r.Start()
	if err == nil {
		t.Errorf("Error was incorrectly reported as nil.")
	}
}
