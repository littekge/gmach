package gmach

// Machine defines an abstract object that performs work.
type Machine interface {
	// Init performs asynchronous tasks required to initialize a Machine.
	Init()
	// Run executes a Machine. Run must be safe for concurrent use.
	Run()
}

// Routine manages the initialization, concurrent execution, and termination of
// a Machine.
type Routine struct {
	machine Machine
}

func (r Routine) Run() {
	r.machine.Init()
	go r.machine.Run()
}
