# go-fortune

A Go implementation of `fortune` to display a random quote or wisdom phrase in your terminal.

## Features

- Indexes fortune files from `/usr/share/fortune`.
- Filters out `.dat` index files and offensive quote categories.
- Selects a random file and parses quotes separated by `%`.

## Requirements

- [Go](https://go.dev/) (1.18 or higher)
- System fortune files installed (e.g. `fortune-mod`)

## Build & Installation

### Local Build
```bash
go build -o gofortune main.go
./gofortune
```

### System-wide / GOPATH Install
```bash
go build -o $HOME/go/bin/gofortune main.go
```

Then run it directly:
```bash
gofortune
```

### Combine with `gocowsay` and `gololcat`!
```bash
gofortune | gocowsay | gololcat
```

---

## Acknowledgements

This project was developed based on the article [Build a fortune clone in Go](https://flaviocopes.com/go-tutorial-fortune/) by Flavio Copes.
