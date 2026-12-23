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
for a in "$@"; do
	if [ "$skip" = yes ]; then
		skip=no
		continue
	fi
	case $a in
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

mkdir -p "$out"
rm -rf "$report" "$artifacts"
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
	echo "PASS: $ran flows ran and passed"
else
	echo "PASS (PARTIAL): $ran flows ran and passed. This was not a full run and is not proof that the suite passes; run with no flow arguments for that."
fi
