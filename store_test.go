package main

import (
	"reflect"
	"testing"
)


func TestKeys(t *testing.T)  {
	store := NewStore()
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