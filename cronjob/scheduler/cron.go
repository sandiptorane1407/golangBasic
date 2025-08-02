package scheduler

import (
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/robfig/cron/v3"
)

type Scheduler struct {
	Cron        *cron.Cron
	RDB         *redis.Client
	LastUpdated map[string]time.Time
}

func NewScheduler() *Scheduler {
	// Connect to Redis
	rdb := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379", // Redis server address
		Password: "",               // No password
		DB:       0,                // Default DB
	})

	// Initialize cron scheduler
	c := cron.New()

	return &Scheduler{
		Cron:        c,
		RDB:         rdb,
		LastUpdated: make(map[string]time.Time),
	}
}

func (s *Scheduler) Start() {
	s.Cron.Start()
}

func (s *Scheduler) ScheduleCronJob(recordID string, createdTime time.Time) {
	// Calculate the next execution time based on the difference between the current time and the record creation time

	// Add the cron job to the scheduler
	_, err := s.Cron.AddFunc("@every 1m", func() {
		// Call API and update data for this record
		fmt.Println("executing job for record", recordID, "current time", time.Now())
		status, err := updateData(s.RDB, recordID)
		if err != nil {
			fmt.Printf("Failed to update data for record %s: %v\n", recordID, err)
			return
		}

		// Update last updated time
		s.LastUpdated[recordID] = time.Now()

		// Check if 7 days have passed since the last run or if we received the expected output
		if time.Since(s.LastUpdated[recordID]) < 7*24*time.Hour && status != "success" && status != "failure" {
			// If 7 days haven't passed and the status is neither success nor failure, schedule the next job
			fmt.Println("scheduling next job for record", recordID, "current time", time.Now())
			s.ScheduleCronJob(recordID, time.Now().Add(60*time.Second)) // Schedule next job
		} else {
			// If 7 days have passed or the status is success or failure, don't schedule the next job
			fmt.Printf("Stopping scheduling for record %s\n", recordID)
		}
	})
	if err != nil {
		fmt.Println("Error scheduling cron job:", err)
	}
}

func updateData(rdb *redis.Client, recordID string) (string, error) {
	recordResp := map[string]string{
		"record1":  "success",
		"record12": "pending",
	}
	return recordResp[recordID], nil
}
