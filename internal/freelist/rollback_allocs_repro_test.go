package freelist

import (
	"testing"

	"go.etcd.io/bbolt/internal/common"
)

func TestRollbackClearsAllocsWithoutPendingPages(t *testing.T) {
	for _, tc := range []struct {
		name string
		newF func() Interface
	}{
		{"hashmap", NewHashMapFreelist},
		{"array", NewArrayFreelist},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := tc.newF()
			f.Init([]common.Pgid{10, 11, 12})

			// Tx 5 allocates page 10 without freeing any pages (so pending[5] == nil),
			// then rolls back (e.g. commit I/O error).
			pid := f.Allocate(5, 1)
			if pid == 0 {
				t.Fatal("expected non-zero pgid from Allocate")
			}
			f.Rollback(5)

			// Verify allocs no longer holds a stale entry for rolled-back tx 5.
			var allocs map[common.Pgid]common.Txid
			switch impl := f.(type) {
			case *hashMap:
				allocs = impl.allocs
			case *array:
				allocs = impl.allocs
			}
			if tid, exists := allocs[pid]; exists {
				t.Fatalf("Rollback(5) leaked allocs[%d] = %d when pending[5] was nil", pid, tid)
			}
		})
	}
}
