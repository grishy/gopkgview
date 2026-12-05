package graph_test

import (
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/grishy/gopkgview/graph"
)

// TestMain makes go list independent of the network and of the Go settings of the user.
// The tests replace dependencies with local directories, so they do not need the network.
func TestMain(m *testing.M) {
	env := map[string]string{"CGO_ENABLED": "1", "GOENV": "off", "GOFLAGS": "", "GOPROXY": "off", "GOWORK": ""}
	for key, value := range env {
		if err := os.Setenv(key, value); err != nil {
			panic(err)
		}
	}
	os.Exit(m.Run())
}

// writeFiles makes a project in a temporary directory and returns its path.
func writeFiles(t *testing.T, files map[string]string) string {
	t.Helper()

	dir := t.TempDir()
	for name, content := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestLoad(t *testing.T) {
	t.Parallel()
	dir := writeFiles(t, map[string]string{
		"go.mod": `module example.com/app

go 1.25

require (
	example.com/dep v0.0.0
	example.com/app/nested v0.0.0
)

replace (
	example.com/dep => ./dep
	example.com/app/nested => ./nested
)
`,
		"app.go": `package app

import _ "example.com/app/nested"
`,
		"cmd/api/main.go": `package main

import (
	_ "fmt"

	_ "example.com/app/internal/core"
	_ "example.com/app/missing"
	_ "example.com/dep"
)

func main() {}
`,
		"cmd/worker/main.go": `package main

import _ "example.com/app/internal/core"

func main() {}
`,
		"internal/core/core.go": "package core\n",

		// "C" is the cgo pseudo-package. It must not show as a package or an edge.
		"cgo/cgo.go": "package cgo\n\nimport \"C\"\n",

		// go list gives the cycle error to one package of the cycle. The graph must show the full cycle.
		"cycle/a/a.go": "package a\n\nimport _ \"example.com/app/cycle/b\"\n",
		"cycle/b/b.go": "package b\n\nimport _ \"example.com/app/cycle/a\"\n",

		// The graph does not include the imports of external packages. Thus "strings" must not show.
		"dep/go.mod": "module example.com/dep\n\ngo 1.25\n",
		"dep/dep.go": "package dep\n\nimport _ \"strings\"\n",

		// A nested module is external, also when its path starts with the main module path.
		"nested/go.mod":    "module example.com/app/nested\n\ngo 1.25\n",
		"nested/nested.go": "package nested\n",
	})

	got, err := graph.Load(t.Context(), dir, []string{"work"})
	if err != nil {
		t.Fatal(err)
	}

	gotTypes := make(map[string]graph.PkgType)
	for _, node := range got.Nodes {
		gotTypes[node.ImportPath] = node.Type
		if (node.Type == graph.PkgTypeErr) != (node.Error != "") {
			t.Errorf("node %s: type %s with error %q", node.ImportPath, node.Type, node.Error)
		}
	}
	wantTypes := map[string]graph.PkgType{
		"example.com/app":               graph.PkgTypeLocal,
		"example.com/app/cgo":           graph.PkgTypeLocal,
		"example.com/app/cmd/api":       graph.PkgTypeLocal,
		"example.com/app/cmd/worker":    graph.PkgTypeLocal,
		"example.com/app/cycle/a":       graph.PkgTypeErr,
		"example.com/app/cycle/b":       graph.PkgTypeLocal,
		"example.com/app/internal/core": graph.PkgTypeLocal,
		"example.com/app/missing":       graph.PkgTypeErr,
		"example.com/app/nested":        graph.PkgTypeExt,
		"example.com/dep":               graph.PkgTypeExt,
		"fmt":                           graph.PkgTypeStd,
	}
	if !maps.Equal(gotTypes, wantTypes) {
		t.Errorf("node types:\n got %v\nwant %v", gotTypes, wantTypes)
	}

	gotEdges := make([]string, 0, len(got.Edges))
	for _, edge := range got.Edges {
		gotEdges = append(gotEdges, edge.From+" -> "+edge.To)
	}
	slices.Sort(gotEdges)
	wantEdges := []string{
		"example.com/app -> example.com/app/nested",
		"example.com/app/cmd/api -> example.com/app/internal/core",
		"example.com/app/cmd/api -> example.com/app/missing",
		"example.com/app/cmd/api -> example.com/dep",
		"example.com/app/cmd/api -> fmt",
		"example.com/app/cmd/worker -> example.com/app/internal/core",
		"example.com/app/cycle/a -> example.com/app/cycle/b",
		"example.com/app/cycle/b -> example.com/app/cycle/a",
	}
	if !slices.Equal(gotEdges, wantEdges) {
		t.Errorf("edges:\n got %q\nwant %q", gotEdges, wantEdges)
	}
}

func TestLoadWorkspace(t *testing.T) {
	t.Parallel()
	dir := writeFiles(t, map[string]string{
		"go.work":     "go 1.25\n\nuse (\n\t./api\n\t./lib\n)\n",
		"api/go.mod":  "module example.com/api\n\ngo 1.25\n",
		"api/main.go": "package main\n\nimport _ \"example.com/lib\"\n\nfunc main() {}\n",
		"lib/go.mod":  "module example.com/lib\n\ngo 1.25\n",
		"lib/lib.go":  "package lib\n",
	})

	got, err := graph.Load(t.Context(), dir, []string{"work"})
	if err != nil {
		t.Fatal(err)
	}

	// The modules of a workspace are main modules. Thus both packages are local.
	want := &graph.Graph{
		Nodes: []graph.Node{
			{ImportPath: "example.com/lib", Name: "lib", Type: graph.PkgTypeLocal},
			{ImportPath: "example.com/api", Name: "main", Type: graph.PkgTypeLocal},
		},
		Edges: []graph.Edge{{From: "example.com/api", To: "example.com/lib"}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("graph:\n got %+v\nwant %+v", got, want)
	}
}

func TestLoadFailsWithoutMainModulePackages(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		files    map[string]string
		patterns []string
		wantErr  string
	}{
		"no Go files": {
			files:    map[string]string{"go.mod": "module example.com/app\n\ngo 1.25\n"},
			patterns: []string{"."},
			wantErr:  "no Go files",
		},
		"empty module": {
			files:    map[string]string{"go.mod": "module example.com/app\n\ngo 1.25\n"},
			patterns: []string{"work"},
			wantErr:  "no package of the main module matches",
		},
		"no go.mod": {
			files:    map[string]string{"main.go": "package main\n"},
			patterns: []string{"."},
			wantErr:  "go.mod",
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := writeFiles(t, tt.files)

			_, err := graph.Load(t.Context(), dir, tt.patterns)
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("got error %v, want it to contain %q", err, tt.wantErr)
			}
		})
	}
}
