// Package testutils provides testutils
package testutils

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
