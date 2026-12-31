package testutils

type WaitingMachine struct {
	end     chan struct{}
	machine StandardMachine
}

func NewWaitingMachine() WaitingMachine {
	var w WaitingMachine
	w.end = make(chan struct{})
	w.machine = NewStandardMachine()
	return w
}

func (w *WaitingMachine) Initialize() {
	w.machine.Initialize()
}

func (w *WaitingMachine) Execute() bool {
	<-w.end
	return w.machine.Execute()
}

func (w *WaitingMachine) Terminate() {
	w.machine.Terminate()
}

func (w *WaitingMachine) Verify() bool {
	return w.machine.Verify()
}

func (w *WaitingMachine) End() {
	close(w.end)
}
