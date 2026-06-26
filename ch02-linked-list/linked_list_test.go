package linkedlist

import (
	"slices"
	"testing"
)

func TestPushFront(t *testing.T) {
	l := New()
	l.PushFront(1)
	l.PushFront(2)
	l.PushFront(3)
	got := l.ToSlice()
	want := []int{3, 2, 1}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if l.Len() != 3 {
		t.Errorf("Len = %d, want 3", l.Len())
	}
}
func TestPushBack(t *testing.T) {
	l := New()
	l.PushBack(1)
	l.PushBack(2)
	l.PushBack(3)
	got := l.ToSlice()
	want := []int{1, 2, 3}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if l.Len() != 3 {
		t.Errorf("Len = %d, want 3", l.Len())
	}
}

func TestEmpty(t *testing.T) {
	l := New()
	got := l.ToSlice()
	want := []int{}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if l.Len() != 0 {
		t.Errorf("Len = %d, want 0", l.Len())
	}
}

func TestPushMixed(t *testing.T) {
	l := New()
	l.PushFront(1)
	l.PushBack(2)
	l.PushFront(3)
	got := l.ToSlice()
	want := []int{3, 1, 2}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if l.Len() != 3 {
		t.Errorf("Len = %d, want 3", l.Len())
	}
}
