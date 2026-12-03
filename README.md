# MiniGit

MiniGit is an educational implementation of Git written in Go.
The Project explores the internal mechanism of distributed version control systems by implementing core Git concepts from scratch.

## Objective

- Understand Git's internal architecture and object model
- Implement content-addressable storage, the staging area, commits, and reference management.
- Explore branching, merging, and repository synchronization.
- Apply modular software design and testing practices in Go.

## Project Status

MiniGit is currently in early development. It is not intended to replace Git or manage production repositories.

The project aims to reproduce selected Git mechanisms while simplifying certain storage formats and behaviors for educational purposes.

## Local Setup

Clone the repository and build the application:

```go build .```

Run the application:

```./minigit```

Alternatively:

```go run .```