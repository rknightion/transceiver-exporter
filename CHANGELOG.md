# Changelog

## [2.2.5](https://github.com/rknightion/transceiver-exporter/compare/v2.2.4...v2.2.5) (2027-01-02)


### Build & CI

* fold dependency-review into combined pr-metadata.yml v1.72.0 ([#403](https://github.com/rknightion/transceiver-exporter/issues/403)) ([9a3e742](https://github.com/rknightion/transceiver-exporter/commit/9a3e742f3648197016f4915087dd5eab9542926e))

## [2.2.4](https://github.com/rknightion/transceiver-exporter/compare/v2.2.3...v2.2.4) (2026-12-30)


### Build & CI

* keep stable releases and candidates in draft until all publishers succeed ([#398](https://github.com/rknightion/transceiver-exporter/issues/398)) ([bf8f0e6](https://github.com/rknightion/transceiver-exporter/commit/bf8f0e6fc535ce6d6846bc761755e0ea79e2e89a))

## [2.2.3](https://github.com/rknightion/transceiver-exporter/compare/v2.2.2...v2.2.3) (2026-12-29)


### Bug Fixes

* serve the landing page only at the root path ([#392](https://github.com/rknightion/transceiver-exporter/issues/392)) ([6a01acd](https://github.com/rknightion/transceiver-exporter/commit/6a01acde1714e1f6d1052644461d2ef299a22af1))


### Documentation

* refresh documentation for changes since v2.2.2 ([#394](https://github.com/rknightion/transceiver-exporter/issues/394)) ([07ac2b8](https://github.com/rknightion/transceiver-exporter/commit/07ac2b81ce4eb9f860812f0cc74e6b82d5668e0a))


### Build & CI

* deduplicate PR metadata checks and scope push security scans ([#389](https://github.com/rknightion/transceiver-exporter/issues/389)) ([2204353](https://github.com/rknightion/transceiver-exporter/commit/220435300aabec7bff2bc709bfc7b03ee7dac022))

## [2.2.2](https://github.com/rknightion/transceiver-exporter/compare/v2.2.1...v2.2.2) (2026-12-27)


### Documentation

* add an optics compatibility check ([#380](https://github.com/rknightion/transceiver-exporter/issues/380)) ([b9a4869](https://github.com/rknightion/transceiver-exporter/commit/b9a4869ecea98d03e4f4f052a31739791d362ec7))

## [2.2.1](https://github.com/rknightion/transceiver-exporter/compare/v2.2.0...v2.2.1) (2026-12-27)


### Build & CI

* **release:** dispatch release-please after auto-merge ([#375](https://github.com/rknightion/transceiver-exporter/issues/375)) ([2c8863f](https://github.com/rknightion/transceiver-exporter/commit/2c8863f261b9cadf3baa03b6efd3b5fcc44db277))

## [2.2.0](https://github.com/rknightion/transceiver-exporter/compare/v2.1.0...v2.2.0) (2026-12-27)


### Features

* ship starter alert rules and a transceiver dashboard ([#358](https://github.com/rknightion/transceiver-exporter/issues/358)) ([be76ce2](https://github.com/rknightion/transceiver-exporter/commit/be76ce2c71ee0c55cbc9a9f1b5858162a107a3c9))


### Bug Fixes

* add language and main landmark to the exporter page ([#353](https://github.com/rknightion/transceiver-exporter/issues/353)) ([af50f7b](https://github.com/rknightion/transceiver-exporter/commit/af50f7b92eb43570cc4146518a6bdb0aafad0d91))
* bound concurrent metrics collection ([#348](https://github.com/rknightion/transceiver-exporter/issues/348)) ([b476ed1](https://github.com/rknightion/transceiver-exporter/commit/b476ed15bf9ddba710fd2fff25829ede387395d1))
* report laser monitoring support for every monitored module ([#356](https://github.com/rknightion/transceiver-exporter/issues/356)) ([70cf3f8](https://github.com/rknightion/transceiver-exporter/commit/70cf3f8d193d06c58607310b5f484290df9ee973))
* report optical measurement and threshold read errors ([#360](https://github.com/rknightion/transceiver-exporter/issues/360)) ([56f72ee](https://github.com/rknightion/transceiver-exporter/commit/56f72ee7c4f77e32c839e868c86a6bbb7d6448fb))


### Refactor

* **collector:** unify optical power measurement export and add dBm scrape coverage ([#367](https://github.com/rknightion/transceiver-exporter/issues/367)) ([8bf401d](https://github.com/rknightion/transceiver-exporter/commit/8bf401d95b36196717c46930f62a52932b6b23e5))


### Documentation

* refresh documentation for changes since 1c9a0df2ec03 ([#363](https://github.com/rknightion/transceiver-exporter/issues/363)) ([48a1f2f](https://github.com/rknightion/transceiver-exporter/commit/48a1f2fd9266914cc9c17e4adac81f038abece67))
* refresh documentation for changes since 48a1f2fd9266 ([#365](https://github.com/rknightion/transceiver-exporter/issues/365)) ([2f9277e](https://github.com/rknightion/transceiver-exporter/commit/2f9277e2a9c1bcbf1fafba96a1a68b3e8a4c40df))
* refresh documentation for changes since v2.1.0 ([#352](https://github.com/rknightion/transceiver-exporter/issues/352)) ([1c9a0df](https://github.com/rknightion/transceiver-exporter/commit/1c9a0df2ec036bdfb3916e9decad764976e4a38d))


### Build & CI

* **semconv:** retry transient Weaver registry clone errors ([#370](https://github.com/rknightion/transceiver-exporter/issues/370)) ([233d0ab](https://github.com/rknightion/transceiver-exporter/commit/233d0ab816e8d1a1bc7ad4eeaa00e49595a48a89))

## [2.1.0](https://github.com/rknightion/transceiver-exporter/compare/v2.0.3...v2.1.0) (2026-12-23)


### Features

* report collector health under the shared exporter names ([#333](https://github.com/rknightion/transceiver-exporter/issues/333)) ([bf8b9c5](https://github.com/rknightion/transceiver-exporter/commit/bf8b9c5c05f89706103855cd9f2b94db35696043))


### Bug Fixes

* **deps:** update module golang.org/x/sys to v0.51.0 ([#336](https://github.com/rknightion/transceiver-exporter/issues/336)) ([8a43aaa](https://github.com/rknightion/transceiver-exporter/commit/8a43aaa500f3fe05b97941dd97d84b70c6cdb77a))


### Documentation

* refresh documentation for changes since v2.0.3 ([#337](https://github.com/rknightion/transceiver-exporter/issues/337)) ([4e1677b](https://github.com/rknightion/transceiver-exporter/commit/4e1677bb04b61e83d2a231d6d170ee9b29a2c814))


### Build & CI

* check the docs and give every page a kind and a reader ([#339](https://github.com/rknightion/transceiver-exporter/issues/339)) ([a3f6e4f](https://github.com/rknightion/transceiver-exporter/commit/a3f6e4fe3c3801041f9ccbc4681f97360111a983))

## [2.0.3](https://github.com/rknightion/transceiver-exporter/compare/v2.0.2...v2.0.3) (2026-12-20)


### Bug Fixes

* align licence references with GPL-3.0 and fix compose image ([#304](https://github.com/rknightion/transceiver-exporter/issues/304)) ([ed9ea74](https://github.com/rknightion/transceiver-exporter/commit/ed9ea74b1d82435212d5c41e0c0f67763a669662))
* **deps:** build with Go 1.27.5 for GO-2026-7052/7051/7038 ([#256](https://github.com/rknightion/transceiver-exporter/issues/256)) ([097e132](https://github.com/rknightion/transceiver-exporter/commit/097e13247879faa4caa4f69c0d98d4b94c826083))
* **deps:** update module go.yaml.in/yaml/v3 to v4 ([#238](https://github.com/rknightion/transceiver-exporter/issues/238)) ([47e6a85](https://github.com/rknightion/transceiver-exporter/commit/47e6a8530f42dc7cfd9fa531b8f105064ee4c172))
* **deps:** update module go.yaml.in/yaml/v3 to v4 ([#249](https://github.com/rknightion/transceiver-exporter/issues/249)) ([000e293](https://github.com/rknightion/transceiver-exporter/commit/000e2933f6e70dab92fd6891f01a86913c655390))


### Documentation

* keep project-specific checks and remove repeated instructions ([#274](https://github.com/rknightion/transceiver-exporter/issues/274)) ([c39d94f](https://github.com/rknightion/transceiver-exporter/commit/c39d94f5724bea43548f8e3842d7fff4fbcfd1dd))
* optimise README and visuals for GitHub discoverability ([#301](https://github.com/rknightion/transceiver-exporter/issues/301)) ([f6befd7](https://github.com/rknightion/transceiver-exporter/commit/f6befd7c5b5ff0fee565a2c97d5d48e7be4d09ca))
* refresh documentation for changes since v2.0.2 ([#309](https://github.com/rknightion/transceiver-exporter/issues/309)) ([36f5884](https://github.com/rknightion/transceiver-exporter/commit/36f588401045a4e0e15fed7ffe20cc82f6da4e4c))


### Build & CI

* drop ready_for_review workflow trigger ([#211](https://github.com/rknightion/transceiver-exporter/issues/211)) ([76af1c1](https://github.com/rknightion/transceiver-exporter/commit/76af1c1ee5c82f9942d8ecd8899823fe59bf389e))

## [2.0.2](https://github.com/rknightion/transceiver-exporter/compare/v2.0.1...v2.0.2) (2026-11-30)


### Bug Fixes

* **deps:** build with Go 1.27.4 ([#103](https://github.com/rknightion/transceiver-exporter/issues/103)) ([aa2d2a8](https://github.com/rknightion/transceiver-exporter/commit/aa2d2a86dfd91090fc8b5324febb239e7b492051))


### Build & CI

* align security workflows with the fleet standard ([18c86e0](https://github.com/rknightion/transceiver-exporter/commit/18c86e0dc1f09ecac38ad73b4be2deea72e38a9b))
* run PR metadata checks in their own workflow so body edits do not restart CI ([#160](https://github.com/rknightion/transceiver-exporter/issues/160)) ([491d74a](https://github.com/rknightion/transceiver-exporter/commit/491d74ae5e6d5a13f64c041390485f682ed70c23))
* run the acceptance-evidence check on pull requests only ([#99](https://github.com/rknightion/transceiver-exporter/issues/99)) ([437bf58](https://github.com/rknightion/transceiver-exporter/commit/437bf589f7046f3342d0c85b2e527460b531a62e))
* stage the packed pull request metadata check ([bb92b0e](https://github.com/rknightion/transceiver-exporter/commit/bb92b0eaf6c0d3cd6ebad5484f41dd964bfd0741)), closes [#104](https://github.com/rknightion/transceiver-exporter/issues/104)
* trim repeated CI work (fleet CI review) ([#173](https://github.com/rknightion/transceiver-exporter/issues/173)) ([a377fc0](https://github.com/rknightion/transceiver-exporter/commit/a377fc0ede501d779f2df8d3001a730db8dd1a50))
* wire the GitHub tracker tools ([87e26b6](https://github.com/rknightion/transceiver-exporter/commit/87e26b61b9983b6758d835fc87dff81784841fc9))
* zizmor fails pull requests on findings ([#100](https://github.com/rknightion/transceiver-exporter/issues/100)) ([b32515f](https://github.com/rknightion/transceiver-exporter/commit/b32515f05e7e72bafebf9d8164aa74d23321e524))

## [2.0.1](https://github.com/rknightion/transceiver-exporter/compare/v2.0.0...v2.0.1) (2026-10-28)


### Build & CI

* **auto-rc:** only cut RCs for pushes from this repository ([c2bb19b](https://github.com/rknightion/transceiver-exporter/commit/c2bb19b9175e98e7aee4569d06b41e8a330546ca))
* clear the zizmor findings that fail fork pull requests ([5e6ee66](https://github.com/rknightion/transceiver-exporter/commit/5e6ee66a56db04c6666710835f7dc9b34237ad56))

## [2.0.0](https://github.com/rknightion/transceiver-exporter/compare/v1.6.0...v2.0.0) (2026-10-21)


### ⚠ BREAKING CHANGES

* This release renames every exported metric from the `transceiver_` prefix to `transceiver_exporter_`; dashboards and alerts must be updated. Additionally, `linux/386` and `linux/arm`/`armv7` release binaries and container images are no longer produced — only `linux/amd64` and `linux/arm64` are supported.

### Features

* **ci:** add govulncheck to align with the rest of the 2otel family ([f67fe75](https://github.com/rknightion/transceiver-exporter/commit/f67fe75b214a7a5265845e0e437866e818d5e67f))
* mint release-please token from the OpenBao broker ([f8138f7](https://github.com/rknightion/transceiver-exporter/commit/f8138f743d88589e4513be150a64f7b66da9be69))


### Bug Fixes

* author is Rob Knight, not Rob Knighton ([67d5b69](https://github.com/rknightion/transceiver-exporter/commit/67d5b69d63b2854cfcf3a307b3d792dcff9a7e8d))
* **ci:** repin rknightion/.github refs to v1.9.7 so Renovate can track them ([2485ebd](https://github.com/rknightion/transceiver-exporter/commit/2485ebdd1049d9537232f170065a00205802f2a9))
* **collector:** use transceiver_exporter_ metric prefix and build descriptors once ([36800a4](https://github.com/rknightion/transceiver-exporter/commit/36800a45fc0fff7655f3cd597c205775cf4931bc))
* default version to "dev" instead of stale release string ([9790544](https://github.com/rknightion/transceiver-exporter/commit/9790544067d73a094194acfc0e54b8f264b4f17d))
* **deps:** build with Go 1.27.2 for the net/http, crypto/tls and html/template fixes ([8c6fab6](https://github.com/rknightion/transceiver-exporter/commit/8c6fab606d808cd991d285d16df62716b8973369))
* **deps:** patch Go and pin repaired runtime trust store ([e261a05](https://github.com/rknightion/transceiver-exporter/commit/e261a05f7ca0708a992d82042c2003d6146657e9))
* **deps:** refresh builder CAs and recognize hosted runner ([c817d62](https://github.com/rknightion/transceiver-exporter/commit/c817d62d1159803b1896449f68feb3f5e0827845))
* **deps:** update module github.com/prometheus/client_golang to v1.24.1 ([#8](https://github.com/rknightion/transceiver-exporter/issues/8)) ([758f6b5](https://github.com/rknightion/transceiver-exporter/commit/758f6b5514bf542babd04e60acfb9473fb47b0f5))
* **deps:** update module github.com/prometheus/client_golang to v1.25.0 ([#46](https://github.com/rknightion/transceiver-exporter/issues/46)) ([cdd9ad6](https://github.com/rknightion/transceiver-exporter/commit/cdd9ad632e30a7ddab2214d456aaa4905896a7a9))
* **deps:** update module github.com/sirupsen/logrus to v1.10.0 ([#11](https://github.com/rknightion/transceiver-exporter/issues/11)) ([77227fb](https://github.com/rknightion/transceiver-exporter/commit/77227fb6df2ee40b2b895fefa5eda58edeb1c006))
* **deps:** update module github.com/sirupsen/logrus to v1.10.1 ([#12](https://github.com/rknightion/transceiver-exporter/issues/12)) ([ec5801d](https://github.com/rknightion/transceiver-exporter/commit/ec5801dfc82abc63da817cef8fed4c4a15939a43))
* **deps:** update module github.com/sirupsen/logrus to v1.10.2 ([#15](https://github.com/rknightion/transceiver-exporter/issues/15)) ([b0e53e1](https://github.com/rknightion/transceiver-exporter/commit/b0e53e1f9630232c7b0767a77f889a7f0f996e73))
* **deps:** update module github.com/wobcom/go-ethtool to v1.0.2 ([#27](https://github.com/rknightion/transceiver-exporter/issues/27)) ([bd4ac28](https://github.com/rknightion/transceiver-exporter/commit/bd4ac28cf3b6890ea8a293b30f1c5a45153c331e))


### Documentation

* add community-health files and v1 roadmap ([3854a50](https://github.com/rknightion/transceiver-exporter/commit/3854a50f52ab4dbe7f48450023a781f85a1999ca))
* adopt canonical routing and bounded root rescue ([828d4b0](https://github.com/rknightion/transceiver-exporter/commit/828d4b073acf86180ed12f19f85e183ab9f5fdc4))
* **agents:** drop stale history, cached facts and restated global rules ([55fc28a](https://github.com/rknightion/transceiver-exporter/commit/55fc28a0001c5c687d614f639487b2adebf48f96))
* **agents:** review fix transceiver-exporter AGENTS.md ([3e00508](https://github.com/rknightion/transceiver-exporter/commit/3e00508118702e87045c376295856c40b060fec7))
* **agents:** transceiver-exporter to AGENTS.md standard ([6bf29a1](https://github.com/rknightion/transceiver-exporter/commit/6bf29a19e2329886d2ad54dfaa8a8a22e0d0b12a))
* align recovery contracts and compaction evidence ([f1c61d8](https://github.com/rknightion/transceiver-exporter/commit/f1c61d8192cd0da7927c714482465db106635c01))
* **backlog:** complete Go 1.27 upgrade ([99de885](https://github.com/rknightion/transceiver-exporter/commit/99de88590aec5a92d3fc90320857dac06d97a333))
* **backlog:** sync fan-out protocol — CodeRabbit review gate ([7963110](https://github.com/rknightion/transceiver-exporter/commit/796311083563ebc15d9a81bfcdaae795fb67f014))
* **backlog:** sync fan-out protocol — success criteria vs write authority ([b417c72](https://github.com/rknightion/transceiver-exporter/commit/b417c72ff52a38790e25b2020dafc73c26879993))
* document all metrics, add install/Docker guide, refresh attribution ([bbf7ed3](https://github.com/rknightion/transceiver-exporter/commit/bbf7ed3f70068a9512078f5fe84136ad5a69ab44))
* improve search result descriptions ([3d04ed3](https://github.com/rknightion/transceiver-exporter/commit/3d04ed31a738626cc4b261b8e394d831ccc7c695))
* publish a documentation site and join the m7kni.io fleet ([25e26df](https://github.com/rknightion/transceiver-exporter/commit/25e26df70db3fe685389f2b71adc07d6a7bd83fd))
* publish canonical agent documents ([4310977](https://github.com/rknightion/transceiver-exporter/commit/43109778bb2e4e6356704592c15d277f753b82b1))
* publish canonical agent documents ([78bb65e](https://github.com/rknightion/transceiver-exporter/commit/78bb65e766cbc855d84a4fc1bf6751ddb116dc9f))
* publish canonical agent documents ([03129ab](https://github.com/rknightion/transceiver-exporter/commit/03129abe0b2d01547ed6fb05b251d0028a92a2da))
* publish canonical agent documents ([2387926](https://github.com/rknightion/transceiver-exporter/commit/2387926657f391ac9d5f6ae325018d4ae8521183))
* publish canonical agent documents ([1134c5e](https://github.com/rknightion/transceiver-exporter/commit/1134c5ec150ac32e22f9cadfb8dcb07cd18ce2f8))
* publish canonical agent documents ([b073a5a](https://github.com/rknightion/transceiver-exporter/commit/b073a5a421368dfd3f57bcbb8cdbe2f50cb0db3c))
* publish canonical agent documents ([93cc485](https://github.com/rknightion/transceiver-exporter/commit/93cc485fde744ace30e3534dc78ecfdd2ca9577c))
* publish canonical agent documents ([a79b59c](https://github.com/rknightion/transceiver-exporter/commit/a79b59c362461be1ee1b3e93955b425ee6c6168c))
* publish canonical agent documents ([d5034bf](https://github.com/rknightion/transceiver-exporter/commit/d5034bf857142e2f1b9f0b29a5c23c183050c401))
* publish canonical agent documents ([16c3490](https://github.com/rknightion/transceiver-exporter/commit/16c3490c24686cf62800c94be7016f0ba04c3b6a))
* publish canonical agent documents ([5425ab9](https://github.com/rknightion/transceiver-exporter/commit/5425ab97b748b8a7febcccd2b9575e624a6fa4eb))
* publish canonical agent documents ([1dd8829](https://github.com/rknightion/transceiver-exporter/commit/1dd8829dae1774245abbb4ed5c4eb17a2b48ff6c))
* publish canonical agent documents ([bdba357](https://github.com/rknightion/transceiver-exporter/commit/bdba3579b57aacf2bc64c4ccbe9e1d0208cfb604))
* publish canonical agent documents ([fa3444f](https://github.com/rknightion/transceiver-exporter/commit/fa3444f1c8e4dbd9ea9e98b2bc8a4f4b228ea3ae))
* publish canonical agent documents ([794848f](https://github.com/rknightion/transceiver-exporter/commit/794848ff4bddb40bba42892e9a928790c8697db7))
* publish canonical agent documents ([eaf2499](https://github.com/rknightion/transceiver-exporter/commit/eaf24992cf9c25585494083d38384e6250beb637))
* publish canonical agent documents ([655c2d3](https://github.com/rknightion/transceiver-exporter/commit/655c2d3d08c40e9181130e8d42e00297c57dc28a))
* publish canonical agent documents ([8658ae4](https://github.com/rknightion/transceiver-exporter/commit/8658ae4d1a7eacca7ee1528ba873f9583d0181ee))
* publish canonical agent documents ([cf96bdf](https://github.com/rknightion/transceiver-exporter/commit/cf96bdfd9f4c783ad5a688b0a57d02a41f18522e))
* publish canonical agent documents ([6ee9988](https://github.com/rknightion/transceiver-exporter/commit/6ee99885b3051362f8d40056c2c70dc3068681fe))
* publish canonical agent documents ([b70307b](https://github.com/rknightion/transceiver-exporter/commit/b70307b0713263ee6de924c7b33470ee55fe15fa))
* publish canonical agent documents ([c9d458d](https://github.com/rknightion/transceiver-exporter/commit/c9d458d583f7b541cdd2941ba37e39a191954a1b))
* publish canonical agent documents ([ed5e312](https://github.com/rknightion/transceiver-exporter/commit/ed5e312351534aeb6d2fb917ff1e01db399cfd82))
* publish canonical agent documents ([f6cdcd6](https://github.com/rknightion/transceiver-exporter/commit/f6cdcd60231ac03a0ff8b37f0da63612d247d888))
* publish canonical agent documents ([77e13b0](https://github.com/rknightion/transceiver-exporter/commit/77e13b012132e0d9cf076a6816b7b6719af89813))
* publish canonical agent documents ([a0a8d3f](https://github.com/rknightion/transceiver-exporter/commit/a0a8d3fedb717bd5837f5ba70c7c0f29fb6857c7))
* publish canonical agent documents ([b8f264e](https://github.com/rknightion/transceiver-exporter/commit/b8f264e9c311eaa5d0151e7d31e5fb72a4e47863))
* publish canonical agent documents ([6c57d33](https://github.com/rknightion/transceiver-exporter/commit/6c57d334915b4cf7e58ecebbaf915c9d3c2c2a5a))
* publish canonical agent documents ([9ca9178](https://github.com/rknightion/transceiver-exporter/commit/9ca9178a6fe6838434691a7f2e5606ff7af64373))
* publish canonical agent documents ([255cd48](https://github.com/rknightion/transceiver-exporter/commit/255cd482283aa3cab0153caa8856a94b3cfd0bce))
* publish canonical agent documents ([0431385](https://github.com/rknightion/transceiver-exporter/commit/0431385402644252916434697850a9a323ce7110))
* publish canonical agent documents ([1db8e40](https://github.com/rknightion/transceiver-exporter/commit/1db8e40e97077974da5a0cec0ee813a8af60af3e))
* publish canonical agent documents ([1e97e9b](https://github.com/rknightion/transceiver-exporter/commit/1e97e9bf3e2fc39523da5ea1765ef4105ef78dce))
* publish canonical agent documents ([23aa26e](https://github.com/rknightion/transceiver-exporter/commit/23aa26e2be244dbe4749ed9e0ffb1cc25607b62b))
* publish canonical agent documents ([60142e1](https://github.com/rknightion/transceiver-exporter/commit/60142e1b2ab22cce9986158f490dd2759c553ac6))
* publish canonical agent documents ([0592f07](https://github.com/rknightion/transceiver-exporter/commit/0592f07bcc928d13ebf96dda2b542caed8f6d649))
* publish canonical agent documents ([70dc4af](https://github.com/rknightion/transceiver-exporter/commit/70dc4afc77d4f72361f62996c91c4f33ceb1fadf))
* publish canonical agent documents ([90ab625](https://github.com/rknightion/transceiver-exporter/commit/90ab625be29218a31ec69a9d476d5ae57ff75501))
* publish canonical agent documents ([a764087](https://github.com/rknightion/transceiver-exporter/commit/a7640870cbd7710c16aa339613a5d25b3f6e1a3d))
* publish canonical agent documents ([800bcc5](https://github.com/rknightion/transceiver-exporter/commit/800bcc5b7f0a3dd631b83cfab9b6e0ab7681562c))
* publish canonical agent documents ([8fd9b10](https://github.com/rknightion/transceiver-exporter/commit/8fd9b1029be57aa3d5abb07a3698ac3765cc6761))
* publish canonical agent documents ([9106bff](https://github.com/rknightion/transceiver-exporter/commit/9106bff49945298a87dd915b92528e2e24b6c539))
* publish canonical agent documents ([99e30b6](https://github.com/rknightion/transceiver-exporter/commit/99e30b64162bc31fc376e7502ba0a2269e209fde))
* publish canonical agent documents ([b939b84](https://github.com/rknightion/transceiver-exporter/commit/b939b848c3dfb2f757e165da092098715fce48e6))
* publish canonical agent documents ([5fc116b](https://github.com/rknightion/transceiver-exporter/commit/5fc116b204e2b054592bc471d922c08d3dfd003f))
* publish public Backlog workspace ([92df5c9](https://github.com/rknightion/transceiver-exporter/commit/92df5c94b14e3f6bcb3f7d17e43b001f67dae3d7))
* put a copy-paste quickstart on the landing page ([c527f66](https://github.com/rknightion/transceiver-exporter/commit/c527f660bee9a8e884a8859704d001ccdc077cbf))
* re-import fan-out protocol (context-cost rules) ([0962df7](https://github.com/rknightion/transceiver-exporter/commit/0962df771a19d958c176b2b8233ecd333b450b2b))
* re-import the fan-out protocol at c1e6cb0 ([957fc50](https://github.com/rknightion/transceiver-exporter/commit/957fc50c526030ec720913c54bfb08e01d957203))
* re-render the fan-out protocol from agent-docs ([6a96261](https://github.com/rknightion/transceiver-exporter/commit/6a96261292cbc563742660dbf374606fba5d5466))
* re-render the fan-out protocol from agent-docs 711db6c ([6a29d16](https://github.com/rknightion/transceiver-exporter/commit/6a29d16bce61d706d13cd666a2eb824f8fb554f1))
* re-render the fan-out protocol from agent-docs b0d76d8 ([c9958a5](https://github.com/rknightion/transceiver-exporter/commit/c9958a5911d89741fdab106cab3e1d7f63853ec1))
* **readme:** lead with what the project is ([508017f](https://github.com/rknightion/transceiver-exporter/commit/508017fb86f1c87525ac047f982ba5b8d780efee))
* repoint moved repo references after the org consolidation ([060ed20](https://github.com/rknightion/transceiver-exporter/commit/060ed20713f7139830f80298fe4c523cba6ea8b5))
* sync agent-docs, a wave's launch message is a file not a chat block ([9e796ac](https://github.com/rknightion/transceiver-exporter/commit/9e796ac6f96e4d3205275e3d0424bf09f1c5897c))
* sync approved fan-out scheduling and route verification ([f7620a7](https://github.com/rknightion/transceiver-exporter/commit/f7620a729bf5ace3dc00fb4559283c19e97ebc28))
* sync Astra routing and default wave reports to files ([428066f](https://github.com/rknightion/transceiver-exporter/commit/428066f9cc485fecbdb27083c96ab7bc3fea7f71))
* sync authorised Astra root judgement ([db36876](https://github.com/rknightion/transceiver-exporter/commit/db368761c9635b88b9aa72609671d6d18f79706f))
* sync cost-aware fan-out routing and prompt guidance ([3d8c251](https://github.com/rknightion/transceiver-exporter/commit/3d8c251453f9109291b0a7fbbf4233714e05d27d))
* sync fan-out async decision-only guidance ([b8eb328](https://github.com/rknightion/transceiver-exporter/commit/b8eb328c5b8678452b03af5fd8f1c98f33c1c2a2))
* sync fan-out protocol from agent-docs ad7abd2 ([b1807fb](https://github.com/rknightion/transceiver-exporter/commit/b1807fb1eea1907d6c9790dfe64c7418eef93c8c))
* sync fan-out protocol, delegated root authority for unattended runs ([3c6f20e](https://github.com/rknightion/transceiver-exporter/commit/3c6f20e2ebbc73e399ff8ec4f20db29fd0c5ab39))
* sync fan-out protocol, explicit add does not bound the commit ([de4fbab](https://github.com/rknightion/transceiver-exporter/commit/de4fbab4aca2fd9188659c05ca35d56c9fe95800))
* sync fixed Astra low orchestration and rescue routing ([ea17d7a](https://github.com/rknightion/transceiver-exporter/commit/ea17d7abaa16a033d8551c4e50d097242c51f262))
* sync nineteen-worker Codex fan-out guidance ([cc0f88b](https://github.com/rknightion/transceiver-exporter/commit/cc0f88be9af634a23628a5ff3287dc285dee2d9d))
* sync polling and integration contracts ([f705017](https://github.com/rknightion/transceiver-exporter/commit/f7050176c5eaf4259368b99251beffdd865cefd0))
* sync root async question policy ([c54215a](https://github.com/rknightion/transceiver-exporter/commit/c54215a1e94cac2fdcc1dd00f11612fbab247032))
* sync same-session fan-out recovery contract ([d378258](https://github.com/rknightion/transceiver-exporter/commit/d378258126c3c8cdf0c49b552bd7f6ec72eab440))
* sync wave orchestration and existing-root contracts ([3522761](https://github.com/rknightion/transceiver-exporter/commit/3522761075c0f9f349cf18ef5c3f84763aa2f649))
* sync wave reliability and worktree contracts ([470b657](https://github.com/rknightion/transceiver-exporter/commit/470b6574b0ec1d33bd771e83c8df311745d0cce3))
* sync wave-root stage authority and lab-Mac GUI gate ([8c9a88d](https://github.com/rknightion/transceiver-exporter/commit/8c9a88d957b440ce9ed10303cefc0cf31326d15e))
* **tracker:** align canonical fan-out protocol ([b571e5e](https://github.com/rknightion/transceiver-exporter/commit/b571e5ea9534c3e65ee3215366d0f897bfef490d))
* **tracker:** correct the canonical owner in the rendered header ([b209dfd](https://github.com/rknightion/transceiver-exporter/commit/b209dfd92630c8d0b8403be6f1354f76467ebbd1))
* **tracker:** re-import the fan-out protocol from canonical ([6574322](https://github.com/rknightion/transceiver-exporter/commit/65743225a5da262349a1aac454bc22936fb481bf))
* **tracker:** render agent documents from the canonical source ([52d93a6](https://github.com/rknightion/transceiver-exporter/commit/52d93a611151932adbc88d62861d22b5d495c2e4))


### Build & CI

* add auto-rc, arm-automerge and ghcr-cleanup ([1b1bd42](https://github.com/rknightion/transceiver-exporter/commit/1b1bd4239b3f1969bef949bb6ccddf765c7706e6))
* **auto-rc:** trigger on CI completion instead of push ([25a860d](https://github.com/rknightion/transceiver-exporter/commit/25a860dc1e93d47eb25fdc1a0f7fe7e08339a5af))
* bump the broker-token action pin ([cf476b6](https://github.com/rknightion/transceiver-exporter/commit/cf476b6ebf6181f99d4717979d015ce42e483b8f))
* docs-sync and grafana-sync targets moved to the m7kni org ([a5c6e9e](https://github.com/rknightion/transceiver-exporter/commit/a5c6e9eb90ee982591d43509b1529ecd6d6268f9))
* move the Go toolchain pin to 1.27.1 ([5d6147c](https://github.com/rknightion/transceiver-exporter/commit/5d6147cc4da3d0df274765a66ae75fab580c4a5d))
* **release:** repin shared binaries workflow, grant attestations: write ([e7037d5](https://github.com/rknightion/transceiver-exporter/commit/e7037d5c552d14e7c605f350e2d956afea90859d))
* repin the release-automation reusables to v1.8.0 ([408b40f](https://github.com/rknightion/transceiver-exporter/commit/408b40f0de99ff7cc7afe512c8520570a043841f))
* repin the shared reusables to v1.18.1 ([19411d8](https://github.com/rknightion/transceiver-exporter/commit/19411d858c797ef4864116d90836fc273dbc606f))
* ship only linux/amd64 and linux/arm64 ([2b50c83](https://github.com/rknightion/transceiver-exporter/commit/2b50c83f3095de7ad142b1231ff6906c69003658))
* upgrade to Go 1.27 ([2d6f5fc](https://github.com/rknightion/transceiver-exporter/commit/2d6f5fcd972a185f0438be54517df0a955453750))

## [1.6.0](https://github.com/rknightion/transceiver-exporter/compare/v1.5.1...v1.6.0) (2026-07-03)


### Features

* use regex to include/exclude interfaces ([003b14d](https://github.com/rknightion/transceiver-exporter/commit/003b14d2f1d5aa127e1d44f36c947e0a9d92b9bd))


### Bug Fixes

* **interfaces-regex:** check for valid regex at start of scrape ([0a5c216](https://github.com/rknightion/transceiver-exporter/commit/0a5c21690378dbbe737bad7684747a2024018265))
* **interfaces-regex:** compile at startup ([e2fd2ee](https://github.com/rknightion/transceiver-exporter/commit/e2fd2eefac7c4681832034578e1f77cc562d1954))
* revert version bump ([b806da7](https://github.com/rknightion/transceiver-exporter/commit/b806da7dc72e7c0da2966cfd9b2df2bc8c158cfc))
* run container as root for ethtool EEPROM access ([8eeb7f3](https://github.com/rknightion/transceiver-exporter/commit/8eeb7f38028c9ab2117fffd39bbc7eb22d7dab99))


### Refactor

* make version variable to support dynamic injection during build ([ffe6b2b](https://github.com/rknightion/transceiver-exporter/commit/ffe6b2b03c5fb0fb6efe3e915faff676e0f61b9f))


### Documentation

* reorganize and expand Docker Compose configuration documentation ([fafeab3](https://github.com/rknightion/transceiver-exporter/commit/fafeab3079d8c4962204a82ec3633776c6d95e3b))


### Build & CI

* add 386 and ARM/v7 architecture builds to Docker publish workflow ([c43e551](https://github.com/rknightion/transceiver-exporter/commit/c43e551eb7a0bf1c3a8033f747b96477f8895e13))
* add Codacy coverage upload and repo-local path excludes ([92a1430](https://github.com/rknightion/transceiver-exporter/commit/92a1430ee46e3e6fdde2c064d99b26a2fd5c1d76))
* add Docker containerization support ([fdbdb23](https://github.com/rknightion/transceiver-exporter/commit/fdbdb23eb62711091ae7477f644e3dabb4f72b7b))
* add GitHub Actions workflow for multi-architecture Docker image publishing ([04838eb](https://github.com/rknightion/transceiver-exporter/commit/04838eb82d0fc0168b083be437d922a070fc98f3))
* add OpenSSF Scorecard via shared reusable workflow ([77b8e47](https://github.com/rknightion/transceiver-exporter/commit/77b8e4724b914255fc4dd2caf27a4babcc53e1b9))
* add Snyk monitor; credit original wobcom authors ([a54906e](https://github.com/rknightion/transceiver-exporter/commit/a54906e6c6447aaeaee0c9828fd055bd6f199d02))
* adopt shared container-publish + snyk reusables; de-fork module path ([53663a9](https://github.com/rknightion/transceiver-exporter/commit/53663a951f31c9fe86fd7af1b182ce9e40199c38))
* bump shared rknightion reusables to v1.3.1 ([d196d9a](https://github.com/rknightion/transceiver-exporter/commit/d196d9a6a38afa8c1a200e670c0f32e3f91c0acd))
* drop CodeQL pull_request trigger to trim Actions fan-out ([3cce558](https://github.com/rknightion/transceiver-exporter/commit/3cce558eee4c3aee548ba997f34e2ea9e6fe5bfa))
* Drop support for 386 architecture ([249e259](https://github.com/rknightion/transceiver-exporter/commit/249e259d0b1f22dcfe7b2ab2d90bc802250605c1))
* Initialize GH Actions ([9d40b48](https://github.com/rknightion/transceiver-exporter/commit/9d40b485760a93575a5b845f6f0b02a960f29ecc))
* keyless-sign release binaries (supply-chain parity) ([935547f](https://github.com/rknightion/transceiver-exporter/commit/935547f41781b9ce511645e10ddc01b7a3384685))
* migrate release binaries to GoReleaser via shared binaries reusable ([add6885](https://github.com/rknightion/transceiver-exporter/commit/add6885b14c63382a5cb53e1e3333e3781783ad3))
* pin shared rknightion reusables to v1.0.0 ([70ae3df](https://github.com/rknightion/transceiver-exporter/commit/70ae3df15407f8a807b9bf69d7831d89db74d0e1))
* refine Docker image tagging strategy for different build contexts ([ec27d6c](https://github.com/rknightion/transceiver-exporter/commit/ec27d6c3ba47883109c1b5e4975dec2c888ef0d6))
* Remove GitLab CI residue ([cc93401](https://github.com/rknightion/transceiver-exporter/commit/cc93401722b46c301cdc2e873fba7ca0c8d5cd09))
* remove notify-maintainer-on-new-issue workflow ([b14eaba](https://github.com/rknightion/transceiver-exporter/commit/b14eaba4671639aae5eb0f1c746ae13ebd9ea80b))
* Run lint checks on every push ([0c52d1e](https://github.com/rknightion/transceiver-exporter/commit/0c52d1e4188a1b2cf2f339ad612f66b9662e3a3a))

## 1.5.1 - 2025-03-03
### Changes
* Fixed a bug when setting include / exclude regex to nil
* Added more logging and minor refactors

## 1.5.0 - 2024-05-06
### Changes
* Added the option to include and exclude interfaces with regex
  * Thanks @rwxd for this contribution! 

## 1.4.1 - 2023-08-01
### Changes
* --version now returns the correct version

## 1.4.0 - 2023-07-10
### Changes
* Added the option to exclude admin down interfaces
  * `-exclude.interfaces-down`
  * Thanks @4xoc for this contribution! 

## 1.3.0 - 2023-06-14
### Changes
* Added the option to include specific interfaces
  * `-include.interfaces`
  * Thanks @SRv6d for this contribution! 

## 1.2.0 - 2023-06-07
### Changes
* Added arm binary to CI

## 1.1.0 - 2022-08-25
### Changes
* Added the option to export optical power in dBm instead of mW
  * `-collector.optical-power-in-dbm`
  * Thanks for @BarbarossaTM (Cloudflare) for contributing this feature.
* Updated dependencies
  * Switched from deprecated `prometheus/common/log` to `sirupsen/logrus`

### Notes
* For this release we moved the repository from GitLab to GitHub.

## 1.0.1 - 2020-07-14
### Changes
* Switched to GoLang compliant versioning scheme
* Fixed a bug where the scrape would fail due to reading bad data

## 1.0 -  2020-07-13
### Changes
* Initial release
