#!/usr/bin/env bash
# Merge SukkaW/Surge domain lists into the matching categories of ./data/std and ./data/exp.
# Mapping: ./tasks/sukka.json. Any failure aborts the build, so that no incomplete data is published.
set -euo pipefail

fetch() { # <repo url> <dir> <path>...
  local url="$1" dir="$2"
  shift 2
  rm -rf "$dir"
  for attempt in 1 2 3; do
    if git clone --quiet --depth 1 --filter=blob:none --sparse "$url" "$dir" \
      && git -C "$dir" sparse-checkout set "$@"; then
      return 0
    fi
    rm -rf "$dir"
    sleep $((attempt * 5))
  done
  echo "Failed to fetch $url" >&2
  return 1
}

echo "Downloading SukkaW/Surge lists..."
fetch https://github.com/SukkaLab/ruleset.skk.moe.git ./temp/sukka-ruleset List
fetch https://github.com/SukkaW/Surge.git ./temp/sukka-source Source

[ -x ./merge-sukka ] || go build -o ./merge-sukka ./tool/sukkamerge
for edition in std exp; do
  echo "Merging SukkaW/Surge lists into ${edition}..."
  ./merge-sukka --datapath "./data/${edition}" --listpath ./temp/sukka-ruleset/List \
    --sourcepath ./temp/sukka-source/Source --config ./tasks/sukka.json
done
