package main

import (
	"reflect"
	"testing"
)

func TestTasks(t *testing.T) {
	if _, b := sum(32767, 1); !b {
		t.Fatal("overflow")
	}
	if s, b := sum(300, 100); b || s.Int64() != 400 {
		t.Fatal("sum")
	}
	if v, e := kg(2, 1000); e != nil || v != 1 {
		t.Fatal(v, e)
	}
	if _, e := kg(9, 1); e == nil {
		t.Fatal("unit")
	}
	a, _ := removeMax([]int{1, 9, 9, 2})
	if !reflect.DeepEqual(a, []int{1, 9, 2}) {
		t.Fatal(a)
	}
	a, _ = insertAt(a, []int{4}, 2)
	if !reflect.DeepEqual(parity(a), []int{4, 2, 1, 9}) {
		t.Fatal(a)
	}
	if !reflect.DeepEqual(findKey([]int{2, 4, 2}, 2), []int{1, 3}) {
		t.Fatal("search")
	}
	r, e := negativeMultiples([][]int{{-3, 6}, {-2, 3}})
	if e != nil || !reflect.DeepEqual(r, map[int]int{1: 1}) {
		t.Fatal(r, e)
	}
	if !reflect.DeepEqual(sortByLength("абетка я дім"), []string{"я", "дім", "абетка"}) {
		t.Fatal("sort")
	}
	if len(senior([]Employee{{"A", 16000, 11}, {"B", 15000, 15}})) != 1 {
		t.Fatal("filter")
	}
	if !reflect.DeepEqual(removeLongest([]string{"а", "аб", "в"}), []string{"а", "в"}) {
		t.Fatal("longest")
	}
}
func TestTable(t *testing.T) {
	a, n := table()
	if n != 21 || len(a) != 48 || a[0] < 0 || a[10] >= 0 || a[47] <= 0 {
		t.Fatal(a, n)
	}
}
