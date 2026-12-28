package utils

import "container/heap"

// parentsFirst orders commits so that each one follows all its parents, oldest
// commit date first among the rest. Dates alone are wrong after a rebase.
func parentsFirst(commits []CommitDetails) []CommitDetails {
	index := make(map[string]int, len(commits))
	for i, c := range commits {
		index[c.Hash] = i
	}
	waiting := make([]int, len(commits))
	children := make([][]int, len(commits))
	ready := &commitHeap{commits: commits}
	for i, c := range commits {
		for _, p := range c.Parents {
			if j, ok := index[p]; ok {
				waiting[i]++
				children[j] = append(children[j], i)
			}
		}
		if waiting[i] == 0 {
			ready.items = append(ready.items, i)
		}
	}
	heap.Init(ready)

	ordered := make([]CommitDetails, 0, len(commits))
	for ready.Len() > 0 {
		i := heap.Pop(ready).(int)
		ordered = append(ordered, commits[i])
		for _, child := range children[i] {
			waiting[child]--
			if waiting[child] == 0 {
				heap.Push(ready, child)
			}
		}
	}
	return ordered
}

type commitHeap struct {
	commits []CommitDetails
	items   []int
}

func (h *commitHeap) Len() int { return len(h.items) }

func (h *commitHeap) Less(a, b int) bool {
	x, y := h.commits[h.items[a]], h.commits[h.items[b]]
	if !x.Timestamp.Equal(y.Timestamp) {
		return x.Timestamp.Before(y.Timestamp)
	}
	return x.Hash < y.Hash
}

func (h *commitHeap) Swap(a, b int) { h.items[a], h.items[b] = h.items[b], h.items[a] }

func (h *commitHeap) Push(v any) { h.items = append(h.items, v.(int)) }

func (h *commitHeap) Pop() any {
	last := h.items[len(h.items)-1]
	h.items = h.items[:len(h.items)-1]
	return last
}

// pendingSince returns the commits that the tagged commit does not contain.
// Without parent data only the order of the list is known.
func pendingSince(commits []CommitDetails, tagged int) []CommitDetails {
	later := commits[tagged+1:]
	if len(commits[tagged].Parents) == 0 {
		return later
	}
	byHash := make(map[string]CommitDetails, len(commits))
	for _, c := range commits {
		byHash[c.Hash] = c
	}
	released := map[string]bool{commits[tagged].Hash: true}
	stack := []string{commits[tagged].Hash}
	for len(stack) > 0 {
		c := byHash[stack[len(stack)-1]]
		stack = stack[:len(stack)-1]
		for _, p := range c.Parents {
			if !released[p] {
				released[p] = true
				stack = append(stack, p)
			}
		}
	}
	pending := make([]CommitDetails, 0, len(later))
	for _, c := range commits {
		if !released[c.Hash] {
			pending = append(pending, c)
		}
	}
	return pending
}
