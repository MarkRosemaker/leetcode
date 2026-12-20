// Package insertdeletegetrandomo1 is LeetCode problem 380, Insert Delete GetRandom O(1).
//
// Design a set that inserts, removes and returns a random element in average O(1) time.
//
// https://leetcode.com/problems/insert-delete-getrandom-o1/
//
// Implement the RandomizedSet class:
//
// - RandomizedSet() Initializes the RandomizedSet object.
// - bool insert(int val) Inserts an item val into the set if not present. Returns true if the item was not present, false otherwise.
// - bool remove(int val) Removes an item val from the set if present. Returns true if the item was present, false otherwise.
// - int getRandom() Returns a random element from the current set of elements (it's guaranteed that at least one element exists when this method is called). Each element must have the same probability of being returned.
//
// You must implement the functions of the class such that each function works in average O(1) time complexity.
//
// Constraints:
//
// - -2^31 <= val <= 2^31 - 1
// - At most 2 * 10^5 calls will be made to insert, remove, and getRandom.
// - There will be at least one element in the data structure when getRandom is called.
package insertdeletegetrandomo1

import (
	"math/rand"
)

// RandomizedSet is the design the problem asks for.
type RandomizedSet struct {
	// Approach: Keep values in a slice and their indices in a map, removing a value by moving the last one into its slot.
	set  map[int]int
	vals []int
}

// Constructor returns a new RandomizedSet.
func Constructor() RandomizedSet { return RandomizedSet{set: map[int]int{}} }

// Insert inserts an item `val` into the set if not present. Returns `true` if the item was not present, `false` otherwise.
func (r *RandomizedSet) Insert(val int) bool {
	if _, ok := r.set[val]; ok {
		return !ok
	}

	// save the index to the value
	r.set[val] = len(r.vals)
	r.vals = append(r.vals, val)

	return true
}

// Remove removes an item `val` from the set if present. Returns `true` if the item was present, `false` otherwise.
func (r *RandomizedSet) Remove(val int) bool {
	if _, ok := r.set[val]; !ok {
		return false
	}

	i := r.set[val]
	last := r.vals[len(r.vals)-1]

	// move the last element to where the value to be removed was
	r.vals[i] = last

	// clip the last element
	r.vals = r.vals[:len(r.vals)-1]
	clear(r.vals[len(r.vals):]) // zero/nil out the obsolete elements, for GC

	// Update the hash map (set) with the new index of the swapped element.
	r.set[last] = i
	delete(r.set, val)

	return true
}

// GetRandom returns a random element from the current set of elements (it's guaranteed that at least one element exists when this method is called). Each element must have the same probability of being returned.
func (r *RandomizedSet) GetRandom() int { return r.vals[rand.Intn(len(r.vals))] }
