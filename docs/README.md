# filepathhelper
[![Go Reference](https://pkg.go.dev/badge/github.com/solsw/filepathhelper.svg)](https://pkg.go.dev/github.com/solsw/filepathhelper)
[![GitHub](https://img.shields.io/badge/github--green?logo=github)](https://github.com/solsw/filepathhelper)

Helpers for Go's [path/filepath](https://pkg.go.dev/path/filepath) package.

The functions are separator-aware: they use [`filepath.Separator`](https://pkg.go.dev/path/filepath#Separator),
so `\` on Windows and `/` on Unix-like systems.

## Installation

```sh
go get github.com/solsw/filepathhelper
```

## Usage

```go
import "github.com/solsw/filepathhelper"
```

## Functions

### Random

`func Random(length int) string`

Returns a random `length`-character name (lowercase letters and digits) suitable for a directory or file.
If `length` is not positive, an empty string is returned.

```go
name := filepathhelper.Random(10) // e.g. "a1b2c3d4e5"
```

### WithoutExt

`func WithoutExt(path string) string`

Returns `path` without its extension and the corresponding dot.
If `path` ends with a dot, the dot is removed.
If `path` has no extension or is empty, `path` is returned unchanged.

```go
filepathhelper.WithoutExt("a/b/c.d") // "a/b/c"
filepathhelper.WithoutExt("a/b/c.")  // "a/b/c"
filepathhelper.WithoutExt("a/b/c")   // "a/b/c"
filepathhelper.WithoutExt("")        // ""
```

### ChangeExt

`func ChangeExt(path, ext string) string`

Changes the extension of `path` to `ext`. `ext` may or may not start with a dot.
If `path` or `ext` is empty, or `ext` is `"."`, `path` is returned unchanged.

```go
filepathhelper.ChangeExt("a/b/c", "d")   // "a/b/c.d"
filepathhelper.ChangeExt("a/b/c", ".d")  // "a/b/c.d"
filepathhelper.ChangeExt("a/b/c", "")    // "a/b/c"
filepathhelper.ChangeExt("a/b/c", ".")   // "a/b/c"
```

### Split

`func Split(path string) []string`

Splits `path` (using [`filepath.Separator`](https://pkg.go.dev/path/filepath#Separator) as
separator) into a slice of directory names and the filename.

```go
// On Windows:
filepathhelper.Split(`a\b\c.d`) // []string{"a", "b", "c.d"}
filepathhelper.Split(`a\b\`)    // []string{"a", "b"}
```

### StartSeparator

`func StartSeparator(path string) string`

Returns `path` guaranteed to start with [`filepath.Separator`](https://pkg.go.dev/path/filepath#Separator).
If `path` is empty, an empty string is returned.

```go
// On Unix-like systems:
filepathhelper.StartSeparator("a/b/c.d")  // "/a/b/c.d"
filepathhelper.StartSeparator("/a/b/c.d") // "/a/b/c.d"
filepathhelper.StartSeparator("")         // ""
```

### EndSeparator

`func EndSeparator(path string) string`

Returns `path` guaranteed to end with [`filepath.Separator`](https://pkg.go.dev/path/filepath#Separator).
If `path` is empty, an empty string is returned.

```go
// On Unix-like systems:
filepathhelper.EndSeparator("/a/b/c.d")  // "/a/b/c.d/"
filepathhelper.EndSeparator("/a/b/c.d/") // "/a/b/c.d/"
filepathhelper.EndSeparator("")          // ""
```
