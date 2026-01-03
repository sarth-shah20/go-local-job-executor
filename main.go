package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

type Job struct {
	ID      string
	Command []string
	Timeout time.Duration
}

type JobResult struct {
	JobID    string
	Success  bool
	Err      error
	Duration time.Duration
}

func Worker(
	ctx context.Context,
	id int,
	jobs <-chan Job,
	results chan<- JobResult,
	wg *sync.WaitGroup,
) {
	defer wg.Done()

	for {
		select {
		case <-ctx.Done():
			fmt.Printf("worker-%d shutting down\n", id)
			return

		case job, ok := <-jobs:
			if !ok {
				return
			}

			start := time.Now()
			jobCtx, cancel := context.WithTimeout(ctx, job.Timeout) // job-specific timeout cancellation context

			cmd := exec.CommandContext(jobCtx, job.Command[0], job.Command[1:]...) // create command with context
			err := cmd.Run()

			cancel()

			results <- JobResult{
				JobID:    job.ID,
				Success: err == nil,
				Err:      err,
				Duration: time.Since(start),
			}
		}
	}
}

func main() {
	ctx, cancel := context.WithCancel(context.Background()) // create root context for cancellation
	defer cancel()

	// SIGTERM / Ctrl+C handling
	sigCh := make(chan os.Signal, 1) // buffer to avoid missing signals
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM) // catch Ctrl+C and termination signals

	jobs := make(chan Job)
	results := make(chan JobResult)

	const workerCount = 3
	var wg sync.WaitGroup

	for i := 1; i <= workerCount; i++ {
		wg.Add(1)
		go Worker(ctx, i, jobs, results, &wg)
	}

	// Producer
	go func() {
		jobList := []Job{
			{"job-1", []string{"sleep", "1"}, 2 * time.Second},
			{"job-2", []string{"sleep", "3"}, 2 * time.Second}, // timeout
			{"job-3", []string{"echo", "hello"}, 1 * time.Second},
		}

		for _, job := range jobList {
			jobs <- job
		}
		close(jobs)
	}()

	// Result consumer
	go func() {
		wg.Wait()
		close(results)
	}()

	for {
		select {
		case <-sigCh:
			fmt.Println("received shutdown signal")
			cancel()

		case res, ok := <-results:
			if !ok {
				fmt.Println("all jobs completed")
				return
			}

			if res.Success {
				fmt.Printf("%s completed in %v\n", res.JobID, res.Duration)
			} else {
				fmt.Printf("%s failed: %v\n", res.JobID, res.Err)
			}
		}
	}
}
