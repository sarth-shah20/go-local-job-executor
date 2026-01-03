# Job Executor (Go)

A simple yet production-grade **local job executor** written in Go that demonstrates
core concurrency patterns such as **worker pools, context-based cancellation, timeouts,
graceful shutdown, and result aggregation**.

This project is intentionally minimal while still following **correct Go concurrency
design principles**, making it ideal for learning and extension.

---

## Features

- Execute local shell commands as jobs
- Fixed-size worker pool for controlled concurrency
- Per-job execution timeouts
- Graceful shutdown using OS signals (SIGINT / SIGTERM)
- Context-based cancellation propagation
- Safe goroutine lifecycle management using `sync.WaitGroup`
- Centralized result collection and reporting

---

## Why This Project Exists

This code is designed to teach:

- How Go **goroutines, channels, contexts, and wait groups** work together
- How to avoid goroutine leaks and race conditions
- How to properly cancel long-running or stuck processes
- How real-world job executors (CI runners, batch systems, schedulers) are structured

It is conceptually similar to a **local version of a batch execution system**, but without
any external dependencies.

---

## High-Level Architecture



```
            +-------------------+
            |   Job Producer    |
            +-------------------+
                      |
                      v
                jobs channel
                      |
    +-----------------+-----------------+
    |                 |                 |
    Worker 1        Worker 2      Worker 3
    |                 |                 |
    +-----------------+-----------------+
                      |
                results channel
                      |
                Result Consumer
````

---

## Code Structure

### Job Definition

```go
type Job struct {
    ID      string
    Command []string
    Timeout time.Duration
}
````

Represents a **single unit of work**:

* `ID`
  Logical identifier for the job, used for logging and result tracking.

* `Command`
  The OS command and arguments to execute
  (e.g. `[]string{"sleep", "3"}`).

* `Timeout`
  Maximum allowed execution time for the job.
  If exceeded, the job is forcibly terminated.

---

### Job Result

```go
type JobResult struct {
    JobID    string
    Success  bool
    Err      error
    Duration time.Duration
}
```

Represents the **outcome of a job execution**:

* `Success` is `true` if the command completed without error
* `Err` contains execution or timeout errors
* `Duration` records how long the job ran

---

### Worker Pool

Workers are long-lived goroutines that:

1. Wait for jobs from the `jobs` channel
2. Create a per-job context with a timeout
3. Execute commands using `exec.CommandContext`
4. Send execution results to the `results` channel
5. Exit cleanly when cancellation is triggered

Each worker is registered with a `sync.WaitGroup` to ensure safe shutdown.

---

### Context Usage

Two levels of context are used.

#### Root Context (`context.WithCancel`)

* Created in `main`
* Cancelled when:

  * SIGINT (Ctrl+C) is received
  * SIGTERM is received
* Cancels all workers and running jobs

```go
ctx, cancel := context.WithCancel(context.Background())
```

---

#### Job Context (`context.WithTimeout`)

* Created per job
* Automatically cancels when:

  * The job exceeds its timeout
  * The root context is cancelled
* Bound to the OS process via `exec.CommandContext`

```go
jobCtx, cancel := context.WithTimeout(ctx, job.Timeout)
```

---

### Why `cancel()` Is Explicitly Called

```go
err := cmd.Run()
cancel()
```

Calling `cancel()`:

* Stops the internal timeout timer
* Frees context-related resources
* Prevents goroutine and timer leaks

This is required **even if the command completes successfully**.

---

## Graceful Shutdown Flow

1. OS signal is received
2. Root context is cancelled
3. All workers stop accepting new jobs
4. Running jobs are terminated if necessary
5. Workers exit and call `wg.Done()`
6. Results channel is closed
7. Main loop exits cleanly

No goroutine leaks, no panics, no zombie processes.

---

## Example Jobs

```go
jobList := []Job{
    {"job-1", []string{"sleep", "1"}, 2 * time.Second},
    {"job-2", []string{"sleep", "3"}, 2 * time.Second}, // times out
    {"job-3", []string{"echo", "hello"}, 1 * time.Second},
}
```

* `job-1` completes successfully
* `job-2` is terminated due to timeout
* `job-3` finishes almost immediately

---

## Running the Program

### Prerequisites

* Go 1.20 or newer
* Unix-like OS (Linux/macOS)

### Run

```bash
go run main.go
```

### Sample Output

```text
job-1 completed in 1.002s
job-2 failed: signal: killed
job-3 completed in 5ms
all jobs completed
```

---

## Key Concepts Demonstrated

* Worker pool concurrency model
* Fan-out / fan-in channel patterns
* Context cancellation propagation
* Per-task timeouts
* Safe channel closing patterns
* Proper `sync.WaitGroup` usage

---

## Possible Extensions

* Job retries with backoff
* Capturing stdout and stderr
* Job priorities
* Dynamic worker scaling
* REST API interface
* Docker or Kubernetes-based execution

---

