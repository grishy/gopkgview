// Package graph makes the import graph of a Go project from the `go list` output.
package graph

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"slices"
	"strings"
)

// PkgType is the type of a package in the UI.
type PkgType string

const (
	PkgTypeStd   PkgType = "std" // Standard library.
	PkgTypeExt   PkgType = "ext" // Package of a dependency module.
	PkgTypeLocal PkgType = "loc" // Package of a main module (go.mod or go.work).
	PkgTypeErr   PkgType = "err" // Package that the go command cannot load.
)

// Node is a package in the graph.
type Node struct {
	ImportPath string  `json:"importPath"`
	Name       string  `json:"name"`
	Type       PkgType `json:"type"`
	Error      string  `json:"error,omitempty"`
}

// Edge is an import: package From imports package To.
type Edge struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// Graph has the local packages, their direct imports, and the edges between them.
// The graph does not include the imports of standard and external packages.
type Graph struct {
	Nodes []Node `json:"nodes"`
	Edges []Edge `json:"edges"`
}

// goListPackage has the fields of `go list -json` that the graph uses. See `go help list`.
type goListPackage struct {
	ImportPath string   `json:"ImportPath"`
	Name       string   `json:"Name"`
	Standard   bool     `json:"Standard"`
	DepOnly    bool     `json:"DepOnly"`
	Imports    []string `json:"Imports"`
	Module     *struct {
		Main bool `json:"Main"`
	} `json:"Module"`
	Error *struct {
		Err string `json:"Err"`
	} `json:"Error"`
}

// Load runs `go list` in dir for the package patterns and makes the graph.
func Load(ctx context.Context, dir string, patterns []string) (*Graph, error) {
	args := []string{"list", "-e", "-deps", "-json=ImportPath,Name,Standard,DepOnly,Imports,Module,Error", "--"}
	//nolint:gosec // G204: This tool must run go with the package patterns of the user.
	cmd := exec.CommandContext(ctx, "go", append(args, patterns...)...)
	cmd.Dir = dir

	out, err := cmd.Output()
	if exitErr, ok := errors.AsType[*exec.ExitError](err); ok {
		return nil, fmt.Errorf("go list: %w\n%s", err, bytes.TrimSpace(exitErr.Stderr))
	}
	if err != nil {
		return nil, fmt.Errorf("go list: %w", err)
	}

	var pkgs []goListPackage
	for dec := json.NewDecoder(bytes.NewReader(out)); dec.More(); {
		var pkg goListPackage
		if decodeErr := dec.Decode(&pkg); decodeErr != nil {
			return nil, fmt.Errorf("decode go list output: %w", decodeErr)
		}
		pkgs = append(pkgs, pkg)
	}

	return newGraph(pkgs)
}

func newGraph(pkgs []goListPackage) (*Graph, error) {
	if !slices.ContainsFunc(pkgs, isLocal) {
		var errs []string
		for _, pkg := range pkgs {
			if !pkg.DepOnly && pkg.Error != nil {
				errs = append(errs, pkg.Error.Err)
			}
		}
		msg := "no package of the main module matches the patterns"
		if len(errs) > 0 {
			msg += ": " + strings.Join(errs, "; ")
		}
		return nil, errors.New(msg + ". Run gopkgview in a Go module or workspace")
	}

	edges, err := localImports(pkgs)
	if err != nil {
		return nil, err
	}

	imported := make(map[string]bool, len(edges))
	for _, edge := range edges {
		imported[edge.To] = true
	}

	nodes := []Node{}
	for _, pkg := range pkgs {
		// Show the local packages and their imports.
		// Also show the packages that match a pattern, because they can have a load error.
		if !isLocal(pkg) && !imported[pkg.ImportPath] && pkg.DepOnly {
			continue
		}

		node := Node{ImportPath: pkg.ImportPath, Name: pkg.Name, Type: pkgType(pkg)}
		if pkg.Error != nil {
			node.Error = pkg.Error.Err
		}
		nodes = append(nodes, node)
	}

	return &Graph{Nodes: nodes, Edges: edges}, nil
}

// localImports returns one edge for each import of each local package.
func localImports(pkgs []goListPackage) ([]Edge, error) {
	listed := make(map[string]bool, len(pkgs))
	for _, pkg := range pkgs {
		listed[pkg.ImportPath] = true
	}

	edges := []Edge{}
	for _, pkg := range pkgs {
		if !isLocal(pkg) {
			continue
		}
		for _, imp := range pkg.Imports {
			if imp == "C" {
				continue // "C" is the cgo pseudo-package. go list does not show it as a package.
			}
			if !listed[imp] {
				return nil, fmt.Errorf("%s imports %s, but go list does not show this package", pkg.ImportPath, imp)
			}
			edges = append(edges, Edge{From: pkg.ImportPath, To: imp})
		}
	}
	return edges, nil
}

// isLocal reports if the package is in a main module. A local package with a load error is also local,
// so that the graph shows its imports, for example an import cycle.
func isLocal(pkg goListPackage) bool {
	return pkg.Module != nil && pkg.Module.Main
}

func pkgType(pkg goListPackage) PkgType {
	switch {
	case pkg.Error != nil:
		return PkgTypeErr
	case pkg.Standard:
		return PkgTypeStd
	case isLocal(pkg):
		return PkgTypeLocal
	case pkg.Module != nil:
		return PkgTypeExt
	default:
		// No module: GOPATH mode or file arguments. These are not supported.
		return PkgTypeErr
	}
}
