// Port of marked v4.3.0 (MIT). See LICENSE.

package marked

import (
	"encoding/json"
	"os"
	"os/exec"
	"testing"
)

func TestSpecs(t *testing.T)           { testOracle(t, "specs") }
func TestFuzzRegressions(t *testing.T) { testOracle(t, "fuzz") }
func TestPlain(t *testing.T)           { testOracle(t, "plain") }

func testOracle(t *testing.T, suite string) {
	data, err := os.ReadFile("testdata/" + suite + ".json")
	if err != nil {
		t.Fatal(err)
	}
	var cases map[string]struct {
		Source, HTML string
		Options      struct{ Breaks bool }
	}
	if err := json.Unmarshal(data, &cases); err != nil || len(cases) == 0 {
		t.Fatal("missing specs", err)
	}
	if suite == "specs" && (os.Getenv("MARKED_CHECKOUT") != "" || os.Getenv("MARKED_CONFORMANCE") == "1") {
		cmd := exec.Command("node", "oracle/generate.mjs", "--original")
		cmd.Stderr = os.Stderr
		original, err := cmd.Output()
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(original, &cases); err != nil {
			t.Fatal(err)
		}
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if got := Parse(tc.Source, Options{Breaks: suite == "plain" || tc.Options.Breaks}); got != tc.HTML {
				t.Errorf("%q: got %q, want %q", tc.Source, got, tc.HTML)
			}
		})
	}
}

func TestLive(t *testing.T) {
	if os.Getenv("MARKED_CONFORMANCE") != "1" {
		t.Skip("set MARKED_CONFORMANCE=1 for the pinned live oracle")
	}
	cmd := exec.Command("node", "oracle/fuzz.mjs")
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
}

func TestDefaultBreaks(t *testing.T) {
	if got := Parse("a\nb  \nc", Options{}); got != "<p>a\nb<br>c</p>\n" {
		t.Fatal(got)
	}
}
