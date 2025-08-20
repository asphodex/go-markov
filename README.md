# go-markov

[![Go Version](https://img.shields.io/badge/go-1.22+-blue.svg)](https://golang.org)

A simple Go implementation of a Markov string substitution system.

## Features

- Markov algorithm implementation with configurable substitutions
- Built-in verification mechanisms (step limits, context cancellation)
- File-based program loading from `.nma` files
- Zero external dependencies (except testing)

## Installation

```bash
go get github.com/asphodex/go-markov
```

## Quick Start

```go
package main

import (
    "fmt"
    "github.com/asphodex/go-markov"
)

func main() {
    // Create substitution rules
    substitutions := []markov.Substitution{
        {In: "*", Out: "_+"},
        {In: "1_", Out: "_11"},
        {In: "_1", Out: ""},
        {In: "+", Out: "-#"},
        {In: "#1", Out: "111#"},
        {In: "11#", Out: "111"},
        {In: "-1", Out: "0@"},
        {In: "@1", Out: "@0"},
        {In: "@0", Out: "0@"},
        {In: "@", Out: "|"},
        {In: "10", Out: ""},
        {In: "0000|", Out: "|1"},
        {In: "1|", Out: "1|"},
        {In: "0", Out: "0"},
        {In: "|1", Out: "11."},
        {In: "1", Out: "1"},
        {In: "|", Out: "1."},
    }

    // Create system with max 1000 steps (0 = unlimited)
    ss := markov.NewSubstitutionSystem(substitutions, 1000)

    // Execute on input string
    result, err := ss.Exec("111*1111")
    if err != nil {
        panic(err)
    }

    fmt.Println("Result:", result) // 111
}
```

## Loading from Files

Load substitution rules from `.nma` files:

```go
import (
    "context"
    "github.com/asphodex/go-markov/filereader"
)

func main() {
    // Load substitutions from .nma file
    substitutions, err := filereader.ReadFileCtx(context.Background(), "program.nma")
    if err != nil {
        panic(err)
    }

    // Create and use system
    ss := markov.NewSubstitutionSystem(substitutions, 0)
    result, err := ss.Exec("input string")
    if err != nil {
        panic(err)
    }
    
    fmt.Println("Result:", result)
}
```

## Error Types

- `ErrNoSubstitutions`: Returned when no substitutions are defined
- `ErrStepsExceeded`: Returned when execution exceeds maximum steps limit

## Testing

Run the test suite:

```bash
go test ./...
```

Generate coverage report:

```bash
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out -o coverage.html
```