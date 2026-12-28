package gmach

// Machine defines an abstract object that performs work.
type Machine interface {
	// Init performs asynchronous tasks required to initialize a Machine.
	Init()
	// Run executes a Machine. Run must be safe for concurrent use.
	Run()
}

// routine manages the initialization, concurrent execution, and termination of
// a Machine.
type routine struct {
	machine Machine
}

// run initializes and exectutes the the Machine wrapped by the routine.
func (r *routine) run() {
	r.machine.Init()
	go r.machine.Run()
}
