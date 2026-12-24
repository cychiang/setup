package skillscripts

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func gitIn(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com"}, args...)...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// gateEnv is a committed project with two expected flows and build/ ignored.
func gateEnv(t *testing.T) *env {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	e := newEnv(t)
	write(t, filepath.Join(e.proj, ".maestro", "expected-flows.txt"), "sign in\ncheckout\n", 0o644)
	write(t, filepath.Join(e.proj, ".gitignore"), "build/\n", 0o644)
	write(t, filepath.Join(e.proj, "app.txt"), "v1", 0o644)
	gitIn(t, e.proj, "init", "-q")
	gitIn(t, e.proj, "add", "-A")
	gitIn(t, e.proj, "commit", "-q", "-m", "v1")
	return e
}

func (e *env) verify(platforms ...string) (int, string) {
	e.t.Helper()
	return e.verifyIn(e.proj, nil, platforms...)
}

func (e *env) verifyIn(dir string, extraEnv []string, platforms ...string) (int, string) {
	e.t.Helper()
	script, err := filepath.Abs("../../bundles/mobile-testing/skills/maestro/scripts/verify-pass.sh")
	if err != nil {
		e.t.Fatal(err)
	}
	cmd := exec.Command("sh", append([]string{script}, platforms...)...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), extraEnv...)
	out, _ := cmd.CombinedOutput()
	return cmd.ProcessState.ExitCode(), string(out)
}

func TestAFullRunRecordsTheCommitAndVerifyAcceptsIt(t *testing.T) {
	e := gateEnv(t)
	head := gitIn(t, e.proj, "rev-parse", "HEAD")

	code, output, _ := e.run(nil, "--platform=ios")
	if code != 0 || !strings.Contains(output, "recorded in build/maestro/passed-ios.txt") {
		t.Fatalf("exit %d\n%s", code, output)
	}
	rec, _ := os.ReadFile(filepath.Join(e.proj, "build", "maestro", "passed-ios.txt"))
	if want := "commit " + head + "\nplatform ios\nflow sign in\nflow checkout\n"; string(rec) != want {
		t.Fatalf("record:\n%s\nwant:\n%s", rec, want)
	}
	if code, output := e.verify("ios"); code != 0 || !strings.HasPrefix(output, "PASS:") {
		t.Fatalf("verify ios: exit %d\n%s", code, output)
	}
	if code, output := e.verify("ios", "android"); code != 1 || !strings.Contains(output, "android: no recorded pass") {
		t.Fatalf("a platform without a record must fail: exit %d\n%s", code, output)
	}
	if code, output, _ := e.run(nil, "-p", "android"); code != 0 || !strings.Contains(output, "recorded") {
		t.Fatalf("-p android: exit %d\n%s", code, output)
	}
	if code, output := e.verify("ios", "android"); code != 0 {
		t.Fatalf("both platforms recorded: exit %d\n%s", code, output)
	}
}

func TestVerifyRefusesAnotherCommitOrUncommittedSource(t *testing.T) {
	e := gateEnv(t)
	if code, output, _ := e.run(nil, "--platform=ios"); code != 0 {
		t.Fatalf("exit %d\n%s", code, output)
	}

	write(t, filepath.Join(e.proj, "app.txt"), "v2", 0o644)
	if code, output := e.verify("ios"); code != 1 || !strings.Contains(output, "uncommitted changes") {
		t.Errorf("uncommitted source must fail: exit %d\n%s", code, output)
	}
	write(t, filepath.Join(e.proj, "new.txt"), "x", 0o644)
	gitIn(t, e.proj, "add", "-A")
	gitIn(t, e.proj, "commit", "-q", "-m", "v2")
	if code, output := e.verify("ios"); code != 1 || !strings.Contains(output, "but HEAD is") {
		t.Errorf("another commit must fail: exit %d\n%s", code, output)
	}

	write(t, filepath.Join(e.proj, "app.txt"), "v3", 0o644)
	if code, output, _ := e.run(nil, "--platform=ios"); code != 0 || !strings.Contains(output, "not recorded: the checkout had uncommitted changes when the flows started") {
		t.Errorf("a run on uncommitted source passes but must not be recorded: exit %d\n%s", code, output)
	}
	if _, err := os.Stat(filepath.Join(e.proj, "build", "maestro", "passed-ios.txt")); !os.IsNotExist(err) {
		t.Errorf("the old record must be gone after a full run that recorded nothing: %v", err)
	}
}

func TestVerifyRefusesMissingFlowsAndFailedRuns(t *testing.T) {
	e := gateEnv(t)
	record := filepath.Join(e.proj, "build", "maestro", "passed-ios.txt")
	if code, output, _ := e.run(nil, "--platform=ios"); code != 0 {
		t.Fatalf("exit %d\n%s", code, output)
	}
	rec, _ := os.ReadFile(record)
	write(t, record, strings.Replace(string(rec), "flow checkout\n", "", 1), 0o644)
	if code, output := e.verify("ios"); code != 1 || !strings.Contains(output, "'checkout' did not pass") {
		t.Errorf("a missing flow must fail: exit %d\n%s", code, output)
	}

	if code, output, _ := e.run([]string{"STUB_EXIT=1"}, "--platform=ios"); code != 1 {
		t.Fatalf("a failed run must fail: exit %d\n%s", code, output)
	}
	if code, output := e.verify("ios"); code != 1 || !strings.Contains(output, "no recorded pass") {
		t.Errorf("a failed full run must remove the earlier record: exit %d\n%s", code, output)
	}

	if code, output, _ := e.run(nil, "--platform=ios", ".maestro/login.yaml"); code != 0 || strings.Contains(output, "recorded in") {
		t.Errorf("a partial run must not record a pass: exit %d\n%s", code, output)
	}
	if code, output, _ := e.run(nil); code != 0 || !strings.Contains(output, "not recorded: pass --platform") {
		t.Errorf("a run without a platform must say it recorded nothing: exit %d\n%s", code, output)
	}
}

// Review findings: the whole repository counts, wherever the output folder is
// and whichever folder the scripts run from, and a record names its platform.
func TestTheGateSeesTheWholeRepository(t *testing.T) {
	e := gateEnv(t)
	outside := []string{"MAESTRO_OUT=" + filepath.Join(t.TempDir(), "out")}
	if code, output, _ := e.run(outside, "--platform=ios"); code != 0 || !strings.Contains(output, "recorded in") {
		t.Fatalf("a clean run with the output outside the repository must record: exit %d\n%s", code, output)
	}
	if code, output := e.verifyIn(e.proj, outside, "ios"); code != 0 {
		t.Fatalf("exit %d\n%s", code, output)
	}
	write(t, filepath.Join(e.proj, "app.txt"), "dirty", 0o644)
	if code, output, _ := e.run(outside, "--platform=ios"); code != 0 || !strings.Contains(output, "not recorded: the checkout had uncommitted changes when the flows started") {
		t.Errorf("output outside the repository must not hide a dirty tree: exit %d\n%s", code, output)
	}
	if code, output := e.verifyIn(e.proj, outside, "ios"); code != 1 || !strings.Contains(output, "uncommitted") {
		t.Errorf("verify with the output outside the repository: exit %d\n%s", code, output)
	}
	gitIn(t, e.proj, "checkout", "--", "app.txt")

	sub := filepath.Join(e.proj, "sub")
	write(t, filepath.Join(e.proj, ".maestro", "x"), "", 0o644)
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(sub, "keep"), "", 0o644)
	gitIn(t, e.proj, "add", "-A")
	gitIn(t, e.proj, "commit", "-q", "-m", "sub")
	if code, output, _ := e.run(nil, "--platform=ios"); code != 0 {
		t.Fatalf("exit %d\n%s", code, output)
	}
	write(t, filepath.Join(e.proj, "untracked-at-root.txt"), "x", 0o644)
	if code, output := e.verifyIn(sub, []string{"MAESTRO_OUT=../build/maestro", "MAESTRO_EXPECTED=../.maestro/expected-flows.txt"}, "ios"); code != 1 || !strings.Contains(output, "uncommitted") {
		t.Errorf("an untracked file at the root must fail verify run from a subfolder: exit %d\n%s", code, output)
	}
	os.Remove(filepath.Join(e.proj, "untracked-at-root.txt"))

	rec := filepath.Join(e.proj, "build", "maestro")
	data, _ := os.ReadFile(filepath.Join(rec, "passed-ios.txt"))
	write(t, filepath.Join(rec, "passed-android.txt"), string(data), 0o644)
	if code, output := e.verify("android"); code != 1 || !strings.Contains(output, "not a record for android") {
		t.Errorf("an iOS record copied to android must fail: exit %d\n%s", code, output)
	}
	if code, output, _ := e.run(nil, "--platform", "IOS"); code != 0 || strings.Contains(output, "recorded in") {
		t.Errorf("an unusual platform name must not be recorded: exit %d\n%s", code, output)
	}
}

// A commit, a branch switch or an edit made while the flows run must not be
// recorded as the commit the flows passed on.
func TestChangesDuringTheRunAreNotRecorded(t *testing.T) {
	e := gateEnv(t)
	record := filepath.Join(e.proj, "build", "maestro", "passed-ios.txt")
	git := "git -c user.name=t -c user.email=t@example.com "
	for _, tc := range []struct{ name, during, want string }{
		{"commit", "echo v2 > app.txt && " + git + "commit -qam v2", "HEAD moved from"},
		{"branch switch", git + "checkout -qb other && echo v3 > app.txt && " + git + "commit -qam v3", "HEAD moved from"},
		{"edit", "echo dirty > app.txt", "the checkout changed during the run"},
	} {
		start := gitIn(t, e.proj, "rev-parse", "HEAD")
		code, output, _ := e.run([]string{"STUB_DURING=" + tc.during}, "--platform=ios")
		if code != 0 || !strings.Contains(output, "not recorded: "+tc.want) {
			t.Errorf("%s: exit %d\n%s", tc.name, code, output)
		}
		if _, err := os.Stat(record); !os.IsNotExist(err) {
			rec, _ := os.ReadFile(record)
			t.Errorf("%s: a record was written for start commit %s:\n%s", tc.name, start, rec)
		}
		gitIn(t, e.proj, "checkout", "-q", "--", ".")
	}

	// Uncommitted at the start and committed during the run: the flows ran
	// on uncommitted source, so the clean end state must not count.
	write(t, filepath.Join(e.proj, "app.txt"), "v4", 0o644)
	if code, output, _ := e.run([]string{"STUB_DURING=" + git + "commit -qam v4"}, "--platform=ios"); code != 0 ||
		!strings.Contains(output, "not recorded: the checkout had uncommitted changes when the flows started") {
		t.Errorf("dirty at start: exit %d\n%s", code, output)
	}

	if code, output, _ := e.run(nil, "--platform=ios"); code != 0 || !strings.Contains(output, "recorded in") {
		t.Fatalf("a quiet run still records: exit %d\n%s", code, output)
	}
	if code, output := e.verify("ios"); code != 0 {
		t.Fatalf("exit %d\n%s", code, output)
	}
}
