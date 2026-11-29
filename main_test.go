package main

import (
	"math"
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name        string
		size        int
		expectedLen int
	}{
		{
			name:        "zero size",
			size:        0,
			expectedLen: 0,
		},
		{
			name:        "negative size",
			size:        -10,
			expectedLen: 0,
		},
		{
			name:        "single element",
			size:        1,
			expectedLen: 1,
		},
		{
			name:        "multiple elements",
			size:        100,
			expectedLen: 100,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := generateRandomElements(tc.size)
			if len(result) != tc.expectedLen {
				t.Fatalf("generateRandomElements(%d) returned slice of length %d, want %d", tc.size, len(result), tc.expectedLen)
			}

			for i, value := range result {
				if value <= 0 {
					t.Fatalf("generateRandomElements(%d)[%d] = %d, want positive integer (> 0)", tc.size, i, value)
				}
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name     string
		data     []int
		expected int
	}{
		{
			name:     "nil slice",
			data:     nil,
			expected: 0,
		},
		{
			name:     "empty slice",
			data:     []int{},
			expected: 0,
		},
		{
			name:     "single positive element",
			data:     []int{42},
			expected: 42,
		},
		{
			name:     "single zero element",
			data:     []int{0},
			expected: 0,
		},
		{
			name:     "single negative element",
			data:     []int{-7},
			expected: -7,
		},
		{
			name:     "maximum at start",
			data:     []int{100, 20, 30, 40},
			expected: 100,
		},
		{
			name:     "maximum in middle",
			data:     []int{10, 50, 99, 25, 3},
			expected: 99,
		},
		{
			name:     "maximum at end",
			data:     []int{1, 2, 3, 4, 5},
			expected: 5,
		},
		{
			name:     "all equal elements",
			data:     []int{7, 7, 7, 7},
			expected: 7,
		},
		{
			name:     "all negative elements",
			data:     []int{-10, -3, -50, -1},
			expected: -1,
		},
		{
			name:     "mixed negative and positive elements",
			data:     []int{-100, 0, 5, -2, 5},
			expected: 5,
		},
		{
			name:     "extreme int bounds",
			data:     []int{math.MinInt, 0, math.MaxInt},
			expected: math.MaxInt,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := maximum(tc.data)
			if got != tc.expected {
				t.Errorf("maximum(%v) = %d, want %d", tc.data, got, tc.expected)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name     string
		data     []int
		expected int
	}{
		{
			name:     "nil slice",
			data:     nil,
			expected: 0,
		},
		{
			name:     "empty slice",
			data:     []int{},
			expected: 0,
		},
		{
			name:     "single element",
			data:     []int{42},
			expected: 42,
		},
		{
			name:     "fewer elements than chunks",
			data:     []int{5, 12, 3},
			expected: 12,
		},
		{
			name:     "fewer negative elements than chunks",
			data:     []int{-5, -1, -9},
			expected: -1,
		},
		{
			name:     "exact chunk count elements",
			data:     []int{1, 2, 3, 4, 5, 6, 7, 8},
			expected: 8,
		},
		{
			name:     "multiple of chunks",
			data:     []int{10, 2, 3, 4, 5, 6, 7, 8, 9, 100, 11, 12, 13, 14, 15, 16},
			expected: 100,
		},
		{
			name:     "not divisible by chunks with max in remainder",
			data:     []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 999},
			expected: 999,
		},
		{
			name:     "not divisible by chunks with max at start",
			data:     []int{500, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11},
			expected: 500,
		},
		{
			name:     "all negative elements larger than chunks",
			data:     []int{-20, -15, -30, -2, -50, -100, -7, -8, -9, -10, -11},
			expected: -2,
		},
		{
			name:     "all equal elements larger than chunks",
			data:     []int{4, 4, 4, 4, 4, 4, 4, 4, 4, 4},
			expected: 4,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := maxChunks(tc.data)
			if got != tc.expected {
				t.Errorf("maxChunks(%v) = %d, want %d", tc.data, got, tc.expected)
			}
		})
	}

	t.Run("matches maximum on random slices", func(t *testing.T) {
		for _, size := range []int{10_000, 10_003} {
			data := generateRandomElements(size)
			expected := maximum(data)
			got := maxChunks(data)
			if got != expected {
				t.Errorf("size=%d: maxChunks() = %d, maximum() = %d", size, got, expected)
			}
		}
	})
}
