// Package gmach defines an application framework based on concurrently running
// machines that communicate via a shared runtime.
package gmach

// Runtime coordinates the concurrent execution of one or multiple Routines.
type Runtime struct {
	routine routine
}

// NewRuntime initializes and returns a new Runtime.
func NewRuntime() Runtime {
	r := Runtime{}
	return r
}

// Start initializes and executes all machines registered in a Runtime.
func (r *Runtime) Start() {
	if r.routine.machine != nil {
		r.routine.run()
	}
}

// RegisterMachine regiesters a Machine to run inside of a given Runtime.
func (r *Runtime) RegisterMachine(m Machine) {
	r.routine.machine = m
}
