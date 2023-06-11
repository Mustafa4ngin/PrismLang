package stdlib

type Stack struct {
	items []int64
}

func NewStack() *Stack {
	return &Stack{}
}

func (s *Stack) Push(v int64) {
	s.items = append(s.items, v)
}

func (s *Stack) Pop() (int64, bool) {
	if len(s.items) == 0 {
		return 0, false
	}
	v := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return v, true
}

func (s *Stack) Peek() (int64, bool) {
	if len(s.items) == 0 {
		return 0, false
	}
	return s.items[len(s.items)-1], true
}

func (s *Stack) Len() int    { return len(s.items) }
func (s *Stack) IsEmpty() bool { return len(s.items) == 0 }

type Queue struct {
	items []int64
}

func NewQueue() *Queue {
	return &Queue{}
}

func (q *Queue) Enqueue(v int64) {
	q.items = append(q.items, v)
}

func (q *Queue) Dequeue() (int64, bool) {
	if len(q.items) == 0 {
		return 0, false
	}
	v := q.items[0]
	q.items = q.items[1:]
	return v, true
}

func (q *Queue) Front() (int64, bool) {
	if len(q.items) == 0 {
		return 0, false
	}
	return q.items[0], true
}

func (q *Queue) Len() int    { return len(q.items) }
func (q *Queue) IsEmpty() bool { return len(q.items) == 0 }

type MinHeap struct {
	items []int64
}

func NewMinHeap() *MinHeap {
	return &MinHeap{}
}

func (h *MinHeap) Insert(v int64) {
	h.items = append(h.items, v)
	h.siftUp(len(h.items) - 1)
}

func (h *MinHeap) ExtractMin() (int64, bool) {
	if len(h.items) == 0 {
		return 0, false
	}
	min := h.items[0]
	last := len(h.items) - 1
	h.items[0] = h.items[last]
	h.items = h.items[:last]
	if len(h.items) > 0 {
		h.siftDown(0)
	}
	return min, true
}

func (h *MinHeap) Peek() (int64, bool) {
	if len(h.items) == 0 {
		return 0, false
	}
	return h.items[0], true
}

func (h *MinHeap) Len() int { return len(h.items) }

func (h *MinHeap) siftUp(i int) {
	for i > 0 {
		parent := (i - 1) / 2
		if h.items[i] >= h.items[parent] {
			break
		}
		h.items[i], h.items[parent] = h.items[parent], h.items[i]
		i = parent
	}
}

func (h *MinHeap) siftDown(i int) {
	n := len(h.items)
	for {
		smallest := i
		left := 2*i + 1
		right := 2*i + 2
		if left < n && h.items[left] < h.items[smallest] {
			smallest = left
		}
		if right < n && h.items[right] < h.items[smallest] {
			smallest = right
		}
		if smallest == i {
			break
		}
		h.items[i], h.items[smallest] = h.items[smallest], h.items[i]
		i = smallest
	}
}