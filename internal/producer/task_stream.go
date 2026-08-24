package producer

import "errors"
var ErrProduce = errors.New("task production failed")
func Stream(items []string, out chan<- string, errs chan<- error) {
	for _, item := range items {
		if item == "produce-error" { errs <- ErrProduce; return }
		out <- item
	}
	close(out)
}
