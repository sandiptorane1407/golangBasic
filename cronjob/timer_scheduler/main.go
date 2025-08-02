package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// TimerCallback defines the callback function for timer expiration
type TimerCallback func()

// Timer represents a single timer instance
type Timer struct {
	Duration time.Duration
	Callback TimerCallback
	RecordID string
	Timer    *time.Timer // Pointer to a time.Timer instance
}

// Scheduler represents a scheduler that manages multiple timers
type Scheduler struct {
	timers map[string]*Timer
	addCh  chan Timer
	mux    sync.Mutex
}

// NewScheduler creates a new instance of Scheduler
func NewScheduler() *Scheduler {
	return &Scheduler{
		timers: make(map[string]*Timer), // Buffered channel to avoid deadlock
		addCh:  make(chan Timer, 100),
	}
}

// AddTimer adds a new timer to the scheduler
func (s *Scheduler) AddTimer(duration time.Duration, callback TimerCallback, id string) {
	//s.mux.Lock()
	//defer s.mux.Unlock()
	timer := time.NewTimer(duration)
	s.addCh <- Timer{Duration: duration, Callback: callback, RecordID: id, Timer: timer}
}

// Start starts all timers in the scheduler
func (s *Scheduler) Start() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	for {
		select {
		case newTimer := <-s.addCh:
			s.mux.Lock()
			s.timers[newTimer.RecordID] = &newTimer
			s.mux.Unlock()

		default:
			if len(s.timers) > 0 {
				s.mux.Lock()
				for _, timer := range s.timers {
					go schedule(ctx, timer)
				}

				for id, _ := range s.timers {
					delete(s.timers, id) // Clean up timers with nil Timer field
				}

				s.mux.Unlock()
				fmt.Printf("scheduled %d taks at %v:", len(s.timers), time.Now())
			}
			time.Sleep(1 * time.Second)
		}
	}
}

func schedule(ctx context.Context, t *Timer) {
	<-t.Timer.C
	fmt.Println("executed cron for", t.RecordID)
	t.Callback()
}

func main() {
	//s := scheduler.NewScheduler()
	//
	//s.ScheduleCronJob("record1", time.Now().Add(30*time.Second))
	//s.ScheduleCronJob("record2", time.Now().Add(15*time.Second))
	//s.Start()

	// Create a new scheduler
	scheduler := NewScheduler()

	// Add timers to the scheduler
	scheduler.AddTimer(5*time.Second, func() {
		fmt.Println("Timer 1 expired after 3 seconds", time.Now())
	}, "100")
	scheduler.AddTimer(2*time.Second, func() {
		fmt.Println("Timer 2 expired after 2 seconds", time.Now())
	}, "200")

	// Start the scheduler
	fmt.Println("Starting scheduler... at :", time.Now())
	go scheduler.Start()

	// Add another timer after the scheduler has started
	time.Sleep(1 * time.Second) // Wait for 1 second
	scheduler.AddTimer(4*time.Second, func() {
		fmt.Println("Timer 3 expired after 4 seconds", time.Now())
	}, "300")

	time.Sleep(10 * time.Second) // Wait for 10 second
	scheduler.AddTimer(4*time.Second, func() {
		fmt.Println("Timer 5 expired after 14 seconds", time.Now())
	}, "400")
	// Wait for all timers to finish
	select {}
}
