package testutils_test

import (
	"testing"

	"github.com/littekge/gmach/internal/testutils"
)

func TestCorrectVerify(t *testing.T) {
	m := testutils.NewStandardMachine()
	m.Initialize()
	m.Execute()
	m.Terminate()
	working := m.Verify()
	if !working {
		t.Errorf("Verification result was incorrect for correct execution.")
	}
}

func TestIncorrectVerify(t *testing.T) {
	m := testutils.NewStandardMachine()
	m.Execute()
	m.Initialize()
	m.Terminate()
	working := m.Verify()
	if working {
		t.Errorf("Verification result was incorrect for incorrect execution.")
	}
}

func TestMissingRunVerify(t *testing.T) {
	m := testutils.NewStandardMachine()
	m.Initialize()
	working := m.Verify()
	if working {
		t.Errorf("Verification result was incorrect for incorrect execution.")
	}
}

func TestMissingInitVerify(t *testing.T) {
	m := testutils.NewStandardMachine()
	m.Execute()
	working := m.Verify()
	if working {
		t.Errorf("Verification result was incorrect for incorrect execution.")
	}
}
