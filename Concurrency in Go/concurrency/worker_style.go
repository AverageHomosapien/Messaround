package concurrency

import (
	"code/testing/concurrency-in-go/helpers"
	"sync"
)

func reverseWorker(input <-chan string, output chan<- string, wg *sync.WaitGroup) {
	defer wg.Done()

	for str := range input {
		output <- helpers.ReverseString(str)
	}
}

// This method is for orchestrating the workers when doing tasks
func ReverseStrings(strings []string, numWorkers int) []string {
	input := make(chan string, len(strings))
	output := make(chan string, len(strings))

	var wg sync.WaitGroup

	// Start workers
	for range numWorkers {
		wg.Add(1)
		go reverseWorker(input, output, &wg)
	}

	// Send work
	for _, s := range strings {
		input <- s
	}
	close(input)

	// Close output when all workers done
	go func() {
		wg.Wait()
		close(output)
	}()

	// Collect results
	var results []string
	for reversed := range output {
		results = append(results, reversed)
	}

	return results
}
