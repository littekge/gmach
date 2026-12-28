package gmach_test

import (
	"testing"

	"github.com/littekge/gmach"
)

func TestRuntime(t *testing.T) {
	r := gmach.NewRuntime()
	m := NewTestMachine()
	r.RegisterMachine(&m)
	r.Start()
	correct := m.Verify()
	if !correct {
		t.Errorf("Verification result was incorrect.")
	}
}
