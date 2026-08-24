package worker

import "context"
func Run(_ context.Context, jobs <-chan string, results chan<- string, invoke func(string)) {
	for job := range jobs {
		invoke(job)
		results <- job
	}
}
