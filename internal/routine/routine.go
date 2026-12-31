// Package routine defines the Routine type for managing the initialization,
// lifetime, and termination of a Machine.
package routine

import "github.com/littekge/gmach/machines"

// Routine manages the initialization, execution, and termination of
// a Machine.
type Routine struct {
	done      chan struct{}
	terminate chan struct{}
	machine   machines.Machine
}

// New initializes and returns an empty routine.
func New(m machines.Machine) *Routine {
	r := Routine{}
	r.done = make(chan struct{})
	r.terminate = make(chan struct{})
	r.machine = m
	return &r
}

// Run initializes, exectutes, and terminates the the Machine wrapped by the
// routine.
func (r *Routine) Run() {
	// Deferred funcs
	defer func() {
		close(r.done)
		// Close terminate if not already closed.
		select {
		case <-r.terminate:
		default:
			close(r.terminate)
		}
	}()
	defer r.machine.Terminate()
	// Regular execution
	r.machine.Initialize()
	finish := false
loop:
	for {
		select {
		case <-r.terminate:
			break loop
		default:
			if finish {
				break loop
			}
		}
		finish = r.machine.Execute()
	}
}

// Done checks if a routine has finished running.
func (r *Routine) Done() bool {
	select {
	case <-r.done:
		return true
	default:
		return false
	}
}

// Wait waits for the routine to finish, then returns.
func (r *Routine) Wait() {
	<-r.done
}

// Terminate safely ends the routine and puts it into a closed state.
func (r *Routine) Terminate() {
	close(r.terminate)
}
