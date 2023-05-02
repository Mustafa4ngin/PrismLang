package runtime

import (
	"fmt"
	"sync"
)

type GCPhase int

const (
	GCIdle GCPhase = iota
	GCMarking
	GCSweeping
)

func (p GCPhase) String() string {
	switch p {
	case GCIdle:
		return "idle"
	case GCMarking:
		return "marking"
	case GCSweeping:
		return "sweeping"
	default:
		return fmt.Sprintf("phase(%d)", int(p))
	}
}

type GCObject struct {
	ID       AllocID
	Size     int64
	TypeName string
	Marked   bool
	Refs     []AllocID
}

type GarbageCollector struct {
	mu        sync.Mutex
	objects   map[AllocID]*GCObject
	roots     map[AllocID]bool
	phase     GCPhase
	pool      *MemoryPool
	threshold int64
	stats     GCStats
}

type GCStats struct {
	CollectionCount int
	ObjectsMarked   int
	ObjectsSwept    int
	BytesFreed      int64
}

func NewGC(pool *MemoryPool) *GarbageCollector {
	return &GarbageCollector{
		objects:   make(map[AllocID]*GCObject),
		roots:     make(map[AllocID]bool),
		phase:     GCIdle,
		pool:      pool,
		threshold: 1024 * 1024,
	}
}

func (gc *GarbageCollector) SetThreshold(bytes int64) {
	gc.mu.Lock()
	defer gc.mu.Unlock()
	gc.threshold = bytes
}

func (gc *GarbageCollector) AllocObject(size int64, typeName string) AllocID {
	gc.mu.Lock()
	defer gc.mu.Unlock()

	id := gc.pool.Alloc(size, typeName)
	gc.objects[id] = &GCObject{
		ID:       id,
		Size:     size,
		TypeName: typeName,
		Refs:     make([]AllocID, 0),
	}

	if gc.pool.Stats().CurrentUsage > gc.threshold {
		gc.collectLocked()
	}

	return id
}

func (gc *GarbageCollector) AddRef(from, to AllocID) {
	gc.mu.Lock()
	defer gc.mu.Unlock()

	if obj, exists := gc.objects[from]; exists {
		for _, ref := range obj.Refs {
			if ref == to {
				return
			}
		}
		obj.Refs = append(obj.Refs, to)
	}
}

func (gc *GarbageCollector) RemoveRef(from, to AllocID) {
	gc.mu.Lock()
	defer gc.mu.Unlock()

	if obj, exists := gc.objects[from]; exists {
		for i, ref := range obj.Refs {
			if ref == to {
				obj.Refs = append(obj.Refs[:i], obj.Refs[i+1:]...)
				return
			}
		}
	}
}

func (gc *GarbageCollector) AddRoot(id AllocID) {
	gc.mu.Lock()
	defer gc.mu.Unlock()
	gc.roots[id] = true
}

func (gc *GarbageCollector) RemoveRoot(id AllocID) {
	gc.mu.Lock()
	defer gc.mu.Unlock()
	delete(gc.roots, id)
}

func (gc *GarbageCollector) Collect() GCStats {
	gc.mu.Lock()
	defer gc.mu.Unlock()
	return gc.collectLocked()
}

func (gc *GarbageCollector) collectLocked() GCStats {
	var stats GCStats

	gc.phase = GCMarking
	for _, obj := range gc.objects {
		obj.Marked = false
	}
	for rootID := range gc.roots {
		gc.markObject(rootID, &stats)
	}

	gc.phase = GCSweeping
	toRemove := make([]AllocID, 0)
	for id, obj := range gc.objects {
		if !obj.Marked {
			toRemove = append(toRemove, id)
			stats.ObjectsSwept++
			stats.BytesFreed += obj.Size
		}
	}
	for _, id := range toRemove {
		gc.pool.Free(id)
		delete(gc.objects, id)
	}

	gc.phase = GCIdle
	stats.CollectionCount = 1
	gc.stats.CollectionCount += stats.CollectionCount
	gc.stats.ObjectsMarked += stats.ObjectsMarked
	gc.stats.ObjectsSwept += stats.ObjectsSwept
	gc.stats.BytesFreed += stats.BytesFreed

	return stats
}

func (gc *GarbageCollector) markObject(id AllocID, stats *GCStats) {
	obj, exists := gc.objects[id]
	if !exists || obj.Marked {
		return
	}
	obj.Marked = true
	stats.ObjectsMarked++

	for _, refID := range obj.Refs {
		gc.markObject(refID, stats)
	}
}

func (gc *GarbageCollector) Phase() GCPhase {
	gc.mu.Lock()
	defer gc.mu.Unlock()
	return gc.phase
}

func (gc *GarbageCollector) ObjectCount() int {
	gc.mu.Lock()
	defer gc.mu.Unlock()
	return len(gc.objects)
}

func (gc *GarbageCollector) TotalStats() GCStats {
	gc.mu.Lock()
	defer gc.mu.Unlock()
	return gc.stats
}