package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/rinatkh/classroom9/internal/demo"
)

// По умолчанию печатаем JSON; -html выдаёт весь автономный HTML, -list — короткий список сцен.
// Полные алгоритмы находятся в пакетах heap/bst/graph, здесь только сериализация снимков.
func main() {
	asHTML := flag.Bool("html", false, "вывести автономный HTML вместо JSON")
	list := flag.Bool("list", false, "перечислить сцены и число кадров")
	flag.Parse()
	if *asHTML && *list {
		fmt.Fprintln(os.Stderr, "выберите один режим: -html или -list")
		os.Exit(2)
	}
	if *list {
		for _, scene := range demo.Scenes() {
			fmt.Printf("%s: %s (%d кадров)\n", scene.ID, scene.Title, len(scene.Frames))
		}
		return
	}
	var data []byte
	var err error
	if *asHTML {
		data, err = demo.HTML()
	} else {
		data, err = json.MarshalIndent(demo.Scenes(), "", "  ")
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if _, err = os.Stdout.Write(append(data, '\n')); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
