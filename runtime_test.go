package gmach_test

import (
	"testing"

	"github.com/littekge/gmach"
)

func TestRuntime(t *testing.T) {
	r := gmach.NewRuntime()
	var m gmach.Machine
	m = NewTestMachine()
	r.RegisterMachine(m)
}
