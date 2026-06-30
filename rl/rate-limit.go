package main

import (
	"math"
	"sync"
	"time"
)

type RateLimit struct {
	Token      float64
	MaxToken   float64
	Mu         *sync.RWMutex
	RefillRate float64
	lastRefill time.Time
}

func NewRateLimit(maxToken float64, refillRate float64) *RateLimit {
	return &RateLimit{
		Token:      maxToken,
		MaxToken:   maxToken,
		Mu:         new(sync.RWMutex),
		RefillRate: refillRate,
		lastRefill: time.Now(),
	}
}

func (rl *RateLimit) Allow() bool {
	rl.Mu.Lock()
	defer rl.Mu.Unlock()
	rl.refill()

	if rl.Token > 0 {
		rl.Token--
		return true
	}

	return false

}

func (rl *RateLimit) refill() {
	elapsed := time.Since(rl.lastRefill).Seconds()
	if elapsed > 0 {
		rl.Token += elapsed * rl.RefillRate
		rl.Token = math.Min(rl.Token, rl.MaxToken)
		rl.lastRefill = time.Now()
	}

}
