package demo

import (
	"bytes"
	"encoding/json"
	"github.com/rinatkh/classroom9/internal/bst"
	"github.com/rinatkh/classroom9/internal/graph"
	"github.com/rinatkh/classroom9/internal/heap"
	"github.com/rinatkh/classroom9/internal/heapsort"
	"slices"
	"strings"
	"testing"
)

func TestSceneFinals(t *testing.T) {
	scenes := Scenes()
	if len(scenes) != 6 {
		t.Fatal("count")
	}
	for _, s := range scenes {
		t.Run(s.ID, func(t *testing.T) {
			last := s.Frames[len(s.Frames)-1]
			switch s.ID {
			case "push":
				h := heap.New(s.Frames[0].Values)
				h.Push(0)
				if !slices.Equal(h.Values(), last.Values) {
					t.Fatal("push frames drift")
				}
			case "pop":
				h := heap.New(s.Frames[0].Values)
				v, ok := h.Pop()
				if !ok || v != 0 || !slices.Equal(h.Values(), last.Values) {
					t.Fatal("pop frames drift")
				}
			case "sort":
				a := []int{4, 1, 3, 2}
				heapsort.Sort(a)
				if !slices.Equal(a, last.Values) {
					t.Fatal("sort frames")
				}
			case "bst":
				var tr bst.Tree
				for _, v := range last.Values {
					tr.Insert(v)
				}
				if !tr.Contains(6) {
					t.Fatal("lookup")
				}
			case "bfs", "dfs":
				g, _ := graph.New(6, false)
				for _, edge := range s.Edges {
					if err := g.AddEdge(edge[0], edge[1]); err != nil {
						t.Fatal(err)
					}
				}
				var order []int
				var err error
				if s.ID == "bfs" {
					order, err = g.BFS(0)
				} else {
					order, err = g.DFS(0)
				}
				if err != nil || !slices.Equal(order, last.Order) {
					t.Fatalf("order %v != %v", order, last.Order)
				}
			}
		})
	}
}
func TestFramesAndHTML(t *testing.T) {
	total := 0
	for _, s := range Scenes() {
		for _, f := range s.Frames {
			total++
			t.Run(s.ID+f.Title, func(t *testing.T) {
				if f.Title == "" || f.Note == "" {
					t.Fatal("explanation missing")
				}
				for _, i := range f.Active {
					if i < 0 || i >= len(f.Values) {
						t.Fatal("active index")
					}
				}
				for _, e := range s.Edges {
					if e[0] >= len(f.Values) || e[1] >= len(f.Values) {
						t.Fatal("edge")
					}
				}
			})
		}
	}
	if total < 20 {
		t.Fatal("insufficient steps")
	}
	html, err := HTML()
	if err != nil || bytes.Contains(html, []byte("{{TRACE_DATA}}")) {
		t.Fatal("template")
	}
	text := string(html)
	marker := `<script type="application/json" id="trace-data">`
	_, data, ok := strings.Cut(text, marker)
	if !ok {
		t.Fatal("JSON marker")
	}
	data, _, _ = strings.Cut(data, "</script>")
	var scenes []Scene
	if err := json.Unmarshal([]byte(data), &scenes); err != nil || len(scenes) != 6 {
		t.Fatal("JSON")
	}
}
