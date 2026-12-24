#!/bin/sh
# Runs Maestro flows on a local device and ends with one PASS or FAIL line.
# It fails when Maestro fails, when no flows ran, when a flow was skipped, or,
# on a full run, when a flow listed in the expected file did not run.
#
# Usage: run-local.sh [maestro test options...] [flow files or folders...]
#        With no flow files or folders it runs .maestro/, which is a full run.
#        Naming flows, or filtering by tag, is a partial run: the expected
#        list is not checked and the result line says PARTIAL.
# Env:   MAESTRO_OUT       output folder, default build/maestro. The script
#                          replaces only report.xml and artifacts/ in it.
#        MAESTRO_EXPECTED  expected flow names, one per line, default
#                          .maestro/expected-flows.txt; '#' lines are comments
# Record: a full run with --platform, from a git checkout with no uncommitted
#         changes, writes $MAESTRO_OUT/passed-<platform>.txt with the commit and
#         the flows that passed. If HEAD moves or the checkout changes during
#         the run, nothing is recorded. verify-pass.sh checks it before a release.
set -u

default=.maestro/
out=${MAESTRO_OUT:-build/maestro}
expected=${MAESTRO_EXPECTED:-.maestro/expected-flows.txt}
report="$out/report.xml"
artifacts="$out/artifacts"

fail() {
	echo "FAIL: $*"
	echo "      report: $report  artifacts: $artifacts"
	exit 1
}

# Find the flow arguments and tag filters among the maestro test options.
# Options that take a value as the next argument must skip that value.
paths=0
full=yes
skip=no
platform=""
prev=""
for a in "$@"; do
	if [ "$skip" = yes ]; then
		skip=no
		[ "$prev" = --platform ] || [ "$prev" = -p ] && platform=$a
		continue
	fi
	prev=$a
	case $a in
	--platform=*) platform=${a#--platform=} ;;
	--include-tags | --exclude-tags) full=no skip=yes ;;
	--include-tags=* | --exclude-tags=*) full=no ;;
	-e | --env | -p | --platform | --device | --udid | --config | --shard-split | --shard-all | \
		-s | --shards | --test-suite-name | --api-key | --api-url | --screen-size) skip=yes ;;
	-*) ;;
	*)
		paths=$((paths + 1))
		case $a in .maestro | .maestro/) ;; *) full=no ;; esac
		;;
	esac
done
[ "$paths" -gt 0 ] || set -- "$@" "$default"

command -v maestro >/dev/null 2>&1 || fail "maestro is not installed"

# The checkout is clean when git status, over the whole repository, lists
# nothing but this script's own output. A git error counts as not clean.
clean() {
	top=$(git rev-parse --show-toplevel 2>/dev/null) || return 1
	mkdir -p "$out" && abs=$(cd "$out" && pwd -P) && top=$(cd "$top" && pwd -P) || return 1
	case $abs/ in
	"$top"/*) changes=$(git -C "$top" status --porcelain -- . ":(exclude)${abs#"$top"/}") ;;
	*) changes=$(git -C "$top" status --porcelain) ;;
	esac || return 1
	[ -z "$changes" ]
}

record=""
case $platform in
'') ;;
*[!abcdefghijklmnopqrstuvwxyz]*) echo "note: --platform $platform is not a lowercase name such as ios or android, so a pass is not recorded" ;;
*) record="$out/passed-$platform.txt" ;;
esac

mkdir -p "$out"
rm -rf "$report" "$artifacts"
[ "$full" = yes ] && [ -n "$record" ] && rm -f "$record"
# The flows run on what is checked out now. Read it before they start, and
# record only if it is the same, and still clean, when they finish.
start_commit=$(git rev-parse HEAD 2>/dev/null) || start_commit=""
start_clean=no
clean && start_clean=yes
MAESTRO_CLI_NO_ANALYTICS=true MAESTRO_DISABLE_UPDATE_CHECK=true \
	maestro test --format junit --output "$report" \
	--debug-output "$artifacts" --flatten-debug-output "$@"
status=$?

[ -s "$report" ] || fail "no report was written, so no flows ran (maestro exit $status)"
ran=$(grep -o '<testcase ' "$report" | wc -l | tr -d ' ')
[ "$ran" -gt 0 ] || fail "the report lists no flows"
if grep -q '<skipped' "$report"; then
	fail "flows were skipped"
fi

if [ "$full" = yes ] && [ -f "$expected" ]; then
	missing=""
	while IFS= read -r name || [ -n "$name" ]; do
		case $name in '' | '#'*) continue ;; esac
		grep -qF "name=\"$name\"" "$report" || missing="$missing
      - $name"
	done <"$expected"
	[ -z "$missing" ] || fail "expected flows did not run:$missing"
fi

failed=$(grep -o '<failure' "$report" | wc -l | tr -d ' ')
[ "$status" -eq 0 ] || fail "$failed of $ran flows failed (maestro exit $status)"
if [ "$full" = yes ]; then
	if [ -z "$record" ]; then
		note="not recorded: pass --platform=ios or --platform=android to record it"
	elif [ -z "$start_commit" ]; then
		note="not recorded: not a git checkout"
	elif [ "$start_clean" != yes ]; then
		note="not recorded: the checkout had uncommitted changes when the flows started"
	elif [ "$(git rev-parse HEAD 2>/dev/null)" != "$start_commit" ]; then
		note="not recorded: HEAD moved from $start_commit during the run, so the flows did not run on the new commit"
	elif ! clean; then
		note="not recorded: the checkout changed during the run"
	elif {
		echo "commit $start_commit"
		echo "platform $platform"
		grep -o '<testcase [^>]*' "$report" | sed -n 's/.* name="\([^"]*\)".*/flow \1/p'
	} >"$record"; then
		note="recorded in $record"
	else
		rm -f "$record"
		note="not recorded: could not write $record"
	fi
	echo "PASS: $ran flows ran and passed ($note)"
else
	echo "PASS (PARTIAL): $ran flows ran and passed. This was not a full run and is not proof that the suite passes; run with no flow arguments for that."
fi
