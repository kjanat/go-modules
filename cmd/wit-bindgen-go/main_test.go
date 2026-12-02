package main

import (
	"bytes"
	"context"
	"os"
	"strings"
	"testing"

	"github.com/kjanat/go-modules/internal/module"
)

func TestSimpleGenVerbosity(t *testing.T) {
	input, err := os.ReadFile("../../testdata/codegen/simple-functions.wit.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, flag := range []string{"", "-v", "-vv", "--verbose"} {
		t.Run(flag, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			cmd := newCommand()
			cmd.Reader = bytes.NewReader(input)
			cmd.Writer = &stdout
			cmd.ErrWriter = &stderr

			args := []string{"wit-bindgen-go"}
			if flag != "" {
				args = append(args, flag)
			}
			args = append(args, "generate", "--package-root", "example.com/test", "--out", t.TempDir(), "--dry-run", "-")
			if err := cmd.Run(context.Background(), args); err != nil {
				t.Fatalf("generation failed: %v\nstderr: %s", err, &stderr)
			}
			if !strings.Contains(stdout.String(), "func F1(") {
				t.Fatalf("generated output missing F1: %s", &stdout)
			}
			if flag == "" && stderr.Len() != 0 {
				t.Fatalf("quiet generation wrote to stderr: %s", &stderr)
			}
			if flag != "" && !strings.Contains(stderr.String(), "Generated ") {
				t.Fatalf("verbose generation missing on stderr: %s", &stderr)
			}
		})
	}
}

func TestVersionText(t *testing.T) {
	saved := version
	t.Cleanup(func() { version = saved })
	for _, tt := range []struct{ set, want string }{
		{"", module.Version()},
		{"0.11.1", "v0.11.1"},
		{"v0.11.1", "v0.11.1"},
	} {
		version = tt.set
		if got := versionText(); got != tt.want {
			t.Errorf("version=%q: got %q, want %q", tt.set, got, tt.want)
		}
	}
}
