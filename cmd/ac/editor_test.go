package main

import (
	"errors"
	"testing"
)

func TestEditorFrom(t *testing.T) {
	env := func(m map[string]string) func(string) string { return func(k string) string { return m[k] } }
	have := func(names ...string) func(string) (string, error) {
		return func(n string) (string, error) {
			for _, h := range names {
				if h == n {
					return n, nil
				}
			}
			return "", errors.New("not found")
		}
	}
	cases := []struct {
		name string
		env  map[string]string
		path []string
		goos string
		want bool
	}{
		{"EDITOR set", map[string]string{"EDITOR": "code -w"}, nil, "linux", true},
		{"VISUAL set", map[string]string{"VISUAL": "vim"}, nil, "linux", true},
		{"fallback nano", nil, []string{"nano"}, "linux", true},
		{"fallback vi", nil, []string{"vi"}, "linux", true},
		{"windows notepad", nil, []string{"notepad"}, "windows", true},
		{"nothing available", nil, nil, "linux", false},
	}
	for _, c := range cases {
		if got := editorFrom(env(c.env), have(c.path...), c.goos) != nil; got != c.want {
			t.Errorf("%s: got %v want %v", c.name, got, c.want)
		}
	}
}
