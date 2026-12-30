package unit_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/hyz-is/arandu-analytics"
)

// TestTheScriptDecidesWhatRuns runs the script the package serves against a
// stand-in for the page, in Node, and reports each scenario as a subtest: the
// script's own in testdata/core.js, and one file per tool in
// testdata/destinations. No browser is opened and nothing is called.
func TestTheScriptDecidesWhatRuns(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		if os.Getenv("CI") != "" {
			t.Fatal("node is not installed, and the page's script is tested with it")
		}
		t.Skip("node is not installed; the page's script is not run")
	}

	data := filepath.Join(packageRoot(t), "tests", "Unit", "testdata")
	served := filepath.Join(t.TempDir(), "analytics.js")
	if err := os.WriteFile(served, analytics.Script(), 0o600); err != nil {
		t.Fatal(err)
	}
	tools, err := filepath.Glob(filepath.Join(data, "destinations", "*.js"))
	if err != nil {
		t.Fatal(err)
	}

	for _, file := range append([]string{filepath.Join(data, "core.js")}, tools...) {
		t.Run(strings.TrimSuffix(filepath.Base(file), ".js"), func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
			defer cancel()
			command := exec.CommandContext(ctx, node, filepath.Join(data, "run.js"), served, file)
			var stdout, stderr bytes.Buffer
			command.Stdout, command.Stderr = &stdout, &stderr
			runErr := command.Run()
			var exit *exec.ExitError
			if runErr != nil && !errors.As(runErr, &exit) {
				t.Fatalf("running node: %v", runErr)
			}

			ran, failed := 0, false
			lines := bufio.NewScanner(&stdout)
			lines.Buffer(make([]byte, 0, 64<<10), 1<<20)
			for lines.Scan() {
				var s struct{ Name, Error string }
				if err := json.Unmarshal(lines.Bytes(), &s); err != nil {
					t.Fatalf("the harness printed %q, which is not a result: %v", lines.Text(), err)
				}
				ran++
				t.Run(s.Name, func(t *testing.T) {
					if s.Error != "" {
						failed = true
						t.Error(s.Error)
					}
				})
			}
			// A harness that crashed, or that printed nothing, passes nothing.
			if ran == 0 || (runErr != nil && !failed) {
				t.Fatalf("the harness ran %d scenarios and ended with %v\n%s", ran, runErr, stderr.String())
			}
		})
	}
}
