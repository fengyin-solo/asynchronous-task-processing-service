package service_test

import (
	"context"
	"errors"
	"reflect"
	"taskqueue/internal/collector"
	"taskqueue/internal/consumer"
	"taskqueue/internal/coordinator"
	"taskqueue/internal/producer"
	"testing"
	"time"
)

func waitForGate(t *testing.T, gate <-chan struct{}) <-chan struct{} {
	t.Helper()
	fn := reflect.ValueOf(coordinator.WaitForGate)
	fnType := fn.Type()
	if fnType.NumIn() < 1 || fnType.NumOut() != 1 {
		t.Fatalf("coordinator gate API shape is unusable: %s", fnType)
	}

	args := make([]reflect.Value, fnType.NumIn())
	args[0] = reflect.ValueOf(gate)
	for i := 1; i < fnType.NumIn(); i++ {
		argType := fnType.In(i)
		if argType.Kind() == reflect.Func {
			args[i] = reflect.MakeFunc(argType, func(_ []reflect.Value) []reflect.Value {
				results := make([]reflect.Value, argType.NumOut())
				for j := range results {
					results[j] = reflect.Zero(argType.Out(j))
				}
				return results
			})
		} else {
			args[i] = reflect.Zero(argType)
		}
	}

	result := fn.Call(args)[0]
	receiveOnly := reflect.TypeOf((<-chan struct{})(nil))
	if !result.Type().ConvertibleTo(receiveOnly) {
		t.Fatalf("coordinator completion result is not a channel: %s", result.Type())
	}
	return result.Convert(receiveOnly).Interface().(<-chan struct{})
}

func callWithOptionalChannels(fn any, fixed ...any) {
	value := reflect.ValueOf(fn)
	fnType := value.Type()
	args := make([]reflect.Value, fnType.NumIn())
	used := make([]bool, len(fixed))
	contextType := reflect.TypeOf((*context.Context)(nil)).Elem()
	for i := 0; i < fnType.NumIn(); i++ {
		argType := fnType.In(i)
		for j, arg := range fixed {
			candidate := reflect.ValueOf(arg)
			if !used[j] && candidate.Type().AssignableTo(argType) {
				args[i], used[j] = candidate, true
				break
			}
		}
		if args[i].IsValid() && args[i].Type().ConvertibleTo(argType) {
			args[i] = args[i].Convert(argType)
			continue
		}
		if argType.Implements(contextType) {
			args[i] = reflect.ValueOf(context.Background())
			continue
		}
		if argType.Kind() == reflect.Chan {
			channel := reflect.MakeChan(reflect.ChanOf(reflect.BothDir, argType.Elem()), 0)
			args[i] = channel.Convert(argType)
		} else {
			args[i] = reflect.Zero(argType)
		}
	}
	value.Call(args)
}

func TestDispatchPipelineClosesOnEveryFailure(t *testing.T) {
	t.Run("producer closes output", func(t *testing.T) {
		out := make(chan string, 2)
		errs := make(chan error, 1)
		callWithOptionalChannels(producer.Stream, []string{"ok", "produce-error"}, out, errs)
		<-out
		select {
		case _, open := <-out:
			if open {
				t.Errorf("producer output remained open after error")
			}
		case <-time.After(100 * time.Millisecond):
			t.Errorf("producer output remained open after error")
		}
		if err := <-errs; !errors.Is(err, producer.ErrProduce) {
			t.Errorf("producer error = %v", err)
		}
	})
	t.Run("wait group counts before spawn", func(t *testing.T) {
		gate := make(chan struct{})
		done := waitForGate(t, gate)
		select {
		case <-done:
			t.Errorf("coordinator completed before gated worker")
		case <-time.After(20 * time.Millisecond):
		}
		close(gate)
		select {
		case <-done:
		case <-time.After(100 * time.Millisecond):
			t.Errorf("coordinator did not complete after worker")
		}
	})
	t.Run("consumer error cannot block", func(t *testing.T) {
		in := make(chan string, 1)
		in <- "consume-error"
		close(in)
		results := make(chan string)
		errs := make(chan error)
		done := make(chan struct{})
		go func() {
			callWithOptionalChannels(consumer.Consume, in, results, errs)
			close(done)
		}()
		select {
		case <-done:
		case <-time.After(100 * time.Millisecond):
			t.Errorf("consumer blocked reporting an unobserved error")
		}
	})
	t.Run("collector observes errors", func(t *testing.T) {
		results := make(chan string)
		errs := make(chan error, 1)
		errs <- consumer.ErrConsume
		ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
		defer cancel()
		done := make(chan error, 1)
		go func() { _, err := collector.Collect(ctx, results, errs); done <- err }()
		select {
		case err := <-done:
			if !errors.Is(err, consumer.ErrConsume) {
				t.Errorf("collector error = %v", err)
			}
		case <-time.After(100 * time.Millisecond):
			t.Errorf("collector ignored error and cancellation")
		}
	})
}
