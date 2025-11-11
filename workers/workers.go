package workers

import (
	"context"
	"log/slog"
)

type Worker interface {
	Start(ctx context.Context) error
	Stop() error
	Name() string
}

type WorkerManager struct {
	workers []Worker
	log     *slog.Logger
}

func NewWorkerManager(log *slog.Logger) *WorkerManager {
	return &WorkerManager{
		workers: make([]Worker, 0),
		log:     log,
	}
}

func (wm *WorkerManager) RegisterWorker(w Worker) {
	wm.workers = append(wm.workers, w)
}

func (wm *WorkerManager) StartAll(ctx context.Context) {
	for _, worker := range wm.workers {
		go func(w Worker) {
			wm.log.Info("Starting worker", "name", w.Name())
			if err := w.Start(ctx); err != nil {
				wm.log.Error("Worker failed", "name", w.Name(), "error", err)
			}
		}(worker)
	}
}

func (wm *WorkerManager) StopAll() {
	for _, worker := range wm.workers {
		wm.log.Info("Stopping worker", "name", worker.Name())
		if err := worker.Stop(); err != nil {
			wm.log.Error("Failed to stop worker", "name", worker.Name(), "error", err)
		}
	}
}
