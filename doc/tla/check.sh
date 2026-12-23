#!/bin/bash
# Checks every configuration with TLC and compares the result with the expected one.
# Usage: TLA2TOOLS=/path/to/tla2tools.jar ./check.sh
set -u
cd "$(dirname "$0")" || exit 1
: "${TLA2TOOLS:?set TLA2TOOLS to the path of tla2tools.jar}"

metadir=$(mktemp -d)
trap 'rm -rf "$metadir"' EXIT

status=0
while read -r config expected; do
	output=$(java -XX:+UseParallelGC -cp "$TLA2TOOLS" tlc2.TLC -workers auto \
		-metadir "$metadir/$config" -config "$config.cfg" SchemaCache.tla 2>&1)
	case "$output" in
	*"No error has been found"*) actual=pass ;;
	*"Invariant NoStaleWrite is violated"*) actual=NoStaleWrite ;;
	*"Invariant NoOrphan is violated"*) actual=NoOrphan ;;
	*"Invariant CacheSettles is violated"*) actual=CacheSettles ;;
	*) actual=error ;;
	esac
	states=$(grep -Eo '[0-9,]+ distinct states' <<<"$output" | tail -1)
	result=ok
	if [ "$actual" != "$expected" ]; then
		result=UNEXPECTED
		status=1
		echo "$output"
	fi
	printf '%-24s %-12s %-26s %s\n' "$config" "$actual" "$states" "$result"
done <<'CONFIGS'
current-write NoStaleWrite
current-late-fill CacheSettles
current-aborted-create CacheSettles
nocache-write NoStaleWrite
validate-two-txn-drop NoOrphan
validate-no-conflicts NoStaleWrite
validate pass
validate-3nodes pass
CONFIGS
exit $status
