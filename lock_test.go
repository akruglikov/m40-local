package main

import (
	"errors"
	"testing"
)

func TestSingleProfileOwner(t *testing.T) {
	dir := t.TempDir()
	first, err := lockProfile(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	if second, err := lockProfile(dir); !errors.Is(err, errProfileBusy) {
		if second != nil {
			second.Close()
		}
		t.Fatalf("concurrent profile access: %v", err)
	}
	other, err := lockProfile(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	if err = first.Close(); err != nil {
		t.Fatal(err)
	}
	next, err := lockProfile(dir)
	if err != nil {
		t.Fatal(err)
	}
	next.Close()
}
