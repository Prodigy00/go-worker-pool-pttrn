package main

import (
	"fmt"
	"time"
)

// worker pool pattern
func worker(id int, jobs <-chan int, results chan<- int) {
	for j := range jobs {
		fmt.Println("worker", id, "started job", j)
		time.Sleep(time.Second)
		fmt.Println("worker", id, "finished job", j)
		results <- j * 2
	}
}

func main() {
	const numJobs = 100
	jobsChan := make(chan int, numJobs)
	resultsChan := make(chan int, numJobs)

	for w := 1; w <= 3; w++ {
		go worker(w, jobsChan, resultsChan)
	}

	for j := 1; j <= numJobs; j++ {
		jobsChan <- j
	}
	close(jobsChan)

	for x := 1; x <= numJobs; x++ {
		<-resultsChan
	}
}
