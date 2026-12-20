// Package examroom is LeetCode problem 855, Exam Room.
//
// Design an exam room in which each student sits as far as possible from the closest other student.
//
// https://leetcode.com/problems/exam-room/
//
// There is an exam room with n seats in a single row labeled from 0 to n - 1.
//
// When a student enters the room, they must sit in the seat that maximizes the distance to the closest person. If there are multiple such seats, they sit in the seat with the lowest number. If no one is in the room, then the student sits at seat number 0.
//
// Design a class that simulates the mentioned exam room.
//
// Implement the ExamRoom class:
//
// - ExamRoom(int n) Initializes the object of the exam room with the number of the seats n.
// - int seat() Returns the label of the seat at which the next student will set.
// - void leave(int p) Indicates that the student sitting at seat p will leave the room. It is guaranteed that there will be a student sitting at seat p.
//
// Constraints:
//
// - 1 <= n <= 10^9
// - It is guaranteed that there is a student sitting at seat p.
// - At most 10^4 calls will be made to seat and leave.
package examroom

import (
	"slices"
)

// ExamRoom is the design the problem asks for.
type ExamRoom struct {
	// Approach: Keep occupied seats in a sorted slice, scanning its gaps for the best seat and binary-searching the seat to vacate.
	occupied []int
	numSeats int
}

// Constructor returns a new ExamRoom.
func Constructor(n int) ExamRoom { return ExamRoom{numSeats: n} }

// Seat implements the problem's seat.
func (e *ExamRoom) Seat() int {
	// If no one is in the room, then the student sits at seat number `0`.
	if len(e.occupied) == 0 {
		e.occupied = append(e.occupied, 0)
		return 0
	}

	// When a student enters the room, they must sit in the seat that maximizes the distance to the closest person. If there are multiple such seats, they sit in the seat with the lowest number.

	// Initialize result with seat 0
	res := 0
	maxDist := e.occupied[0]
	idx := 0

	// Check the seats in between people
	for i, occ := range e.occupied[1:] {
		seat := (occ + e.occupied[i]) / 2
		if dist := seat - e.occupied[i]; maxDist < dist {
			res = seat
			maxDist = dist
			idx = i + 1
		}
	}

	// Check the last seat
	seat := e.numSeats - 1
	dist := seat - e.occupied[len(e.occupied)-1]
	if maxDist < dist {
		res = seat
		idx = len(e.occupied)
	}

	e.occupied = slices.Insert(e.occupied, idx, res)

	return res
}

// Leave implements the problem's leave.
func (e *ExamRoom) Leave(p int) {
	l, r := 0, len(e.occupied)-1
	for l < r {
		if m := (l + r) / 2; e.occupied[m] < p {
			l = m + 1
		} else {
			r = m
		}
	}

	e.occupied = slices.Delete(e.occupied, l, l+1)
}
