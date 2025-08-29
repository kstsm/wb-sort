package sorter

import (
    "reflect"
    "testing"
)

func TestSort_Numeric(t *testing.T) {
    lines := []string{"10", "2", "-3", "7"}
    got := Sort(append([]string{}, lines...), Config{Numeric: true})
    want := []string{"-3", "2", "7", "10"}
    if !reflect.DeepEqual(got, want) {
        t.Fatalf("numeric sort: got %v, want %v", got, want)
    }
}

func TestSort_Human(t *testing.T) {
    lines := []string{"1K", "900", "2k", "1M", "512"}
    got := Sort(append([]string{}, lines...), Config{Human: true})
    want := []string{"512", "900", "1K", "2k", "1M"}
    if !reflect.DeepEqual(got, want) {
        t.Fatalf("human sort: got %v, want %v", got, want)
    }
}

func TestSort_Months(t *testing.T) {
    lines := []string{"Mar", "Jan", "Dec", "aug", "February"}
    got := Sort(append([]string{}, lines...), Config{Month: true})
    want := []string{"Jan", "February", "Mar", "aug", "Dec"}
    if !reflect.DeepEqual(got, want) {
        t.Fatalf("month sort: got %v, want %v", got, want)
    }
}

func TestSort_ByColumn_WithTabs(t *testing.T) {
    lines := []string{
        "a\t3",
        "b\t1",
        "c\t2",
    }
    got := Sort(append([]string{}, lines...), Config{Column: 2, Numeric: true})
    want := []string{"b\t1", "c\t2", "a\t3"}
    if !reflect.DeepEqual(got, want) {
        t.Fatalf("column sort: got %v, want %v", got, want)
    }
}

func TestSort_UniqueAdjacent(t *testing.T) {
    lines := []string{"a", "a", "b", "b", "b", "c"}
    got := Sort(append([]string{}, lines...), Config{Unique: true})
    want := []string{"a", "b", "c"}
    if !reflect.DeepEqual(got, want) {
        t.Fatalf("unique: got %v, want %v", got, want)
    }
}

func TestSort_Reverse(t *testing.T) {
    lines := []string{"a", "c", "b"}
    got := Sort(append([]string{}, lines...), Config{Reverse: true})
    want := []string{"c", "b", "a"}
    if !reflect.DeepEqual(got, want) {
        t.Fatalf("reverse: got %v, want %v", got, want)
    }
}

func TestIsSorted(t *testing.T) {
    if !IsSorted([]string{"1", "2", "3"}, Config{Numeric: true}) {
        t.Fatal("expected sorted numeric slice")
    }
    if IsSorted([]string{"2", "1"}, Config{Numeric: true}) {
        t.Fatal("expected unsorted numeric slice")
    }
}


