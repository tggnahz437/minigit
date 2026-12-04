# MiniGit

MiniGit is an educational implementation of Git written in Go.
The Project explores the internal mechanism of distributed version control systems by implementing core Git concepts from scratch.

## Objective

- Understand Git's internal architecture and object model
- Implement content-addressable storage, the staging area, commits, and reference management.
- Explore branching, merging, and repository synchronization.
- Apply modular software design and testing practices in Go.

## Build

Build MiniGit from the project root:

```bash
make build
```
Alternatively:

```bash
go build -o minigit
```

## Usage

Display available commands

```bash
./minigit --help
```

Display current version:

```bash
./minigit version
```

Display only the version number:

```bash
./minigit version --short
./minight version -s
```

## Development

Run the automated test suite:

```bash
make test
```

Format the source code:

```bash
make fmt
```

Run static analysis, tests, and compilation:

```bash
make check
```

Generate a test coverage report:

```bash
make coverage
go tool cover -html=coverage.out
```

## Project Status

MiniGit is currently in early development. The CLI foundation, automated testing, and build infrastructure are implemented.

Core version control functionality, including repository initialization, object storage, staging, commits, and reference management, has not yet been implemented.