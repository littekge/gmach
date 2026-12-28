package gmach_test

import (
	"testing"
)

type testMachine struct {
	results chan int
}

func NewTestMachine() testMachine {
	var t testMachine
	t.results = make(chan int, 2)
	return t
}

func (t *testMachine) Init() {
	t.results <- 0
}

func (t *testMachine) Run() {
	t.results <- 1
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
	m.Init()
	m.Run()
	working := m.Verify()
	if !working {
		t.Errorf("Verification result was incorrect for correct execution.")
	}
}

func TestIncorrectVerify(t *testing.T) {
	m := NewTestMachine()
	m.Run()
	m.Init()
	working := m.Verify()
	if working {
		t.Errorf("Verification result was incorrect for incorrect execution.")
	}
}

func TestMissingRunVerify(t *testing.T) {
	m := NewTestMachine()
	m.Init()
	working := m.Verify()
	if working {
		t.Errorf("Verification result was incorrect for incorrect execution.")
	}
}

func TestMissingInitVerify(t *testing.T) {
	m := NewTestMachine()
	m.Run()
	working := m.Verify()
	if working {
		t.Errorf("Verification result was incorrect for incorrect execution.")
	}
}
