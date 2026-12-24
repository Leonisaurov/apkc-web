package nativearm64

import "sort"

// freeHeap is address-ordered and coalesced. A released tail is moved back
// into the arena's unallocated frontier (backing memory stays committed).
// There are two disjoint arenas; neither can absorb the gap between them.
func (r *Guest) insertFreeHeap(b heapBlock) {
	i := sort.Search(len(r.freeHeap), func(i int) bool { return r.freeHeap[i].base >= b.base })
	if i > 0 && r.freeHeap[i-1].base+r.freeHeap[i-1].size == b.base {
		i--
		b.base = r.freeHeap[i].base
		b.size += r.freeHeap[i].size
		r.freeHeap = append(r.freeHeap[:i], r.freeHeap[i+1:]...)
	}
	if i < len(r.freeHeap) && b.base+b.size == r.freeHeap[i].base {
		b.size += r.freeHeap[i].size
		r.freeHeap = append(r.freeHeap[:i], r.freeHeap[i+1:]...)
	}
	if b.base < guestExtraHeapBase && b.base+b.size == r.heapNext {
		r.heapNext = b.base
		return
	}
	if b.base >= guestExtraHeapBase && b.base+b.size == r.heapExtraNext {
		r.heapExtraNext = b.base
		return
	}
	r.freeHeap = append(r.freeHeap, heapBlock{})
	copy(r.freeHeap[i+1:], r.freeHeap[i:])
	r.freeHeap[i] = b
}

// The caller already validated ownership and rounded the new size. No
// architectural pointer changes when shrinking or extending an adjacent block.
// An unsuccessful attempt must not consume free blocks or change the frontier.
func (r *Guest) resizeHeapInPlace(ptr, oldSize, size uint64) bool {
	if size == oldSize {
		return true
	}
	if size < oldSize {
		r.heapAllocs[ptr] = size
		r.insertFreeHeap(heapBlock{ptr + size, oldSize - size})
		return true
	}
	if size > r.heapBudget {
		return false
	}
	end, delta := ptr+oldSize, size-oldSize
	i := sort.Search(len(r.freeHeap), func(i int) bool { return r.freeHeap[i].base >= end })
	if i < len(r.freeHeap) && r.freeHeap[i].base == end && r.freeHeap[i].size >= delta {
		if r.freeHeap[i].size == delta {
			r.freeHeap = append(r.freeHeap[:i], r.freeHeap[i+1:]...)
		} else {
			r.freeHeap[i].base += delta
			r.freeHeap[i].size -= delta
		}
		r.heapAllocs[ptr] = size
		return true
	}
	if ptr < guestExtraHeapBase {
		if end != r.heapNext || size > probeHeap+maxGuestHeapSize-ptr {
			return false
		}
		if e := r.growHeap(ptr + size); e != nil {
			return false
		}
		r.heapNext = ptr + size
	} else {
		if end != r.heapExtraNext || size > guestExtraHeapBase+(r.heapBudget-maxGuestHeapSize)-ptr {
			return false
		}
		if e := r.growExtraHeap(ptr + size); e != nil {
			return false
		}
		r.heapExtraNext = ptr + size
	}
	r.heapAllocs[ptr] = size
	return true
}
