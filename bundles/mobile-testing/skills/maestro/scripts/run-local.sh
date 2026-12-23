#!/bin/sh
# Runs Maestro flows on a local device and ends with one PASS or FAIL line.
# It fails when Maestro fails, when no flows ran, when a flow was skipped, or
# when a flow listed in the expected file did not run.
#
# Usage: run-local.sh [maestro test arguments...]    default: .maestro/
# Env:   MAESTRO_OUT       output folder, default build/maestro (emptied first)
#        MAESTRO_EXPECTED  expected flow names, one per line, default
#                          .maestro/expected-flows.txt; '#' lines are comments
set -u

out=${MAESTRO_OUT:-build/maestro}
expected=${MAESTRO_EXPECTED:-.maestro/expected-flows.txt}
report="$out/report.xml"

fail() {
	echo "FAIL: $*"
	echo "      report: $report  artifacts: $out/artifacts"
	exit 1
}

command -v maestro >/dev/null 2>&1 || fail "maestro is not installed"
[ $# -gt 0 ] || set -- .maestro/

rm -rf "$out"
mkdir -p "$out"
MAESTRO_CLI_NO_ANALYTICS=true MAESTRO_DISABLE_UPDATE_CHECK=true \
	maestro test --format junit --output "$report" \
	--debug-output "$out/artifacts" --flatten-debug-output "$@"
status=$?

[ -s "$report" ] || fail "no report was written, so no flows ran (maestro exit $status)"
ran=$(grep -o '<testcase ' "$report" | wc -l | tr -d ' ')
[ "$ran" -gt 0 ] || fail "the report lists no flows"
if grep -q '<skipped' "$report"; then
	fail "flows were skipped"
fi

if [ -f "$expected" ]; then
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
echo "PASS: $ran flows ran and passed"
