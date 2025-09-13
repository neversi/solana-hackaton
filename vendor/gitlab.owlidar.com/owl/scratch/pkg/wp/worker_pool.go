// Package wp provides various functions to manage worker pools
package wp

import (
	"context"
	"sync"

	scratchLogger "gitlab.owlidar.com/owl/scratch/pkg/logger"
)

// DEFAULT_COLLECTION_SIZE is the default allocation size of the collection in the coll worker pool
const DEFAULT_COLLECTION_SIZE = 1 << 7 //nolint

// HandlerFn is a function that handles an item in worker pool
type HandlerFn[T any] func(ctx context.Context, arg T) error

// HandlerCollectionFn is a function that handles an item in the coll worker pool
type HandlerCollectionFn[T any, S ~[]E, E any] func(ctx context.Context, arg T, collection S) (S, error)

// StartWorkerPool starts worker pool with generic type T
func StartWorkerPool[T any](ctx context.Context, logger scratchLogger.Logger, count int, handler HandlerFn[T]) (chan<- T, <-chan struct{}) {
	itemChan := make(chan T)
	doneChan := make(chan struct{})

	wg := &sync.WaitGroup{}
	for range count {
		wg.Add(1)
		go func(itemChan <-chan T) {
			defer wg.Done()
			for arg := range itemChan {
				if err := handler(ctx, arg); err != nil {
					logger.Error(ctx, "failed to handle item", "err", err)
				}
			}
		}(itemChan)
	}

	go func() {
		wg.Wait()
		doneChan <- struct{}{}
		close(doneChan)
	}()

	return itemChan, doneChan
}

// StartCollectionWorkerPool starts worker pool with generic type T and collection S
//
// Handler must return collection of type S
func StartCollectionWorkerPool[T any, S ~[]E, E any](ctx context.Context, logger scratchLogger.Logger, count int, handlerColl HandlerCollectionFn[T, S, E]) (chan<- T, <-chan struct{}) {
	itemChan := make(chan T)
	doneChan := make(chan struct{})

	wg := &sync.WaitGroup{}
	for range count {
		wg.Add(1)
		go func(itemChan <-chan T) {
			defer wg.Done()
			collection := make(S, 0, DEFAULT_COLLECTION_SIZE)
			for arg := range itemChan {
				var err error
				if collection, err = handlerColl(ctx, arg, collection); err != nil {
					logger.Error(ctx, "failed to handle item", "err", err)
				}
			}
		}(itemChan)
	}

	go func() {
		wg.Wait()
		doneChan <- struct{}{}
		close(doneChan)
	}()

	return itemChan, doneChan
}
