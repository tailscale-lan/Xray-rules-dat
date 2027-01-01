Write-Host "Downloading GFWList..."
Invoke-WebRequest -Uri "https://raw.githubusercontent.com/gfwlist/gfwlist/refs/heads/master/list.txt" -OutFile ".\temp\pre-gfwlist-cn"
.\extract-abp.exe --inputpath ".\temp\pre-gfwlist-cn" --outputname "gfwlist-cn" --outputdir ".\data\std\"
.\extract-abp.exe --inputpath ".\temp\pre-gfwlist-cn" --outputname "gfwlist-cn" --outputdir ".\data\exp\"
Write-Host "Downloading dnsmasq-china-list..."
Invoke-WebRequest -Uri "https://raw.githubusercontent.com/felixonmars/dnsmasq-china-list/refs/heads/master/accelerated-domains.china.conf" -OutFile ".\temp\pre-acc-cn"
.\extract-dnsmasq.exe --inputpath ".\temp\pre-acc-cn" --outputname "dnsmasq-china-list" --outputdir ".\data\exp\"
Write-Host "Downloading GreatFire.org List..."
Invoke-WebRequest -Uri "https://raw.githubusercontent.com/Loyalsoldier/cn-blocked-domain/refs/heads/release/domains.txt" -OutFile ".\temp\pre-greatfire-list-cn"
.\sanitize.exe --inputpath ".\temp\pre-greatfire-list-cn" --outputname "greatfire-list-cn" --outputdir ".\data\exp\"
Write-Host "Merging SukkaW/Surge lists..."
git clone --quiet --depth 1 "https://github.com/SukkaLab/ruleset.skk.moe.git" ".\temp\sukka-ruleset"
if ($LASTEXITCODE -ne 0) { exit 1 }
git clone --quiet --depth 1 "https://github.com/SukkaW/Surge.git" ".\temp\sukka-source"
if ($LASTEXITCODE -ne 0) { exit 1 }
foreach ($edition in "std", "exp") {
    .\merge-sukka.exe --datapath ".\data\$edition" --listpath ".\temp\sukka-ruleset\List" --sourcepath ".\temp\sukka-source\Source" --config ".\tasks\sukka.json"
    if ($LASTEXITCODE -ne 0) { exit 1 }
}
