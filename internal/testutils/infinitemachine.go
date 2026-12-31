package testutils

type InfiniteMachine struct {
	executed bool
	end      chan struct{}
	machine  StandardMachine
}

func NewInfiniteMachine() InfiniteMachine {
	var i InfiniteMachine
	i.executed = false
	i.end = make(chan struct{})
	i.machine = NewStandardMachine()
	return i
}

func (i *InfiniteMachine) Initialize() {
	i.machine.Initialize()
}

func (i *InfiniteMachine) Execute() bool {
	if !i.executed {
		i.machine.Execute()
		i.executed = true
	}
	select {
	case <-i.end:
		return true
	default:
		return false
	}
}

func (i *InfiniteMachine) Terminate() {
	i.machine.Terminate()
}

func (i *InfiniteMachine) Verify() bool {
	return i.machine.Verify()
}

func (i *InfiniteMachine) End() {
	close(i.end)
}
