// Package recursion holds two recursions: counting files and Fibonacci numbers.
package recursion

import (
	"os"
	"path/filepath"
)

// NOTE: Anything recursive can be implemented iteratively (i.e. without recursion).

// countTxt counts the number of .txt files in the directory and all subdirectories.
func countTxt(dir string) int {
	files, _ := os.ReadDir(dir)

	count := 0
	for _, file := range files {
		if file.IsDir() {
			count += countTxt(filepath.Join(dir, file.Name()))
		} else if filepath.Ext(file.Name()) == ".txt" {
			count++
		}
	}

	return count
}

// fib is an inefficient implementation of the Fibonacci sequence.
func fib(n int) int {
	switch {
	case n <= 0:
		return 0
	case n == 1:
		return 1
	default:
		return fib(n-1) + fib(n-2)
	}
}
