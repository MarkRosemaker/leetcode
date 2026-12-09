package recursion

import (
	"os"
	"path/filepath"
)

// NOTE: Anything recursive can be implemented iteratively (i.e. without recursion).

// countTxt counts the number of .txt files in the directory and all subdirectories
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

// inefficient implementation of the fibonacci sequnce
func fib(n int) int {
	if n <= 0 {
		return 0
	} else if n == 1 {
		return 1
	} else {
		return fib(n-1) + fib(n-2)
	}
}
