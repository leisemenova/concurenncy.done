package pool

import "sync"

// RunPool обрабатывает задачи параллельно в заданном количестве воркеров
// и возвращает сумму результатов.
func RunPool(jobs []int, workers int) int {
	var wg sync.WaitGroup
	jobsChan := make(chan int)
	resultChan := make(chan int)
	go func() {
		for _, job := range jobs {
			jobsChan <- job
		}
		close(jobsChan)
	}()
	if workers >= 1 {
		for i := 0; i < workers; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for job := range jobsChan {
					resultChan <- job
				}
			}()

		}
		go func() {
			wg.Wait()
			close(resultChan)
		}()
		sum := 0
		for result := range resultChan {
			sum += result
		}
		return sum

	} else {
		sum := 0
		for job := range jobsChan {
			sum += job
		}
		return sum
	}

}
