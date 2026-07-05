package engine

import "sync"

// EngineStatus 引擎状态
type EngineStatus struct {
	CurrentTask string
	CurrentPage string
	Running     bool
	LastError   string
}

type StateMachine struct {
	mu          sync.RWMutex
	currentTask string
	currentPage string
	running     bool
	lastError   string
}

func NewStateMachine() *StateMachine {
	return &StateMachine{}
}

func (s *StateMachine) SetRunning(v bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.running = v
}

func (s *StateMachine) Running() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.running
}

func (s *StateMachine) SetTask(name string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.currentTask = name
}

func (s *StateMachine) SetPage(page string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.currentPage = page
}

func (s *StateMachine) SetError(err string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lastError = err
}

func (s *StateMachine) Status() EngineStatus {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return EngineStatus{
		CurrentTask: s.currentTask,
		CurrentPage: s.currentPage,
		Running:     s.running,
		LastError:   s.lastError,
	}
}
