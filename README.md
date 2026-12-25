# GeoSite

English | [简体中文](./README_zh-Hans.md) | [Русский](./README_ru-RU.md) | [فارسی](./README_fa-IR.md)

This repository builds GeoSite data packages that conform to the standard GeoSite semantics, using the original domain classification data from [v2fly/domain-list-community](https://github.com/v2fly/domain-list-community) as its upstream baseline. The build process uses a ported version of the standard data encoder included in `v2fly/domain-list-community`, augmenting the original domain classification data with additional datasets from selected sources.

## Design Philosophy

The accuracy and coverage of GeoSite data affect the effectiveness of domain-based traffic routing. The semantic design of GeoSite data also plays a role in determining routing outcomes. Accordingly, this repository uses the data encoder ported from `v2fly/domain-list-community` to encode and build the relevant domain categories, preserving semantic integrity to the greatest extent possible while maintaining full compatibility with upstream changes.

On top of implementing the complete upstream domain classification dataset, this repository incorporates additional practical domain lists and transforms them into datasets that conform to GeoSite semantics. These additional lists serve as a supplementary layer of coverage beyond the upstream dataset.

To balance dataset completeness against the size of the encoded artifacts, this repository provides two builds: the standard edition (`geosite.dat`) and the expanded edition (`geosite-expand.dat`). For tracking and verification purposes, a separate verification build (`validation.dat`) is also provided. This build can be regarded as a mirror build of upstream data only, intended to verify that the encoding and build tooling remains consistent with upstream behavior.

## Data Contents

The verification build (`validation.dat`) contains only data sourced from `v2fly/domain-list-community`.

### Standard Edition: `geosite.dat`

| Entry | Description | Included In | Includes | Notes |
|---|---|---|---|---|
| Data indices matching `domain-list-community` | Complete dataset from `v2fly/domain-list-community` | | | No modifications or adjustments have been made to the corresponding data indices. |
| `gfwlist-cn` | Data sourced from GFWList, converted into GeoSite-compatible semantics by `abpextract` | `blocked-in-cn` | | |
| `iran-hosted-domains-lite` | A validated set of domains inside Iran, sourced from `Chocolate4U/Iran-v2ray-rules` | `located-in-ir` | | Matches `category-ir` in `Chocolate4U/Iran-v2ray-rules`. |
| `dynx-antiban-domains` | MrDevAnony/DynX-AntiBan-Domains | `blocked-in-ir` | | |
| `iran-sanctioned-domains` | armanlife/iran-sanctioned-domains | `blocked-in-ir` | | |
| `available-only-in-ru` | Domains available exclusively within Russia, sourced from `runetfreedom/russia-domains-list` | `located-in-ru` | | Matches `ru-available-only-inside` in `russia-blocked-geosite` and `russia-v2ray-rules-dat`. |
| `refilter` | Complete domain list from Re:filter | `blocked-in-ru` | | |
| `refilter-community` | List of domains restricted access from Russian IP from Re:filter | `blocked-in-ru` | | |
| `antifilter-list-community` | Domain list from the community edition of Antifilter.Download | `blocked-in-ru` | | Matches `antifilter-download-community` in `russia-blocked-geosite` and `russia-v2ray-rules-dat`. |
| `blocked-in-cn` | Mainland China blacklist | | `gfwlist-cn` | |
| `blocked-in-ir` | Iran blacklist | | `dynx-antiban-domains`, `iran-sanctioned-domains` | |
| `blocked-in-ru` | Russia blacklist | | `refilter`, `refilter-community`, `antifilter-list-community` | Matches `ru-blocked` in `russia-blocked-geosite` and `russia-v2ray-rules-dat`. |
| `located-in-cn` | Mainland China whitelist | | `tld-cn` `geolocation:cn` | |
| `located-in-ir` | Iran whitelist | | `category-ir` `iran-hosted-domains-lite` | |
| `located-in-ru` | Russia whitelist | | `category-ru` `available-only-in-ru` | |

### Expanded Edition: `geosite-expand.dat`

| Entry | Description | Included In | Includes | Notes |
|---|---|---|---|---|
| Data indices matching `domain-list-community` | Complete dataset from `v2fly/domain-list-community` | | | Unmodified, except for the five categories extended with Sukka's Ruleset and the categories that include them (see below). |
| `gfwlist-cn` | Data sourced from GFWList, converted into GeoSite-compatible semantics by `abpextract` | `blocked-in-cn`, `blocked-in-cn-expand` | | |
| `dnsmasq-china-list` | Mainland China domain data from `felixonmars/dnsmasq-china-list`, converted into a domain list by `dnsmasqextract` | `located-in-cn-expand` | | Not recommended for simultaneous use with `cn`, `tld-cn`, or `geosite-cn`. |
| `greatfire-list-cn` | Data sourced from GreatFire.org and converted by `Loyalsoldier/cn-blocked-domain` | `blocked-in-cn-expand` | | |
| `iran-hosted-domains-lite` | A validated set of domains inside Iran, sourced from `Chocolate4U/Iran-v2ray-rules` | `located-in-ir`, `located-in-ir-expand` | | Matches `category-ir` in `Chocolate4U/Iran-v2ray-rules`. |
| `iran-hosted-domains` | A set of domains inside Iran, sourced from Iran Hosted Domains | `located-in-ir-expand` | | Matches `ir` in `Chocolate4U/Iran-v2ray-rules`. |
| `dynx-antiban-domains` | MrDevAnony/DynX-AntiBan-Domains | `blocked-in-ir`, `blocked-in-ir-expand` | | |
| `iran-sanctioned-domains` | armanlife/iran-sanctioned-domains | `blocked-in-ir`, `blocked-in-ir-expand` | | |
| `iran-blocked-domains` | armanlife/iran-blocked-domains | `blocked-in-ir-expand` | | |
| `available-only-in-ru` | Domains available exclusively within Russia, sourced from `runetfreedom/russia-domains-list` | `located-in-ru` | | Matches `ru-available-only-inside` in `russia-blocked-geosite` and `russia-v2ray-rules-dat`. |
| `refilter` | Complete domain list from Re:filter | `blocked-in-ru`, `blocked-in-ru-expand` | | |
| `refilter-community` | List of domains restricted access from Russian IP from Re:filter | `blocked-in-ru`, `blocked-in-ru-expand` | | |
| `antifilter-list-community` | Domain list from the community edition of Antifilter.Download | `blocked-in-ru`, `blocked-in-ru-expand` | | Matches `antifilter-download-community` in `russia-blocked-geosite` and `russia-v2ray-rules-dat`. |
| `antifilter-list-full` | Domain list from Antifilter.Download | `blocked-in-ru-expand` | | Matches `antifilter-download` in `russia-blocked-geosite` and `russia-v2ray-rules-dat`. Excessive record count; use with caution. |
| `blocked-in-cn` | Mainland China blacklist | `blocked-in-cn-expand` | `gfwlist-cn` | |
| `blocked-in-cn-expand` | Expanded mainland China blacklist | | `blocked-in-cn`, `greatfire-list-cn` | |
| `blocked-in-ir` | Iran blacklist | `blocked-in-ir-expand` | `dynx-antiban-domains`, `iran-sanctioned-domains` | |
| `blocked-in-ir-expand` | Expanded Iran blacklist | | `blocked-in-ir`, `iran-blocked-domains` | |
| `blocked-in-ru` | Russia blacklist | `blocked-in-ru-expand` | `refilter`, `refilter-community`, `antifilter-list-community` | Matches `ru-blocked` in `russia-blocked-geosite` and `russia-v2ray-rules-dat`. |
| `blocked-in-ru-expand` | Expanded Russia blacklist | | `blocked-in-ru`, `antifilter-list-full` | Matches `ru-blocked-all` in `russia-blocked-geosite` and `russia-v2ray-rules-dat`. Excessive record count; use with caution. |
| `located-in-cn` | Mainland China whitelist | `located-in-cn-expand` | `tld-cn`, `geolocation:cn` | |
| `located-in-cn-expand` | Expanded mainland China whitelist | | `located-in-cn`, `dnsmasq-china-list` | |
| `located-in-ir` | Iran whitelist | `located-in-ir-expand` | `category-ir`, `iran-hosted-domains-lite` | |
| `located-in-ir-expand` | Expanded Iran whitelist | | `located-in-ir`, `iran-hosted-domains` | |
| `located-in-ru` | Russia whitelist | | `category-ru`, `available-only-in-ru` | |

#### Categories from Sukka's Ruleset

The expanded edition also contains the categories below, converted by `surgeextract` from [Sukka's Ruleset](https://github.com/SukkaW/Surge). The standard edition does not contain them. Rules that GeoSite cannot express, such as IP, process name, User-Agent and URL rules, are left out.

| Entry | Description |
|---|---|
| `reject` | Ads, trackers and malware |
| `reject-extra` | Additional blocklist, to be used together with `reject` |
| `reject-phishing` | Phishing sites |
| `sogouinput` | Data collection by Sogou Input; blocking it breaks account sync and dictionary updates |
| `cdn` | Static asset CDNs and object storage |
| `stream` | All streaming services |
| `stream-us` `stream-eu` `stream-jp` `stream-kr` `stream-hk` `stream-tw` `stream-biliintl` | Streaming services by region; a few rules of `stream-tw` are not in `stream` |
| `ai` | AI services |
| `apple-cdn` `apple-cn` `apple-services` | Apple CDN in mainland China, Apple services operated in mainland China, other Apple services |
| `icloud-private-relay` | iCloud Private Relay |
| `microsoft-cdn` | Microsoft CDN in mainland China |
| `neteasemusic` | NetEase Cloud Music |
| `download` `game-download` | Software, system and game downloads |
| `lan` | LAN domains |
| `domestic` `domestic-cdn` | Common services and CDNs in mainland China |
| `direct` | Services that should always be connected directly |
| `global` | Common services outside mainland China, including about 100 whole top-level domains |
| `speedtest` `microsoft` `telegram` `apple-intelligence` `gitlab` | Same as upstream, with the rules from Sukka's Ruleset added. Upstream categories that include them, such as `geolocation-!cn`, grow accordingly |

Place `domestic` before `global`, otherwise domains such as `jd.hk` match a top-level domain in `global`.

These categories are also available on their own, for use alongside the standard edition: `delta-reject.dat` contains `reject`, `reject-extra` and `reject-phishing`; `delta-service.dat` contains the rest.

#### Using them with Remnawave

With Remnawave Node 3.1.0 or later, merge the following into the Config Profile. The node downloads missing files before starting Xray, and Xray then updates them on schedule. Replace the outbound tags with your own.

```json
{
  "geodata": {
    "cron": "30 4 * * *",
    "assets": [
      {
        "url": "https://raw.githubusercontent.com/tailscale-lan/Xray-rules-dat/release/geosite/delta/delta-reject.dat",
        "file": "delta-reject.dat"
      },
      {
        "url": "https://raw.githubusercontent.com/tailscale-lan/Xray-rules-dat/release/geosite/delta/delta-service.dat",
        "file": "delta-service.dat"
      }
    ]
  },
  "routing": {
    "rules": [
      { "domain": ["ext:delta-reject.dat:reject"], "outboundTag": "BLOCK" },
      { "domain": ["ext:delta-service.dat:ai", "ext:delta-service.dat:stream"], "outboundTag": "DIRECT" }
    ]
  }
}
```

Use the `.dat` URLs here, not `.dat.gz`: the first download is not decompressed. It must also finish within 15 seconds per file, otherwise Xray fails to start.

On slower nodes, or to use every category of the expanded edition, download the file on the host and mount it instead. Decompress it first, mount only this file rather than the whole directory, and restart the container after each update.

```sh
curl -fL --retry 3 -o geosite-expand.dat.gz https://raw.githubusercontent.com/tailscale-lan/Xray-rules-dat/release/geosite/geosite-expand.dat.gz
gzip -df geosite-expand.dat.gz
```

```yaml
services:
  remnanode:
    volumes:
      - './geosite-expand.dat:/usr/local/share/xray/geosite-expand.dat:ro'
```

Then reference it as `ext:geosite-expand.dat:reject`. Every node that uses the Config Profile needs the file before the rules are added.

## Build

Prepare a `./data` directory at the repository root. This directory must contain the source classification files after conversion and sanitization.

The `./predata/std` and `./predata/exp` directories contain the supplemental indices for the standard and expanded editions, respectively. To enable these additional indices, copy the relevant files into `./data`. A corresponding domain category must already exist in the data directory for its supplemental index to be applicable.

Then execute the following command to generate the encoded `geosite.dat` artifact in the current directory:

```sh
go run ./main.go --datapath ./data --outputname geosite.dat --outputdir ./
```

``` sh
go run ./main.go --datapath ./data --datprofile ./tasks/standard.json --outputdir ./
go run ./main.go --datapath ./data --datprofile ./tasks/expand.json --outputdir ./
```

## License

- [MIT](./LICENSE-inherited): The data encoder and data exporter ported from `v2fly`.
- [MIT](./LICENSE): The additional utilities provided by this repository.
  - `abpextract`: Converts text lists encoded using basic Adblock Plus rules into datasets conforming to GeoSite's standard rules and semantics.
  - `dnsmasqextract`: Converts text lists encoded using DNSMasq rules into domain datasets conforming to GeoSite's standard rules.
  - `sanitizer`: Sanitizes and transforms domain datasets containing entries that do not conform to GeoSite's standard rules, bringing them into compliance.
  - `surgeextract`: Converts Surge rulesets into datasets conforming to GeoSite's standard rules.
- [AGPL-3.0](./LICENSE-SukkaW): The data from Sukka's Ruleset contained in `geosite-expand.dat`, `delta-reject.dat` and `delta-service.dat`. Corresponding source: [SukkaW/Surge](https://github.com/SukkaW/Surge) and this repository.

## Acknowledgments

- This project ports the data encoder and data exporter from [`v2fly/domain-list-community@e449533`](https://github.com/v2fly/domain-list-community/commit/e449533a4ab2c00716e351f13b592153b39a5618).
- [Domain List Community](https://github.com/v2fly/domain-list-community)
- [Antifilter](https://antifilter.download/)
- [Antifilter.Download Community Edition](https://community.antifilter.download/)
- [Loyalsoldier/cn-blocked-domain](https://github.com/Loyalsoldier/cn-blocked-domain)
- [felixonmars/dnsmasq-china-list](https://github.com/felixonmars/dnsmasq-china-list)
- [DynX-AntiBan-Domains](https://github.com/MrDevAnony/DynX-AntiBan-Domains)
- [GFWList](https://github.com/gfwlist/gfwlist)
- [Iran Hosted Domains](https://github.com/bootmortis/iran-hosted-domains)
- [Chocolate4U/Iran-v2ray-rules](https://github.com/Chocolate4U/Iran-v2ray-rules)
- [List of Blocked Domains in Iran](https://github.com/armanlife/iran-blocked-domains)
- [List of sanctioned domains for Iran](https://github.com/armanlife/iran-sanctioned-domains)
- [Re:filter](https://github.com/1andrevich/Re-filter-lists)
- [runetfreedom/russia-domains-list](https://github.com/runetfreedom/russia-domains-list)
- [Sukka Ruleset](https://github.com/SukkaW/Surge)
