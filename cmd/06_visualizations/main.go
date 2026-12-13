package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"github.com/rinatkh/classroom9/internal/demo"
	"os"
)

func main() {
	asHTML := flag.Bool("html", false, "вывести автономный HTML вместо JSON")
	flag.Parse()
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
