// Package integration проверяет поведение настоящих исполняемых примеров.
package integration

import (
	"context"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestCommands(t *testing.T) {
	cases := []struct {
		name     string
		args     []string
		contains string
	}{
		{"heap-input", []string{"01_heap"}, "input=[1 3 4 9 7]"},
		{"heap-pop", []string{"01_heap"}, "pop-order=[0 1 3 4 7 9]"},
		{"priority-stable", []string{"02_priorityqueue"}, "alert-A priority=1\nalert-B priority=1\nreport priority=3"},
		{"sort", []string{"03_heapsort"}, "after=[1 2 3 4]"},
		{"bst-inorder", []string{"04_bst"}, "inorder=[1 3 6 8 9 10 14]"},
		{"bst-degradation", []string{"04_bst"}, "sorted-input-height=4"},
		{"graph-bfs", []string{"05_graph"}, "BFS=[0 1 2 3 4]"},
		{"graph-dfs", []string{"05_graph"}, "DFS=[0 1 3 2 4]"},
		{"graph-path", []string{"05_graph"}, "path-0-4=[0 1 3 4] found=true"},
		{"graph-unreachable", []string{"05_graph"}, "path-0-5 found=false"},
		{"trace-json", []string{"06_visualizations"}, `"ID": "push"`},
		{"trace-html", []string{"06_visualizations", "-html"}, "<html lang=\"ru\">"},
		{"trace-list", []string{"06_visualizations", "-list"}, "push: Heap Push(0): один уровень за шаг (4 кадров)"},
		{"top-k-values", []string{"07_heap_topk"}, "top-3=[9 5 5] ok=true input=[3 1 5 5 2 9]"},
		{"top-k-invalid", []string{"07_heap_topk"}, "invalid-k ok=false result-is-nil=true"},
		{"delete-three-cases", []string{"08_bst_delete"}, "delete-8=true inorder=[6 9 10 14] len=4"},
		{"delete-missing", []string{"08_bst_delete"}, "delete-999=false inorder=[6 9 10 14] len=4"},
		{"postorder", []string{"09_postorder"}, "postorder=[1 6 3 9 14 10 8]"},
		{"components", []string{"10_components"}, "components=[[0 1 2] [3 4] [5] [6]] count=4"},
		{"components-directed", []string{"10_components"}, "directed-rejected=true"},
		{"dfs-stack", []string{"11_dfs_stack"}, "iterative=[0 1 3 2 4]"},
		{"dfs-matches-recursion", []string{"11_dfs_stack"}, "same-order=true"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
			defer cancel()
			args := append([]string{"run", "./cmd/" + tc.args[0]}, tc.args[1:]...)
			cmd := exec.CommandContext(ctx, "go", args...)
			cmd.Dir = "../.."
			out, err := cmd.CombinedOutput()
			if err != nil || !strings.Contains(string(out), tc.contains) {
				t.Fatalf("%v\n%s\nwant %q", err, out, tc.contains)
			}
		})
	}
}

func TestVisualizationModesAreExclusive(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", "run", "./cmd/06_visualizations", "-html", "-list")
	cmd.Dir = "../.."
	out, err := cmd.CombinedOutput()
	if err == nil || !strings.Contains(string(out), "выберите один режим") {
		t.Fatalf("err=%v output=%s", err, out)
	}
}
