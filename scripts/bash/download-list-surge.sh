#!/usr/bin/env bash
set -euo pipefail

# The release workflow only builds the other tools
if [[ ! -x ./extract-surge ]]; then
  echo "Building GeoSite Extract-Surge..."
  go build -trimpath -o ./extract-surge ./tool/surgeextract/main.go
fi

echo "Downloading Sukka's rulesets..."
ruleset_dir=./temp/surge-ruleset
for attempt in 1 2 3; do
  rm -rf "$ruleset_dir"
  if git clone --quiet --depth 1 --filter=blob:none --sparse https://github.com/SukkaLab/ruleset.skk.moe.git "$ruleset_dir" &&
    git -C "$ruleset_dir" sparse-checkout set List/domainset List/non_ip; then
    break
  fi
  if ((attempt == 3)); then
    echo "Failed to download Sukka's rulesets" >&2
    exit 1
  fi
  sleep $((attempt * 10))
done
echo "Ruleset source: SukkaLab/ruleset.skk.moe@$(git -C "$ruleset_dir" rev-parse HEAD)"
./extract-surge --inputdir "$ruleset_dir/List" --outputdir ./data/exp/
