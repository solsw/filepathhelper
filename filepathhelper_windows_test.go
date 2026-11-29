package filepathhelper

import (
	"path/filepath"
	"slices"
	"testing"
)

func TestStartSeparatorLeadingSlash(t *testing.T) {
	for path, want := range map[string]string{
		"/":              `\`,
		"/logs/today":    `\logs/today`,
		"//server/share": `\/server/share`,
	} {
		if got := StartSeparator(path); got != want {
			t.Errorf("StartSeparator(%q) = %q, want %q", path, got, want)
		}
	}
}

func TestSplitWindowsVolume(t *testing.T) {
	for _, tc := range []struct {
		path string
		want []string
	}{
		{`C:\..\logs`, []string{"C:", "logs"}},
		{`\\server\share\..\logs`, []string{"server", "share", "logs"}},
		{`C:dir\..\..\logs`, []string{"C:..", "logs"}},
		{`C:`, []string{"C:"}},
		{`\\.\C:\logs`, []string{".", "C:", "logs"}},
	} {
		if got := Split(tc.path); !slices.Equal(got, tc.want) {
			t.Errorf("Split(%q) = %q, want %q", tc.path, got, tc.want)
		}
	}
}

func TestRandomAvoidsReservedDeviceNames(t *testing.T) {
	for range 200_000 {
		if name := Random(3); !filepath.IsLocal(name) {
			t.Fatalf("Random(3) returned reserved name %q", name)
		}
	}
}
