package benchreport

import (
	"fmt"
	"go/types"
	"strings"
	"testing"
)

func TestEnvironmentAndScenarioSeparation(t *testing.T) {
	for count := 1; count <= 12; count++ {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			var samples []Sample
			for _, env := range []Environment{{"linux", "amd64", "example/benchmark", "CPU A"}, {"darwin", "arm64", "example/benchmark", "CPU B"}} {
				for _, impl := range []string{"heapify", "push"} {
					for i := 0; i < count; i++ {
						n, _ := ParseName("BenchmarkHeap/build/" + impl + "/n=128")
						samples = append(samples, Sample{Environment: env, Name: n, Iterations: 10, NS: float64(i + 1), Bytes: 8, Allocs: 1})
					}
				}
			}
			rows, err := Aggregate(samples, count)
			if err != nil || len(rows) != 4 {
				t.Fatal(rows, err)
			}
			text, err := Render(rows, "full")
			if err != nil || strings.Count(text, "## BenchmarkHeap/build") != 2 || !strings.Contains(text, "CPU A") || !strings.Contains(text, "CPU B") {
				t.Fatal(text, err)
			}
			for _, row := range rows {
				if row.Repeats != count {
					t.Fatal("mixed repeats")
				}
			}
		})
	}
}
func TestFormatMetricBoundaries(t *testing.T) {
	for _, tc := range []struct {
		n           float64
		time, bytes string
	}{
		{0, "0 ns", "0 B"}, {1, "1 ns", "1 B"}, {999, "999 ns", "999 B"}, {1000, "1 µs", "1000 B"}, {1024, "1.024 µs", "1 KiB"}, {1000000, "1 ms", "976.6 KiB"}, {1048576, "1.049 ms", "1 MiB"}, {1000000000, "1 s", "953.7 MiB"}, {1073741824, "1.074 s", "1 GiB"}, {0.5, "0.5 ns", "0.5 B"},
	} {
		t.Run(fmt.Sprint(tc.n), func(t *testing.T) {
			if got := FormatTime(tc.n); got != tc.time {
				t.Fatal(got, tc.time)
			}
			if got := FormatBytes(tc.n); got != tc.bytes {
				t.Fatal(got, tc.bytes)
			}
		})
	}
}
func TestArchitectureSizes(t *testing.T) {
	for _, arch := range []string{"386", "amd64", "arm", "arm64", "mips", "mipsle", "mips64", "mips64le", "ppc64", "ppc64le", "riscv64", "s390x", "wasm", "unknown"} {
		t.Run(arch, func(t *testing.T) {
			sizes := types.SizesFor("gc", arch)
			want := 0
			if sizes != nil {
				want = int(sizes.Sizeof(types.Typ[types.Int]))
			}
			if got := IntBytes(arch); got != want {
				t.Fatalf("%s got %d want %d", arch, got, want)
			}
		})
	}
}
