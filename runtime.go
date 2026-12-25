// Package gmach defines an application framework based on concurrently running
// machines that communicate via a shared runtime.
package gmach

// Runtime coordinates the concurrent execution of one or multiple Routines.
type Runtime struct {
	routine Routine
}

func (r Runtime) Start() {
	r.routine.Run()
}
