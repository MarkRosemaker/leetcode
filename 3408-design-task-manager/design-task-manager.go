// Package designtaskmanager is LeetCode problem 3408, Design Task Manager.
//
// Design a task manager that adds, edits, removes and executes tasks by priority.
//
// https://leetcode.com/problems/design-task-manager/
//
// There is a task management system that allows users to manage their tasks, each associated with a priority. The system should efficiently handle adding, modifying, executing, and removing tasks.
//
// Implement the TaskManager class:
//
// - TaskManager(vector<vector<int>>& tasks) initializes the task manager with a list of user-task-priority triples. Each element in the input list is of the form [userId, taskId, priority], which adds a task to the specified user with the given priority.
// - void add(int userId, int taskId, int priority) adds a task with the specified taskId and priority to the user with userId. It is guaranteed that taskId does not exist in the system.
// - void edit(int taskId, int newPriority) updates the priority of the existing taskId to newPriority. It is guaranteed that taskId exists in the system.
// - void rmv(int taskId) removes the task identified by taskId from the system. It is guaranteed that taskId exists in the system.
// - int execTop() executes the task with the highest priority across all users. If there are multiple tasks with the same highest priority, execute the one with the highest taskId. After executing, the taskId is removed from the system. Return the userId associated with the executed task. If no tasks are available, return -1.
//
// Note that a user may be assigned multiple tasks.
//
// Constraints:
//
// - 1 <= tasks.length <= 10^5
// - 0 <= userId <= 10^5
// - 0 <= taskId <= 10^5
// - 0 <= priority <= 10^9
// - 0 <= newPriority <= 10^9
// - At most 2 * 10^5 calls will be made in total to add, edit, rmv, and execTop methods.
// - The input is generated such that taskId will be valid.
package designtaskmanager

import "container/heap"

// TaskManager is the design the problem asks for.
type TaskManager struct {
	// Approach: Use a max-heap ordered by priority then task ID, with a map from task ID to its heap entry for editing and removal.
	byID  map[int]*Task
	queue Tasks
}

// Task is a user's task, with its priority and its index in the heap.
type Task struct {
	ID       int
	User     int
	Priority int
	idx      int
}

// Tasks implements heap.Interface and holds tasks.
type Tasks []*Task

// Less implements heap.Interface.
func (pq Tasks) Less(i, j int) bool {
	if pq[i].Priority == pq[j].Priority {
		return pq[i].ID > pq[j].ID
	}

	// We want Pop to give us the highest, not lowest, priority so we use greater than here.
	return pq[i].Priority > pq[j].Priority
}

// Len implements heap.Interface.
func (pq Tasks) Len() int { return len(pq) }

// Swap implements heap.Interface.
func (pq Tasks) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
	pq[i].idx = i
	pq[j].idx = j
}

// Push implements heap.Interface.
func (pq *Tasks) Push(x any) {
	task := x.(*Task)
	task.idx = len(*pq)
	*pq = append(*pq, task)
}

// Pop implements heap.Interface.
func (pq *Tasks) Pop() any {
	old := *pq
	n := len(old)
	task := old[n-1]
	old[n-1] = nil // don't stop the GC from reclaiming the item eventually
	task.idx = -1  // for safety
	*pq = old[:n-1]

	return task
}

// NewTaskManager initializes the task manager with a list of user-task-priority triples. Each element in the input list is of the form [userId, taskID, priority], which adds a task to the specified user with the given priority.
func NewTaskManager(tasks [][]int) TaskManager {
	tm := TaskManager{
		byID:  map[int]*Task{},
		queue: make(Tasks, len(tasks)),
	}

	// initialize the queue
	for i, t := range tasks {
		tsk := &Task{User: t[0], ID: t[1], Priority: t[2], idx: i}
		tm.queue[i] = tsk
		tm.byID[tsk.ID] = tsk
	}

	heap.Init(&tm.queue)

	return tm
}

// Add adds a task with the specified taskID and priority to the user with userId. It is guaranteed that taskID does not exist in the system.
func (tm *TaskManager) Add(userId, taskID, priority int) {
	tsk := &Task{User: userId, ID: taskID, Priority: priority}
	tm.byID[taskID] = tsk
	heap.Push(&tm.queue, tsk)
}

// Edit updates the priority of the existing taskID to newPriority. It is guaranteed that taskID exists in the system.
func (tm *TaskManager) Edit(taskID, newPriority int) {
	tsk := tm.byID[taskID]
	tsk.Priority = newPriority
	heap.Fix(&tm.queue, tsk.idx)
}

// Rmv removes the task identified by taskID from the system. It is guaranteed that taskID exists in the system.
func (tm *TaskManager) Rmv(taskID int) {
	tsk := tm.byID[taskID]
	delete(tm.byID, taskID)
	heap.Remove(&tm.queue, tsk.idx)
}

// ExecTop executes the task with the highest priority across all users. If there are multiple tasks with the same highest priority, execute the one with the highest taskID. After executing, the taskID is removed from the system. Return the userId associated with the executed task. If no tasks are available, return -1.
func (tm *TaskManager) ExecTop() int {
	if len(tm.queue) == 0 {
		return -1
	}

	return heap.Pop(&tm.queue).(*Task).User
}
