# GeoSite

[English](./README.md) | 简体中文 | [Русский](./README_ru-RU.md) | [فارسی](./README_fa-IR.md)

本仓库基于 [v2fly/domain-list-community](https://github.com/v2fly/domain-list-community) 仓库中的原始域名分类数据，使用基于 v2fly/domain-list-community 包含的标准数据编码器移植的编码器，在原有域名分类数据的基础上通过增补特定数据源的方式，构建符合标准语义的 GeoSite 数据包。

## 设计理念

GeoSite 数据的精准程度与覆盖程度，会对基于域名的分流效果带来影响，而 GeoSite 的语义设计也会对此存在影响。因此，本仓库采用由 v2fly/domain-list-community 移植的数据编码器对相关数据分类进行编码构建，以最大程度上在保证数据语义完整的同时，能完整跟进上游更改。

同时，在完整实现原有上游域名分类数据的基础上，引入附加的实用域名分类表，并且将引入的额外域名表转换成合乎 GeoSite 语义的数据。这些新引入的域名分类表可以视为在上游数据之外的另一层补充和扩充。

考虑到数据集在完备程度和编码后体积之间的平衡，本仓库将编码后的数据包分为两个版本：标准版（geosite.dat）和扩展版（geosite-expand.dat）。另外为了便于跟踪以保证编码构建工具与上游行为保持一致，另有可以视为仅对上游的数据进行镜像构建的验证版本（validation.dat）。

## 数据内容

验证版本（validation.dat）仅包含来自 v2fly/domain-list-community 的数据。

### 标准版 geosite.dat

| 内容 | 描述 | 包含于 | 包含 | 备注 |
|----|----|----|----|----|
| 与 domain-list-community 一致的数据索引 | 来自 v2fly/domain-list-community 的完整数据 | | | 未对相关数据索引进行改动或调整 |
| `gfwlist-cn` | 来自 GFWList 的数据，经过 abpextract 转换为 GeoSite 语义 | `blocked-in-cn` | | |
| `iran-hosted-domains-lite` | 来自 Chocolate4U/Iran-v2ray-rules 中经过有效性检查的用于绕过伊朗境内的域名集合 | `located-in-ir` | | 与 Chocolate4U/Iran-v2ray-rules 中 `category-ir` 一致 |
| `dynx-antiban-domains` | MrDevAnony/DynX-AntiBan-Domains | `blocked-in-ir` | | |
| `iran-sanctioned-domains` | armanlife/iran-sanctioned-domains | `blocked-in-ir` | | |
| `available-only-in-ru` | 来自 runetfreedom/russia-domains-list 中仅能在俄罗斯境内使用的域名 | `located-in-ru` | | 与 russia-blocked-geosite 和 russia-v2ray-rules-dat 中 `ru-available-only-inside` 一致 |
| `refilter` | 来自 Re:filter 的完整域名列表 | `blocked-in-ru` | | |
| `refilter-community` | 来自 Re:filter 的限制来自俄罗斯地址访问的域名列表 | `blocked-in-ru` | | |
| `antifilter-list-community` | 来自 Antifilter.Download community edition 的域名列表 | `blocked-in-ru` | | 与 russia-blocked-geosite 和 russia-v2ray-rules-dat 中 `antifilter-download-community` 一致 |
| `blocked-in-cn` | 中国大陆黑名单 | |  `gfwlist-cn` | |
| `blocked-in-ir` | 伊朗黑名单 | | `dynx-antiban-domains` `iran-sanctioned-domains` | |
| `blocked-in-ru` | 俄罗斯黑名单 | | `refilter` `refilter-community` `antifilter-list-community` | 与 russia-blocked-geosite 和 russia-v2ray-rules-dat 中 `ru-blocked` 一致 |
| `located-in-cn` | 中国大陆白名单 | | `tld-cn` `geolocation:cn` | |
| `located-in-ir` | 伊朗白名单 | | `category-ir` `iran-hosted-domains-lite` | |
| `located-in-ru` | 俄罗斯白名单 | | `category-ru` `available-only-in-ru` | |

### 扩展版 geosite-expand.dat

| 内容 | 描述 | 包含于 | 包含 | 备注 |
|----|----|----|----|----|
| 与 domain-list-community 一致的数据索引 | 来自 v2fly/domain-list-community 的完整数据 | | | 除追加了 Sukka Ruleset 规则的五个分类及包含它们的分类外（见下文），未对相关数据索引进行改动或调整 |
| `gfwlist-cn` | 来自 GFWList 的数据，经过 abpextract 转换为 GeoSite 语义 | `blocked-in-cn` `blocked-in-cn-expand` | | |
| `dnsmasq-china-list` | 来自 felixonmars/dnsmasq-china-list 中的中国大陆域名数据，经过 dnsmasqextract 转换为域名数据列表 | `located-in-cn-expand` | | 不建议与 `cn` `tld-cn` `geosite-cn` 同时使用 |
| `greatfire-list-cn` | 来自 GreatFire.org 的数据，由 Loyalsoldier/cn-blocked-domain 转换 | `blocked-in-cn-expand` | | |
| `iran-hosted-domains-lite` | 来自 Chocolate4U/Iran-v2ray-rules 中经过有效性检查的用于绕过伊朗境内的域名集合 | `located-in-ir` `located-in-ir-expand` | | 与 Chocolate4U/Iran-v2ray-rules 中 `category-ir` 一致 |
| `iran-hosted-domains` | 来自 Iran Hosted Domains 中用于绕过伊朗境内的域名集合 | `located-in-ir-expand` | | 与 Chocolate4U/Iran-v2ray-rules 中 `ir` 一致 |
| `dynx-antiban-domains` | MrDevAnony/DynX-AntiBan-Domains | `blocked-in-ir` `blocked-in-ir-expand` | | |
| `iran-sanctioned-domains` | armanlife/iran-sanctioned-domains | `blocked-in-ir` `blocked-in-ir-expand` | | |
| `iran-blocked-domains` | armanlife/iran-blocked-domains | `blocked-in-ir-expand` | | |
| `available-only-in-ru` | 来自 runetfreedom/russia-domains-list 中仅能在俄罗斯境内使用的域名 | `located-in-ru` | | 与 russia-blocked-geosite 和 russia-v2ray-rules-dat 中 `ru-available-only-inside` 一致 |
| `refilter` | 来自 Re:filter 的完整域名列表 | `blocked-in-ru` `blocked-in-ru-expand` | | |
| `refilter-community` | 来自 Re:filter 的限制来自俄罗斯地址访问的域名列表 | `blocked-in-ru` `blocked-in-ru-expand` | | |
| `antifilter-list-community` | 来自 Antifilter.Download community edition 的域名列表 | `blocked-in-ru` `blocked-in-ru-expand` | | 与 russia-blocked-geosite 和 russia-v2ray-rules-dat 中 `antifilter-download-community` 一致 |
| `antifilter-list-full` | 来自 Antifilter.Download 的域名列表 | `blocked-in-ru-expand` | | 与 russia-blocked-geosite 和 russia-v2ray-rules-dat 中 `antifilter-download` 一致；记录数过多，慎用 |
| `blocked-in-cn` | 中国大陆黑名单 | `blocked-in-cn-expand` | `gfwlist-cn` | |
| `blocked-in-cn-expand` | 中国大陆扩展黑名单 | | `blocked-in-cn` `greatfire-list-cn` | |
| `blocked-in-ir` | 伊朗黑名单 | `blocked-in-ir-expand` | `dynx-antiban-domains` `iran-sanctioned-domains` | |
| `blocked-in-ir-expand` | 伊朗扩展黑名单 | | `blocked-in-ir` `iran-blocked-domains` | |
| `blocked-in-ru` | 俄罗斯黑名单 | `blocked-in-ru-expand` | `refilter` `refilter-community` `antifilter-list-community` | 与 russia-blocked-geosite 和 russia-v2ray-rules-dat 中 `ru-blocked` 一致 |
| `blocked-in-ru-expand` | 俄罗斯扩展黑名单 | | `blocked-in-ru` `antifilter-list-full` | 与 russia-blocked-geosite 和 russia-v2ray-rules-dat 中 `ru-blocked-all` 一致；记录数过多，慎用 |
| `located-in-cn` | 中国大陆白名单 | `located-in-cn-expand` | `tld-cn` `geolocation:cn` | |
| `located-in-cn-expand` | 中国大陆扩展白名单 | | `located-in-cn` `dnsmasq-china-list` | |
| `located-in-ir` | 伊朗白名单 | `located-in-ir-expand` | `category-ir` `iran-hosted-domains-lite` | |
| `located-in-ir-expand` | 伊朗扩展白名单 | | `located-in-ir` `iran-hosted-domains` | |
| `located-in-ru` | 俄罗斯白名单 | | `category-ru` `available-only-in-ru` | |

#### 来自 Sukka Ruleset 的分类

扩展版还包含以下分类，由 `surgeextract` 从 [Sukka Ruleset](https://github.com/SukkaW/Surge) 转换而来，标准版不包含。GeoSite 无法表达的规则（IP、进程名、User-Agent、URL 等）不会收录。

| 内容 | 描述 |
|---|---|
| `reject` | 广告、跟踪与恶意软件 |
| `reject-extra` | 扩展拦截列表，需与 `reject` 一起使用 |
| `reject-phishing` | 钓鱼网站 |
| `sogouinput` | 搜狗输入法的数据回传；拦截后会影响账号同步和词库更新 |
| `cdn` | 常见静态资源 CDN 与对象存储 |
| `stream` | 全部流媒体 |
| `stream-us` `stream-eu` `stream-jp` `stream-kr` `stream-hk` `stream-tw` `stream-biliintl` | 按地区划分的流媒体；`stream-tw` 有少量规则不在 `stream` 中 |
| `ai` | AI 服务 |
| `apple-cdn` `apple-cn` `apple-services` | Apple 在中国大陆的 CDN、Apple 在中国大陆运营的服务、其他 Apple 服务 |
| `icloud-private-relay` | iCloud 专用代理 |
| `microsoft-cdn` | Microsoft 在中国大陆的 CDN |
| `neteasemusic` | 网易云音乐 |
| `download` `game-download` | 软件、系统与游戏下载 |
| `lan` | 内网域名 |
| `domestic` `domestic-cdn` | 中国大陆常见服务与 CDN |
| `direct` | 始终应当直连的服务 |
| `global` | 境外常见服务，包含约 100 个完整的顶级域 |
| `speedtest` `microsoft` `telegram` `apple-intelligence` `gitlab` | 与上游一致，并追加 Sukka Ruleset 中的规则；包含它们的上游分类（如 `geolocation-!cn`）也会相应增加 |

`domestic` 应放在 `global` 之前，否则 `jd.hk` 等域名会命中 `global` 中的顶级域。

这些分类也提供单独的文件，可与标准版搭配使用：`delta-reject.dat` 包含 `reject`、`reject-extra` 和 `reject-phishing`，`delta-service.dat` 包含其余分类。

#### 在 Remnawave 中使用

使用 Remnawave Node 3.1.0 或更新版本时，将以下内容合并到 Config Profile。节点会在启动 Xray 前下载缺少的文件，之后由 Xray 定时更新。请将出站标签换成自己的。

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

此处须使用 `.dat` 地址，不能使用 `.dat.gz`，因为首次下载不会解压。每个文件的首次下载还须在 15 秒内完成，否则 Xray 无法启动。

如果节点下载较慢，或需要使用扩展版的全部分类，可在宿主机上下载文件后挂载。文件须先解压；只挂载该文件，不要挂载整个目录；每次更新后重启容器。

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

然后以 `ext:geosite-expand.dat:reject` 的形式引用。使用该 Config Profile 的所有节点都须先放好文件，再添加规则。

## 构建

在仓库根目录准备 `./data` 目录，目录中应包含经过转换与清洗的原始分类数据文件。其中，`./predata/std` 与 `./predata/exp` 中包含的内容分别为标准版附加索引以及扩展版附加索引，须在数据目录中存在相关分类的情况下方可复制到 `./data` 下启用这些附加索引。

然后执行以下命令，在当前目录中生成编码构建后的 geosite.dat：

``` sh
go run ./main.go --datapath ./data --outputname geosite.dat --outputdir ./
```

``` sh
go run ./main.go --datapath ./data --datprofile ./tasks/standard.json --outputdir ./
go run ./main.go --datapath ./data --datprofile ./tasks/expand.json --outputdir ./
```

## License

- [MIT](./LICENSE-inherited)：由 v2fly 移植的数据编码器以及数据导出器
- [MIT](./LICENSE)：本仓库提供的附加工具
  - abpextract：此工具将使用简单 AdBlock Plus 规则编码的文本列表转换成符合 GeoSite 标准规则及语义的数据列表
  - dnsmasqextract：此工具将使用 DNSMasq 规则编码的文本列表转换成符合 GeoSite 标准规则的数据列表
  - sanitizer：此工具将包含不符合 GeoSite 标准规则的数据列表进行数据清洗及转换使其符合标准规则
  - surgeextract：此工具将 Surge 规则组转换成符合 GeoSite 标准规则的数据列表
- [AGPL-3.0](./LICENSE-SukkaW)：`geosite-expand.dat`、`delta-reject.dat` 与 `delta-service.dat` 中来自 Sukka Ruleset 的数据。对应源码见 [SukkaW/Surge](https://github.com/SukkaW/Surge) 与本仓库

## 致谢

- 本项目从 [`v2fly/domain-list-community@e449533`](https://github.com/v2fly/domain-list-community/commit/e449533a4ab2c00716e351f13b592153b39a5618) 获得数据编码器、数据导出器并进行移植而来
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
