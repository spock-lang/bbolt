package freelist

import (
	"testing"

	"go.etcd.io/bbolt/internal/common"
)

func TestHashMapInitEmptyReindexesCache(t *testing.T) {
	f := NewHashMapFreelist()
	f.Init([]common.Pgid{3, 4, 5})
	if !f.Freed(3) {
		t.Fatal("expected pgid 3 to be in free cache after Init([3,4,5])")
	}

	// Reload / Init with an empty free-page set (e.g. empty on-disk freelist page
	// or all free pages pending). HashMap must reindex f.cache just like Array does.
	f.Init([]common.Pgid{})

	if f.Freed(3) {
		t.Fatal("stale cache entry: Freed(3) is still true after HashMap.Init(empty)")
	}

	// Freeing page 3 now must succeed rather than panicking with "page 3 already freed".
	var p common.Page
	p.SetId(3)
	f.Free(1, &p)
	if !f.Freed(3) {
		t.Fatal("expected pgid 3 to be marked freed after Free")
	}
}
