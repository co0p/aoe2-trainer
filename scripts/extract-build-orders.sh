#!/bin/sh
# Re-extracts every build order in resources/ from the sourceUrl it was saved from.
set -eu

cd "$(dirname "$0")/.."

for file in resources/*.json; do
	url=$(sed -n 's/^  "sourceUrl": "\(.*\)",\{0,1\}$/\1/p' "$file" | head -n 1)
	if [ -z "$url" ]; then
		echo "skip $file: no sourceUrl" >&2
		continue
	fi
	echo "extracting $url"
	./bin/build-order-extract "$url"
done
