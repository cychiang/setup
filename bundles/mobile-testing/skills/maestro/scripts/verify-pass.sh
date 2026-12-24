#!/bin/sh
# Checks that the end-to-end flows passed on exactly this commit, on each
# platform named, before a release. Ends with one PASS or FAIL line.
#
# Usage: verify-pass.sh <platform>...      for example: verify-pass.sh ios android
# Env:   MAESTRO_OUT       folder with the passed-<platform>.txt records that
#                          run-local.sh writes, default build/maestro
#        MAESTRO_EXPECTED  expected flow names, default .maestro/expected-flows.txt
set -u

out=${MAESTRO_OUT:-build/maestro}
expected=${MAESTRO_EXPECTED:-.maestro/expected-flows.txt}

fail() {
	echo "FAIL: $*"
	exit 1
}

[ $# -gt 0 ] || fail "name the platforms to verify, for example: verify-pass.sh ios android"
head=$(git rev-parse HEAD 2>/dev/null) || fail "not a git checkout"
top=$(git rev-parse --show-toplevel) || fail "not a git checkout"
top=$(cd "$top" && pwd -P)
abs=$(cd "$out" 2>/dev/null && pwd -P) || abs=""
case $abs/ in
"$top"/?*) changes=$(git -C "$top" status --porcelain -- . ":(exclude)${abs#"$top"/}") ;;
*) changes=$(git -C "$top" status --porcelain) ;;
esac || fail "git status failed, so uncommitted changes can't be ruled out"
[ -z "$changes" ] ||
	fail "the checkout has uncommitted changes, so it is not the commit the flows passed on"

for platform in "$@"; do
	record="$out/passed-$platform.txt"
	[ -f "$record" ] || fail "$platform: no recorded pass ($record); run a full run with --platform=$platform"
	[ "$(sed -n 's/^platform //p' "$record")" = "$platform" ] || fail "$platform: $record is not a record for $platform"
	commit=$(sed -n 's/^commit //p' "$record")
	[ "$commit" = "$head" ] || fail "$platform: flows passed on ${commit:-no commit}, but HEAD is $head"
	grep -q '^flow ' "$record" || fail "$platform: the record lists no flows"
	[ -f "$expected" ] || fail "no expected flow list ($expected), so missing flows can't be ruled out"
	while IFS= read -r name || [ -n "$name" ]; do
		case $name in '' | '#'*) continue ;; esac
		grep -qxF "flow $name" "$record" || fail "$platform: expected flow '$name' did not pass on this commit"
	done <"$expected"
done
echo "PASS: flows passed on $head for: $*"
