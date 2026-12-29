package testutils

type WaitingMachine struct {
	finish  chan struct{}
	done    chan struct{}
	machine StandardMachine
}

func NewWaitingMachine() WaitingMachine {
	var w WaitingMachine
	w.finish = make(chan struct{})
	w.done = make(chan struct{})
	w.machine = NewStandardMachine()
	return w
}

func (w *WaitingMachine) Initialize() {
	w.machine.Initialize()
}

func (w *WaitingMachine) Execute() {
	defer close(w.done)
	<-w.finish
	w.machine.Execute()
}

func (w *WaitingMachine) Terminate() {
	w.machine.Terminate()
}

func (w *WaitingMachine) Verify() bool {
	return w.machine.Verify()
}

func (w *WaitingMachine) Finish() {
	close(w.finish)
}

func (w *WaitingMachine) Wait() {
	<-w.done
}
