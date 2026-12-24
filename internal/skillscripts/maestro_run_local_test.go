// Package skillscripts tests the scripts that bundles ship inside skills.
package skillscripts

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const stubMaestro = `#!/bin/sh
# Stand-in for maestro: records its arguments, writes $STUB_REPORT to the
# --output path, runs $STUB_DURING as if during the run, and exits with $STUB_EXIT.
printf '%s\n' "$@" > "$STUB_ARGS"
out=""
prev=""
for a in "$@"; do
	[ "$prev" = --output ] && out=$a
	prev=$a
done
[ -n "${STUB_REPORT:-}" ] && cp "$STUB_REPORT" "$out"
[ -n "${STUB_DURING:-}" ] && sh -c "$STUB_DURING"
exit ${STUB_EXIT:-0}
`

const passReport = `<testsuites><testsuite tests="2">
<testcase id="sign in" name="sign in" status="SUCCESS"></testcase>
<testcase id="checkout" name="checkout" status="SUCCESS"></testcase>
</testsuite></testsuites>
`

type env struct {
	t      *testing.T
	proj   string
	stub   string
	report string
}

func newEnv(t *testing.T) *env {
	t.Helper()
	dir := t.TempDir()
	stub := filepath.Join(dir, "bin")
	proj := filepath.Join(dir, "proj")
	for _, d := range []string{stub, filepath.Join(proj, ".maestro")} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	write(t, filepath.Join(stub, "maestro"), stubMaestro, 0o755)
	report := filepath.Join(dir, "report.xml")
	write(t, report, passReport, 0o644)
	return &env{t: t, proj: proj, stub: stub, report: report}
}

func write(t *testing.T, path, body string, mode os.FileMode) {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), mode); err != nil {
		t.Fatal(err)
	}
}

// run runs run-local.sh in the project and returns its exit code, its output,
// and the arguments the stand-in maestro received.
func (e *env) run(extraEnv []string, args ...string) (int, string, []string) {
	e.t.Helper()
	script, err := filepath.Abs("../../bundles/mobile-testing/skills/maestro/scripts/run-local.sh")
	if err != nil {
		e.t.Fatal(err)
	}
	argsFile := filepath.Join(e.t.TempDir(), "args")
	cmd := exec.Command("sh", append([]string{script}, args...)...)
	cmd.Dir = e.proj
	cmd.Env = append(os.Environ(), "PATH="+e.stub+string(os.PathListSeparator)+os.Getenv("PATH"),
		"STUB_ARGS="+argsFile, "STUB_REPORT="+e.report)
	cmd.Env = append(cmd.Env, extraEnv...)
	out, _ := cmd.CombinedOutput()
	code := cmd.ProcessState.ExitCode()
	got, _ := os.ReadFile(argsFile)
	return code, string(out), strings.Split(strings.TrimSpace(string(got)), "\n")
}

func TestOnlyTheScriptsOwnOutputIsReplaced(t *testing.T) {
	e := newEnv(t)
	out := filepath.Join(e.proj, "shared")
	write(t, filepath.Join(e.proj, "keep.txt"), "x", 0o644)
	if err := os.MkdirAll(filepath.Join(out, "artifacts"), 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(out, "notes.txt"), "mine", 0o644)
	write(t, filepath.Join(out, "artifacts", "old.log"), "old", 0o644)

	code, output, _ := e.run([]string{"MAESTRO_OUT=" + out})
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, output)
	}
	if _, err := os.Stat(filepath.Join(out, "notes.txt")); err != nil {
		t.Fatalf("a file the script did not create was deleted: %v", err)
	}
	if _, err := os.Stat(filepath.Join(out, "artifacts", "old.log")); !os.IsNotExist(err) {
		t.Fatalf("the previous run's artifacts must be replaced: %v", err)
	}
}

func TestAPartialRunSkipsTheExpectedListAndSaysSo(t *testing.T) {
	e := newEnv(t)
	write(t, filepath.Join(e.proj, ".maestro", "expected-flows.txt"), "sign in\ncheckout\nrefund\n", 0o644)

	code, output, _ := e.run(nil)
	if code != 1 || !strings.Contains(output, "- refund") {
		t.Fatalf("a full run must fail on a missing expected flow: exit %d\n%s", code, output)
	}
	for _, args := range [][]string{
		{"--device=abc", ".maestro/login.yaml"},
		{"--include-tags=smoke"},
		{"--exclude-tags", "wip"},
	} {
		code, output, _ := e.run(nil, args...)
		if code != 0 || !strings.HasPrefix(output, "PASS (PARTIAL):") || !strings.Contains(output, "not a full run") {
			t.Errorf("%v must pass as a partial run and say so: exit %d\n%s", args, code, output)
		}
	}
}

func TestOptionsAloneStillRunTheDefaultFolder(t *testing.T) {
	e := newEnv(t)
	for _, args := range [][]string{{"--device=abc"}, {"--device", "abc"}, {"-e", "USER=a", "--platform", "ios"}} {
		code, output, got := e.run(nil, args...)
		if code != 0 || got[len(got)-1] != ".maestro/" {
			t.Errorf("%v: maestro must get .maestro/ as the flow folder: exit %d, args %q\n%s", args, code, got, output)
		}
		if !strings.HasPrefix(output, "PASS: 2 flows") {
			t.Errorf("%v runs every flow, so it is a full run:\n%s", args, output)
		}
	}
}

func TestEmptyAndSkippedRunsFail(t *testing.T) {
	e := newEnv(t)
	for name, report := range map[string]string{
		"no flows": `<testsuites><testsuite tests="0"></testsuite></testsuites>`,
		"skipped":  `<testsuites><testsuite tests="1"><testcase name="a"><skipped/></testcase></testsuite></testsuites>`,
	} {
		write(t, e.report, report, 0o644)
		if code, output, _ := e.run(nil); code != 1 || !strings.HasPrefix(output, "FAIL:") {
			t.Errorf("%s must fail: exit %d\n%s", name, code, output)
		}
	}
	if code, output, _ := e.run([]string{"STUB_REPORT=", "STUB_EXIT=1"}); code != 1 || !strings.Contains(output, "no report was written") {
		t.Errorf("no report must fail: exit %d\n%s", code, output)
	}
}
