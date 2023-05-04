package runtime

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

type AllocID uint64

type Allocation struct {
	ID        AllocID
	Size      int64
	TypeName  string
	Timestamp time.Time
	Freed     bool
}

type MemoryPool struct {
	mu          sync.Mutex
	nextID      uint64
	allocations map[AllocID]*Allocation
	totalAlloc  int64
	totalFreed  int64
	peakUsage   int64
	currentUsage int64
	allocCount  int64
	freeCount   int64
}

func NewMemoryPool() *MemoryPool {
	return &MemoryPool{
		allocations: make(map[AllocID]*Allocation),
	}
}

func (mp *MemoryPool) Alloc(size int64, typeName string) AllocID {
	mp.mu.Lock()
	defer mp.mu.Unlock()

	id := AllocID(atomic.AddUint64(&mp.nextID, 1))
	mp.allocations[id] = &Allocation{
		ID:        id,
		Size:      size,
		TypeName:  typeName,
		Timestamp: time.Now(),
	}

	mp.totalAlloc += size
	mp.currentUsage += size
	mp.allocCount++
	if mp.currentUsage > mp.peakUsage {
		mp.peakUsage = mp.currentUsage
	}

	return id
}

func (mp *MemoryPool) Free(id AllocID) bool {
	mp.mu.Lock()
	defer mp.mu.Unlock()

	alloc, exists := mp.allocations[id]
	if !exists || alloc.Freed {
		return false
	}

	alloc.Freed = true
	mp.totalFreed += alloc.Size
	mp.currentUsage -= alloc.Size
	mp.freeCount++
	delete(mp.allocations, id)

	return true
}

func (mp *MemoryPool) Stats() MemoryStats {
	mp.mu.Lock()
	defer mp.mu.Unlock()

	return MemoryStats{
		TotalAllocated: mp.totalAlloc,
		TotalFreed:     mp.totalFreed,
		CurrentUsage:   mp.currentUsage,
		PeakUsage:      mp.peakUsage,
		AllocCount:     mp.allocCount,
		FreeCount:      mp.freeCount,
		LiveObjects:    mp.allocCount - mp.freeCount,
	}
}

func (mp *MemoryPool) IsAlive(id AllocID) bool {
	mp.mu.Lock()
	defer mp.mu.Unlock()
	_, exists := mp.allocations[id]
	return exists
}

func (mp *MemoryPool) GetAllocation(id AllocID) (*Allocation, bool) {
	mp.mu.Lock()
	defer mp.mu.Unlock()
	alloc, exists := mp.allocations[id]
	if !exists {
		return nil, false
	}
	cp := *alloc
	return &cp, true
}

func (mp *MemoryPool) LiveAllocations() []Allocation {
	mp.mu.Lock()
	defer mp.mu.Unlock()

	result := make([]Allocation, 0, len(mp.allocations))
	for _, alloc := range mp.allocations {
		result = append(result, *alloc)
	}
	return result
}

func (mp *MemoryPool) Reset() {
	mp.mu.Lock()
	defer mp.mu.Unlock()

	mp.allocations = make(map[AllocID]*Allocation)
	mp.totalAlloc = 0
	mp.totalFreed = 0
	mp.peakUsage = 0
	mp.currentUsage = 0
	mp.allocCount = 0
	mp.freeCount = 0
}

type MemoryStats struct {
	TotalAllocated int64
	TotalFreed     int64
	CurrentUsage   int64
	PeakUsage      int64
	AllocCount     int64
	FreeCount      int64
	LiveObjects    int64
}

func (s MemoryStats) String() string {
	return fmt.Sprintf(
		"Memory: alloc=%d freed=%d current=%d peak=%d objects=%d",
		s.TotalAllocated, s.TotalFreed, s.CurrentUsage, s.PeakUsage, s.LiveObjects,
	)
}