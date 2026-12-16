// Zeeshan Kamal 251ADB053
// Resources used: Claude (Anthropic AI assistant), link: PASTE_YOUR_CLAUDE_SHARE_LINK_HERE; A Tour of Go (https://go.dev/tour); assignment text section 6 (sync.WaitGroup, strings/strconv hints)

package main

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
)

// Fill in your details: plain ASCII, no spaces (for example "Anna", "Berzina", "221RDB123").
const (
	StudentName    = "Zeeshan"
	StudentSurname = "Kamal"
	StudentID      = "251ADB053"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// AI (Claude): prompt "do everything for me" (with the assignment PDF and the
// starter zip attached). Link: PASTE_YOUR_CLAUDE_SHARE_LINK_HERE
// Claude wrote the function bodies below; I read, tested and can explain each one.

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)
func ChunkCount(n int) int {
	// Smallest k with k*k >= n is exactly ceil(sqrt(n)).
	// Integers only, so there are no floating-point rounding errors.
	k := 0
	for k*k < n {
		k++
	}
	if k < 4 {
		k = 4
	}
	return k
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
func SplitChunks(nums []int, k int) [][]int {
	base := len(nums) / k  // every chunk gets at least this many
	extra := len(nums) % k // the first `extra` chunks get one more

	chunks := make([][]int, k)
	start := 0
	for i := 0; i < k; i++ {
		size := base
		if i < extra {
			size++
		}
		end := start + size
		// Sub-slice of nums (no copy). The third index caps the capacity,
		// so an append on one chunk can never overwrite the next chunk.
		chunks[i] = nums[start:end:end]
		start = end
	}
	return chunks
}

// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
func MergeTwo(a, b []int) []int {
	result := make([]int, 0, len(a)+len(b))
	i, j := 0, 0
	// Take the smaller front element until one slice runs out.
	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			result = append(result, a[i])
			i++
		} else {
			result = append(result, b[j])
			j++
		}
	}
	// One slice is finished; the rest of the other is already sorted.
	result = append(result, a[i:]...)
	result = append(result, b[j:]...)
	return result
}

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
func MergeAll(chunks [][]int) []int {
	if len(chunks) == 0 {
		return nil
	}
	// Merge in rounds, like a tournament bracket: pair up neighbours
	// (0+1, 2+3, ...) until one slice is left. Each number is copied only
	// about log2(k) times, so this stays fast for hundreds of thousands
	// of numbers. The caller's chunks slice is never modified.
	current := chunks
	for len(current) > 1 {
		next := make([][]int, 0, (len(current)+1)/2)
		for i := 0; i < len(current); i += 2 {
			if i+1 < len(current) {
				next = append(next, MergeTwo(current[i], current[i+1]))
			} else {
				next = append(next, current[i]) // odd one out goes to next round
			}
		}
		current = next
	}
	return MergeTwo(current[0], nil) // always return a new slice
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup
	for _, chunk := range chunks {
		wg.Add(1) // before starting the goroutine
		go func(c []int) {
			defer wg.Done()
			sortFn(c) // each goroutine touches only its own chunk: no data race
		}(chunk)
	}
	wg.Wait() // block until every goroutine has called Done
}

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
func ConcurrentSort(nums []int) []int {
	// Chunks are sub-slices, so sorting them would sort nums too.
	// Work on a copy so the caller's slice stays unchanged.
	work := make([]int, len(nums))
	copy(work, nums)

	k := ChunkCount(len(work))
	chunks := SplitChunks(work, k)
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
func ParseNumbers(text string) ([]int, error) {
	var nums []int
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		s := strings.TrimSpace(line) // removes spaces, tabs and \r
		if s == "" {
			continue // blank lines are skipped but still counted (i keeps going)
		}
		n, err := strconv.Atoi(s)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, s)
		}
		nums = append(nums, n)
	}
	return nums, nil
}
