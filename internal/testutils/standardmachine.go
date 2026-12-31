// Package testutils provides testutils
package testutils

type StandardMachine struct {
	results chan int
}

func NewStandardMachine() StandardMachine {
	var t StandardMachine
	t.results = make(chan int, 3)
	return t
}

func (t *StandardMachine) Initialize() {
	t.results <- 0
}

func (t *StandardMachine) Execute() bool {
	t.results <- 1
	return true
}

func (t *StandardMachine) Terminate() {
	t.results <- 2
}

func (t *StandardMachine) Verify() bool {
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
