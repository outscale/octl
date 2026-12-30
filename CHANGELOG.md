# 📜 Changelog

## [v0.0.39-preview.2](https://github.com/outscale/octl/releases/tag/v0.0.39-preview.2) - 2026-12-30

### ✨ Added
* ✨ feat(storage): sync command by @ryohkhn in https://github.com/outscale/octl/pull/449
### 🐛 Fixed
* 🐛 fix(kube): project/cluster use took the wrong profile by @jfbus in https://github.com/outscale/octl/pull/450
### 📦 Dependency updates
* ⬆️ deps(gomod): update module github.com/itchyny/gojq to v0.12.21 by @Open-Source-Bot in https://github.com/outscale/octl/pull/451
* ⬆️ deps(gomod): update module golang.org/x/tools to v0.54.0 by @Open-Source-Bot in https://github.com/outscale/octl/pull/455
### 🌱 Others
* 🚸 ux: update to preview releases by @jfbus in https://github.com/outscale/octl/pull/447
* ✅ tests: add unit tests by @jfbus in https://github.com/outscale/octl/pull/445


## [v0.0.38](https://github.com/outscale/octl/releases/tag/v0.0.38) - 2026-12-16

### ✨ Added
* 🚸 ux(iaas): sort access keys by state and expiration date by @jfbus in https://github.com/outscale/octl/pull/426
### 🛠️ Changed / Refactoring
* 🚸 ux(iaas): show expired state for unusable ak in table output by @ryohkhn in https://github.com/outscale/octl/pull/424
* 🔇 logs: only display 'Credentials from' once by @jfbus in https://github.com/outscale/octl/pull/430
### 📦 Dependency updates
* ⬆️ deps: SDK v3.0.0-rc.8 by @jfbus in https://github.com/outscale/octl/pull/421
* ⬆️ deps(gomod): update go toolchain directive to v1.27.5 by @Open-Source-Bot in https://github.com/outscale/octl/pull/429
* ⬆️ SDK v3.0.0 by @jfbus in https://github.com/outscale/octl/pull/427
* ⬆️ deps(gomod): update module github.com/gabriel-vasile/mimetype to v1.4.16 by @Open-Source-Bot in https://github.com/outscale/octl/pull/389


## [v0.0.37](https://github.com/outscale/octl/releases/tag/v0.0.37) - 2026-12-01

### ✨ Added
* 🚸 ux(output): replace -o raw with -o json --raw / do not hide 0 values in yaml by @jfbus in https://github.com/outscale/octl/pull/401
* 🚸 ux(--watch): display disappearing rows in --watch by @jfbus in https://github.com/outscale/octl/pull/403
* ✨ feat(storage): bucket teardown command by @ryohkhn in https://github.com/outscale/octl/pull/408
* ✨ feat(storage): object teardown command by @ryohkhn in https://github.com/outscale/octl/pull/409
### 🛠️ Changed / Refactoring
* 🚸 ux(storage): add --version flag to 'object describe' by @ryohkhn in https://github.com/outscale/octl/pull/400
* 🚸 ux(iaas): change apiaccespolicy output to yaml by @ryohkhn in https://github.com/outscale/octl/pull/411
* 🚸 ux(iaas): add colors for ReadVmsHealth states by @jfbus in https://github.com/outscale/octl/pull/418
### 🐛 Fixed
* 🐛 fix(yaml): display oneOf attributes by @jfbus in https://github.com/outscale/octl/pull/402
* 🐛 fix(update): avoid displaying update message twice by @jfbus in https://github.com/outscale/octl/pull/404
* 🐛 fix(net_teardown): route_table can be linked to a net by @ryohkhn in https://github.com/outscale/octl/pull/410
### 📦 Dependency updates
* ⬆️ deps(gomod): update go toolchain directive to v1.27.4 by @Open-Source-Bot in https://github.com/outscale/octl/pull/394
* ⬆️ deps(dockerfile): update gcr.io/distroless/static-debian13:debug docker digest to ebd3275 by @Open-Source-Bot in https://github.com/outscale/octl/pull/397
* ⬆️ deps(gomod): update module github.com/itchyny/gojq to v0.12.20 by @Open-Source-Bot in https://github.com/outscale/octl/pull/405


## [v0.0.36](https://github.com/outscale/octl/releases/tag/v0.0.36) - 2026-11-12

### 💥 Breaking
* 💥 change(kube): rename --allow-from to --admin-whitelist in cluster create by @jfbus in https://github.com/outscale/octl/pull/391
### 🛠️ Changed / Refactoring
* 🚸 ux: add color to starting state by @jfbus in https://github.com/outscale/octl/pull/386
### 📦 Dependency updates
* ⬆️ deps(dockerfile): update gcr.io/distroless/static-debian13:debug docker digest to 63b4c00 by @Open-Source-Bot in https://github.com/outscale/octl/pull/378
* ⬆️ deps: SDK v3.0.0-rc.6 by @jfbus in https://github.com/outscale/octl/pull/392


## [v0.0.35](https://github.com/outscale/octl/releases/tag/v0.0.35) - 2026-10-21

### 📦 Dependency updates
* ⬆️ deps(gomod): update module golang.org/x/tools to v0.52.0 by @Open-Source-Bot in https://github.com/outscale/octl/pull/374
* ⬆️ deps(dockerfile): update gcr.io/distroless/static-debian13:debug docker digest to fdd11b2 by @Open-Source-Bot in https://github.com/outscale/octl/pull/369
* ⬆️ deps(gomod): update module github.com/outscale/goutils/sdk to v0.0.10 by @Open-Source-Bot in https://github.com/outscale/octl/pull/371
* ⬆️ deps(gomod): update module github.com/gabriel-vasile/mimetype to v1.4.15 by @Open-Source-Bot in https://github.com/outscale/octl/pull/293
* ⬆️ deps(gomod): update go toolchain directive to v1.27.2 by @Open-Source-Bot in https://github.com/outscale/octl/pull/370
* ⬆️ deps(gomod): update go toolchain directive to v1.27.3 by @Open-Source-Bot in https://github.com/outscale/octl/pull/376


## [v0.0.34](https://github.com/outscale/octl/releases/tag/v0.0.34) - 2026-10-14

### ✨ Added
* ✨ feat(silence): --silent silences spinners by @jfbus in https://github.com/outscale/octl/pull/364
* ✨ feat(iaas): add vm restart by @jfbus in https://github.com/outscale/octl/pull/365
### 🛠️ Changed / Refactoring
* 🔊 logs: log errors in verbose mode by @jfbus in https://github.com/outscale/octl/pull/352
### 📝 Documentation
* 📝 compliance files and workflow by @outscale-rce in https://github.com/outscale/octl/pull/349
* 🚸 ux: add enum values in usage by @jfbus in https://github.com/outscale/octl/pull/358
* 📝 doc: fix iaas policyversion args by @jfbus in https://github.com/outscale/octl/pull/360
### 🐛 Fixed
* 🐛 fix(flags): support float flags by @jfbus in https://github.com/outscale/octl/pull/359
* 🐛 fix(output): elapsed was missing in table format by @jfbus in https://github.com/outscale/octl/pull/361
* 🐛 fix: prompt flags were ignored by @jfbus in https://github.com/outscale/octl/pull/366
* 🐛 fix(watch): dedup only on visible fields by @jfbus in https://github.com/outscale/octl/pull/363


## [v0.0.33](https://github.com/outscale/octl/releases/tag/v0.0.33) - 2026-09-21

### ✨ Added
* ✨ feat(iaas): add elapsed time in readconsole --watch by @jfbus in https://github.com/outscale/octl/pull/338
* ✨ feat(iaas): add securitygroup rules + simplify flags in securitygrouprule create by @jfbus in https://github.com/outscale/octl/pull/342
* ✨ feat(kube): add --print-path flag to cluster kubeconfig by @jfbus in https://github.com/outscale/octl/pull/346
### 🛠️ Changed / Refactoring
* 🚸 ux(iaas): improve base64 & file flags use + retrocompatibility by @jfbus in https://github.com/outscale/octl/pull/345
### 🐛 Fixed
* 🚸 ux(yaml): display round numbers as int by @jfbus in https://github.com/outscale/octl/pull/341
### 📦 Dependency updates
* ⬆️ deps(dockerfile): update gcr.io/distroless/static-debian13:debug docker digest to 07148a6 by @Open-Source-Bot in https://github.com/outscale/octl/pull/343


## [v0.0.32](https://github.com/outscale/octl/releases/tag/v0.0.32) - 2026-09-14

### ✨ Added
* ✨ feat(iaas): --watch support for readconsole by @jfbus in https://github.com/outscale/octl/pull/315
* ✨ feat(iaas): add --force flag to vm stop by @jfbus in https://github.com/outscale/octl/pull/318
* 🚸 ux(iaas): add vm stophistory / vm states as table by @jfbus in https://github.com/outscale/octl/pull/307
* 🚸 ux(kube): add --control-plane/--version/--subregions autocompletion by @jfbus in https://github.com/outscale/octl/pull/326
* ✨ feat(kube): add cluster use to set a default value for --cluster by @jfbus in https://github.com/outscale/octl/pull/327
* 🚸 ux: YAML syntax highlighting by @jfbus in https://github.com/outscale/octl/pull/329
* ✨ feat(output): add rawyaml output by @jfbus in https://github.com/outscale/octl/pull/335
### 🛠️ Changed / Refactoring
* ♻️ refacto: --silent refactoring by @jfbus in https://github.com/outscale/octl/pull/310
* ⚡️ perfs: disable markdown, fix zip loading by @jfbus in https://github.com/outscale/octl/pull/314
* 🚸 ux: allow base64 encoded files as base64File flag value by @jfbus in https://github.com/outscale/octl/pull/316
* ♻️ refacto(init): pregenerate command tree at build time by @jfbus in https://github.com/outscale/octl/pull/317
* 💬 help(iaas): fix typo in usage by @jfbus in https://github.com/outscale/octl/pull/320
* 🔒️ security: sanitize sensitive data/personal info in profile output & logs by @jfbus in https://github.com/outscale/octl/pull/321
* ♻️ refacto: Go 1.27 modernizations by @jfbus in https://github.com/outscale/octl/pull/330
### 🐛 Fixed
* 🐛 fix(aliases): aliases to iterating flags were broken by @jfbus in https://github.com/outscale/octl/pull/324
### 📦 Dependency updates
* ⬆️ deps(gomod): update go toolchain directive to v1.27.1 by @Open-Source-Bot in https://github.com/outscale/octl/pull/323
* ⬆️ deps(gomod): update module github.com/stretchr/testify to v1.12.1 by @Open-Source-Bot in https://github.com/outscale/octl/pull/305
* ⬆️ deps(dockerfile): update gcr.io/distroless/static-debian13:debug docker digest to 53cd815 by @Open-Source-Bot in https://github.com/outscale/octl/pull/312
* ⬆️ deps(terraform): update terraform outscale to v1.8.0 by @Open-Source-Bot in https://github.com/outscale/octl/pull/311


## [v0.0.31](https://github.com/outscale/octl/releases/tag/v0.0.31) - 2026-08-20

### ✨ Added
* 🚸 ux(iaas): improve netpeering state in table output by @jfbus in https://github.com/outscale/octl/pull/280
* ✨ feat(oks): add apis for all CRDs, add netpeering/ippool/oosaccess aliases by @jfbus in https://github.com/outscale/octl/pull/281
* ✨ feat(preferences): profile-based preferences by @jfbus in https://github.com/outscale/octl/pull/285
* ✨ feat(storage): automatic content-type detection in object put by @jfbus in https://github.com/outscale/octl/pull/286
* ✨ feat: add --silent/-s to silence messages by @jfbus in https://github.com/outscale/octl/pull/302
### 🛠️ Changed / Refactoring
* ♻️ refacto(kube): refactoring of project/cluster name handling by @jfbus in https://github.com/outscale/octl/pull/283
### 📝 Documentation
* 📝 doc(README): Update instructions for Homebrew + a tiny edit by @chrisfinazzo in https://github.com/outscale/octl/pull/279
### 🐛 Fixed
* 🚸 ux(storage): fix bucket delete prompt by @jfbus in https://github.com/outscale/octl/pull/282
### 📦 Dependency updates
* ⬆️ deps(gomod): update module github.com/gabriel-vasile/mimetype to v1.4.14 by @Open-Source-Bot in https://github.com/outscale/octl/pull/284
* ⬆️ deps(gomod): update go toolchain directive to v1.26.6 by @Open-Source-Bot in https://github.com/outscale/octl/pull/297
* ⬆️ bump: bump oapi to 1.42 by @jobs62 in https://github.com/outscale/octl/pull/295
* ⬆️ deps(gomod): update module github.com/outscale/goutils/sdk to v0.0.6 by @Open-Source-Bot in https://github.com/outscale/octl/pull/299
* ⬆️ deps(gomod): update module golang.org/x/mod to v0.40.0 by @Open-Source-Bot in https://github.com/outscale/octl/pull/306


## [v0.0.30](https://github.com/outscale/octl/releases/tag/v0.0.30) - 2026-07-17

### ✨ Added
* ✨ feat: add --watch by @jfbus in https://github.com/outscale/octl/pull/263
* ✨ feat: add --max-pages by @jfbus in https://github.com/outscale/octl/pull/264
* ✨ feat: add reverse filter by @jfbus in https://github.com/outscale/octl/pull/266
* ✨ feat(iaas): improve apilog ls + add apilog tail by @jfbus in https://github.com/outscale/octl/pull/267
* ✨ feat(watch): add elapsed column by @jfbus in https://github.com/outscale/octl/pull/270
* 🚸 ux(iaas): allow use of device name instead of volume id by @jfbus in https://github.com/outscale/octl/pull/268
### 🛠️ Changed / Refactoring
* ♻️ refacto(jq): isolate json conversion filter by @jfbus in https://github.com/outscale/octl/pull/262
### 🐛 Fixed
* 🐛 fix(watch): consecutive calls fetched consecutive pages by @jfbus in https://github.com/outscale/octl/pull/265
* 🧵 fix(watch): avoid potential race by @jfbus in https://github.com/outscale/octl/pull/272
### 📦 Dependency updates
* ⬆️ deps(dockerfile): update gcr.io/distroless/static-debian13:debug docker digest to e741251 by @Open-Source-Bot in https://github.com/outscale/octl/pull/254


## [v0.0.29](https://github.com/outscale/octl/releases/tag/v0.0.29) - 2026-07-13

### ✨ Added
* ✨ feat: --dry-run by @jfbus in https://github.com/outscale/octl/pull/248
* ✨ feat(storage): presigned PutObject/DeleteObject URLs by @jfbus in https://github.com/outscale/octl/pull/247
### 🛠️ Changed / Refactoring
* 🚸 ux: fix kube api usage by @jfbus in https://github.com/outscale/octl/pull/241
* 🚸 ux(profile): add profile name in profile current by @jfbus in https://github.com/outscale/octl/pull/246
* 🚸 ux(kube): use id_or_name as primary field / missing flags in cluster kubeconfig by @jfbus in https://github.com/outscale/octl/pull/249
### 📝 Documentation
* 📝 doc(usage): label required flags by @jfbus in https://github.com/outscale/octl/pull/250
### 🐛 Fixed
* 🐛 fix(kubectl): kubectl does not report the kubectl version by @jfbus in https://github.com/outscale/octl/pull/239
* 🐛 fix: avoid duplicate service group in usage by @jfbus in https://github.com/outscale/octl/pull/240
* 🐛 fix(version): fix pkg versions in --version by @jfbus in https://github.com/outscale/octl/pull/242
### 📦 Dependency updates
* ⬆️ deps(gomod): update module golang.org/x/mod to v0.37.0 by @Open-Source-Bot in https://github.com/outscale/octl/pull/244
* ⬆️ deps(gomod): update module golang.org/x/tools to v0.47.0 by @Open-Source-Bot in https://github.com/outscale/octl/pull/245
* ⬆️ deps(gomod): update kubernetes monorepo to v0.36.2 by @Open-Source-Bot in https://github.com/outscale/octl/pull/216
* ⬆️ deps(gomod): update module github.com/outscale/goutils/sdk to v0.0.5 by @Open-Source-Bot in https://github.com/outscale/octl/pull/251
* ⬆️ deps(gomod): update module golang.org/x/tools to v0.48.0 by @Open-Source-Bot in https://github.com/outscale/octl/pull/253
### 🌱 Others
* 🚀 release v0.0.28 by @jfbus in https://github.com/outscale/octl/pull/233


## [v0.0.28] - 2026-06-29

### ✨ Added
* 🚸 ux(iaas): add sg alias to securitygroup by @jfbus in https://github.com/outscale/octl/pull/231
* ✨ feat(kube): add command to create CCM/CSI secrets by @jfbus in https://github.com/outscale/octl/pull/229
* 🐛 fix(kube): add missing --project flag on cluster commands by @jfbus in https://github.com/outscale/octl/pull/230

## [v0.0.27] - 2026-06-24

### ✨ Added
* ✨ feat(storage): add missing flags to object download by @jfbus in https://github.com/outscale/octl/pull/227
### 🛠️ Changed / Refactoring
* 🚸 ux: iaas image columns by @jfbus in https://github.com/outscale/octl/pull/224
### 🐛 Fixed
* 🐛 fix: allow --filter to work with null values by @jfbus in https://github.com/outscale/octl/pull/225
### 📦 Dependency updates
* ⬆️ deps(gomod): update module github.com/outscale/goutils/sdk to v0.0.4 by @Open-Source-Bot in https://github.com/outscale/octl/pull/222


## [v0.0.26] - 2026-06-16

### ✨ Added
* ✨ feat(iaas): add consumption aggregate commands by @jfbus in https://github.com/outscale/octl/pull/200
### 🛠️ Changed / Refactoring
* 🚸 ux(iaas): success output on vm start/stop by @jfbus in https://github.com/outscale/octl/pull/214
* 🚸 ux: updated status colors by @jfbus in https://github.com/outscale/octl/pull/218
### 📝 Documentation
* 📝 doc: insecure mode by @jfbus in https://github.com/outscale/octl/pull/217
* 📝 doc: update project stage badge to graduated by @outscale-rce in https://github.com/outscale/octl/pull/219
### 🗑️ Removed
* 🔥 cleanup(kube): remove kube kubeconfig by @jfbus in https://github.com/outscale/octl/pull/215

## [v0.0.25] - 2026-06-08

### 🛠️ Changed / Refactoring
* 👷 build: build octl with Go 1.26.4 by @jfbus in https://github.com/outscale/octl/pull/207
### 🐛 Fixed
* 🐛 fix(profile): fix profile ls output by @jfbus in https://github.com/outscale/octl/pull/209
### 📦 Dependency updates
* ⬆️ deps(dockerfile): update gcr.io/distroless/static-debian13:debug docker digest to 8555404 by @Open-Source-Bot in https://github.com/outscale/octl/pull/193

## [v0.0.24] - 2026-06-04

### ✨ Added
* ✨ feat(storage): url presigning by @jfbus in https://github.com/outscale/octl/pull/197
* ✨ feat(iaas): add default dates to consumption list by @jfbus in https://github.com/outscale/octl/pull/199

## [v0.0.23] - 2026-05-20

### ✨ Added
* ✨ feat(kube): add --node-labels and --node-annotations to nodepool create by @jfbus in https://github.com/outscale/octl/pull/190
### 🛠️ Changed / Refactoring
* ♻️ refacto(kube): refactored kubectl args & flags by @jfbus in https://github.com/outscale/octl/pull/189
### 📝 Documentation
* 📝 doc: updated overview by @jfbus in https://github.com/outscale/octl/pull/191
### 📦 Dependency updates
* ⬆️ deps(gomod): update module golang.org/x/tools to v0.45.0 by @Open-Source-Bot in https://github.com/outscale/octl/pull/182

## [v0.0.22] - 2026-05-19

### ✨ Added
* ✨ feat(kube): add OKS aliases by @jfbus in https://github.com/outscale/octl/pull/142
* 🚸 ux(jq): jq should always return a list by @jfbus in https://github.com/outscale/octl/pull/158
* ✨ feat(metadata): add metadata commands by @jfbus in https://github.com/outscale/octl/pull/162
* ✨ feat(flags): allow json content in addition to filename by @jfbus in https://github.com/outscale/octl/pull/173
### 📝 Documentation
* 📝 doc(README): updated install section by @jfbus in https://github.com/outscale/octl/pull/178
### 🐛 Fixed
* 🐛 fix(kube): fix crash with invalid kubeconfig content by @jfbus in https://github.com/outscale/octl/pull/175
* 🐛 fix(kube): config/profile/verbose flags on piped commands, tags by @jfbus in https://github.com/outscale/octl/pull/183
### 📦 Dependency updates
* 📌 deps: lock aws sdk version by @jfbus in https://github.com/outscale/octl/pull/153
* ⬆️ deps(gomod): update module github.com/itchyny/gojq to v0.12.19 by @Open-Source-Bot in https://github.com/outscale/octl/pull/150
* ⬆️ deps(gomod): update module github.com/mattn/go-isatty to v0.0.21 by @Open-Source-Bot in https://github.com/outscale/octl/pull/159
* ⬆️ deps(gomod): update module golang.org/x/mod to v0.35.0 by @Open-Source-Bot in https://github.com/outscale/octl/pull/160
* ⬆️ deps(dockerfile): pin gcr.io/distroless/static-debian13 docker tag to a77dbde by @Open-Source-Bot in https://github.com/outscale/octl/pull/169
* ⬆️ deps(gomod): update module golang.org/x/tools to v0.44.0 by @Open-Source-Bot in https://github.com/outscale/octl/pull/171
* ⬆️ deps: bump go, pin goreleaser by @jfbus in https://github.com/outscale/octl/pull/174
* ⬆️ deps(gomod): update module github.com/outscale/osc-sdk-go/v3 to v3.0.0-rc.2 by @Open-Source-Bot in https://github.com/outscale/octl/pull/179

## [v0.0.21] - 2026-04-03

### ✨ Added
* ✨ feat(storage): more bucket aliases by @jfbus in https://github.com/outscale/octl/pull/141
* 🚸 ux(storage): bucket describe/objectlock, object acl/retention/tagging/copy by @jfbus in https://github.com/outscale/octl/pull/145
### 🛠️ Changed / Refactoring
* 🚨 lint: modernize fixes by @jfbus in https://github.com/outscale/octl/pull/147
* 👽️ homebrew: use homebrew for updates by @jfbus in https://github.com/outscale/octl/pull/148

## [v0.0.20] - 2026-03-24

### ✨ Added
* ✨ feat(waitfor): run query until jq condition by @jfbus in https://github.com/outscale/octl/pull/139
### 🐛 Fixed
* 🐛 fix: missing int64 flags by @jfbus in https://github.com/outscale/octl/pull/138

## [v0.0.19] - 2026-03-19

### 🐛 Fixed
* 🐛 fix(iaas): fix iaas vm ls by @jfbus in https://github.com/outscale/octl/pull/133
### 🌱 Others
* 🔒️ security: check signature during updates by @jfbus in https://github.com/outscale/octl/pull/135

## [v0.0.18] - 2026-03-18

### ✨ Added
* ✨ feat(iaas): add nic unlink by @jfbus in https://github.com/outscale/octl/pull/124
* ✨ feat(iaas): add net teardown by @jfbus in https://github.com/outscale/octl/pull/129
### 🛠️ Changed / Refactoring
* 🚸 ux(vm/lbu): migrate vmshealth/vmsstate to lbu/vm subcommands by @jfbus in https://github.com/outscale/octl/pull/120
* 🚨 lint: linter fixes by @jfbus in https://github.com/outscale/octl/pull/119
### 🗑️ Removed
* 🔥 cleanup: remove useless config by @jfbus in https://github.com/outscale/octl/pull/125
### 🐛 Fixed
* 🐛 fix(iaas): fix policyversion delete by @jfbus in https://github.com/outscale/octl/pull/130
* 🐛 fix(iaas): remove duplicate column in net/subnet/subregion by @jfbus in https://github.com/outscale/octl/pull/131
### 📦 Dependency updates
* ⬆️ deps(gomod): update module golang.org/x/tools to v0.43.0 by @Open-Source-Bot in https://github.com/outscale/octl/pull/126
* ⬆️ deps: upgrade Go SDK to v3.0.0-rc.1 by @jfbus in https://github.com/outscale/octl/pull/132

## [v0.0.17] - 2026-03-10

### ✨ Added
* 🍻 feat: Add signature verification to update process by @jobs62 in https://github.com/outscale/octl/pull/86
* ✨ feat(storage): add bucket versioning/encyption aliases by @jfbus in https://github.com/outscale/octl/pull/112

## [v0.0.16] - 2026-03-09

### 📝 Documentation
* 📝 doc: autogenerate reference doc by @jfbus in https://github.com/outscale/octl/pull/107
### 📦 Dependency updates
* ⬆️ deps(gomod): update module github.com/aws/smithy-go to v1.24.2 by @Open-Source-Bot in https://github.com/outscale/octl/pull/91
* ⬆️ deps(gomod): update module github.com/aws/aws-sdk-go-v2/service/s3 to v1.96.2 by @Open-Source-Bot in https://github.com/outscale/octl/pull/90
* ⬆️ deps(gomod): update module github.com/samber/lo to v1.53.0 by @Open-Source-Bot in https://github.com/outscale/octl/pull/102
* ⬆️ deps(gomod): update aws-sdk-go-v2 monorepo by @Open-Source-Bot in https://github.com/outscale/octl/pull/111
### 🌱 Others
* ✨ feat(output): CSV format by @jfbus in https://github.com/outscale/octl/pull/103

## [v0.0.15] - 2026-03-05

### ✨ Added
* 🚸 ux: group top level commands by @jfbus in https://github.com/outscale/octl/pull/96
### 🛠️ Changed / Refactoring
* ♻️ refactor(columns): fetch column content using jq, not expr by @jfbus in https://github.com/outscale/octl/pull/99
* 💄 ui(delete): newline after success message by @jfbus in https://github.com/outscale/octl/pull/100
### 🗑️ Removed
* ⚡️ reduce binary size by @jfbus in https://github.com/outscale/octl/pull/98

## [v0.0.14] - 2026-03-04

### ✨ Added
* ⚗️ feat(oos): experimental oos client by @jfbus in https://github.com/outscale/octl/pull/81
* 🚸 ux(update): display changelog after update by @jfbus in https://github.com/outscale/octl/pull/93
* ✨ feat(output): output to a file by @jfbus in https://github.com/outscale/octl/pull/92
* ✨ feat(chaining): allow chaining with arbitrary json by @jfbus in https://github.com/outscale/octl/pull/87
* 🚸 ux(single): replace single format option with --single flag by @jfbus in https://github.com/outscale/octl/pull/94
* 🚸 ux(flags): fix case on some aliases, replace --subregion-name with --subregion by @jfbus in https://github.com/outscale/octl/pull/89

## [v0.0.13] - 2026-02-25

### 📝 Documentation
* 📝 doc : fixes, improvements & doc tree by @outscale-rce in https://github.com/outscale/octl/pull/76
### 🗑️ Removed
* ♻️ refacto(iaas): reworked policy/user aliases by @jfbus in https://github.com/outscale/octl/pull/79
### 🐛 Fixed
* 🐛 fix(update): no update if already the latest version by @jfbus in https://github.com/outscale/octl/pull/78

## [v0.0.12] - 2026-02-24

### ✨ Added
* ✨ feat(iaas): add aliases (link/unlink, ...) by @jfbus in [#74](https://github.com/outscale/octl/pull/74)

### 🛠️ Changed / Refactoring
* 💄 ui: markdown command help + shorter flag help by @jfbus in [#75](https://github.com/outscale/octl/pull/75)

## [v0.0.11] - 2026-02-23

### ✨ Added
* ✨ feat(flags): add file based flags (keys, policies) by @jfbus in [#72](https://github.com/outscale/octl/pull/72)

### 🐛 Fixed
* 🥅 errors: hide github api errors by @jfbus in [#70](https://github.com/outscale/octl/pull/70)
* 🐛 fix(profile): fix profile loading priority by @jfbus in [#71](https://github.com/outscale/octl/pull/71)

## [v0.0.10] - 2026-02-20

### ✨ Added
* ✨ feat(iaas): iterate over API pages by @jfbus in [#57](https://github.com/outscale/octl/pull/57)
* ✨ feat: add filters, move jq to filter by @jfbus in [#60](https://github.com/outscale/octl/pull/60)
* ✨ feat(iaas): allow multiple describe/updates/deletes by @jfbus in [#62](https://github.com/outscale/octl/pull/62)
* ✨ feat(iaas): vm start/stop by @jfbus in [#68](https://github.com/outscale/octl/pull/68)
* ✨ feat(iaas): vm readconsole by @jfbus in [#69](https://github.com/outscale/octl/pull/69)

### 🛠️ Changed / Refactoring
* 🚸 ux(profile): autocomplete --profile with profile names by @jfbus in [#58](https://github.com/outscale/octl/pull/58)
* 🚸 ux(catalog): add columns for catalog + sort table by @jfbus in [#63](https://github.com/outscale/octl/pull/63)

### 🐛 Fixed
* 🐛 fix: single responses were converted to lists by @jfbus in [#61](https://github.com/outscale/octl/pull/61)
* 💩 poop: hardcode a pagination limit to avoid infinite loops by @jfbus in [#67](https://github.com/outscale/octl/pull/67)

## [v0.0.9] - 2026-02-18

### ✨ Added
* ✨ feat(iaas): add create/update aliases by @jfbus in [#51](https://github.com/outscale/octl/pull/51)
* ✨ feat(iaas): more table definitions (apilogs, ...) by @jfbus in [#54](https://github.com/outscale/octl/pull/54)
* ✨ feat(iaas): quotas & exploded lists by @jfbus in [#56](https://github.com/outscale/octl/pull/56)

### 🐛 Fixed
* 🐛 fix(spinner): cursor not reappearing after spinner display by @jfbus in [#52](https://github.com/outscale/octl/pull/52)
* 🐛 fix(iaas): some flags were wrongly marked as required by @jfbus in [#53](https://github.com/outscale/octl/pull/53)

### 📦 Dependency updates
* ⬆️ deps(gomod): update module github.com/expr-lang/expr to v1.17.8 by @Open-Source-Bot in [#55](https://github.com/outscale/octl/pull/55)
* ⬆️ deps(gomod): update module golang.org/x/mod to v0.33.0 by @Open-Source-Bot in [#40](https://github.com/outscale/octl/pull/40)

## [v0.0.8] - 2026-02-17

### ✨ Added
* ✨ feat(columns): + to add columns to output by @jfbus in [#44](https://github.com/outscale/octl/pull/44)
* ✨ feat: add profile management commands by @jfbus in [#45](https://github.com/outscale/octl/pull/45)

### 🛠️ Changed / Refactoring
* 🚸 ux: add spinner on long API calls by @jfbus in [#49](https://github.com/outscale/octl/pull/49)

### 🐛 Fixed
* 🐛 fix: fix compilation bug by @jfbus in [#50](https://github.com/outscale/octl/pull/50)

## [v0.0.7] - 2026-02-13

### ✨ Added
* ✨ feat: add delete aliases by @jfbus in [#38](https://github.com/outscale/octl/pull/38)

### 🛠️ Changed / Refactoring
* 💄 ui(confirm): use borders for confirm options by @jfbus in [#41](https://github.com/outscale/octl/pull/41)

### 🐛 Fixed
* 🐛 fix(errors): api errors crashed the output by @jfbus in [#39](https://github.com/outscale/octl/pull/39)

## [v0.0.6] - 2026-02-12

### ✨ Added
* ✨ feat: add OKS provider by @jobs62 in [#34](https://github.com/outscale/octl/pull/34)

### 🛠️ Changed / Refactoring
* 🚸 ux: add some entity aliases/columns definition by @jfbus in [#33](https://github.com/outscale/octl/pull/33)
* 🚸 ux(flags): add required flags by @jfbus in [#36](https://github.com/outscale/octl/pull/36)
* ♻️ change name to octl by @jfbus in [#37](https://github.com/outscale/octl/pull/37)

### 🐛 Fixed
* 🐛 fix(generator): fix iaas api generation by @jfbus in [#35](https://github.com/outscale/octl/pull/35)

## [v0.0.5] - 2026-02-11

### 🛠️ Changed / Refactoring
* 🚸 ux(list): change list shortcut to ls by @jfbus in [#31](https://github.com/outscale/octl/pull/31)
* 🚸 ux(tables): add name tag by @jfbus in [#32](https://github.com/outscale/octl/pull/32)
* 🚸 ux(tables): add colors to states by @jfbus in [#30](https://github.com/outscale/octl/pull/30)

## [v0.0.4] - 2026-02-10

### ✨ Added
* ✨ feat: add high level cli with table output by @jfbus in [#25](https://github.com/outscale/octl/pull/25)

### 🛠️ Changed / Refactoring
* 🚸 ux(slices): dynamically set NumEntriesInSlices by @jfbus in [#22](https://github.com/outscale/octl/pull/22)
* 🚸 ux(profile): add flags for profile file/name by @jfbus in [#23](https://github.com/outscale/octl/pull/23)
* 🚸 ux(templating): add templates by @jfbus in [#24](https://github.com/outscale/octl/pull/24)
* 🚸 ux(times): allow durations or day/month/year offsets in time-based flags by @jfbus in [#26](https://github.com/outscale/octl/pull/26)

### 🐛 Fixed
* 🐛 fix(completion): fix completion of enums in aliases by @jfbus in [#27](https://github.com/outscale/octl/pull/27)
* 🐛 fix(auth): config/profile flags were broken by @jfbus in [#28](https://github.com/outscale/octl/pull/28)

## [v0.0.3] - 2026-02-06

### ✨ Added
* ✨ feat(help): add help texts by @jfbus in [#15](https://github.com/outscale/octl/pull/15)
* ✨ feat(chaining): chain commands by @jfbus in [#18](https://github.com/outscale/octl/pull/18)
* ✨ feat(input): send a raw JSON document by @jfbus in [#19](https://github.com/outscale/octl/pull/19)
* ✨ feat: aliases by @jfbus in #21

### 🛠️ Changed / Refactoring
* ♻️ refacto: move version to --version flag by @jfbus in [#16](https://github.com/outscale/octl/pull/16)
* ♻️ refacto: add builder/runner abstractions by @jfbus in [#20](https://github.com/outscale/octl/pull/20)

### 📝 Documentation
* 📝 doc(readme): improvements by @jfbus in [#11](https://github.com/outscale/octl/pull/11)

## [v0.0.2] - 2026-02-04

### ✨ Added
* ✨ feat(version): add API version by @jfbus in [#12](https://github.com/outscale/octl/pull/12)
* ✨ feat(flags): autocompletion of enums by @jfbus in [#14](https://github.com/outscale/octl/pull/14)

### 🛠️ Changed / Refactoring
* 🚸 ux(booleans): display warning when using --flag false instead of --flag=false by @jfbus in [#13](https://github.com/outscale/octl/pull/13)

## [v0.0.1] - 2026-02-03

### ✨ Added
* 🎉 first version of the cli by @jfbus in [#1](https://github.com/outscale/octl/pull/1)
* ✨ feat(output): add jq-like output filter by @jfbus in [#7](https://github.com/outscale/octl/pull/7)
* ✨ feat(update): add autoupdate by @jfbus in [#8](https://github.com/outscale/octl/pull/8)
### 🐛 Fixed
* 🐛 fix(flags): fix for date slices flags by @jfbus in [#6](https://github.com/outscale/octl/pull/6)
