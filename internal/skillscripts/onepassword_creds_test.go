package skillscripts

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const secret = "s3cret-value"

// stubOp stands in for the 1Password CLI. Like the real one, item get and
// read print the secret, and run resolves every op:// variable it is given.
const stubOp = `#!/bin/sh
printf '%s\n' "$*" >> "$STUB_LOG"
case "$1 $2" in
"vault list") echo '[{"id":"v1","name":"Work","items":2},{"id":"v2","name":"Private","items":9},{"id":"v3","name":"Twin"},{"id":"v4","name":"twin"}]' ;;
"item list") echo '[{"id":"i1","title":"github","category":"API_CREDENTIAL"},{"id":"i2","title":"db","category":"DATABASE"}]' ;;
"item get") echo '{"id":"i1","title":"github","fields":[{"id":"f1","label":"token","type":"CONCEALED","value":"s3cret-value"},{"id":"f2","label":"a/b","type":"STRING","value":"s3cret-value","section":{"id":"s1","label":"extra"}},{"id":"f3","label":"notes","type":"STRING"},{"id":"f4","label":"pin","type":"STRING"},{"id":"f5","label":"PIN","type":"STRING"},{"id":"f6","label":"token","type":"STRING","section":{"id":"s2"}}],"files":[{"id":"x1","name":"key.p8"}]}' ;;
"read "*)
	for a in "$@"; do ref=$a; done
	case "$ref" in *missing*) echo "[ERROR] no such field" >&2; exit 1 ;; esac
	out=""; prev=""
	for a in "$@"; do [ "$prev" = --out-file ] && out=$a; prev=$a; done
	if [ -n "$out" ]; then echo s3cret-value > "$out"; else echo s3cret-value; fi ;;
"run "*)
	while [ "$1" != -- ]; do shift; done
	shift
	env | grep '=op://' | sort >> "$STUB_LOG"
	[ -n "$OP_RUN_NO_MASKING" ] && echo s3cret-value
	exec "$@" ;;
esac
`

type credsEnv struct {
	t                    *testing.T
	proj, log, cfg, stub string
	extra                []string
}

func newCreds(t *testing.T) *credsEnv {
	t.Helper()
	dir := t.TempDir()
	e := &credsEnv{t: t, proj: filepath.Join(dir, "proj"), log: filepath.Join(dir, "log"),
		cfg: filepath.Join(dir, "cfg"), stub: filepath.Join(dir, "bin")}
	for _, d := range []string{e.proj, e.stub} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	write(t, filepath.Join(e.stub, "op"), stubOp, 0o755)
	if out, err := exec.Command("git", "init", "-q", e.proj).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v %s", err, out)
	}
	return e
}

func (e *credsEnv) run(args ...string) (int, string) {
	e.t.Helper()
	script, err := filepath.Abs("../../bundles/credentials/skills/onepassword/scripts/creds.py")
	if err != nil {
		e.t.Fatal(err)
	}
	cmd := exec.Command("python3", append([]string{script}, args...)...)
	cmd.Dir = e.proj
	cmd.Env = append(os.Environ(), "PATH="+e.stub+":"+os.Getenv("PATH"), "STUB_LOG="+e.log, "XDG_CONFIG_HOME="+e.cfg)
	cmd.Env = append(cmd.Env, e.extra...)
	out, err := cmd.CombinedOutput()
	if _, isExit := err.(*exec.ExitError); err != nil && !isExit {
		e.t.Fatal(err)
	}
	if strings.Contains(string(out), secret) {
		e.t.Errorf("%v printed the secret:\n%s", args, out)
	}
	return cmd.ProcessState.ExitCode(), string(out)
}

func (e *credsEnv) want(code int, text string, args ...string) {
	e.t.Helper()
	got, out := e.run(args...)
	if got != code || !strings.Contains(out, text) {
		e.t.Errorf("%v: exit %d, want %d with %q in:\n%s", args, got, code, text, out)
	}
}

func (e *credsEnv) calls() string {
	b, _ := os.ReadFile(e.log)
	return string(b)
}

func TestCredsNeedsAVaultChoice(t *testing.T) {
	e := newCreds(t)
	for _, args := range [][]string{{"status"}, {"items"}, {"fields", "github"}, {"run", "--env", "A=github/token", "--", "true"}} {
		e.want(1, "no vault chosen", args...)
	}
	if e.calls() != "" {
		t.Errorf("op ran before a vault was chosen: %s", e.calls())
	}
	e.want(0, "Private  (9 items)", "vaults")
	e.want(1, "no vault named", "use", "Nope")
	e.want(1, "use an ID: v3, v4", "use", "Twin")
	e.want(0, "saved Work for all projects", "use", "work")
}

func TestCredsProjectChoiceWins(t *testing.T) {
	e := newCreds(t)
	e.want(0, "Work", "use", "Work")
	e.want(0, "saved Private for this repository", "use", "Private", "--project")
	e.want(0, "but this repository still uses Private", "use", "Work")
	repo := e.proj
	e.proj = t.TempDir()
	e.want(0, "vault: Work (for all projects)", "status")
	e.want(1, "needs a Git repository", "use", "Private", "--project")
	e.proj = repo
	e.want(0, "vault: Work (for all projects)", "forget")
	e.want(1, "no choice of its own", "forget")
}

// Git refuses a repository that another user owns. That must not look like
// "no repository", which would switch vaults or save a secret unprotected.
func TestCredsStopsWhenGitFails(t *testing.T) {
	e := newCreds(t)
	e.run("use", "Work")
	e.extra = []string{"GIT_TEST_ASSUME_DIFFERENT_OWNER=1", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1"}
	e.want(1, "git failed", "status")
	e.want(1, "git failed", "file", "github/key.p8", "key.p8")
}

func TestCredsIgnoresTheRepositoryOfAHook(t *testing.T) {
	e := newCreds(t)
	e.run("use", "Work")
	other := newCreds(t)
	write(t, filepath.Join(other.proj, ".gitignore"), "*\n", 0o644)
	e.extra = []string{"GIT_DIR=" + filepath.Join(other.proj, ".git"), "GIT_WORK_TREE=" + other.proj}
	e.want(1, "Git would commit", "file", "github/key.p8", "key.p8")
}

func TestCredsRunKeepsMaskingAndTheServiceToken(t *testing.T) {
	e := newCreds(t)
	e.run("use", "Work")
	e.extra = []string{"OP_RUN_NO_MASKING=true", "OP_SERVICE_ACCOUNT_TOKEN=master"}
	e.want(0, "token: none", "run", "--env", "A=github/token", "--", "sh", "-c", "echo token: ${OP_SERVICE_ACCOUNT_TOKEN:-none}")
}

func TestCredsFailsCleanly(t *testing.T) {
	e := newCreds(t)
	e.run("use", "Work")
	write(t, filepath.Join(e.proj, "latin.env"), "A=\xff\n", 0o644)
	write(t, filepath.Join(e.proj, ".gitignore"), "latin.env\n", 0o644)
	for _, args := range [][]string{{"check", "--file", "."}, {"check", "--file", "latin.env"}, {"file", "github/key.p8", "latin.env/key"}} {
		if code, out := e.run(args...); code != 1 || strings.Contains(out, "Traceback") {
			t.Errorf("%v: exit %d:\n%s", args, code, out)
		}
	}
	write(t, filepath.Join(e.cfg, "onepassword-credentials", "config.json"), "[]", 0o644)
	e.want(1, "not a creds.py config", "status")
}

func TestCredsListsPathsNotValues(t *testing.T) {
	e := newCreds(t)
	e.run("use", "Work")
	e.want(0, "github  (api_credential, id i1)", "items", "GIT")
	for _, line := range []string{"github/token  (concealed, has a value)", "github/extra/f2  (string, has a value, named 'a/b')", "github/f4  (string, empty", "github/f5  (string, empty", "github/s2/token  (string, empty)", "github/notes  (string, empty)", "github/key.p8  (file)"} {
		e.want(0, line, "fields", "github")
	}
	e.want(0, "i1/token  (concealed", "fields", "i1")
	e.want(1, "not an option", "fields", "--", "--vault=Private")
	if !strings.Contains(e.calls(), "item get github --vault v1") {
		t.Errorf("fields did not stay in the chosen vault: %s", e.calls())
	}
}

func TestCredsRunPassesReferencesFromTheChosenVault(t *testing.T) {
	e := newCreds(t)
	e.run("use", "Work")
	write(t, filepath.Join(e.proj, "credentials.env"), "# needs\nTOKEN=github/token\n\nDB=\"staging db/password\"\n", 0o644)
	if code, out := e.run("run", "--env", "DB=db/password", "--", "sh", "-c", "exit 7"); code != 7 {
		t.Errorf("exit %d, want the command's own 7: %s", code, out)
	}
	for _, want := range []string{"TOKEN=op://v1/github/token", "DB=op://v1/db/password"} {
		if !strings.Contains(e.calls(), want) {
			t.Errorf("missing %s in %s", want, e.calls())
		}
	}
	e.extra = []string{"STRAY=op://v2/bank/password"}
	e.want(1, "unset these first, they point at 1Password outside this tool: STRAY", "run", "--", "true")
}

func TestCredsRefusesOtherVaultsAndPlainValues(t *testing.T) {
	e := newCreds(t)
	e.run("use", "Work")
	e.want(1, "without op://", "run", "--env", "A=op://Private/bank/password", "--", "true")
	e.want(1, "item/field", "run", "--env", "A="+secret, "--", "true")
	e.want(1, "after '?'", "run", "--env", "A=github/token?x=../y", "--", "true")
	e.want(1, "no credentials named", "run", "--", "true")
	e.want(1, "would change how op itself runs", "run", "--env", "PATH=a/b", "--", "true")
	for _, padding := range []string{"=", "=="} {
		if _, out := e.run("run", "--env", "c2VjcmV0"+padding, "--", "true"); strings.Contains(out, "c2VjcmV0") {
			t.Errorf("repeated a possible secret: %s", out)
		}
	}
	write(t, filepath.Join(e.proj, "credentials.env"), "A="+secret+"\n", 0o644)
	e.want(1, "credentials.env:1: A: a path must look like", "run", "--", "true")
}

func TestCredsCheck(t *testing.T) {
	e := newCreds(t)
	e.run("use", "Work")
	e.want(1, "does not exist", "check")
	write(t, filepath.Join(e.proj, "credentials.env"), "A=github/token?attribute=otp\n", 0o644)
	e.want(0, "ok       A", "check")
	if !strings.Contains(e.calls(), "op://v1/github/token?attribute=type") {
		t.Errorf("check fetched more than the type: %s", e.calls())
	}
	write(t, filepath.Join(e.proj, "credentials.env"), "A=github/token\nB=github/missing\n", 0o644)
	e.want(1, "missing  B: [ERROR] no such field", "check")
}

func TestCredsFileStaysOutOfGit(t *testing.T) {
	e := newCreds(t)
	e.run("use", "Work")
	dest := filepath.Join(e.proj, "secrets", "key.p8")
	e.want(1, "Git would commit", "file", "github/key.p8", "secrets/key.p8")
	if _, err := os.Stat(filepath.Dir(dest)); err == nil {
		t.Error("a refused file still made its folder")
	}
	write(t, filepath.Join(e.proj, ".gitignore"), "secrets/\n", 0o644)
	e.want(0, "delete it when the task is done", "file", "github/key.p8", "secrets/key.p8")
	info, err := os.Stat(dest)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("mode %v, err %v, want 0600", info, err)
	}
	e.want(1, "use --force", "file", "github/key.p8", "secrets/key.p8")
	e.want(0, "saved", "file", "github/key.p8", "secrets/key.p8", "--force")
}
