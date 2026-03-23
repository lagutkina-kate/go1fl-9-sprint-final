package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Пишите тесты в этом файле
func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name        string
		size        int
		expectedLen int
	}{
		{
			name:        "test 1",
			size:        0,
			expectedLen: 0,
		},
		{
			name:        "test 2",
			size:        1,
			expectedLen: 1,
		},
		{
			name:        "test 3",
			size:        1600,
			expectedLen: 1600,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := generateRandomElements(test.size)

			if !assert.Len(t, result, test.expectedLen) {
				t.Errorf("got %v, want %v", len(result), test.expectedLen)
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name        string
		data        []int
		expectedMax int
	}{
		{
			name:        "test 1",
			data:        []int{},
			expectedMax: 0,
		},
		{
			name:        "test 2",
			data:        []int{5},
			expectedMax: 5,
		},
		{
			name:        "test 3",
			data:        []int{4, 8, 9, 5},
			expectedMax: 9,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := maximum(test.data)

			if !assert.Equal(t, result, test.expectedMax) {
				t.Errorf("got %v, want %v", result, test.expectedMax)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name        string
		data        []int
		expectedMax int
	}{
		{
			name:        "test 1",
			data:        []int{},
			expectedMax: 0,
		},
		{
			name:        "test 2",
			data:        []int{3},
			expectedMax: 3,
		},
		{
			name:        "test 3",
			data:        []int{4, 8, 9, 5, 20, 18, 45, 34, 23, 467, 345678, 4, 55, 89},
			expectedMax: 345678,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := maxChunks(test.data)

			if !assert.Equal(t, result, test.expectedMax) {
				t.Errorf("got %v, want %v", result, test.expectedMax)
			}
		})
	}
}
