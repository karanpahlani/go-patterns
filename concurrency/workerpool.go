package main

import(
	"context"
	"fmt"
	"sync"
	"time"
)

type Task int

func worker(ctx context.Context, id int, jobs <-chan Task, results chan<- string, wg *sync.WaitGroup) {
	defer wg.Done()
	for {
		select{
		case <-ctx.Done():
			return
		case t, ok := <-jobs:
			if !ok {return}
			//simulate work
			time.Sleep(50 * time.Millisecond)
			results <- fmt.Sprintf("worker %d -> %d", id, t)
		}
	}
}