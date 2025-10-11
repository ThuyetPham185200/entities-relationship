package workerpocessor

import (
	"log"
	"sync/atomic"
	"time"
)

// BaseServerProcessor implement sẵn Start/Stop/Restart
// để các server embed lại
type BaseWorkerProcessor struct {
	processor WorkerProcessor
	isRunning atomic.Bool
}

func (b *BaseWorkerProcessor) Init(p WorkerProcessor) {
	b.isRunning.Store(false)
	b.processor = p
}

func (b *BaseWorkerProcessor) Start() error {
	log.Println("Starting Worker...")
	b.isRunning.Store(true)
	// chạy task trong goroutine riêng
	go func() {
		for b.isRunning.Load() {
			err := b.processor.RunningTask()
			if err != nil {
				log.Printf("RunningTask has an error %v\n", err)
				b.Stop()
			}
		}

	}()
	log.Println("Started Worker!!")
	return nil
}

func (b *BaseWorkerProcessor) IsRunning() bool {
	return b.isRunning.Load()
}

func (b *BaseWorkerProcessor) Stop() error {
	log.Println("Stopping Worker...")
	b.isRunning.Store(false)
	return nil
}

func (b *BaseWorkerProcessor) Restart() error {
	log.Println("Restarting Worker...")
	if err := b.Stop(); err != nil {
		return err
	}
	time.Sleep(1 * time.Second)
	return b.Start()
}
