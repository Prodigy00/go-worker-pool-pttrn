# Go Worker Pool Pattern Example

This repository contains a simple Go program (`main.go`) demonstrating the **Worker Pool Pattern**.

## What is the Worker Pool Pattern?

The Worker Pool Pattern is a concurrency design pattern used to manage and distribute a fixed number of tasks among a group of worker goroutines. It's particularly useful for:

*   **Controlling Concurrency:** Limiting the number of goroutines actively processing tasks to prevent resource exhaustion.
*   **Decoupling Task Production from Consumption:** Allowing tasks to be produced at a different rate than they are consumed.
*   **Load Distribution:** Spreading the workload evenly across a set of workers.

## How this Example Works

The `main.go` file illustrates the pattern with the following components:

1.  **`worker` Function:**
    *   This function represents an individual worker.
    *   It takes an `id`, a `jobs` channel (to receive tasks), and a `results` channel (to send back processed results).
    *   Workers continuously read integers (representing jobs) from the `jobs` channel.
    *   For each job, it simulates work (a 1-second delay) and then sends a processed result (the job value multiplied by 2) to the `results` channel.
    *   The `for range` loop ensures the worker processes jobs until the `jobs` channel is closed.

2.  **`main` Function:**
    *   **Channels Initialization:** It creates two buffered channels:
        *   `jobsChan`: Used to send jobs to the workers.
        *   `resultsChan`: Used to receive results from the workers.
    *   **Worker Spawning:** It launches 3 `worker` goroutines. These workers immediately start listening for jobs on `jobsChan`.
    *   **Job Dispatch:** It sends 100 integer jobs into the `jobsChan`.
    *   **Closing `jobsChan`:** After all jobs are sent, `jobsChan` is closed. This is crucial as it signals to the workers that no more jobs will arrive, allowing their `for range` loops to terminate and the goroutines to exit gracefully once they've processed all outstanding jobs.
    *   **Result Collection:** Finally, the `main` goroutine waits to receive all 100 results from `resultsChan`, ensuring all work is completed before the program exits.

## Running the Example

To run this example, navigate to the `adv-go/worker-pool-pattern` directory in your terminal and execute:

```bash
go run main.go
```

You will see output similar to this, demonstrating multiple workers processing jobs concurrently:

```
worker 1 started job 1
worker 2 started job 2
worker 3 started job 3
worker 1 finished job 1
worker 1 started job 4
worker 2 finished job 2
worker 2 started job 5
worker 3 finished job 3
worker 3 started job 6
...
```
