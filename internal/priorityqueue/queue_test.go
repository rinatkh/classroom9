package priorityqueue

import (
	"fmt"
	"github.com/rinatkh/classroom9/internal/testutil"
	"slices"
	"testing"
)

func TestQueue(t *testing.T) {
	for _, tc := range testutil.Cases() {
		t.Run(tc.Name, func(t *testing.T) {
			var q Queue
			want := []Job{}
			for i, p := range tc.Values {
				j := Job{Name: fmt.Sprintf("job-%d", i), Priority: p}
				q.Enqueue(j)
				want = append(want, j)
				if q.Len() != i+1 {
					t.Fatal("Len after Enqueue")
				}
			}
			slices.SortStableFunc(want, func(a, b Job) int {
				if a.Priority < b.Priority {
					return -1
				}
				if a.Priority > b.Priority {
					return 1
				}
				return 0
			})
			for i, j := range want {
				v, ok := q.Peek()
				if !ok || v != j || q.Len() != len(want)-i {
					t.Fatal("Peek")
				}
				v, ok = q.Dequeue()
				if !ok || v != j {
					t.Fatalf("Dequeue %v want %v", v, j)
				}
			}
			if v, ok := q.Peek(); ok || v != (Job{}) {
				t.Fatal("empty Peek")
			}
			if v, ok := q.Dequeue(); ok || v != (Job{}) {
				t.Fatal("empty Dequeue")
			}
			q.Enqueue(Job{"after-drain", 2})
			if v, ok := q.Dequeue(); !ok || v.Name != "after-drain" {
				t.Fatal("reuse")
			}
			if len(q.values) > 0 {
				t.Fatal("retained length")
			}
		})
	}
}
func TestEqualPriorityDuringInterleave(t *testing.T) {
	for count := 1; count <= 12; count++ {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			var q Queue
			for i := 0; i < count; i++ {
				q.Enqueue(Job{fmt.Sprint(i), 7})
			}
			first, _ := q.Dequeue()
			if first.Name != "0" {
				t.Fatal("first")
			}
			q.Enqueue(Job{"new", 7})
			for i := 1; i < count; i++ {
				v, _ := q.Dequeue()
				if v.Name != fmt.Sprint(i) {
					t.Fatal("stable tie")
				}
			}
			last, _ := q.Dequeue()
			if last.Name != "new" {
				t.Fatal("new must follow older ties")
			}
			backing := q.values[:cap(q.values)]
			for _, e := range backing {
				if e != (entry{}) {
					t.Fatal("removed entry retains string")
				}
			}
		})
	}
}
