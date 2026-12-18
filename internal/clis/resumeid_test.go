package clis

import (
	"reflect"
	"testing"
)

func TestBuildResumeID(t *testing.T) {
	p, _ := Lookup("claude")
	inv, ok := p.BuildResumeID("", "--model opus", "ca27ac2f-5525")
	if !ok || !reflect.DeepEqual(inv.Args, []string{"--resume", "ca27ac2f-5525", "--model", "opus"}) {
		t.Fatalf("got %v ok=%v", inv.Args, ok)
	}
	// The session id is one argv element, however odd; the id is never split.
	inv, _ = p.BuildResumeID("", "", "a b")
	if !reflect.DeepEqual(inv.Args, []string{"--resume", "a b"}) {
		t.Fatalf("id must stay one arg: %v", inv.Args)
	}
}

func TestBuildResumeIDUnsupportedOrEmpty(t *testing.T) {
	for _, name := range []string{"codex", "aider", "goose", "amp", "kiro-cli", "no-such-cli"} {
		p, _ := Lookup(name)
		if _, ok := p.BuildResumeID("", "", "abc"); ok {
			t.Errorf("%s should not claim by-id resume", name)
		}
	}
	c, _ := Lookup("claude")
	if _, ok := c.BuildResumeID("", "", ""); ok {
		t.Error("empty id must not resume")
	}
}
