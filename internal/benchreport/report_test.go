package benchreport

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"strings"
	"testing"
)

const header = "goos: linux\ngoarch: amd64\npkg: example/benchmark\ncpu: Test CPU\n"
const line = "BenchmarkHeap/build/heapify/n=128 100 12 ns/op 8 B/op 1 allocs/op"
const footer = "\nPASS\nok example/benchmark 0.1s\n"

func TestCatalogNames(t *testing.T) {
	for key, spec := range specs {
		for _, impl := range spec.Implementations {
			for _, n := range []int{128, 1024, 4096} {
				raw := fmt.Sprintf("%s/%s/n=%d-2", key, impl, n)
				t.Run(raw, func(t *testing.T) {
					v, err := ParseName(raw)
					if err != nil || v.Size != n || v.Procs != 2 || v.Implementation != impl {
						t.Fatal(v, err)
					}
				})
			}
		}
	}
}
func TestRejectNames(t *testing.T) {
	for _, name := range []string{"", "BenchmarkHeap", "BenchmarkHeap/build", "BenchmarkHeap/build/no/n=1", "BenchmarkNo/build/heap/n=1", "BenchmarkHeap/no/heapify/n=1", "BenchmarkHeap/build/heapify/n=0", "BenchmarkHeap/build/heapify/n=-1", "BenchmarkHeap/build/heapify/n=x", "BenchmarkHeap/build/heapify/cap=1", "BenchmarkHeap/build/heapify/n=1/extra", "BenchmarkHeap/build/heapify/n=1-0"} {
		t.Run(name, func(t *testing.T) {
			if _, err := ParseName(name); err == nil {
				t.Fatal("accepted")
			}
		})
	}
}
func TestRejectIncompleteLogs(t *testing.T) {
	for name, raw := range map[string]string{
		"empty": "", "header": header, "no-data": header + "PASS\nok example/benchmark 0.1s\n", "no-pass": header + line + "\nok example/benchmark 0.1s\n", "no-ok": header + line + "\nPASS\n", "fail": header + line + "\nFAIL\n", "after-ok": header + line + footer + "FAIL\n", "wrong-pkg": header + line + "\nPASS\nok other 0.1s\n", "bad-metric": header + strings.Replace(line, "12 ns/op", "NaN ns/op", 1) + footer, "missing-benchmem": header + strings.Replace(line, " 8 B/op 1 allocs/op", "", 1) + footer, "zero-iterations": header + strings.Replace(line, " 100 ", " 0 ", 1) + footer, "duplicate-unit": header + strings.Replace(line, "B/op", "ns/op", 1) + footer,
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := Parse(strings.NewReader(raw)); err == nil {
				t.Fatal("partial accepted")
			}
		})
	}
}
func TestStatsRenderCSV(t *testing.T) {
	for count := 1; count <= 12; count++ {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			raw := header
			for i := 0; i < count; i++ {
				raw += strings.Replace(line, "12 ns/op", fmt.Sprintf("%d ns/op", i+1), 1) + "\n"
			}
			raw += strings.TrimPrefix(footer, "\n")
			samples, err := Parse(strings.NewReader(raw))
			if err != nil {
				t.Fatal(err)
			}
			rows, err := Aggregate(samples, count)
			if err != nil || len(rows) != 1 {
				t.Fatal(rows, err)
			}
			want := float64(count+1) / 2
			if rows[0].MedianNS != want || rows[0].MeanNS != want {
				t.Fatal("stats", rows)
			}
			if _, err := Aggregate(samples, count+1); err == nil {
				t.Fatal("missing repeat accepted")
			}
			report, err := Render(rows, "full")
			if err != nil || !strings.Contains(report, "heapify") {
				t.Fatal(report, err)
			}
			var out bytes.Buffer
			if err := WriteCSV(&out, rows); err != nil {
				t.Fatal(err)
			}
			records, err := csv.NewReader(&out).ReadAll()
			if err != nil || len(records) != 2 {
				t.Fatal("CSV")
			}
		})
	}
}
func TestPatternAndSize(t *testing.T) {
	for name := range roots {
		for _, n := range []int{0, 1, 128, 1024} {
			t.Run(fmt.Sprintf("%s-%d", name, n), func(t *testing.T) {
				if _, err := Pattern(name, n, ""); err != nil {
					t.Fatal(err)
				}
				if _, err := Pattern(name, n, "wrong"); err == nil {
					t.Fatal("unknown")
				}
				if n == 0 && SizeFilter(n) != "" {
					t.Fatal("all")
				}
			})
		}
	}
}
