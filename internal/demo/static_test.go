package demo

import (
	"bytes"
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

func TestPublishedVisualizationsMatchGo(t *testing.T) {
	data, err := os.ReadFile("../../docs/visualizations-data.json")
	if err != nil {
		t.Fatal(err)
	}
	var scenes []Scene
	if err := json.Unmarshal(data, &scenes); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(scenes, Scenes()) {
		t.Fatal("regenerate visualizations-data.json")
	}
	want, err := HTML()
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile("../../docs/visualizations.html")
	if err != nil || !bytes.Equal(bytes.TrimSpace(got), bytes.TrimSpace(want)) {
		t.Fatal("regenerate visualizations.html", err)
	}
}
