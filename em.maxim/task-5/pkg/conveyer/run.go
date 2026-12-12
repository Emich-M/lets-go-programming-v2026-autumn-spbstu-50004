package conveyer

import (
	"context"
	"sync"
)

func (p *Pipeline) closeAllChannels() {
	p.closeFn.Do(func() {
		p.mu.Lock()
		p.closed = true
		for _, ch := range p.channels {
			close(ch)
		}
		p.mu.Unlock()
	})
}

func (p *Pipeline) Run(ctx context.Context) error {
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	p.mu.RLock()
	tasksCopy := append([]task(nil), p.tasks...)
	p.mu.RUnlock()

	var wg sync.WaitGroup
	errCh := make(chan error, len(tasksCopy))

	for _, t := range tasksCopy {
		wg.Add(1)
		go func(fn task) {
			defer wg.Done()
			if err := fn(runCtx); err != nil {
				select {
				case errCh <- err:
				default:
				}
				cancel()
			}
		}(t)
	}

	doneCh := make(chan struct{})
	go func() {
		wg.Wait()
		close(doneCh)
	}()

	var firstErr error

	select {
	case <-ctx.Done():
		cancel()
	case err := <-errCh:
		firstErr = err
		cancel()
	case <-doneCh:
	}

	<-doneCh
	p.closeAllChannels()

	if firstErr != nil {
		return firstErr
	}

	return ctx.Err()
}
