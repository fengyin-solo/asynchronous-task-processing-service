package collector

import "context"
func Collect(_ context.Context, results <-chan string, _ <-chan error) ([]string, error) {
	var collected []string
	for item := range results { collected = append(collected, item) }
	return collected, nil
}
