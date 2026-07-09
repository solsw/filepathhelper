package filepathhelper

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestRandom(t *testing.T) {
	const length = 10
	got := Random(length)
	if got == "" {
		t.Fatal("Random() returned empty string")
	}
	if len(got) != length {
		t.Errorf("Random() length = %d, want %d", len(got), length)
	}
	if strings.ContainsRune(got, filepath.Separator) {
		t.Errorf("Random() = %q, want base name without path separator", got)
	}
	if r := Random(0); r != "" {
		t.Errorf("Random(0) = %q, want empty string", r)
	}
}

func TestWithoutExt(t *testing.T) {
	type args struct {
		p string
	}
	tests := []struct {
		name string
		args args
		want string
	}{
		{name: "00",
			args: args{p: ``},
			want: ``,
		},
		{name: "01",
			args: args{p: `.`},
			want: ``,
		},
		{name: "02",
			args: args{p: `.a`},
			want: ``,
		},
		{name: "1",
			args: args{p: `a/b/c`},
			want: `a/b/c`,
		},
		{name: "2",
			args: args{p: `a/b/c.d`},
			want: `a/b/c`,
		},
		{name: "3",
			args: args{p: `a/b/cd.e`},
			want: `a/b/cd`,
		},
		{name: "4",
			args: args{p: `a/b/c.`},
			want: `a/b/c`,
		},
		{name: "5",
			args: args{p: `a/b/.c`},
			want: `a/b/`,
		},
		{name: "6",
			args: args{p: `a/b/.`},
			want: `a/b/`,
		},
		{name: "7",
			args: args{p: `a/b/`},
			want: `a/b/`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := WithoutExt(filepath.FromSlash(tt.args.p))
			if got != filepath.FromSlash(tt.want) {
				t.Errorf("WithoutExt() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestChangeExt(t *testing.T) {
	type args struct {
		p   string
		ext string
	}
	tests := []struct {
		name string
		args args
		want string
	}{
		{name: "00",
			args: args{p: ``, ext: ``},
			want: ``,
		},
		{name: "01",
			args: args{p: ``, ext: `txt`},
			want: ``,
		},
		{name: "1",
			args: args{p: `a/b/c`, ext: ``},
			want: `a/b/c`,
		},
		{name: "2",
			args: args{p: `a/b/c`, ext: `.`},
			want: `a/b/c`,
		},
		{name: "3",
			args: args{p: `.`, ext: `txt`},
			want: `.txt`,
		},
		{name: "4",
			args: args{p: `.`, ext: `.txt`},
			want: `.txt`,
		},
		{name: "5",
			args: args{p: `a/b/c`, ext: `d`},
			want: `a/b/c.d`,
		},
		{name: "6",
			args: args{p: `a/b/c`, ext: `.d`},
			want: `a/b/c.d`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ChangeExt(filepath.FromSlash(tt.args.p), tt.args.ext)
			if got != filepath.FromSlash(tt.want) {
				t.Errorf("ChangeExt() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSplit(t *testing.T) {
	type args struct {
		p string
	}
	tests := []struct {
		name string
		args args
		want []string
	}{
		{name: "1",
			args: args{p: "a/b/c.d"},
			want: []string{"a", "b", "c.d"},
		},
		{name: "2",
			args: args{p: "a/b/"},
			want: []string{"a", "b"},
		},
		{name: "3",
			args: args{p: "a/b"},
			want: []string{"a", "b"},
		},
		{name: "4",
			args: args{p: "a/"},
			want: []string{"a"},
		},
		{name: "5",
			args: args{p: "a"},
			want: []string{"a"},
		},
		{name: "6",
			args: args{p: "/"},
			want: []string{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Split(tt.args.p); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Split() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestStartSeparator(t *testing.T) {
	type args struct {
		p string
	}
	tests := []struct {
		name string
		args args
		want string
	}{
		{name: "0",
			args: args{p: ""},
			want: "",
		},
		{name: "1",
			args: args{p: "a/b/c.d"},
			want: "/a/b/c.d",
		},
		{name: "2",
			args: args{p: "/a/b/c.d"},
			want: "/a/b/c.d",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := StartSeparator(filepath.FromSlash(tt.args.p))
			if got != filepath.FromSlash(tt.want) {
				t.Errorf("StartSeparator() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestEndSeparator(t *testing.T) {
	type args struct {
		p string
	}
	tests := []struct {
		name string
		args args
		want string
	}{
		{name: "0",
			args: args{p: ""},
			want: "",
		},
		{name: "1",
			args: args{p: "/a/b/c.d"},
			want: "/a/b/c.d/",
		},
		{name: "2",
			args: args{p: "a/b/c.d/"},
			want: "a/b/c.d/",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := EndSeparator(filepath.FromSlash(tt.args.p))
			if got != filepath.FromSlash(tt.want) {
				t.Errorf("EndSeparator() = %v, want %v", got, tt.want)
			}
		})
	}
}
