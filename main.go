package main

import (
	"fmt"
	"math/rand"
	"slices"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

// generateRandomElements generates random elements.
func generateRandomElements(size int) (randomArray []int) {
	for range size {
		randomArray = append(randomArray, rand.Int())
	}

	return
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}

	return slices.Max(data[:])
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	chunkSize := len(data) / CHUNKS
	if chunkSize == 0 {
		return maximum(data)
	}

	results := make([]int, CHUNKS)

	var wg sync.WaitGroup
	maximumRoutine := func(chunk []int, workerIndex int) {
		defer wg.Done()
		results[workerIndex] = maximum(chunk)
	}

	for i := range CHUNKS {
		wg.Add(1)
		if i < CHUNKS-1 {
			go maximumRoutine(data[i*chunkSize:(i+1)*chunkSize], i)
		} else {
			go maximumRoutine(data[i*chunkSize:], i)
		}
	}

	wg.Wait()

	return slices.Max(results[:])
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	data := generateRandomElements(SIZE)

	var max int
	fmt.Println("Ищем максимальное значение в один поток")
	start := time.Now()
	max = maximum(data)
	elapsed := time.Since(start)

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	start = time.Now()
	max = maxChunks(data)
	elapsed = time.Since(start)

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
