package engine

import (
	"fmt"
	"sync"

	"github.com/robfig/cron/v3"
)

// Scheduler 任务调度器
type Scheduler struct {
	cron    *cron.Cron
	tasks   map[string]Task
	manual  chan string
	wg      sync.WaitGroup
	mu      sync.Mutex
	running bool
}

func NewScheduler() *Scheduler {
	return &Scheduler{
		cron:   cron.New(),
		tasks:  make(map[string]Task),
		manual: make(chan string, 10),
	}
}

func (s *Scheduler) Register(task Task) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tasks[task.Name()] = task
}

func (s *Scheduler) Schedule(name, spec string) error {
	s.mu.Lock()
	task, ok := s.tasks[name]
	s.mu.Unlock()
	if !ok {
		return fmt.Errorf("task %s not registered", name)
	}
	_, err := s.cron.AddFunc(spec, func() {
		s.manual <- task.Name()
	})
	return err
}

func (s *Scheduler) RunOnStart(names []string) {
	s.mu.Lock()
	if !s.running {
		s.mu.Unlock()
		return
	}
	valid := make([]string, 0, len(names))
	for _, name := range names {
		if _, ok := s.tasks[name]; ok {
			valid = append(valid, name)
		}
	}
	s.mu.Unlock()

	for _, name := range valid {
		s.manual <- name
	}
}

func (s *Scheduler) Next() (string, bool) {
	s.mu.Lock()
	if !s.running {
		s.mu.Unlock()
		return "", false
	}
	s.mu.Unlock()

	select {
	case name, ok := <-s.manual:
		if !ok {
			return "", false
		}
		return name, true
	default:
		return "", false
	}
}

func (s *Scheduler) Trigger(name string) error {
	s.mu.Lock()
	if !s.running {
		s.mu.Unlock()
		return fmt.Errorf("scheduler stopped")
	}
	_, ok := s.tasks[name]
	s.mu.Unlock()
	if !ok {
		return fmt.Errorf("task %s not registered", name)
	}
	select {
	case s.manual <- name:
		return nil
	default:
		return fmt.Errorf("manual channel full")
	}
}

func (s *Scheduler) Start() {
	s.mu.Lock()
	s.running = true
	s.mu.Unlock()
	s.cron.Start()
}

func (s *Scheduler) Stop() {
	s.mu.Lock()
	s.running = false
	s.mu.Unlock()
	s.cron.Stop()
	close(s.manual)
}
