$ErrorActionPreference = "Stop"

Write-Host "Downloading Sukka's rulesets..."
$RulesetDir = ".\temp\surge-ruleset"
if (Test-Path $RulesetDir) { Remove-Item $RulesetDir -Recurse -Force }
git clone --quiet --depth 1 --filter=blob:none --sparse "https://github.com/SukkaLab/ruleset.skk.moe.git" $RulesetDir
if ($LASTEXITCODE -ne 0) { throw "Failed to download Sukka's rulesets" }
git -C $RulesetDir sparse-checkout set List/domainset List/non_ip
if ($LASTEXITCODE -ne 0) { throw "Failed to check out Sukka's rulesets" }
Write-Host "Ruleset source: SukkaLab/ruleset.skk.moe@$(git -C $RulesetDir rev-parse HEAD)"
.\extract-surge.exe --inputdir "$RulesetDir\List" --outputdir ".\data\exp\"
if ($LASTEXITCODE -ne 0) { throw "Failed to convert Sukka's rulesets" }
