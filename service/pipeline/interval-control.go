package pipeline

import (
	"math"

	"github.com/rs/zerolog/log"

	"mlbb_backend/core/config"
)

const (
	shortAlpha      = 0.3  // alpha for short term ewma
	longAlpha       = 0.02 // alpha for long term ewma
	minIntervalMs   = 50   // min time in ms between each request
	defaultInterval = 500  // min time in ms for request interval
	batchSize       = 16   // number of requests to calculate short-term ewma and update the fetch interval
	k               = 0.2  // sensitivity exponent to adjust the interval
)

type ewma struct {
	value float64
	init  bool
	alpha float64
}

func (e *ewma) add(x float64) float64 {
	if !e.init {
		e.init = true
		e.value = x
		return e.value
	}

	e.value = e.alpha*x + (1-e.alpha)*e.value
	return e.value
}

func (e *ewma) reset(x float64) {
	e.init = false
	e.value = x
}

type intervalControl struct {
	total           int // total number of requests has been made
	longEwma        *ewma
	shortEwma       *ewma
	currentInterval float64
}

func newIntervalControl() *intervalControl {
	return &intervalControl{
		total:           0,
		longEwma:        &ewma{init: false, alpha: longAlpha},
		shortEwma:       &ewma{init: false, alpha: shortAlpha},
		currentInterval: minIntervalMs,
	}
}

/*
calculateInterval return new interval calculated by the formula $I(L) = I_0 \cdot \left(\frac{L_0}{L}\right)^k$,
clamped to [Config.MinIntervalMs, Config.MaxintervalMs], as integer
*/
func (i *intervalControl) calculateInterval() float64 {
	if i.longEwma.value <= 0 {
		log.Fatal().Msg("longEWMA must be greater than 0")
	}

	newInterval := math.Round(i.currentInterval * math.Pow(i.longEwma.value/i.shortEwma.value, k))

	// Clamp the value
	if newInterval < minIntervalMs {
		newInterval = minIntervalMs
	}

	if newInterval > config.GetConfig().MaxIntervalMs {
		newInterval = config.GetConfig().MaxIntervalMs
	}

	return newInterval
}

func (i *intervalControl) tryUpdateInterval(latency float64) bool {

	if i.total < batchSize {
		i.shortEwma.add(latency)
		i.longEwma.add(latency)
		i.total++
		return false
	}

	i.longEwma.add(latency)
	i.shortEwma.add(latency)
	i.currentInterval = i.calculateInterval()
	i.shortEwma.reset(latency)
	i.total = 0
	return true
}
