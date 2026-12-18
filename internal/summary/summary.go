package summary

import "sync"

type Task struct {
	ID     int
	Status string
}

type Counts struct{ New, Done, Other int }

// Count assumes that the caller doesn't mutate tasks until it returns.
func Count(tasks []Task, workers int) Counts {
	// TODO: normalize the worker count, start the channels and workers,
	// and collect the results in one goroutine.
	if len(tasks) == 0 {
		return Counts{}
	}

	if workers < 1 {
		workers = 1
	}
	if workers > len(tasks) {
		workers = len(tasks)
	}

	jobs := make(chan Task)
	results := make(chan string)

	var wg sync.WaitGroup
	wg.Add(workers)

	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			for task := range jobs {
				results <- task.Status
			}
		}()
	}

	go func() {
		for _, task := range tasks {
			jobs <- task
		}
		close(jobs)
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	var counts Counts
	for status := range results {
		switch status {
		case "new":
			counts.New++
		case "done":
			counts.Done++
		default:
			counts.Other++
		}
	}

	return counts
}
