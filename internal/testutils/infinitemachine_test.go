package testutils_test

import (
	"testing"
	"testing/synctest"

	"github.com/littekge/gmach/internal/testutils"
)

func TestInfiniteMachine(t *testing.T) {
	synctest.Test(t, func(*testing.T) {
		i := testutils.NewInfiniteMachine()
		i.Initialize()
	})
}
