package consumer

import "errors"
var ErrConsume = errors.New("task consumption failed")
func Consume(in <-chan string, results chan<- string, errs chan<- error) {
	defer close(results)
	for item := range in {
		if item == "consume-error" { errs <- ErrConsume; return }
		results <- item
	}
}
