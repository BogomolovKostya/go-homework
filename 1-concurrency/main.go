package main

import (
	"fmt"
	"math/rand"
	"strings"
	"sync"
)

func randomNumber(count int, streamNumbersCh chan int) {
	numbers := make([]int, count)

	for i := 0; i < count; i++ {
		numbers[i] = rand.Intn(101)
	}

	for _, number := range numbers {
		streamNumbersCh <- number
	}

}

func squaring(number int, squaringNumberCh chan int) {
	squaringNumberCh <- number * number
}

func main() {
	var results []string
	var wg sync.WaitGroup

	streamCount := 10

	streamNumbersCh := make(chan int, streamCount)
	squaringNumberCh := make(chan int, streamCount)

	wg.Add(2)

	go func() {
		defer wg.Done()
		defer close(streamNumbersCh)
		randomNumber(streamCount, streamNumbersCh)
	}()

	go func() {
		defer wg.Done()
		defer close(squaringNumberCh)

		for num := range streamNumbersCh {
			squaring(num, squaringNumberCh)
		}
	}()

	for sqNumber := range squaringNumberCh {
		results = append(results, fmt.Sprintf("%d", sqNumber))
	}

	fmt.Println(strings.Join(results, " "))

	wg.Wait()
}
