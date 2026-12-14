package observability

import "sync/atomic"

type WorkerStatus struct {
	ready atomic.Bool
}

func NewWorkerStatus() *WorkerStatus {
	return &WorkerStatus{}
}

func (s *WorkerStatus) MarkReady() {
	if s != nil {
		s.ready.Store(true)
	}
}

func (s *WorkerStatus) MarkUnready() {
	if s != nil {
		s.ready.Store(false)
	}
}

func (s *WorkerStatus) Ready() bool {
	return s != nil && s.ready.Load()
}
