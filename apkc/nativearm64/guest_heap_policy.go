package nativearm64

import (
	"fmt"
	"io"
	"os"
	"strconv"
)

// The original 64 MiB arena ends exactly at the platform-global mapping.
// A separate 64-bit address range avoids moving existing ABI data. The host
// must explicitly request a larger budget; the default and JNI array cap are
// unchanged. This is committed dense guest memory, not unlimited overcommit.
const guestExtraHeapBase = uint64(0x1000000000)
const maxGuestConfiguredHeap = uint64(256 << 20)

func guestHeapBudgetFromEnvironment() (uint64, error) {
	s := os.Getenv("APKC_NATIVE_HEAP_MIB")
	if s == "" {
		return maxGuestHeapSize, nil
	}
	n, err := strconv.ParseUint(s, 10, 16)
	if err != nil || n < maxGuestHeapSize>>20 || n > maxGuestConfiguredHeap>>20 {
		return 0, fmt.Errorf("APKC_NATIVE_HEAP_MIB must be an integer between %d and %d", maxGuestHeapSize>>20, maxGuestConfiguredHeap>>20)
	}
	return n << 20, nil
}

func (r *Guest) allocateExtraHeap(size uint64) (uint64, error) {
	capacity := r.heapBudget - maxGuestHeapSize
	used := r.heapExtraNext - guestExtraHeapBase
	if size > capacity-used {
		return 0, fmt.Errorf("guest heap exhausted: requested %d bytes, extra arena %d/%d used", size, used, capacity)
	}
	ptr := r.heapExtraNext
	if err := r.growExtraHeap(ptr + size); err != nil {
		return 0, err
	}
	r.heapExtraNext += size
	r.heapAllocs[ptr] = size
	return ptr, nil
}

func (r *Guest) growExtraHeap(requiredEnd uint64) error {
	capacity := r.heapBudget - maxGuestHeapSize
	if requiredEnd < guestExtraHeapBase || requiredEnd-guestExtraHeapBase > capacity {
		return fmt.Errorf("extra heap exceeds configured capacity")
	}
	needed := requiredEnd - guestExtraHeapBase
	current := r.heapExtraLimit - guestExtraHeapBase
	if needed > current {
		grown := current
		if grown == 0 {
			grown = minU64(probeHeapSize, capacity)
		}
		for grown < needed {
			grown = minU64(grown*2, capacity)
		}
		var err error
		if current == 0 {
			// Check overlap before allocating backing memory.
			if err = r.memory.checkMapRange(guestExtraHeapBase, grown); err == nil {
				err = r.memory.Map(guestExtraHeapBase, make([]byte, int(grown)))
			}
		} else {
			err = r.memory.Grow(guestExtraHeapBase, int(grown))
		}
		if err != nil {
			return fmt.Errorf("grow extra guest heap: %w", err)
		}
		r.heapExtraLimit = guestExtraHeapBase + grown
	}
	return nil
}

func (r *Guest) writeHeapDiagnostics(w io.Writer) {
	var live, free, largest uint64
	for _, size := range r.heapAllocs {
		live += size
	}
	for _, b := range r.freeHeap {
		free += b.size
		largest = max(largest, b.size)
	}
	fmt.Fprintf(w, "JNI-HEAP budget=%d committed=%d live=%d blocks=%d free=%d largest_free=%d low_used=%d extra_used=%d failures=%d last=%q\n",
		r.heapBudget, (r.heapLimit-probeHeap)+(r.heapExtraLimit-guestExtraHeapBase), live, len(r.heapAllocs), free, largest,
		r.heapNext-probeHeap, r.heapExtraNext-guestExtraHeapBase, r.heapFailures, r.heapLastFailure)
}
