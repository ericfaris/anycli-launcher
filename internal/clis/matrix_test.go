package clis

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

// TestBuildMatrix runs every built-in profile through every mode, with and
// without a launch override, flags and prompt, and checks the argv against
// the documented order: launch subcommand, resume/picker args, flags, prompt.
func TestBuildMatrix(t *testing.T) {
	profiles := append([]Profile{}, Profiles...)
	profiles = append(profiles, Profile{Name: "mycli", Prompt: PromptPositional}) // unknown CLI
	for _, p := range profiles {
		for _, mode := range []Mode{Fresh, Resume, Picker} {
			for _, launch := range []string{"", "sub --x"} {
				for _, flags := range []string{"", "--a 'b c'"} {
					for _, prompt := range []string{"", "do it"} {
						name := fmt.Sprintf("%s/%s/launch=%q/flags=%q/prompt=%q", p.Name, mode, launch, flags, prompt)
						t.Run(name, func(t *testing.T) {
							got := p.Build(launch, flags, prompt, mode)

							var want []string
							if launch != "" {
								want = append(want, "sub", "--x")
							} else {
								want = append(want, p.Launch...)
							}
							var wantNotes []string
							sendPrompt := prompt != ""
							if mode != Fresh {
								extra := p.Resume
								if mode == Picker {
									extra = p.Picker
								}
								if len(extra) > 0 {
									want = append(want, extra...)
									sendPrompt = false // never re-seed a resumed session
								} else {
									wantNotes = append(wantNotes, "no session "+mode.String()+" support")
								}
							}
							if flags != "" {
								want = append(want, "--a", "b c")
							}
							if sendPrompt {
								if p.Prompt == PromptPositional {
									want = append(want, prompt)
								} else {
									wantNotes = append(wantNotes, "prompt not sent")
								}
							}

							if got.Name != p.Name {
								t.Fatalf("name %q", got.Name)
							}
							if !reflect.DeepEqual(append([]string{}, got.Args...), append([]string{}, want...)) {
								t.Fatalf("args %q want %q", got.Args, want)
							}
							if len(got.Notes) != len(wantNotes) {
								t.Fatalf("notes %q want fragments %q", got.Notes, wantNotes)
							}
							for i, n := range wantNotes {
								if !strings.Contains(got.Notes[i], n) {
									t.Fatalf("note %d %q want %q", i, got.Notes[i], n)
								}
							}
							// A prompt must never be split or lose its spaces.
							if sendPrompt && p.Prompt == PromptPositional && got.Args[len(got.Args)-1] != prompt {
								t.Fatalf("prompt not last/intact: %q", got.Args)
							}
						})
					}
				}
			}
		}
	}
}

// TestEveryProfileSupportsItsAdvertisedModes: a profile that lists a resume
// or picker arg list must not have it empty-but-non-nil, and picker without
// resume would be unreachable from the r/p menu keys' fallback story.
func TestProfileModeConsistency(t *testing.T) {
	for _, p := range Profiles {
		if p.Resume != nil && len(p.Resume) == 0 || p.Picker != nil && len(p.Picker) == 0 {
			t.Errorf("%s: empty non-nil mode args", p.Name)
		}
		for _, a := range append(append([]string{}, p.Resume...), p.Picker...) {
			if a == "" {
				t.Errorf("%s: empty arg in mode list", p.Name)
			}
		}
	}
}
