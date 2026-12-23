package ap1week3

import (
	"fmt"
	"sync"
)

func Goroutines() {
	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg.Go(func() {
			fmt.Printf("hello from goroutine %d\n", i)
		})
	}
	wg.Wait()
}
