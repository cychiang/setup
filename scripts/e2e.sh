#!/bin/sh
set -eu

ROOT=$(cd "$(dirname "$0")/.." && pwd)
WORK=$(mktemp -d)
trap 'rm -rf "$WORK"' EXIT
export SETUP_HOME="$WORK/home"
SETUP="$WORK/setup"

pass() { printf 'ok   %s\n' "$1"; }
fail() { printf 'FAIL %s\n' "$1" >&2; exit 1; }

expect_code() {
	want=$1; label=$2; shift 2
	set +e
	"$@" >"$WORK/out.txt" 2>&1
	got=$?
	set -e
	[ "$got" -eq "$want" ] || { cat "$WORK/out.txt" >&2; fail "$label: exit $got, want $want"; }
	pass "$label (exit $want)"
}

cd "$ROOT"
go build -trimpath -o "$SETUP" ./cmd/setup || fail "build binary"
pass "build binary"

PINS=$(cat bundles/sources.lock)
ALL=$(for f in bundles/*/bundle.yaml; do basename "$(dirname "$f")"; done)
ALL_CSV=$(echo $ALL | tr ' ' ',')
HEADINGS=$(cat bundles/*/instructions/*.md | sed -n 's/^## //p')
NB=$(echo "$ALL" | wc -w | tr -d ' ')
NH=$(echo "$HEADINGS" | wc -l | tr -d ' ')
expect_code 0 "bundle check" "$SETUP" bundle check

mkdir "$WORK/A" "$WORK/B"
"$SETUP" bundle release --out "$WORK/A" --allow-missing-scanners >"$WORK/out.txt" 2>&1 \
	|| { cat "$WORK/out.txt" >&2; fail "release all bundles"; }
[ "$(grep -c ': built ' "$WORK/out.txt")" -eq "$NB" ] || { cat "$WORK/out.txt" >&2; fail "release should build all $NB bundles"; }
pass "release all $NB bundles in one command"
"$SETUP" bundle release base finance --out "$WORK/B" --allow-missing-scanners >"$WORK/out.txt" 2>&1 \
	|| { cat "$WORK/out.txt" >&2; fail "re-release base and finance"; }
n=0
for f in "$WORK"/B/*; do
	cmp "$f" "$WORK/A/$(basename "$f")" || fail "archive $(basename "$f") differs between releases"
	n=$((n + 1))
done
[ "$n" -ge 2 ] || fail "expected archives in B, found $n"
pass "base and finance archives byte-identical across releases ($n files)"

PROJ="$WORK/proj"
mkdir "$PROJ"
git -C "$PROJ" init -q
printf 'my own line\n' >"$PROJ/AGENTS.md"
cd "$PROJ"
expect_code 0 "init" "$SETUP" init --bundles "$ALL_CSV" --catalog "$WORK/A" --yes

grep -q '^my own line$' AGENTS.md || fail "user line lost from AGENTS.md"
pass "user line survives in AGENTS.md"
[ "$(grep -c '^<!-- setup:begin' AGENTS.md)" -eq 1 ] || fail "AGENTS.md should hold exactly one setup:begin"
[ "$(grep -c '^<!-- setup:end' AGENTS.md)" -eq 1 ] || fail "AGENTS.md should hold exactly one setup:end"
echo "$HEADINGS" | while read -r h; do
	grep -q "^## $h\$" AGENTS.md || fail "AGENTS.md lacks the $h heading"
done
grep -q '^@AGENTS.md$' CLAUDE.md || fail "CLAUDE.md lacks the @AGENTS.md import"
[ "$(cat CLAUDE.md)" = "@AGENTS.md" ] || fail "CLAUDE.md should hold only the import"
! grep -q 'setup:begin finance' CLAUDE.md || fail "CLAUDE.md repeats a bundle block"
pass "AGENTS.md has one managed block with all $NH bundle headings, CLAUDE.md only the import"
SKILLS=$("$SETUP" list --json --catalog "$WORK/A" | python3 -c 'import json,sys; print("\n".join(s for b in json.load(sys.stdin) for s in b["skills"]))')
NS=$(echo "$SKILLS" | wc -l | tr -d ' ')
[ "$NS" -gt 10 ] || fail "catalog lists only $NS skills"
for s in $SKILLS; do
	[ -f ".agents/skills/$s/SKILL.md" ] || fail ".agents/skills/$s/SKILL.md missing"
	[ -L ".claude/skills/$s" ] || fail ".claude/skills/$s is not a symlink"
	[ "$(readlink ".claude/skills/$s")" = "../../.agents/skills/$s" ] || fail ".claude/skills/$s points to $(readlink ".claude/skills/$s")"
	[ -f ".claude/skills/$s/SKILL.md" ] || fail ".claude/skills/$s/SKILL.md does not resolve through the link"
done
count=$(find .agents/skills -mindepth 1 -maxdepth 1 -type d | wc -l | tr -d ' ')
[ "$count" -eq "$NS" ] || fail ".agents/skills has $count skills, want $NS"
count=$(find .claude/skills -mindepth 1 -maxdepth 1 -type l | wc -l | tr -d ' ')
[ "$count" -eq "$NS" ] || fail ".claude/skills has $count links, want $NS"
[ -z "$(find .claude/skills -type f)" ] || fail "regular files under .claude/skills: $(find .claude/skills -type f)"
pass ".agents/skills holds $NS real skills and .claude/skills holds $NS links to them, no regular files"

expect_code 0 "check after init" "$SETUP" check
expect_code 0 "list" "$SETUP" list --json
grep -q '"installed": true' "$WORK/out.txt" || fail "list does not mark installed bundles"
pass "list marks installed bundles"

find . -path ./.git -prune -o -type f -exec touch -t 200001010000 {} +
touch -t 200001010001 "$WORK/marker"
expect_code 0 "rerun init" "$SETUP" init --bundles "$ALL_CSV" --catalog "$WORK/A" --yes
touched=$(find . -path ./.git -prune -o -type f -newer "$WORK/marker" -print)
[ -z "$touched" ] || fail "rerun init touched: $touched"
pass "rerun init changed no file mtimes"

DRIFTED=.agents/skills/money-precision/SKILL.md
printf '\nlocal edit\n' >>.claude/skills/money-precision/SKILL.md
expect_code 1 "check detects drift" "$SETUP" check
grep -q "$DRIFTED" "$WORK/out.txt" || { cat "$WORK/out.txt" >&2; fail "check output does not name $DRIFTED"; }
pass "check names $DRIFTED"

expect_code 1 "update refuses without --force" "$SETUP" update
expect_code 0 "update --force" "$SETUP" update --force
expect_code 0 "check after update --force" "$SETUP" check

# Dev mode runs against a copy of the catalog, so the real bundles/ is never touched.
cd "$ROOT"
DEVCAT="$WORK/devcat"
cp -R bundles "$DEVCAT"
DEVPROJ="$WORK/devproj"
mkdir "$DEVPROJ"
git -C "$DEVPROJ" init -q
cd "$DEVPROJ"
expect_code 0 "dev init from a source catalog" "$SETUP" init --bundles "$ALL_CSV" --catalog "$DEVCAT" --yes
grep -q '^setup.local.yaml$' .gitignore || fail "setup.local.yaml is not gitignored"
! grep -q "$WORK" setup.yaml setup.lock || fail "setup.yaml or setup.lock leaks a local path"
pass "dev link stays out of setup.yaml and setup.lock"
expect_code 1 "check fails while dev linked" "$SETUP" check
printf '\ndev edit\n' >>"$DEVCAT/finance/skills/money-precision/SKILL.md"
expect_code 0 "dev update" "$SETUP" update
grep -q 'dev edit' .claude/skills/money-precision/SKILL.md || fail "dev update did not pick up the catalog edit"
pass "dev update shows the catalog edit"
expect_code 0 "unlink to the released dist" "$SETUP" unlink --catalog "$WORK/A"
[ ! -e setup.local.yaml ] || fail "unlink left setup.local.yaml"
expect_code 0 "check after unlink" "$SETUP" check

[ "$(cat "$ROOT/bundles/sources.lock")" = "$PINS" ] || fail "e2e changed bundles/sources.lock"
pass "sources.lock unchanged (pinned commits are fetched on demand)"
