// Package simplifypath is LeetCode problem 71, Simplify Path.
//
// Simplify an absolute Unix-style path to its canonical form.
//
// https://leetcode.com/problems/simplify-path/
//
// You are given an absolute path for a Unix-style file system, which always begins with a slash '/'. Your task is to transform this absolute path into its simplified canonical path.
//
// The rules of a Unix-style file system are as follows:
//
// - A single period '.' represents the current directory.
// - A double period '..' represents the previous/parent directory.
// - Multiple consecutive slashes such as '//' and '///' are treated as a single slash '/'.
// - Any sequence of periods that does not match the rules above should be treated as a valid directory or file name. For example, '...' and '....' are valid directory or file names.
//
// The simplified canonical path should follow these rules:
//
// - The path must start with a single slash '/'.
// - Directories within the path must be separated by exactly one slash '/'.
// - The path must not end with a slash '/', unless it is the root directory.
// - The path must not have any single or double periods ('.' and '..') used to denote current or parent directories.
//
// Return the simplified canonical path.
//
// Constraints:
//
// - 1 <= path.length <= 3000
// - path consists of English letters, digits, period '.', slash '/' or '_'.
// - path is a valid absolute Unix path.
package simplifypath

import (
	"strings"
)

func simplifyPath(path string) string {
	// Approach: Split the path on slashes and use a stack of directory names, skipping empty and '.' parts and popping on '..'.
	dirs := []string{}
	for elem := range strings.SplitSeq(path, "/") {
		switch elem {
		default:
			// The path only contains the directories on the path from the root directory to the target file or directory (i.e., no period `'.'` or double period `'..'`)
			dirs = append(dirs, elem)
		case "", ".":
		case "..":
			// double period means we go up
			if l := len(dirs); l > 0 {
				dirs = dirs[:l-1]
			}
		}
	}

	// The path starts with a single slash `'/'`.
	// Any two directories are separated by a single slash `'/'`.
	// The path does not end with a trailing `'/'`.
	return "/" + strings.Join(dirs, "/")
}
