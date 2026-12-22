package kv

import (
	"errors"
	"reflect"
	"testing"
	"github.com/Hussein-miracle/redis-clone-go/store"
)


func TestKeys_ReturnsAllKeysSorted(t *testing.T)  {
	store := NewStore(3)
	store.Set("charlie","3")
	store.Set("alpha","1")
	store.Set("bravo","2")

	ks := store.Keys()

	expected := []string{"alpha","bravo","charlie"}

	if !reflect.DeepEqual(ks,expected) {
		t.Error("The keys are not as expected.")
		t.Errorf("Keys() = %v, expected %v",ks,expected)
	}
}



func TestKeys_EmptyStore(t *testing.T)  {
	s := NewStore(3)
	keys := s.Keys()


	if len(keys) != 0 {
		t.Errorf("Keys() on empty store = %v, expected empty slice",keys)
	}

}

func TestSetGet_EmptyKeys(t *testing.T)  {
	s := NewStore(3)

	if _,err := s.Get(""); err == nil || !errors.Is(err,store.ErrorEmptyKey) {
		t.Error("Get() failed")
	}
}


func TestSetGet_RoundTrip(t *testing.T)  {
	newStore := NewStore(3)

	newStore.Set("foo","bar")

	v,err := newStore.Get("foo")

	if err != nil || v != "bar" {
		t.Errorf("Get() on store failed")
	}


	if v, err := newStore.Get("bar"); err == nil || v != "" {
		t.Errorf("Get() on store failed")
	}
}


// Table driven test
func TestDelete(t *testing.T) {
	tests := []struct {
		name      string
		setup     map[string]string
		deleteKey string
		wantLen   int
	}{
		{"deletes existing key", map[string]string{"a": "1", "b": "2"}, "a", 1},
		{"no-op on missing key", map[string]string{"a": "1"}, "x", 1},
		{"no-op on empty store", map[string]string{}, "x", 0},
		{"deletes last remaining key", map[string]string{"only": "value"}, "only", 0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			store := NewStore(3)
			for k, v := range tc.setup {
				store.Set(k, v)
			}

			store.Delete(tc.deleteKey)

			if got := store.Len(); got != tc.wantLen {
				t.Errorf("after Delete(%q): Len() = %d, want %d", tc.deleteKey, got, tc.wantLen)
			}

			if _, err := store.Get(tc.deleteKey); err == nil {
				t.Errorf("after Delete(%q): key still present", tc.deleteKey)
			}
		})
	}
}
