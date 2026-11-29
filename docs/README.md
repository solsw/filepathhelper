# filepathhelper
[![Go Reference](https://pkg.go.dev/badge/github.com/solsw/filepathhelper.svg)](https://pkg.go.dev/github.com/solsw/filepathhelper)
[![GitHub](https://img.shields.io/badge/github--green?logo=github)](https://github.com/solsw/filepathhelper)

Helpers for Go's [path/filepath](https://pkg.go.dev/path/filepath) package.

Path handling follows the operating system where the program runs. The native separator is
`\` on Windows and `/` on Unix-like systems.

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

Generates a file or directory name of exactly `length` lowercase ASCII letters and digits.
On Windows, it retries if it generates a reserved device name such as `nul` or `com1`.
A zero or negative length returns `""`.

```go
name := filepathhelper.Random(10) // e.g. "a1b2c3d4e5"
```

### WithoutExt

`func WithoutExt(path string) string`

Removes the suffix beginning at the last dot in the final path component, following
[`filepath.Ext`](https://pkg.go.dev/path/filepath#Ext). A trailing dot also counts as an
extension. A path with no extension is returned unchanged.

```go
filepathhelper.WithoutExt("a/b/c.d") // "a/b/c"
filepathhelper.WithoutExt("a/b/c.")  // "a/b/c"
filepathhelper.WithoutExt(".env")    // ""
```

### ChangeExt

`func ChangeExt(path, ext string) string`

Changes the extension of `path` to `ext`. `ext` may or may not start with a dot.
If `path` or `ext` is empty, or `ext` is `"."`, `path` is returned unchanged.

```go
filepathhelper.ChangeExt("a/b/c", "d")       // "a/b/c.d"
filepathhelper.ChangeExt("a/b/c.txt", ".md") // "a/b/c.md"
filepathhelper.ChangeExt("a/b/c", "")        // "a/b/c"
filepathhelper.ChangeExt("a/b/c", ".")       // "a/b/c"
```

### Split

`func Split(path string) []string`

Splits a path into components after resolving `.` and `..` lexically. Leading and trailing
separators are omitted. An empty path, `.`, or `/` yields an empty slice.
On Windows, `..` at a drive or UNC share root stays at that root. For a UNC path,
the server and share names are the first two components.

```go
filepathhelper.Split("a/./b/../c/") // []string{"a", "c"}
filepathhelper.Split("../logs")     // []string{"..", "logs"}

// Windows
filepathhelper.Split(`C:\..\logs`)             // []string{"C:", "logs"}
filepathhelper.Split(`\\server\share\..\logs`) // []string{"server", "share", "logs"}
```

### StartSeparator

`func StartSeparator(path string) string`

Returns `path` guaranteed to start with [`filepath.Separator`](https://pkg.go.dev/path/filepath#Separator).
On Windows, it converts a leading `/` to `\` and preserves the rest of the path.
If `path` is empty, an empty string is returned.

```go
// On Unix-like systems:
filepathhelper.StartSeparator("a/b/c.d")  // "/a/b/c.d"
filepathhelper.StartSeparator("/a/b/c.d") // "/a/b/c.d"
filepathhelper.StartSeparator("")         // ""

// Windows
filepathhelper.StartSeparator(`/logs/today`) // `\logs/today`
```

### EndSeparator

`func EndSeparator(path string) string`

Returns `path` guaranteed to end with [`filepath.Separator`](https://pkg.go.dev/path/filepath#Separator).
On Windows, a path ending in `/` gets a trailing `\` as well.
If `path` is empty, an empty string is returned.

```go
// On Unix-like systems:
filepathhelper.EndSeparator("/a/b/c.d")  // "/a/b/c.d/"
filepathhelper.EndSeparator("/a/b/c.d/") // "/a/b/c.d/"
filepathhelper.EndSeparator("")          // ""

// Windows
filepathhelper.EndSeparator(`logs\`) // `logs\`
filepathhelper.EndSeparator(`logs/`) // `logs/\`
```
