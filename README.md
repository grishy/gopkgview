<p align="center">
   <img src="./frontend/public/favicon.png" width="150">
   <br />
   <strong>See how the packages of your Go project connect.</strong>
   <br />
   <br />
   <strong>Status: </strong>Maintained
</p>

<p align="center">
  <img src="https://img.shields.io/github/v/tag/grishy/gopkgview" alt="GitHub tag">
  <img src="https://goreportcard.com/badge/github.com/grishy/gopkgview" alt="Go Report Card">
  <img src="https://github.com/grishy/gopkgview/actions/workflows/commit.yml/badge.svg" alt="Build Status">
</p>

## Why gopkgview

A Go project grows. Packages import more packages, and soon nobody can see the full structure.
Which package imports the database layer? Why does a small tool import half of the project? Is there an import cycle?

Run `gopkgview` in your project, and you see the answer in your browser as an interactive graph.

> go mod graph... doesn't show... a graph.  
> gopkgview does.
>
> -- <cite><a href="https://newsletter.appliedgo.net/archive/dont-mess-with-that-property/">The Applied Go Weekly Newsletter</a></cite>

The import graph of [lazydocker](https://github.com/jesseduffield/lazydocker):

https://github.com/user-attachments/assets/d9715b85-9f77-4b2e-8ef4-1581071f1e66

## Features

- Automatic layout: imports go from left to right.
- Click a package to see only its imports and importers.
- Hover over a package to highlight its connections.
- Show or hide the standard library and external modules.
- See missing packages and import cycles in red.
- Works with modules, workspaces, `replace` and cgo, because it uses `go list`.
- Runs on your computer from one binary.

## Quick start

```bash
go install github.com/grishy/gopkgview@latest
cd my-go-project
gopkgview
```

gopkgview reads your project and opens the graph in your browser. Stop it with `Ctrl+C`.

## Install

You need Go 1.25 or later in your `PATH`.

**With Go:**

```bash
go install github.com/grishy/gopkgview@latest
```

**As a binary:** download it from the [Releases page](https://github.com/grishy/gopkgview/releases).

**With Docker** (the image contains Go):

```bash
docker run --rm -p 8080:8080 -v "$(pwd)":/app ghcr.io/grishy/gopkgview:latest
```

Then open http://localhost:8080.

## Usage

```bash
gopkgview [flags] [packages]
```

Without arguments, gopkgview shows all packages of your module, or of all modules in `go.work`.
To show a part of the project, give [package patterns](https://pkg.go.dev/cmd/go#hdr-Package_lists_and_patterns), the same as for `go build`:

```bash
gopkgview ./cmd/api                 # One program and the local packages that it imports
gopkgview ./internal/...            # All packages in internal
gopkgview --root ~/src/my-project   # A project in a different directory
gopkgview --addr :8080              # Let other computers open the graph
```

| Flag             | Environment variable      | Default       | Description                                                 |
| ---------------- | ------------------------- | ------------- | ----------------------------------------------------------- |
| `--addr`         | `GO_PKGVIEW_ADDR`         | `127.0.0.1:0` | Address to listen on. Port 0 selects a free port.           |
| `--root`         | `GO_PKGVIEW_ROOT`         | `.`           | Directory of the project. It can be any directory in it.    |
| `--skip-browser` | `GO_PKGVIEW_SKIP_BROWSER` | `false`       | Do not open the browser. The log shows the address to open. |

## How it works

1. gopkgview runs `go list -deps -json` in your project.
2. It keeps your packages, their direct imports and the import edges between them.
3. It starts a small web server. The page in your browser calculates the layout with [ELK](https://github.com/kieler/elkjs) and draws the graph with [React Flow](https://reactflow.dev/).

## Alternatives

- [go-callvis](https://github.com/ondrajz/go-callvis): shows the call graph of functions.
- [godepgraph](https://github.com/kisielk/godepgraph): shows the package graph as a static image.
- [gomod](https://github.com/Helcaraxan/gomod): analyzes the module dependency graph.
- [depgraph](https://github.com/becheran/depgraph): the project that gave me the idea for gopkgview.

## Contributing

Issues and pull requests are welcome.

The frontend is in `frontend`. The Go binary embeds the build in `frontend/dist`.
After a change in `frontend`, run `npm run build` and commit `frontend/dist` with your change.

To work on the frontend with live reload, run these two commands:

```bash
go run . --addr 127.0.0.1:3000 --skip-browser  # The graph data for the dev server
cd frontend && npm run dev                      # The page with live reload
```

## License

© 2025 [Sergei G.](https://github.com/grishy)
This project is licensed under the [GPL-3.0 license](./LICENSE).
