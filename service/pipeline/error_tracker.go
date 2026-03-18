package pipeline

import (
	"context"
	"sync"
	"time"

	"github.com/rs/zerolog/log"
)

const (
	tolerance = 5 // number of errors per minute
)

type errorRateTracker struct {
	mu          sync.Mutex
	errors      []time.Time // saves the timestamp of error
	toleranceCh chan<- struct{}
}

func newErrorRateTracker(toleranceCh chan<- struct{}) *errorRateTracker {
	tracker := &errorRateTracker{
		errors:      make([]time.Time, 0),
		mu:          sync.Mutex{},
		toleranceCh: toleranceCh,
	}

	return tracker
}

// vacumn removes any element that exceeds 1 minute
func (e *errorRateTracker) vacumn() {
	e.mu.Lock()
	defer e.mu.Unlock()
	now := time.Now()
	// remove errors that over a minute
	for len(e.errors) > 0 && now.Sub(e.errors[0]) > time.Minute {
		e.errors = e.errors[1:]
	}
}

func (e *errorRateTracker) reset() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.errors = e.errors[:0]
}

func (e *errorRateTracker) start(ctx context.Context) {
	log.Debug().Msg("tracker goroutine running")
	defer func() {
		if err := recover(); err != nil {
			log.Fatal().Err(err.(error)).Msg("tracker start panic")
		} else {
			log.Debug().Msg("tracker goroutine closes")
		}
	}()

	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			e.vacumn()
		}
	}
}

// addError adds new error to the tracker, and returns whether the error has exceeding the tolerance
func (e *errorRateTracker) addError() {
	e.mu.Lock()
	defer e.mu.Unlock()
	now := time.Now()
	e.errors = append(e.errors, now)

	if len(e.errors) >= tolerance {
		e.toleranceCh <- struct{}{}
		//select {
		//case e.toleranceCh <- struct{}{}:
		//default:
		//	log.Error().Msg("multiple error signals have been sent")
		//}
	}
}

// GetErrorCount returns current error count in the last minute
func (e *errorRateTracker) GetErrorCount() int {
	e.mu.Lock()
	defer e.mu.Unlock()
	return len(e.errors)
}
