package filepathhelper

import (
	"math/rand"
	"path/filepath"
	"strings"

	"github.com/solsw/pathhelper"
)

// Random returns a random name (for directory or file) of 'length' characters.
// If 'length' is not positive, empty string is returned.
func Random(length int) string {
	if length <= 0 {
		return ""
	}
	const letters = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, length)
	for {
		for i := range b {
			b[i] = letters[rand.Intn(len(letters))]
		}
		name := string(b)
		if filepath.IsLocal(name) {
			return name
		}
	}
}

// WithoutExt returns 'path' without extension and corresponding dot.
// If 'path' ends with dot, the dot is removed.
// If 'path' has no extension or is empty, 'path' is returned.
func WithoutExt(path string) string {
	if path == "" {
		return ""
	}
	e := filepath.Ext(path)
	if e == "" {
		return path
	}
	return path[:len(path)-len(e)]
}

// ChangeExt changes extension of 'path' to 'ext'. 'ext' may or may not start with dot.
// If 'path' or 'ext' is empty or 'ext' is ".", 'path' is returned.
func ChangeExt(path, ext string) string {
	if path == "" || ext == "" || ext == "." {
		return path
	}
	if strings.HasPrefix(ext, ".") {
		return WithoutExt(path) + ext
	}
	return WithoutExt(path) + "." + ext
}

// Split splits 'path' (using [filepath.Separator] as separator)
// into slice of strings containing directory names and filename.
// It resolves "." and ".." while preserving Windows drive and share roots.
// (E.g. on Windows "a\b\c.d" is split into {"a", "b", "c.d"} slice.)
func Split(path string) []string {
	if volume := filepath.VolumeName(path); volume != "" {
		clean := filepath.Clean(path)
		if clean == volume+"." {
			return []string{volume}
		}
		// A second, slash-based clean would strip the "." in a Windows device prefix.
		return strings.FieldsFunc(filepath.ToSlash(clean), func(r rune) bool { return r == '/' })
	}
	return pathhelper.Split(filepath.ToSlash(path))
}

// StartSeparator returns 'path' guaranteed to start with [filepath.Separator].
// If 'path' is empty, empty string is returned.
func StartSeparator(path string) string {
	if path == "" {
		return ""
	}
	if path[0] == filepath.Separator {
		return path
	}
	return string(filepath.Separator) + strings.TrimPrefix(path, "/")
}

// EndSeparator returns 'path' guaranteed to end with [filepath.Separator].
// If 'path' is empty, empty string is returned.
func EndSeparator(path string) string {
	if path == "" {
		return ""
	}
	if strings.HasSuffix(path, string(filepath.Separator)) {
		return path
	}
	return path + string(filepath.Separator)
}
