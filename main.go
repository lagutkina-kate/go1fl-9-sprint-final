package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

// generateRandomElements generates random elements.
func generateRandomElements(size int) []int {
	// ваш код здесь
	sliceNum := make([]int, 0, size)

	for i := 0; i < size; i++ {
		numRand := rand.Int()
		if numRand == 0 {
			continue
		}

		sliceNum = append(sliceNum, numRand)
	}
	return sliceNum
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	// ваш код здесь
	maxNum := 0

	for _, v := range data {
		if v > maxNum {
			maxNum = v
		}
	}
	return maxNum
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
    const CHUNKS = 4 // Define the constant
    
    if len(data) == 0 {
        return 0
    }
    
    if len(data) <= CHUNKS {
        return maximum(data)
    }
    
    lenChunk := len(data) / CHUNKS
    if lenChunk == 0 {
        lenChunk = 1
    }
    
    var wg sync.WaitGroup
    sliceMaxNum := make([]int, CHUNKS)
    
    for i := 0; i < CHUNKS; i++ {
        start := i * lenChunk
        end := start + lenChunk
        if end > len(data) {
            end = len(data)
        }
        if start >= len(data) {
            break
        }
        
        wg.Add(1)
        go func(start, end, idx int) {
            defer wg.Done()
            maxNumber := maximum(data[start:end])
            sliceMaxNum[idx] = maxNumber
        }(start, end, i)
    }
    
    wg.Wait()
    
    return maximum(sliceMaxNum)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел", SIZE)
	// ваш код здесь
	randElements := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	// ваш код здесь
	ts := time.Now()
	max := maximum(randElements)
	elapsed := time.Since(ts).Milliseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков", CHUNKS)
	// ваш код здесь
	ts = time.Now()
	max = maxChunks(randElements)
	elapsed = time.Since(ts).Milliseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
