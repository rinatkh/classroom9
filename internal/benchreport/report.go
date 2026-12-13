package benchreport

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

func FormatTime(ns float64) string {
	units := []string{"ns", "µs", "ms", "s"}
	i := 0
	for ns >= 1000 && i < len(units)-1 {
		ns /= 1000
		i++
	}
	return number(ns) + " " + units[i]
}

// FormatBytes использует двоичные единицы. Это allocation на op, если значение
// взято из B/op; тот же formatter не превращает его в retained heap.
func FormatBytes(bytes float64) string {
	units := []string{"B", "KiB", "MiB", "GiB"}
	i := 0
	for bytes >= 1024 && i < len(units)-1 {
		bytes /= 1024
		i++
	}
	return number(bytes) + " " + units[i]
}

func number(value float64) string { return strconv.FormatFloat(value, 'g', 4, 64) }

// IntBytes выводится из архитектуры самого лога, а не машины, читающей файл.
// Неизвестная архитектура не получает выдуманной оценки размера данных.
func IntBytes(arch string) int {
	switch arch {
	case "386", "arm", "mips", "mipsle", "amd64p32":
		return 4
	case "amd64", "arm64", "ppc64", "ppc64le", "mips64", "mips64le", "s390x", "riscv64", "loong64", "sparc64", "wasm":
		return 8
	default:
		return 0
	}
}

// Render группирует эквивалентные опыты в одну таблицу для каждого n.
func Render(rows []Row, view string) (string, error) {
	if len(rows) == 0 || !oneOf(view, "compact", "full") {
		return "", fmt.Errorf("нет строк или неизвестный вид %q", view)
	}
	list := append([]Row(nil), rows...)
	sort.Slice(list, func(i, j int) bool { return rowLess(list[i], list[j]) })
	var groups [][]Row
	for _, row := range list {
		same := false
		if len(groups) > 0 {
			previous := groups[len(groups)-1][0]
			a, b := previous.Name, row.Name
			a.Implementation = ""
			b.Implementation = ""
			same = a == b && previous.Environment == row.Environment
		}
		if same {
			groups[len(groups)-1] = append(groups[len(groups)-1], row)
		} else {
			groups = append(groups, []Row{row})
		}
	}
	var out strings.Builder
	fmt.Fprintln(&out, "# Структуры данных — реальные benchmark-измерения")
	fmt.Fprintln(&out, "Медианы запусков, min/max времени. Среднее отдельно в CSV. b.N — повторы тела внутри одного запуска; k — число запусков.")
	for _, group := range groups {
		first := group[0]
		n := first.Name
		spec := specs[n.Root+"/"+n.Operation]
		fmt.Fprintf(&out, "\n## %s/%s, n=%d, GOMAXPROCS=%d\n1 op: %s.\n%s\n", n.Root, n.Operation, n.Size, n.Procs, operationText(n), spec.Preparation)
		fmt.Fprintf(&out, "Окружение: %s/%s, %s.\n", first.Environment.GOOS, first.Environment.GOARCH, first.Environment.CPU)
		cells := [][]string{{"Реализация", "Медиана / op", "Min / op", "Max / op", "B/op", "allocs/op", "k"}}
		for _, row := range group {
			cells = append(cells, []string{row.Name.Implementation, FormatTime(row.MedianNS), FormatTime(row.MinNS), FormatTime(row.MaxNS), FormatBytes(row.MedianBytes), number(row.MedianAllocs), strconv.Itoa(row.Repeats)})
		}
		out.WriteString(table(cells))
		if spec.Comparable && len(group) > 1 {
			minimum, maximum := first.MedianNS, first.MedianNS
			for _, row := range group[1:] {
				minimum = min(minimum, row.MedianNS)
				maximum = max(maximum, row.MedianNS)
			}
			if minimum > 0 {
				fmt.Fprintf(&out, "Отношение max/min медиан в этом опыте: %s×. Статистическая значимость не оценивалась.\n", number(maximum/minimum))
			}
		}
	}
	fmt.Fprintln(&out, "\nB/op — выделения за op, а не весь удерживаемый heap. Heap как структура данных и Go heap — разные понятия. Benchmark не доказывает Big O.")
	return out.String(), nil
}

func table(cells [][]string) string {
	widths := make([]int, len(cells[0]))
	for i := range widths {
		widths[i] = 3 // Не меньше трёх дефисов в разделителе Markdown-таблицы.
	}
	for _, row := range cells {
		for i, cell := range row {
			if n := utf8.RuneCountInString(cell); n > widths[i] {
				widths[i] = n
			}
		}
	}
	var result strings.Builder
	for j, row := range cells {
		result.WriteString("| ")
		for i, cell := range row {
			result.WriteString(cell)
			result.WriteString(strings.Repeat(" ", widths[i]-utf8.RuneCountInString(cell)))
			result.WriteString(" |")
			if i+1 < len(row) {
				result.WriteByte(' ')
			}
		}
		result.WriteByte('\n')
		if j == 0 {
			result.WriteString("| ")
			for i, width := range widths {
				result.WriteString(strings.Repeat("-", width))
				result.WriteString(" |")
				if i+1 < len(widths) {
					result.WriteByte(' ')
				}
			}
			result.WriteByte('\n')
		}
	}
	return result.String()
}
