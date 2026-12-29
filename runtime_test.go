package gmach_test

import (
	"testing"

	"github.com/littekge/gmach"
	"github.com/littekge/gmach/internal/testutils"
)

func TestRuntime(t *testing.T) {
	r := gmach.NewRuntime()
	m := testutils.NewTestMachine()
	r.RegisterMachine(&m)
	r.Start()
	correct := m.Verify()
	if !correct {
		t.Errorf("Verification result was incorrect.")
	}
}
