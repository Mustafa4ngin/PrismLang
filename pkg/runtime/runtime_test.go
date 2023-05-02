package runtime

import "testing"

// --- MemoryPool tests ---

func TestPoolAlloc(t *testing.T) {
	pool := NewMemoryPool()
	id := pool.Alloc(100, "array")
	if id == 0 { t.Error("expected non-zero ID") }
	if !pool.IsAlive(id) { t.Error("should be alive") }
}

func TestPoolFree(t *testing.T) {
	pool := NewMemoryPool()
	id := pool.Alloc(100, "string")
	if !pool.Free(id) { t.Error("free should succeed") }
	if pool.IsAlive(id) { t.Error("should be freed") }
}

func TestPoolDoubleFree(t *testing.T) {
	pool := NewMemoryPool()
	id := pool.Alloc(50, "int")
	pool.Free(id)
	if pool.Free(id) { t.Error("double free should fail") }
}

func TestPoolStats(t *testing.T) {
	pool := NewMemoryPool()
	pool.Alloc(100, "a")
	pool.Alloc(200, "b")
	id := pool.Alloc(50, "c")
	pool.Free(id)

	stats := pool.Stats()
	if stats.TotalAllocated != 350 { t.Errorf("total alloc: %d", stats.TotalAllocated) }
	if stats.TotalFreed != 50 { t.Errorf("total freed: %d", stats.TotalFreed) }
	if stats.CurrentUsage != 300 { t.Errorf("current: %d", stats.CurrentUsage) }
	if stats.PeakUsage != 350 { t.Errorf("peak: %d", stats.PeakUsage) }
	if stats.AllocCount != 3 { t.Errorf("alloc count: %d", stats.AllocCount) }
	if stats.FreeCount != 1 { t.Errorf("free count: %d", stats.FreeCount) }
	if stats.LiveObjects != 2 { t.Errorf("live: %d", stats.LiveObjects) }
}

func TestPoolGetAllocation(t *testing.T) {
	pool := NewMemoryPool()
	id := pool.Alloc(64, "map")
	alloc, ok := pool.GetAllocation(id)
	if !ok { t.Fatal("should exist") }
	if alloc.Size != 64 { t.Error("size") }
	if alloc.TypeName != "map" { t.Error("type") }
}

func TestPoolLiveAllocations(t *testing.T) {
	pool := NewMemoryPool()
	pool.Alloc(10, "a")
	id := pool.Alloc(20, "b")
	pool.Alloc(30, "c")
	pool.Free(id)

	live := pool.LiveAllocations()
	if len(live) != 2 { t.Errorf("expected 2 live, got %d", len(live)) }
}

func TestPoolReset(t *testing.T) {
	pool := NewMemoryPool()
	pool.Alloc(100, "x")
	pool.Reset()
	stats := pool.Stats()
	if stats.CurrentUsage != 0 { t.Error("should be 0 after reset") }
	if stats.AllocCount != 0 { t.Error("should be 0 allocs after reset") }
}

func TestPoolPeakTracking(t *testing.T) {
	pool := NewMemoryPool()
	a := pool.Alloc(100, "a")
	pool.Alloc(200, "b")
	pool.Free(a)
	pool.Alloc(50, "c")
	stats := pool.Stats()
	if stats.PeakUsage != 300 { t.Errorf("peak should be 300, got %d", stats.PeakUsage) }
}

func TestMemoryStatsString(t *testing.T) {
	s := MemoryStats{TotalAllocated: 100, CurrentUsage: 50}
	str := s.String()
	if len(str) == 0 { t.Error("empty stats string") }
}

// --- GC tests ---

func TestGCAllocObject(t *testing.T) {
	pool := NewMemoryPool()
	gc := NewGC(pool)
	id := gc.AllocObject(100, "array")
	if id == 0 { t.Error("expected non-zero ID") }
	if gc.ObjectCount() != 1 { t.Error("expected 1 object") }
}

func TestGCCollectNoRoots(t *testing.T) {
	pool := NewMemoryPool()
	gc := NewGC(pool)
	gc.SetThreshold(1000000)
	gc.AllocObject(100, "a")
	gc.AllocObject(200, "b")
	stats := gc.Collect()
	if stats.ObjectsSwept != 2 { t.Errorf("expected 2 swept, got %d", stats.ObjectsSwept) }
	if gc.ObjectCount() != 0 { t.Error("all should be collected") }
}

func TestGCCollectWithRoots(t *testing.T) {
	pool := NewMemoryPool()
	gc := NewGC(pool)
	gc.SetThreshold(1000000)
	id1 := gc.AllocObject(100, "root")
	gc.AllocObject(200, "garbage")
	gc.AddRoot(id1)
	stats := gc.Collect()
	if stats.ObjectsMarked != 1 { t.Errorf("marked: %d", stats.ObjectsMarked) }
	if stats.ObjectsSwept != 1 { t.Errorf("swept: %d", stats.ObjectsSwept) }
	if gc.ObjectCount() != 1 { t.Error("root should survive") }
}

func TestGCRefChain(t *testing.T) {
	pool := NewMemoryPool()
	gc := NewGC(pool)
	gc.SetThreshold(1000000)
	root := gc.AllocObject(10, "root")
	child := gc.AllocObject(20, "child")
	grandchild := gc.AllocObject(30, "grandchild")
	garbage := gc.AllocObject(40, "garbage")
	_ = garbage

	gc.AddRoot(root)
	gc.AddRef(root, child)
	gc.AddRef(child, grandchild)

	stats := gc.Collect()
	if stats.ObjectsMarked != 3 { t.Errorf("marked: %d", stats.ObjectsMarked) }
	if stats.ObjectsSwept != 1 { t.Errorf("swept: %d", stats.ObjectsSwept) }
}

func TestGCCyclicRefs(t *testing.T) {
	pool := NewMemoryPool()
	gc := NewGC(pool)
	gc.SetThreshold(1000000)
	a := gc.AllocObject(10, "a")
	b := gc.AllocObject(10, "b")
	gc.AddRef(a, b)
	gc.AddRef(b, a)
	gc.AddRoot(a)

	stats := gc.Collect()
	if stats.ObjectsMarked != 2 { t.Errorf("cyclic marked: %d", stats.ObjectsMarked) }
	if stats.ObjectsSwept != 0 { t.Error("cyclic objects should survive") }
}

func TestGCCyclicNoRoot(t *testing.T) {
	pool := NewMemoryPool()
	gc := NewGC(pool)
	gc.SetThreshold(1000000)
	a := gc.AllocObject(10, "a")
	b := gc.AllocObject(10, "b")
	gc.AddRef(a, b)
	gc.AddRef(b, a)

	stats := gc.Collect()
	if stats.ObjectsSwept != 2 { t.Error("unreachable cycle should be collected") }
}

func TestGCRemoveRoot(t *testing.T) {
	pool := NewMemoryPool()
	gc := NewGC(pool)
	gc.SetThreshold(1000000)
	id := gc.AllocObject(100, "temp")
	gc.AddRoot(id)
	gc.RemoveRoot(id)
	stats := gc.Collect()
	if stats.ObjectsSwept != 1 { t.Error("should be collected after root removal") }
}

func TestGCRemoveRef(t *testing.T) {
	pool := NewMemoryPool()
	gc := NewGC(pool)
	gc.SetThreshold(1000000)
	root := gc.AllocObject(10, "root")
	child := gc.AllocObject(10, "child")
	gc.AddRoot(root)
	gc.AddRef(root, child)
	gc.RemoveRef(root, child)
	stats := gc.Collect()
	if stats.ObjectsSwept != 1 { t.Error("child should be collected after ref removal") }
}

func TestGCPhase(t *testing.T) {
	pool := NewMemoryPool()
	gc := NewGC(pool)
	if gc.Phase() != GCIdle { t.Error("should start idle") }
}

func TestGCTotalStats(t *testing.T) {
	pool := NewMemoryPool()
	gc := NewGC(pool)
	gc.SetThreshold(1000000)
	gc.AllocObject(100, "a")
	gc.Collect()
	gc.AllocObject(200, "b")
	gc.Collect()
	total := gc.TotalStats()
	if total.CollectionCount != 2 { t.Errorf("collections: %d", total.CollectionCount) }
}

func TestGCPhaseString(t *testing.T) {
	if GCIdle.String() != "idle" { t.Error("idle") }
	if GCMarking.String() != "marking" { t.Error("marking") }
	if GCSweeping.String() != "sweeping" { t.Error("sweeping") }
}

func TestGCBytesFreed(t *testing.T) {
	pool := NewMemoryPool()
	gc := NewGC(pool)
	gc.SetThreshold(1000000)
	gc.AllocObject(100, "a")
	gc.AllocObject(200, "b")
	stats := gc.Collect()
	if stats.BytesFreed != 300 { t.Errorf("bytes freed: %d", stats.BytesFreed) }
}

func TestGCAutoCollect(t *testing.T) {
	pool := NewMemoryPool()
	gc := NewGC(pool)
	gc.SetThreshold(50)
	gc.AllocObject(60, "trigger")
	if gc.TotalStats().CollectionCount != 1 { t.Error("should auto-collect") }
}