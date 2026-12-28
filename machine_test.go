package gmach_test

import (
	"testing"
)

type testMachine struct {
	results chan int
}

func NewTestMachine() testMachine {
	var t testMachine
	t.results = make(chan int, 3)
	return t
}

func (t *testMachine) Initialize() {
	t.results <- 0
}

func (t *testMachine) Execute() {
	t.results <- 1
}

func (t *testMachine) Terminate() {
	t.results <- 2
}

func (t *testMachine) Verify() bool {
	correct := true
	i := 0
	close(t.results)
	for val := range t.results {
		correct = correct && val == i
		i++
	}
	if i != cap(t.results) {
		correct = false
	}
	return correct
}

func TestCorrectVerify(t *testing.T) {
	m := NewTestMachine()
	m.Initialize()
	m.Execute()
	m.Terminate()
	working := m.Verify()
	if !working {
		t.Errorf("Verification result was incorrect for correct execution.")
	}
}

func TestIncorrectVerify(t *testing.T) {
	m := NewTestMachine()
	m.Execute()
	m.Initialize()
	m.Terminate()
	working := m.Verify()
	if working {
		t.Errorf("Verification result was incorrect for incorrect execution.")
	}
}

func TestMissingRunVerify(t *testing.T) {
	m := NewTestMachine()
	m.Initialize()
	working := m.Verify()
	if working {
		t.Errorf("Verification result was incorrect for incorrect execution.")
	}
}

func TestMissingInitVerify(t *testing.T) {
	m := NewTestMachine()
	m.Execute()
	working := m.Verify()
	if working {
		t.Errorf("Verification result was incorrect for incorrect execution.")
	}
}
