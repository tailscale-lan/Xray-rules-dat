# GeoSite

[English](./README.md) | [简体中文](./README_zh-Hans.md) | Русский | [فارسی](./README_fa-IR.md)

Этот репозиторий предназначен для сборки пакетов данных GeoSite на основе исходных классификаций доменов из [v2fly/domain-list-community](https://github.com/v2fly/domain-list-community). Для этого используется адаптированный кодировщик данных из `v2fly/domain-list-community`. Исходные классификации дополняются данными из дополнительных источников, после чего формируются наборы данных, соответствующие семантике GeoSite.

## Принципы проектирования

Точность и полнота данных GeoSite влияют на эффективность маршрутизации трафика по доменам. На результат маршрутизации также влияет семантическая модель классификации GeoSite. Поэтому в этом репозитории используется портированный кодировщик данных из `v2fly/domain-list-community`. Он позволяет формировать соответствующие категории доменов, максимально сохраняя исходную семантику данных и обеспечивая совместимость с изменениями в upstream-проекте.

Помимо полного набора исходных классификаций доменов, в репозиторий добавлены дополнительные списки доменов, которые могут быть полезны на практике. Эти списки преобразуются в наборы данных, соответствующие семантике GeoSite. Таким образом, они дополняют исходные данные и расширяют их охват.

Чтобы найти баланс между полнотой наборов данных и размером закодированных файлов, предусмотрены две сборки: стандартная (`geosite.dat`) и расширенная (`geosite-expand.dat`). Кроме того, для отслеживания изменений и проверки соответствия поведения инструментов сборки upstream-проекту предусмотрена отдельная проверочная сборка (`validation.dat`). Она содержит только исходные данные upstream-проекта и предназначена для проверки процесса кодирования и сборки без дополнительных классификаций.

## Состав данных

Проверочная сборка (`validation.dat`) содержит только данные из `v2fly/domain-list-community`.

### Стандартная сборка: `geosite.dat`

| Категория | Описание | Входит в | Содержит | Примечания |
|---|---|---|---|---|
| Индексы данных, соответствующие `domain-list-community` | Полный набор данных из `v2fly/domain-list-community` | | | Соответствующие индексы данных не изменялись и не корректировались. |
| `gfwlist-cn` | Данные из GFWList, преобразованные утилитой `abpextract` в соответствии с семантикой GeoSite | `blocked-in-cn` | | |
| `iran-hosted-domains-lite` | Проверенный набор доменов из `Chocolate4U/Iran-v2ray-rules`, предназначенный для обхода ограничений внутри Ирана | `located-in-ir` | | Соответствует категории `category-ir` в `Chocolate4U/Iran-v2ray-rules`. |
| `dynx-antiban-domains` | MrDevAnony/DynX-AntiBan-Domains | `blocked-in-ir` | | |
| `iran-sanctioned-domains` | armanlife/iran-sanctioned-domains | `blocked-in-ir` | | |
| `available-only-in-ru` | Домены, доступные только на территории России, из `runetfreedom/russia-domains-list` | `located-in-ru` | | Соответствует категории `ru-available-only-inside` в `russia-blocked-geosite` и `russia-v2ray-rules-dat`. |
| `refilter` | Полный список доменов из Re:filter | `blocked-in-ru` | | |
| `refilter-community` | Полный список доменов от сообщества из Re:filter | `blocked-in-ru` | | |
| `antifilter-list-community` | Список доменов из сообщества Antifilter.Download | `blocked-in-ru` | | Соответствует категории `antifilter-download-community` в `russia-blocked-geosite` и `russia-v2ray-rules-dat`. |
| `blocked-in-cn` | Чёрный список для материкового Китая | | `gfwlist-cn` | |
| `blocked-in-ir` | Чёрный список для Ирана | | `dynx-antiban-domains`, `iran-sanctioned-domains` | |
| `blocked-in-ru` | Чёрный список для России | | `refilter`, `refilter-community`, `antifilter-list-community` | Соответствует категории `ru-blocked` в `russia-blocked-geosite` и `russia-v2ray-rules-dat`. |
| `located-in-cn` | Белый список для материкового Китая | | `tld-cn` `geolocation:cn` | |
| `located-in-ir` | Белый список для Ирана | | `category-ir` `iran-hosted-domains-lite` | |
| `located-in-ru` | Белый список для России | | `category-ru` `available-only-in-ru` | |

### Расширенная сборка: `geosite-expand.dat`

| Категория | Описание | Входит в | Содержит | Примечания |
|---|---|---|---|---|
| Индексы данных, соответствующие `domain-list-community` | Полный набор данных из `v2fly/domain-list-community` | | | Без изменений, кроме пяти категорий, дополненных правилами Sukka Ruleset, и включающих их категорий (см. ниже). |
| `gfwlist-cn` | Данные из GFWList, преобразованные утилитой `abpextract` в соответствии с семантикой GeoSite | `blocked-in-cn`, `blocked-in-cn-expand` | | |
| `dnsmasq-china-list` | Домены материкового Китая из `felixonmars/dnsmasq-china-list`, преобразованные утилитой `dnsmasqextract` в список доменов | `located-in-cn-expand` | | Не рекомендуется использовать одновременно с `cn`, `tld-cn` или `geosite-cn`. |
| `greatfire-list-cn` | Данные из GreatFire.org, преобразованные проектом `Loyalsoldier/cn-blocked-domain` | `blocked-in-cn-expand` | | |
| `iran-hosted-domains-lite` | Проверенный набор доменов из `Chocolate4U/Iran-v2ray-rules`, предназначенный для обхода ограничений внутри Ирана | `located-in-ir`, `located-in-ir-expand` | | Соответствует категории `category-ir` в `Chocolate4U/Iran-v2ray-rules`. |
| `iran-hosted-domains` | Набор доменов для обхода ограничений внутри Ирана из Iran Hosted Domains | `located-in-ir-expand` | | Соответствует категории `ir` в `Chocolate4U/Iran-v2ray-rules`. |
| `dynx-antiban-domains` | MrDevAnony/DynX-AntiBan-Domains | `blocked-in-ir`, `blocked-in-ir-expand` | | |
| `iran-sanctioned-domains` | armanlife/iran-sanctioned-domains | `blocked-in-ir`, `blocked-in-ir-expand` | | |
| `iran-blocked-domains` | armanlife/iran-blocked-domains | `blocked-in-ir-expand` | | |
| `available-only-in-ru` | Домены, доступные только на территории России, из `runetfreedom/russia-domains-list` | `located-in-ru` | | Соответствует категории `ru-available-only-inside` в `russia-blocked-geosite` и `russia-v2ray-rules-dat`. |
| `refilter` | Полный список доменов из Re:filter | `blocked-in-ru`, `blocked-in-ru-expand` | | |
| `refilter-community` | Полный список доменов от сообщества из Re:filter | `blocked-in-ru`, `blocked-in-ru-expand` | | |
| `antifilter-list-community` | Список доменов из сообщества Antifilter.Download | `blocked-in-ru`, `blocked-in-ru-expand` | | Соответствует категории `antifilter-download-community` в `russia-blocked-geosite` и `russia-v2ray-rules-dat`. |
| `antifilter-list-full` | Список доменов из Antifilter.Download | `blocked-in-ru-expand` | | Соответствует категории `antifilter-download` в `russia-blocked-geosite` и `russia-v2ray-rules-dat`. Содержит очень много записей; используйте с осторожностью. |
| `blocked-in-cn` | Чёрный список для материкового Китая | `blocked-in-cn-expand` | `gfwlist-cn` | |
| `blocked-in-cn-expand` | Расширенный чёрный список для материкового Китая | | `blocked-in-cn`, `greatfire-list-cn` | |
| `blocked-in-ir` | Чёрный список для Ирана | `blocked-in-ir-expand` | `dynx-antiban-domains`, `iran-sanctioned-domains` | |
| `blocked-in-ir-expand` | Расширенный чёрный список для Ирана | | `blocked-in-ir`, `iran-blocked-domains` | |
| `blocked-in-ru` | Чёрный список для России | `blocked-in-ru-expand` | `refilter`, `refilter-community`, `antifilter-list-community` | Соответствует категории `ru-blocked` в `russia-blocked-geosite` и `russia-v2ray-rules-dat`. |
| `blocked-in-ru-expand` | Расширенный чёрный список для России | | `blocked-in-ru`, `antifilter-list-full` | Соответствует категории `ru-blocked-all` в `russia-blocked-geosite` и `russia-v2ray-rules-dat`. Содержит очень много записей; используйте с осторожностью. |
| `located-in-cn` | Белый список для материкового Китая | `located-in-cn-expand` | `tld-cn`, `geolocation:cn` | |
| `located-in-cn-expand` | Расширенный белый список для материкового Китая | | `located-in-cn`, `dnsmasq-china-list` | |
| `located-in-ir` | Белый список для Ирана | `located-in-ir-expand` | `category-ir`, `iran-hosted-domains-lite` | |
| `located-in-ir-expand` | Расширенный белый список для Ирана | | `located-in-ir`, `iran-hosted-domains` | |
| `located-in-ru` | Белый список для России | | `category-ru`, `available-only-in-ru` | |

#### Категории из Sukka Ruleset

Расширенная сборка также содержит перечисленные ниже категории, преобразованные утилитой `surgeextract` из [Sukka Ruleset](https://github.com/SukkaW/Surge). В стандартную сборку они не входят. Правила, которые нельзя выразить в GeoSite (IP, имя процесса, User-Agent, URL), пропускаются.

| Категория | Описание |
|---|---|
| `reject` | Реклама, трекеры и вредоносное ПО |
| `reject-extra` | Дополнительный список блокировки, используется вместе с `reject` |
| `reject-phishing` | Фишинговые сайты |
| `sogouinput` | Сбор данных Sogou Input; блокировка нарушает синхронизацию аккаунта и обновление словарей |
| `cdn` | CDN статических ресурсов и объектные хранилища |
| `stream` | Все стриминговые сервисы |
| `stream-us` `stream-eu` `stream-jp` `stream-kr` `stream-hk` `stream-tw` `stream-biliintl` | Стриминговые сервисы по регионам; несколько правил `stream-tw` отсутствуют в `stream` |
| `ai` | Сервисы ИИ |
| `apple-cdn` `apple-cn` `apple-services` | CDN Apple в материковом Китае, сервисы Apple, работающие в материковом Китае, прочие сервисы Apple |
| `icloud-private-relay` | Частный узел iCloud |
| `microsoft-cdn` | CDN Microsoft в материковом Китае |
| `neteasemusic` | NetEase Cloud Music |
| `download` `game-download` | Загрузка программ, системных обновлений и игр |
| `lan` | Домены локальной сети |
| `domestic` `domestic-cdn` | Популярные сервисы и CDN материкового Китая |
| `direct` | Сервисы, к которым всегда следует подключаться напрямую |
| `global` | Популярные сервисы за пределами материкового Китая, включая около 100 доменов верхнего уровня целиком |
| `speedtest` `microsoft` `telegram` `apple-intelligence` `gitlab` | Соответствуют исходным категориям с добавлением правил из Sukka Ruleset. Включающие их исходные категории, например `geolocation-!cn`, также увеличиваются |

Размещайте `domestic` перед `global`, иначе такие домены, как `jd.hk`, совпадут с доменом верхнего уровня из `global`.

Эти категории доступны и в отдельных файлах, которые можно использовать вместе со стандартной сборкой: `delta-reject.dat` содержит `reject`, `reject-extra` и `reject-phishing`, а `delta-service.dat` — остальные категории.

#### Использование в Remnawave

Для Remnawave Node 3.1.0 и новее добавьте в Config Profile следующий фрагмент. Узел загрузит недостающие файлы перед запуском Xray, после чего Xray будет обновлять их по расписанию. Замените теги исходящих подключений на свои.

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

Указывайте здесь ссылки на `.dat`, а не на `.dat.gz`: при первой загрузке файл не распаковывается. Кроме того, первая загрузка каждого файла должна завершиться за 15 секунд, иначе Xray не запустится.

Если загрузка на узле медленная или нужны все категории расширенной сборки, скачайте файл на хост и смонтируйте его. Сначала распакуйте файл, монтируйте только его, а не весь каталог, и перезапускайте контейнер после каждого обновления.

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

Затем используйте запись вида `ext:geosite-expand.dat:reject`. Файл должен появиться на всех узлах с этим Config Profile до добавления правил.

## Сборка

В корне репозитория необходимо подготовить каталог `./data`. В нём должны находиться исходные файлы классификаций доменов после преобразования и очистки.

Каталоги `./predata/std` и `./predata/exp` содержат дополнительные индексы для стандартной и расширенной сборок соответственно. Чтобы включить эти индексы, скопируйте соответствующие файлы в `./data`. При этом в каталоге данных уже должна существовать соответствующая категория доменов, иначе дополнительный индекс не будет применён.

Затем выполните следующую команду, чтобы создать закодированный файл `geosite.dat` в текущем каталоге:

```sh
go run ./main.go --datapath ./data --outputname geosite.dat --outputdir ./
```

``` sh
go run ./main.go --datapath ./data --datprofile ./tasks/standard.json --outputdir ./
go run ./main.go --datapath ./data --datprofile ./tasks/expand.json --outputdir ./
```

## Лицензии

- [MIT](./LICENSE-inherited): кодировщик данных и экспортёр данных, портированные из `v2fly`.
- [MIT](./LICENSE): дополнительные утилиты, предоставляемые этим репозиторием.
  - `abpextract`: преобразует текстовые списки, использующие базовые правила Adblock Plus, в наборы данных, соответствующие стандартным правилам и семантике GeoSite.
  - `dnsmasqextract`: преобразует текстовые списки, использующие правила DNSMasq, в списки доменов, соответствующие стандартным правилам GeoSite.
  - `sanitizer`: очищает и преобразует наборы данных доменов, содержащие записи, не соответствующие стандартным правилам GeoSite, приводя их к требуемому формату.
  - `surgeextract`: преобразует наборы правил Surge в списки, соответствующие стандартным правилам GeoSite.
- [AGPL-3.0](./LICENSE-SukkaW): данные из Sukka Ruleset в файлах `geosite-expand.dat`, `delta-reject.dat` и `delta-service.dat`. Исходный код: [SukkaW/Surge](https://github.com/SukkaW/Surge) и этот репозиторий.

## Благодарности

- Проект использует портированные кодировщик и экспортёр данных из [`v2fly/domain-list-community@e449533`](https://github.com/v2fly/domain-list-community/commit/e449533a4ab2c00716e351f13b592153b39a5618).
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
