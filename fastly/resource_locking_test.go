package fastly

import (
	"runtime"
	"testing"
)

func TestResourceLockManager_GetSameKey(t *testing.T) {
	t.Parallel()

	rlm := NewResourceLockManager()
	a := rlm.Get("resource")
	b := rlm.Get("resource")
	if a != b {
		t.Fatal("Get returned different mutexes for the same key while the first was still in use")
	}
	runtime.KeepAlive(a)
}

func TestResourceLockManager_GetAfterCollection(t *testing.T) {
	t.Parallel()

	rlm := NewResourceLockManager()
	rlm.Get("resource")
	runtime.GC()
	runtime.GC()

	if rlm.Get("resource") == nil {
		t.Fatal("Get returned a nil mutex after the previous one was collected")
	}
}
