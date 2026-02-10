package main

import "fmt"

const (
	StateCreated   string = "created"
	StateProcessing string = "processing"
	StateCompleted  string = "completed"
	StateCancelled  string = "cancelled"
)

const (
	EventStart   string = "start"
	EventFinish  string = "finish"
	EventCancel  string = "cancel"
)

type StateMachine struct {
	state       string
	transitions map[string]map[string]string
	callbacks   map[string]func(from, to, event string)
}

func NewStateMachine(
	initialState string,
	transitions map[string]map[string]string,
	callbacks map[string]func(from, to, event string),
) *StateMachine {
	return &StateMachine{
		state:       initialState,
		transitions: transitions,
		callbacks:   callbacks,
	}
}

func (sm *StateMachine) State() string {
	return sm.state
}

func (sm *StateMachine) Trigger(event string) error {
	nextState, ok := sm.transitions[sm.state][event]
	if !ok {
		return fmt.Errorf("invalid event %s for current state %s", event, sm.state)
	}

	prevState := sm.state
	sm.state = nextState

	fmt.Printf("Transition: %s to %s (event: %s)\n", prevState, nextState, event)

	if cb, exists := sm.callbacks[nextState]; exists {
		cb(prevState, nextState, event)
	}

	return nil
}

func main() {

	transitions := map[string]map[string]string{
		StateCreated: {
			EventStart: StateProcessing,
			EventCancel: StateCancelled,
		},
		StateProcessing: {
			EventFinish: StateCompleted,
			EventCancel: StateCancelled,
		},
	}

	callbacks := map[string]func(from, to, event string){
		StateProcessing: func(from, to, event string) {
			fmt.Println("[Callback]: iniciou o processamento")
		},
		StateCompleted: func(from, to, event string) {
			fmt.Println("[Callback]: processamento concluído com sucesso")
		},
		StateCancelled: func(from, to, event string) {
			fmt.Println("[Callback]: operação cancelada")
		},
	}

	sm := NewStateMachine(StateCreated, transitions, callbacks)

	events := []string{
		EventStart,
		EventFinish,
	}

	for _, e := range events {
		if err := sm.Trigger(e); err != nil {
			fmt.Println("Erro:", err)
			continue
		}
		fmt.Println("Estado atual:", sm.State())
	}

	fmt.Println("Estado final:", sm.State())
}
