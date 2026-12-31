// Package machines defines the Machine interface
package machines

// Machine defines an abstract object that performs work. Machines must be
// thread-safe.
type Machine interface {
	// Initialize performs tasks required to initialize a Machine.
	Initialize()
	// Execute runs a single iteration of a Machine.
	Execute() bool
	// Terminate performs tasks required to safely terminate a Machine.
	Terminate()
}
