package routine

import (
	"testing"

	"github.com/littekge/gmach/internal/testutils"
)

func TestWait(t *testing.T) {
	m := testutils.NewTestMachine()
	r := New(&m)
	go r.Run()
}
