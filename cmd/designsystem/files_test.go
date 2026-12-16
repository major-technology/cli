package designsystem

import (
	"reflect"
	"strings"
	"testing"
)

func TestMergePackage(t *testing.T) {
	const base = "a\nb\nc\nd\ne\n"
	tests := []struct {
		name          string
		base, ours    files
		theirs        files
		want          map[string]string
		wantConflicts []string
	}{
		{
			name:   "a file only the new version changed takes it",
			base:   files{"x.css": []byte(base)},
			ours:   files{"x.css": []byte(base)},
			theirs: files{"x.css": []byte("A\nb\nc\nd\ne\n")},
			want:   map[string]string{"x.css": "A\nb\nc\nd\ne\n"},
		},
		{
			name:   "a file only the app changed keeps the app's",
			base:   files{"x.css": []byte(base)},
			ours:   files{"x.css": []byte("a\nb\nc\nd\nE\n")},
			theirs: files{"x.css": []byte(base)},
			want:   map[string]string{"x.css": "a\nb\nc\nd\nE\n"},
		},
		{
			name:   "both changing different lines merges cleanly",
			base:   files{"x.css": []byte(base)},
			ours:   files{"x.css": []byte("a\nb\nc\nd\nE\n")},
			theirs: files{"x.css": []byte("A\nb\nc\nd\ne\n")},
			want:   map[string]string{"x.css": "A\nb\nc\nd\nE\n"},
		},
		{
			name:          "both changing the same line leaves markers",
			base:          files{"x.css": []byte(base)},
			ours:          files{"x.css": []byte("ours\nb\nc\nd\ne\n")},
			theirs:        files{"x.css": []byte("theirs\nb\nc\nd\ne\n")},
			wantConflicts: []string{"x.css"},
		},
		{
			name:          "a binary both changed keeps the app's",
			base:          files{"font.woff2": []byte("\x00base")},
			ours:          files{"font.woff2": []byte("\x00ours")},
			theirs:        files{"font.woff2": []byte("\x00theirs")},
			want:          map[string]string{"font.woff2": "\x00ours"},
			wantConflicts: []string{"font.woff2"},
		},
		{
			name:   "a file the new version deleted and the app didn't touch goes",
			base:   files{"old.ts": []byte("x"), "keep.ts": []byte("k")},
			ours:   files{"old.ts": []byte("x"), "keep.ts": []byte("k")},
			theirs: files{"keep.ts": []byte("k")},
			want:   map[string]string{"keep.ts": "k"},
		},
		{
			name:   "files added on either side stay",
			base:   files{},
			ours:   files{"app.ts": []byte("app")},
			theirs: files{"new.ts": []byte("new")},
			want:   map[string]string{"app.ts": "app", "new.ts": "new"},
		},
		{
			name:          "a file the app changed and the new version deleted keeps the app's",
			base:          files{"x.ts": []byte("x")},
			ours:          files{"x.ts": []byte("changed")},
			theirs:        files{},
			want:          map[string]string{"x.ts": "changed"},
			wantConflicts: []string{"x.ts"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			merged, conflicts, err := mergePackage(tt.base, tt.ours, tt.theirs, "v1", "v2")
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(conflicts, tt.wantConflicts) {
				t.Fatalf("conflicts = %v, want %v", conflicts, tt.wantConflicts)
			}
			if tt.want == nil {
				content := string(merged["x.css"])
				if !strings.Contains(content, "<<<<<<< app") || !strings.Contains(content, ">>>>>>> v2") {
					t.Fatalf("merged without conflict markers:\n%s", content)
				}
				return
			}
			got := map[string]string{}
			for name, content := range merged {
				got[name] = string(content)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("merged = %q, want %q", got, tt.want)
			}
		})
	}
}
