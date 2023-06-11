package stdlib

import "testing"

func TestStack(t *testing.T) {
	s := NewStack()
	if !s.IsEmpty() { t.Error("new stack should be empty") }
	s.Push(1)
	s.Push(2)
	s.Push(3)
	if s.Len() != 3 { t.Errorf("len = %d", s.Len()) }
	v, ok := s.Peek()
	if !ok || v != 3 { t.Error("peek") }
	v, ok = s.Pop()
	if !ok || v != 3 { t.Error("pop 3") }
	v, ok = s.Pop()
	if !ok || v != 2 { t.Error("pop 2") }
	v, ok = s.Pop()
	if !ok || v != 1 { t.Error("pop 1") }
	_, ok = s.Pop()
	if ok { t.Error("pop empty should fail") }
}

func TestQueue(t *testing.T) {
	q := NewQueue()
	if !q.IsEmpty() { t.Error("new queue should be empty") }
	q.Enqueue(1)
	q.Enqueue(2)
	q.Enqueue(3)
	if q.Len() != 3 { t.Errorf("len = %d", q.Len()) }
	v, ok := q.Front()
	if !ok || v != 1 { t.Error("front") }
	v, ok = q.Dequeue()
	if !ok || v != 1 { t.Error("dequeue 1") }
	v, ok = q.Dequeue()
	if !ok || v != 2 { t.Error("dequeue 2") }
	v, ok = q.Dequeue()
	if !ok || v != 3 { t.Error("dequeue 3") }
	_, ok = q.Dequeue()
	if ok { t.Error("dequeue empty should fail") }
}

func TestMinHeap(t *testing.T) {
	h := NewMinHeap()
	h.Insert(5)
	h.Insert(3)
	h.Insert(7)
	h.Insert(1)
	h.Insert(4)

	if h.Len() != 5 { t.Errorf("len = %d", h.Len()) }

	v, ok := h.Peek()
	if !ok || v != 1 { t.Errorf("peek = %d", v) }

	expected := []int64{1, 3, 4, 5, 7}
	for _, exp := range expected {
		v, ok := h.ExtractMin()
		if !ok || v != exp {
			t.Errorf("extract = %d, want %d", v, exp)
		}
	}

	_, ok = h.ExtractMin()
	if ok { t.Error("extract from empty should fail") }
}

func TestMinHeapSorted(t *testing.T) {
	h := NewMinHeap()
	for _, v := range []int64{10, 4, 3, 8, 2, 1, 9, 7, 5, 6} {
		h.Insert(v)
	}
	prev := int64(-1)
	for h.Len() > 0 {
		v, _ := h.ExtractMin()
		if v < prev {
			t.Errorf("heap sort broken: %d after %d", v, prev)
		}
		prev = v
	}
}