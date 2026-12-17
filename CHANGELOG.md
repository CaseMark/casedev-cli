# Changelog

## [0.54.0](https://github.com/CaseMark/casedev-cli/compare/v0.53.0...v0.54.0) (2026-12-17)


### Features

* **api:** api update ([e662833](https://github.com/CaseMark/casedev-cli/commit/e662833686852f4ddc888b88f68ba69fbc4bfd4b))

## [0.53.0](https://github.com/CaseMark/casedev-cli/compare/v0.52.0...v0.53.0) (2026-12-17)


### Features

* **api:** api update ([338ed5f](https://github.com/CaseMark/casedev-cli/commit/338ed5f1964804d9306988f3a44b88b0f388f3f0))

## [0.52.0](https://github.com/CaseMark/casedev-cli/compare/v0.51.0...v0.52.0) (2026-12-16)


### Features

* **api:** api update ([ba22ad9](https://github.com/CaseMark/casedev-cli/commit/ba22ad9b9b5881703363e29259357c4d40b73418))

## [0.51.0](https://github.com/CaseMark/casedev-cli/compare/v0.50.0...v0.51.0) (2026-12-15)


### Features

* **api:** api update ([64e8371](https://github.com/CaseMark/casedev-cli/commit/64e83714921896df87e484a04cddfcf1bc0f94fd))
* **api:** api update ([cf32ce0](https://github.com/CaseMark/casedev-cli/commit/cf32ce0ad558ae9127465a8ab16ab4bbbf9e1f1b))
* **api:** api update ([9b9bd07](https://github.com/CaseMark/casedev-cli/commit/9b9bd07d18dde76bda05b175b20560d689fe9e19))
* **api:** api update ([6ccf5f7](https://github.com/CaseMark/casedev-cli/commit/6ccf5f79c23162a69a3161a6d9c151b2e109210c))
* **api:** api update ([0d5a2c1](https://github.com/CaseMark/casedev-cli/commit/0d5a2c1303f3dcc0c8f0cad4ec1c6375af17910a))
* **api:** api update ([71d84e0](https://github.com/CaseMark/casedev-cli/commit/71d84e0bf813152d4aed62816610d84d8106fbb9))
* **api:** api update ([fb47216](https://github.com/CaseMark/casedev-cli/commit/fb47216874c9515982b2231ca2c2d062f65f9461))
* **api:** api update ([f096392](https://github.com/CaseMark/casedev-cli/commit/f096392ddc008b5c7a14c5181f32d12ef374aed1))
* **api:** api update ([f39726a](https://github.com/CaseMark/casedev-cli/commit/f39726a04ba0178d334911041d8bcd08fbda919d))
* **api:** api update ([1f59c6b](https://github.com/CaseMark/casedev-cli/commit/1f59c6b08a9852b68d9216d76669e89ec6f249a0))


### Bug Fixes

* use casedev-go v0.72.0 for Linc session commands ([1f03acb](https://github.com/CaseMark/casedev-cli/commit/1f03acba937db3a0cb3f6e79bb13efa74a101397))

## [0.50.0](https://github.com/CaseMark/casedev-cli/compare/v0.49.0...v0.50.0) (2026-11-17)


### Features

* **api:** api update ([6ad7331](https://github.com/CaseMark/casedev-cli/commit/6ad7331b37b3d34c71dce25d383baaa2de8b4301))

## [0.49.0](https://github.com/CaseMark/casedev-cli/compare/v0.48.0...v0.49.0) (2026-10-15)


### Features

* **api:** add SEC XBRL financial data and skill alias metadata (CD-1816) ([c6682be](https://github.com/CaseMark/casedev-cli/commit/c6682be8c88834e51035a640a62db825475642c1))

## [0.48.0](https://github.com/CaseMark/casedev-cli/compare/v0.47.0...v0.48.0) (2026-10-14)


### Features

* **api:** CD-1819: release CLI vault APIs with Go SDK 0.59.0 ([096917e](https://github.com/CaseMark/casedev-cli/commit/096917ef4960dfaf0b2c2cec508b41b47820988a))

## [0.47.0](https://github.com/CaseMark/casedev-cli/compare/v0.46.0...v0.47.0) (2026-10-06)


### Compatibility, purge safeguards and dependency update

This pre-1.0 minor release includes breaking API and CLI flag changes. Remove retired GraphRAG flags and graph/global/local/entity search modes; use hybrid, fast, or vector search instead. New list and multipart-completion APIs expose typed response envelopes and cursor pagination.

Matter deletion and content-purge creation now require --confirm. Content purges also require at least one nonempty target ID after flags, stdin and file input are combined. Empty or malformed targets are refused before any HTTP request, and confirmation is never sent to the API.

The CLI pins the published production Go SDK v0.58.0 and is validated without a staging module replacement. Debug request logging redacts x-vercel-protection-bypass headers. Release metadata now marks production releases as stable.

Migration examples and operational guidance: https://github.com/CaseMark/casedotdev-mono/blob/preview/stainless/RELEASE_RECONCILIATION.md. Connector token creation and webhook endpoint creation return one-time credentials; protect them and exclude responses from logs.

### Features

* **api:** api update ([0c99c12](https://github.com/CaseMark/casedev-cli/commit/0c99c12003332836aa2592f09a8f3ba4cc7a6903))

## [0.46.0](https://github.com/CaseMark/casedev-cli/compare/v0.45.0...v0.46.0) (2026-08-05)


### Features

* **api:** api update ([#8](https://github.com/CaseMark/casedev-cli/issues/8)) ([81d3269](https://github.com/CaseMark/casedev-cli/commit/81d3269655bf10b8af41212eb2885eeb1ba0ba98))

## [0.45.0](https://github.com/CaseMark/casedev-cli/compare/v0.44.0...v0.45.0) (2026-06-11)


### Features

* **api:** api update ([5b11d1d](https://github.com/CaseMark/casedev-cli/commit/5b11d1d3a57c5faf3f17042a647631e3cfbde02a))

## [0.44.0](https://github.com/CaseMark/casedev-cli/compare/v0.43.0...v0.44.0) (2026-06-09)


### Features

* **api:** api update ([ee58611](https://github.com/CaseMark/casedev-cli/commit/ee58611dacf19e700e0ab2948ddc65503409bfb3))


### Bug Fixes

* bump Go SDK dependency ([14f8b35](https://github.com/CaseMark/casedev-cli/commit/14f8b35696dcbcb87ec8b31da8d758c306250f6a))


### Chores

* use stable release metadata ([bdc4b32](https://github.com/CaseMark/casedev-cli/commit/bdc4b32a997c057997d520cc39f74640f8374418))
* use stable release metadata ([#101](https://github.com/CaseMark/casedev-cli/issues/101)) ([5bc7dd6](https://github.com/CaseMark/casedev-cli/commit/5bc7dd68e4ae906ea5e19a2238cff45134a94444))

## [0.43.0](https://github.com/CaseMark/casedev-cli/compare/v0.42.0...v0.43.0) (2026-06-01)


### Features

* **api:** api update ([d32a7b7](https://github.com/CaseMark/casedev-cli/commit/d32a7b7923229c86b36f62937cba15785dba624b))
* **api:** api update ([7b2d42e](https://github.com/CaseMark/casedev-cli/commit/7b2d42e95ff3d9a37aa89f190f0d26e724a131d3))


### Bug Fixes

* update Go SDK dependency to v0.55.0 ([0e1ba5b](https://github.com/CaseMark/casedev-cli/commit/0e1ba5b13219b6001d5f652d6a8bc8b6ff08284f))


### Chores

* harden CLI staging Go SDK link ([4e6e032](https://github.com/CaseMark/casedev-cli/commit/4e6e0325a9621a41c6121d7894e52a102825c305))
* harden CLI staging Go SDK link ([81cc12c](https://github.com/CaseMark/casedev-cli/commit/81cc12c20dda93f0bf76220e57306cee775690cd))
* keep generated mock spec for CLI custom code ([aff4e8f](https://github.com/CaseMark/casedev-cli/commit/aff4e8f30ebdd06c1c58de0242a94c7e69b8fc65))
* merge main for stlc custom code ([bb8a3cd](https://github.com/CaseMark/casedev-cli/commit/bb8a3cd405741589608a29e04fe23a47c0642fe5))

## 0.42.0 (2026-05-20)

Full Changelog: [v0.41.1...v0.42.0](https://github.com/CaseMark/casedev-cli/compare/v0.41.1...v0.42.0)

### Features

* **api:** api update ([d06097c](https://github.com/CaseMark/casedev-cli/commit/d06097c1d178290e0946d1459b97cf5653e871ce))
* **api:** api update ([56ea31e](https://github.com/CaseMark/casedev-cli/commit/56ea31e486d561f29a84266cd4db67f0dcebacd7))

## 0.41.1 (2026-05-19)

Full Changelog: [v0.41.0...v0.41.1](https://github.com/CaseMark/casedev-cli/compare/v0.41.0...v0.41.1)

### Chores

* **internal:** codegen related update ([9445d30](https://github.com/CaseMark/casedev-cli/commit/9445d30479c10615a1cb203117f277afc4677d60))

## 0.41.0 (2026-05-15)

Full Changelog: [v0.40.2...v0.41.0](https://github.com/CaseMark/casedev-cli/compare/v0.40.2...v0.41.0)

### Features

* **api:** api update ([9eedca7](https://github.com/CaseMark/casedev-cli/commit/9eedca75f31e4ed9aee5d408c37b0def6cdfd4b6))

## 0.40.2 (2026-05-14)

Full Changelog: [v0.40.1...v0.40.2](https://github.com/CaseMark/casedev-cli/compare/v0.40.1...v0.40.2)

### Chores

* **internal:** codegen related update ([681c102](https://github.com/CaseMark/casedev-cli/commit/681c10219b960e494fa2f78f399c6f4c9c1d75ec))

## 0.40.1 (2026-05-13)

Full Changelog: [v0.40.0...v0.40.1](https://github.com/CaseMark/casedev-cli/compare/v0.40.0...v0.40.1)

## 0.40.0 (2026-05-08)

Full Changelog: [v0.39.1...v0.40.0](https://github.com/CaseMark/casedev-cli/compare/v0.39.1...v0.40.0)

### Features

* **api:** api update ([a9f64a6](https://github.com/CaseMark/casedev-cli/commit/a9f64a63d8499556a231606a5f3daa35b5183b52))

## 0.39.1 (2026-05-08)

Full Changelog: [v0.39.0...v0.39.1](https://github.com/CaseMark/casedev-cli/compare/v0.39.0...v0.39.1)

### Chores

* redact api-key headers in debug logs ([91435ff](https://github.com/CaseMark/casedev-cli/commit/91435ffeb774c17f0fafc3543dbe5b0c0686bcd5))
* **test:** scope body requests to a single variant ([4adf974](https://github.com/CaseMark/casedev-cli/commit/4adf9746632058ff11daff0f35c46dae7d2247d6))

## 0.39.0 (2026-05-07)

Full Changelog: [v0.38.1...v0.39.0](https://github.com/CaseMark/casedev-cli/compare/v0.38.1...v0.39.0)

### Features

* **api:** api update ([cdc7f7d](https://github.com/CaseMark/casedev-cli/commit/cdc7f7df814fc4b299f569a97255caa1ea01aec7))

## 0.38.1 (2026-05-05)

Full Changelog: [v0.38.0...v0.38.1](https://github.com/CaseMark/casedev-cli/compare/v0.38.0...v0.38.1)

### Bug Fixes

* remove go.sum conflict markers ([#89](https://github.com/CaseMark/casedev-cli/issues/89)) ([7d90512](https://github.com/CaseMark/casedev-cli/commit/7d905122d398de5204b59fe5625836bdb021f629))

## 0.38.0 (2026-05-05)

Full Changelog: [v0.37.0...v0.38.0](https://github.com/CaseMark/casedev-cli/compare/v0.37.0...v0.38.0)

### Features

* **api:** api update ([03dc61f](https://github.com/CaseMark/casedev-cli/commit/03dc61f58b5169925ccff9634c6ecd154f1dc4ec))


### Chores

* **internal:** codegen related update ([f3e2408](https://github.com/CaseMark/casedev-cli/commit/f3e2408782c0dcb3a42621fbccfd47628e9fc13f))

## 0.37.0 (2026-05-01)

Full Changelog: [v0.36.1...v0.37.0](https://github.com/CaseMark/casedev-cli/compare/v0.36.1...v0.37.0)

### Features

* support passing path and query params over stdin ([74c0191](https://github.com/CaseMark/casedev-cli/commit/74c0191c34889b9cb5ba072aa07609c3775c5b42))

## 0.36.1 (2026-05-01)

Full Changelog: [v0.36.0...v0.36.1](https://github.com/CaseMark/casedev-cli/compare/v0.36.0...v0.36.1)

### Bug Fixes

* flags for nullable body scalar fields are strictly typed ([e1c5807](https://github.com/CaseMark/casedev-cli/commit/e1c5807e29b5ba4cdc07dc8b5204c78a1cc51167))

## 0.36.0 (2026-04-30)

Full Changelog: [v0.35.0...v0.36.0](https://github.com/CaseMark/casedev-cli/compare/v0.35.0...v0.36.0)

### Features

* **api:** api update ([1424201](https://github.com/CaseMark/casedev-cli/commit/14242013338a0b77ab8bd4f2d77a64fce75ceb47))
* **api:** api update ([9143f6b](https://github.com/CaseMark/casedev-cli/commit/9143f6ba94b08d8e38cfc6ed85a215b8e8fdd3cd))
* **api:** api update ([f47954b](https://github.com/CaseMark/casedev-cli/commit/f47954b053fd2308c408b72e50da436e7bcd5fb8))


### Bug Fixes

* **cli:** correctly load zsh autocompletion ([4e234b9](https://github.com/CaseMark/casedev-cli/commit/4e234b9bce0fdaa4d15f1c9d473354f6b3d1b8c9))


### Chores

* **internal:** codegen related update ([821253a](https://github.com/CaseMark/casedev-cli/commit/821253ad321c035fb4bbfb00e7ba86309ec4237f))
* **internal:** codegen related update ([cc2a845](https://github.com/CaseMark/casedev-cli/commit/cc2a845ed8be9d5fd9fa9bf091956a214bcd630b))

## 0.35.0 (2026-04-29)

Full Changelog: [v0.34.0...v0.35.0](https://github.com/CaseMark/casedev-cli/compare/v0.34.0...v0.35.0)

### Features

* **api:** api update ([6dfb72c](https://github.com/CaseMark/casedev-cli/commit/6dfb72ceee97c71976735a056390f2b11adc72ea))

## 0.34.0 (2026-04-29)

Full Changelog: [v0.33.0...v0.34.0](https://github.com/CaseMark/casedev-cli/compare/v0.33.0...v0.34.0)

### Features

* **api:** api update ([b7874a6](https://github.com/CaseMark/casedev-cli/commit/b7874a63552a94cfed32fadaa445b61d5a6616ce))

## 0.33.0 (2026-04-28)

Full Changelog: [v0.32.0...v0.33.0](https://github.com/CaseMark/casedev-cli/compare/v0.32.0...v0.33.0)

### Features

* **webhook-listen:** add ngrok-backed webhook:listen tunnel (CD-1032) ([#79](https://github.com/CaseMark/casedev-cli/issues/79)) ([9713aaa](https://github.com/CaseMark/casedev-cli/commit/9713aaa60b0b6d54fa8f0f51bddf2ea8db347661))

## 0.32.0 (2026-04-28)

Full Changelog: [v0.31.1...v0.32.0](https://github.com/CaseMark/casedev-cli/compare/v0.31.1...v0.32.0)

### Features

* **api:** api update ([4dd3a3f](https://github.com/CaseMark/casedev-cli/commit/4dd3a3fd1989327e0b2519fd0d93de11b9d28957))
* **api:** api update ([a6b311c](https://github.com/CaseMark/casedev-cli/commit/a6b311cd6c76656822d9485d49ebd85bdf9f7dc0))


### Chores

* **internal:** codegen related update ([2027ac6](https://github.com/CaseMark/casedev-cli/commit/2027ac606db53e721267e8deb1326d33f9187e6d))
* **internal:** codegen related update ([25c0272](https://github.com/CaseMark/casedev-cli/commit/25c0272a7a97c12d053fdcbc9feb3d42e0dc5d05))

## 0.31.1 (2026-04-23)

Full Changelog: [v0.31.0...v0.31.1](https://github.com/CaseMark/casedev-cli/compare/v0.31.0...v0.31.1)

### Chores

* **internal:** more robust bootstrap script ([54a25f7](https://github.com/CaseMark/casedev-cli/commit/54a25f79b2d6c8ccdce93a9ba0a2c2093daf4e6d))

## 0.31.0 (2026-04-22)

Full Changelog: [v0.30.0...v0.31.0](https://github.com/CaseMark/casedev-cli/compare/v0.30.0...v0.31.0)

### Features

* **api:** api update ([bb200ab](https://github.com/CaseMark/casedev-cli/commit/bb200ab4d0093c4b68dca80c3b04dd848a1b27d0))


### Chores

* **internal:** codegen related update ([c72d3d2](https://github.com/CaseMark/casedev-cli/commit/c72d3d2de3842d6219f6a7338aaf2daf6558e394))

## 0.30.0 (2026-04-22)

Full Changelog: [v0.29.1...v0.30.0](https://github.com/CaseMark/casedev-cli/compare/v0.29.1...v0.30.0)

### Features

* **api:** api update ([e5af329](https://github.com/CaseMark/casedev-cli/commit/e5af329e3323113a9610175d1965a5ee6b51ddc3))

## 0.29.1 (2026-04-21)

Full Changelog: [v0.29.0...v0.29.1](https://github.com/CaseMark/casedev-cli/compare/v0.29.0...v0.29.1)

## 0.29.0 (2026-04-21)

Full Changelog: [v0.28.1...v0.29.0](https://github.com/CaseMark/casedev-cli/compare/v0.28.1...v0.29.0)

### Features

* **api:** api update ([57a12d5](https://github.com/CaseMark/casedev-cli/commit/57a12d50f073d8d66ea49ee0b69e4cfcbe9ae2ca))
* **api:** api update ([6e44895](https://github.com/CaseMark/casedev-cli/commit/6e44895295ee671de50fd4865d0f632128976b53))


### Chores

* **internal:** codegen related update ([f8510b9](https://github.com/CaseMark/casedev-cli/commit/f8510b9eb55fc5959be628a3ed50ece44150afdc))

## 0.28.1 (2026-04-20)

Full Changelog: [v0.28.0...v0.28.1](https://github.com/CaseMark/casedev-cli/compare/v0.28.0...v0.28.1)

### Chores

* **cli:** use `ShowJSONOpts` as argument to `formatJSON` instead of many positionals ([9f0a6f1](https://github.com/CaseMark/casedev-cli/commit/9f0a6f1d7e0276290e672a0e59fe74dd71a386e6))
* **internal:** codegen related update ([9e4700d](https://github.com/CaseMark/casedev-cli/commit/9e4700d47b65159cdff104348b487dea54492705))
* **tests:** bump steady to v0.22.1 ([c990cdb](https://github.com/CaseMark/casedev-cli/commit/c990cdb2cbaf4c5f9d91ba787a044c9c0f14d02f))

## 0.28.0 (2026-04-17)

Full Changelog: [v0.27.0...v0.28.0](https://github.com/CaseMark/casedev-cli/compare/v0.27.0...v0.28.0)

### Features

* **api:** api update ([d41f6b9](https://github.com/CaseMark/casedev-cli/commit/d41f6b977a9bd7d9df4cdb4e224352d5b9ef635d))
* **api:** api update ([aeaa8f6](https://github.com/CaseMark/casedev-cli/commit/aeaa8f6e18c6b116090769db46926bb9a2e1b421))
* **cli:** add `--raw-output`/`-r` option to print raw (non-JSON) strings ([e2a4421](https://github.com/CaseMark/casedev-cli/commit/e2a442191225b55453cef19a2df1aa2959af7b8d))
* **cli:** send filename and content type when reading input from files ([332ceb0](https://github.com/CaseMark/casedev-cli/commit/332ceb0f087f89cd35cacef9b0980771dd469a77))


### Chores

* **ci:** support manually triggering release workflow ([5b7282c](https://github.com/CaseMark/casedev-cli/commit/5b7282cc6ba1c69ea0d00b4156db85ef3d5d8f63))
* **internal:** codegen related update ([eff28ea](https://github.com/CaseMark/casedev-cli/commit/eff28eabba4ec10428cdcae29d78fc4d5986de73))

## 0.27.0 (2026-04-16)

Full Changelog: [v0.26.0...v0.27.0](https://github.com/CaseMark/casedev-cli/compare/v0.26.0...v0.27.0)

### Features

* **api:** api update ([5df5861](https://github.com/CaseMark/casedev-cli/commit/5df58613c3c2d8890bb925dac033dd5d83f0b610))
* **api:** api update ([aa38633](https://github.com/CaseMark/casedev-cli/commit/aa3863330c12e906e28a2924078bcda9c3a74c22))
* **api:** api update ([6f734a6](https://github.com/CaseMark/casedev-cli/commit/6f734a6ebb00a3152cfd4f82892159bb9b2d35d2))
* **api:** api update ([0a67827](https://github.com/CaseMark/casedev-cli/commit/0a678277deb88c37eddf4e88b0298be6a9687f6d))
* **cli:** alias parameters in data with `x-stainless-cli-data-alias` ([7c7dc28](https://github.com/CaseMark/casedev-cli/commit/7c7dc285b4339a283b724275dcbeabf94e2577c2))


### Bug Fixes

* bump casedev-go to v0.34.0 (adds NewStreamToken method) ([#67](https://github.com/CaseMark/casedev-cli/issues/67)) ([157a024](https://github.com/CaseMark/casedev-cli/commit/157a024615cf5ae0e190e56c7eb849f529575e75))
* **cli:** fix incompatible Go types for flag generated as array of maps ([c9b58c7](https://github.com/CaseMark/casedev-cli/commit/c9b58c724783266a77a4688f580b9013099b1af9))
* fix for failing to drop invalid module replace in link script ([1aa0569](https://github.com/CaseMark/casedev-cli/commit/1aa05699f63a8ee22ec823fb9dd2aade44a19ef2))
* remove OcrV1GetParams usage to match Go SDK v0.34.0 signature ([#68](https://github.com/CaseMark/casedev-cli/issues/68)) ([0602203](https://github.com/CaseMark/casedev-cli/commit/0602203689c6df14953f6796ca283d378e655f1f))


### Chores

* add documentation for ./scripts/link ([ce980aa](https://github.com/CaseMark/casedev-cli/commit/ce980aa23f7a0eaeacd2abfdcc593c55136420ac))
* **cli:** additional test cases for `ShowJSONIterator` ([b0c1672](https://github.com/CaseMark/casedev-cli/commit/b0c1672f1ae7a45e3439fd4aced32f8c92215802))
* **cli:** fall back to JSON when using default "explore" with non-TTY ([8f8f2da](https://github.com/CaseMark/casedev-cli/commit/8f8f2da23887ad4c3b77fb3365cbe0a5c8baad2a))
* **cli:** let `--format raw` be used in conjunction with `--transform` ([e02b71b](https://github.com/CaseMark/casedev-cli/commit/e02b71be52fdd17569497fa24a0df956603262b0))
* **cli:** switch long lists of positional args over to param structs ([4c3cb47](https://github.com/CaseMark/casedev-cli/commit/4c3cb4732234e8a728b8a5633a2affbb1e07548e))
* **internal:** codegen related update ([e2c8adb](https://github.com/CaseMark/casedev-cli/commit/e2c8adbf914e90dbc44c155f6c5cae3719fbc570))

## 0.26.0 (2026-04-07)

Full Changelog: [v0.25.2...v0.26.0](https://github.com/CaseMark/casedev-cli/compare/v0.25.2...v0.26.0)

### Features

* allow `-` as value representing stdin to binary-only file parameters in CLIs ([9fd4903](https://github.com/CaseMark/casedev-cli/commit/9fd4903f65c85ec8f51b64dc49d165da5e2bc6da))
* **api:** api update ([2f4ef56](https://github.com/CaseMark/casedev-cli/commit/2f4ef5662b3e632c901cbb66b38c220c8e66c416))
* **api:** api update ([30b729e](https://github.com/CaseMark/casedev-cli/commit/30b729e294208980bf00e811b2459f95ccc8e829))
* **api:** api update ([2d39064](https://github.com/CaseMark/casedev-cli/commit/2d390642d42555851011245a14c0e61d4c83418f))
* **api:** api update ([d18fa62](https://github.com/CaseMark/casedev-cli/commit/d18fa62dfdcd441a0ac7d6d57fcd71cfa2d77f1f))
* **api:** api update ([16afc4e](https://github.com/CaseMark/casedev-cli/commit/16afc4e566a3bbc20d4d69ff9beb7826349f2c3a))
* **api:** api update ([61ef998](https://github.com/CaseMark/casedev-cli/commit/61ef998738a607870192cdf402ad8dacb501878d))
* better error message if scheme forgotten in CLI `*_BASE_URL`/`--base-url` ([168324f](https://github.com/CaseMark/casedev-cli/commit/168324f33e51bdb17e2ab1579cc1910ba880628f))
* binary-only parameters become CLI flags that take filenames only ([2a9a312](https://github.com/CaseMark/casedev-cli/commit/2a9a31231ffa4fc550f5eb182f6b7793df3dc3ae))


### Bug Fixes

* fall back to main branch if linking fails in CI ([3750136](https://github.com/CaseMark/casedev-cli/commit/375013610c04b5e32bfe3a2f6792d4cdd9492263))
* fix quoting typo ([c0f148c](https://github.com/CaseMark/casedev-cli/commit/c0f148cbe310f1e161586acd755bfbc6bb9bb834))


### Chores

* **internal:** codegen related update ([f564468](https://github.com/CaseMark/casedev-cli/commit/f564468bf5bc0d07cb896da63538ffe78dc70c59))
* **internal:** codegen related update ([fb3f89e](https://github.com/CaseMark/casedev-cli/commit/fb3f89e2c9b38de2221f5eb5e0b6b2fdcdccb2e9))
* mark all CLI-related tests in Go with `t.Parallel()` ([0f9c2dc](https://github.com/CaseMark/casedev-cli/commit/0f9c2dc14c21ebaad9ad668c18d1309bdaf5a911))
* modify CLI tests to inject stdout so mutating `os.Stdout` isn't necessary ([5a946ed](https://github.com/CaseMark/casedev-cli/commit/5a946ed97ead93a7234f8e1f59a0e7b02868233e))
* switch some CLI Go tests from `os.Chdir` to `t.Chdir` ([1ced5f6](https://github.com/CaseMark/casedev-cli/commit/1ced5f6d806cec2d62df41e8e930a904eecf291b))

## 0.25.2 (2026-04-02)

Full Changelog: [v0.25.1...v0.25.2](https://github.com/CaseMark/casedev-cli/compare/v0.25.1...v0.25.2)

### Chores

* remove custom code ([f50bf06](https://github.com/CaseMark/casedev-cli/commit/f50bf060a6eec14c78d3f7fe1799d239dbc8d58f))

## 0.25.1 (2026-04-01)

Full Changelog: [v0.25.0...v0.25.1](https://github.com/CaseMark/casedev-cli/compare/v0.25.0...v0.25.1)

### Chores

* **tests:** bump steady to v0.20.1 ([3fa2419](https://github.com/CaseMark/casedev-cli/commit/3fa2419ed3b8a1e5ceeed29407149bedb3cdc8b1))

## 0.25.0 (2026-03-31)

Full Changelog: [v0.24.0...v0.25.0](https://github.com/CaseMark/casedev-cli/compare/v0.24.0...v0.25.0)

### Features

* **api:** api update ([6a331c2](https://github.com/CaseMark/casedev-cli/commit/6a331c2248b088fcc01fc7c12ac9b45531f35373))

## 0.24.0 (2026-03-31)

Full Changelog: [v0.23.0...v0.24.0](https://github.com/CaseMark/casedev-cli/compare/v0.23.0...v0.24.0)

### Features

* **api:** api update ([dc8a45c](https://github.com/CaseMark/casedev-cli/commit/dc8a45cd071c7640d8bacbf4b25cffd84b3acb30))

## 0.23.0 (2026-03-30)

Full Changelog: [v0.22.0...v0.23.0](https://github.com/CaseMark/casedev-cli/compare/v0.22.0...v0.23.0)

### Features

* add default description for enum CLI flags without an explicit description ([c564ecb](https://github.com/CaseMark/casedev-cli/commit/c564ecbaeafc59ae38bc5a1f6890d2450eec3eb0))
* **api:** api update ([d638c0b](https://github.com/CaseMark/casedev-cli/commit/d638c0b1e3d9279ab75408ce506d14d1c7a32c1d))
* **api:** api update ([30d3adf](https://github.com/CaseMark/casedev-cli/commit/30d3adf6b533ca86f32b503b26363d8ed002d71c))
* **api:** api update ([78eb231](https://github.com/CaseMark/casedev-cli/commit/78eb231eb2f916e5234c232dbc0ebf51e7ad24f0))
* set CLI flag constant values automatically where `x-stainless-const` is set ([9ed07b2](https://github.com/CaseMark/casedev-cli/commit/9ed07b218aca315d5b740c3695b0c77dce8c91c7))


### Bug Fixes

* cli no longer hangs when stdin is attached to a pipe with empty input ([136a9fb](https://github.com/CaseMark/casedev-cli/commit/136a9fb53c2f3e83054711fbc0c5d01718bf3ac5))
* fix for off-by-one error in pagination logic ([db09c87](https://github.com/CaseMark/casedev-cli/commit/db09c872956e4c7c038a6d4f0dadb5b60e44a910))


### Chores

* **ci:** skip lint on metadata-only changes ([baf033b](https://github.com/CaseMark/casedev-cli/commit/baf033bf1d0af73628e0c6877d364c22ddcdd33c))
* **internal:** codegen related update ([23e1822](https://github.com/CaseMark/casedev-cli/commit/23e18227417db0663835bd61037bff322337b8ad))
* **internal:** codegen related update ([79f80bc](https://github.com/CaseMark/casedev-cli/commit/79f80bceb5ce0ce97c0c9fe79e2aef74eb29d2e1))
* **internal:** update gitignore ([391e22e](https://github.com/CaseMark/casedev-cli/commit/391e22ee305269489ee8737a53e5e1b072015031))
* **internal:** update multipart form array serialization ([9680caf](https://github.com/CaseMark/casedev-cli/commit/9680caf8afbb66bfe8266ab9ccd4ada71b046530))
* omit full usage information when missing required CLI parameters ([aba147c](https://github.com/CaseMark/casedev-cli/commit/aba147ccffe743a48b2d3140b0787cecd2db100f))
* **tests:** bump steady to v0.19.4 ([8a8ce29](https://github.com/CaseMark/casedev-cli/commit/8a8ce29d99f5b155ba8b40e71a4d23376f23adaa))
* **tests:** bump steady to v0.19.5 ([1b3ef46](https://github.com/CaseMark/casedev-cli/commit/1b3ef46113bf79ca6426b4d49268bcabaac58bfe))
* **tests:** bump steady to v0.19.6 ([c51c368](https://github.com/CaseMark/casedev-cli/commit/c51c368560db70442f2a2b02f5eaddeacb57ec98))
* **tests:** bump steady to v0.19.7 ([2f8e158](https://github.com/CaseMark/casedev-cli/commit/2f8e1588667c4420c613ae60c5c1f982f17102be))


### Refactors

* **tests:** switch from prism to steady ([4f50ad5](https://github.com/CaseMark/casedev-cli/commit/4f50ad5efa6345b97bf9f69beaaa3669e393cb1f))

## 0.22.0 (2026-03-19)

Full Changelog: [v0.21.1...v0.22.0](https://github.com/CaseMark/casedev-cli/compare/v0.21.1...v0.22.0)

### Features

* add `--max-items` flag for paginated/streaming endpoints ([161d0f2](https://github.com/CaseMark/casedev-cli/commit/161d0f2f88a18632f6b01edb2c1a10ad8f5186aa))
* add support for file downloads from binary response endpoints ([ca496e8](https://github.com/CaseMark/casedev-cli/commit/ca496e865692771ab3dfb1f99f97382e25ac3fc6))
* **api:** api update ([302e01a](https://github.com/CaseMark/casedev-cli/commit/302e01af3df9fe604bfcde198c03f1beaca17771))
* **api:** api update ([9abcbc3](https://github.com/CaseMark/casedev-cli/commit/9abcbc3ac32c890b8e800100ec1179a910634421))
* **api:** api update ([55398aa](https://github.com/CaseMark/casedev-cli/commit/55398aaee864618bcbbe0823c8e283475b060a5b))
* **api:** api update ([7d0fdb9](https://github.com/CaseMark/casedev-cli/commit/7d0fdb98e3e83a7c66da614d49e8f04b132490c1))
* **api:** api update ([e06c732](https://github.com/CaseMark/casedev-cli/commit/e06c7324a2defa3ff645a8a7d83cf6b30be22b20))
* **api:** api update ([f5c04cd](https://github.com/CaseMark/casedev-cli/commit/f5c04cdd99d24af359d313d85c5124b14bde4d8b))
* **api:** api update ([0673986](https://github.com/CaseMark/casedev-cli/commit/0673986c650e889d56636668b7b7434838b279f4))
* **api:** api update ([bbf3531](https://github.com/CaseMark/casedev-cli/commit/bbf3531a2bddc2d903a3ceb8c1bd9972220826a4))
* **api:** api update ([d530243](https://github.com/CaseMark/casedev-cli/commit/d5302438f10ebf09d244939e0a2f906fb7e75e3e))
* **api:** api update ([cc9a197](https://github.com/CaseMark/casedev-cli/commit/cc9a197be9209d744372909c690b222232b48949))
* **api:** api update ([57dc9a8](https://github.com/CaseMark/casedev-cli/commit/57dc9a8f52e1a0ffc0219d6d7cc69323d1fd57f7))
* **api:** api update ([c3b8f51](https://github.com/CaseMark/casedev-cli/commit/c3b8f5128945bc7eaff19e42659eeea0f84f7e5a))
* **api:** api update ([a99754f](https://github.com/CaseMark/casedev-cli/commit/a99754fd54fe7104c2eebba99af7b70318c7adab))
* **api:** api update ([fc663ad](https://github.com/CaseMark/casedev-cli/commit/fc663adddf3eca77a8e658de11de42eb4952c79d))
* **api:** api update ([9c3c3ca](https://github.com/CaseMark/casedev-cli/commit/9c3c3ca2cc84fed8d734ac8b876332b8c94c2b58))
* **api:** api update ([ebfe266](https://github.com/CaseMark/casedev-cli/commit/ebfe266a1b37a444e5beea911f8098ce97893d5e))
* **api:** api update ([7c7c979](https://github.com/CaseMark/casedev-cli/commit/7c7c9795e927b6d31077647494c4f9f11db86357))
* **api:** api update ([25967a9](https://github.com/CaseMark/casedev-cli/commit/25967a98543354995c77341905c1d05f8eca53cb))
* **api:** api update ([822ccc7](https://github.com/CaseMark/casedev-cli/commit/822ccc73492432fe86d11e7f8b2ed704d91a8d6d))
* **api:** api update ([0e0fd94](https://github.com/CaseMark/casedev-cli/commit/0e0fd946aad66fe7b61eab40f2f58786bc5f4bde))
* **api:** api update ([f8e26f5](https://github.com/CaseMark/casedev-cli/commit/f8e26f51d21ca18956b62c140c783189907620e2))
* improved documentation and flags for client options ([94e1cb9](https://github.com/CaseMark/casedev-cli/commit/94e1cb9ba8b19d54e2729ed89b9869659ff1e62f))
* support passing required body params through pipes ([e61b278](https://github.com/CaseMark/casedev-cli/commit/e61b27882931978ef068b50f759b2c22c0fa965d))


### Bug Fixes

* add casedev-go checksum entries ([#46](https://github.com/CaseMark/casedev-cli/issues/46)) ([11c0b42](https://github.com/CaseMark/casedev-cli/commit/11c0b424578eca073b5b73b54df9f4aa50fe74ee))
* align casedev-go version with generated agent APIs ([01b54d0](https://github.com/CaseMark/casedev-cli/commit/01b54d0f37daee74fada0d97079d1cc4c0e25ed8))
* avoid printing usage errors twice ([1f49bd9](https://github.com/CaseMark/casedev-cli/commit/1f49bd9c3a000f057be6ba88b400b2bd11dea74a))
* avoid reading from stdin unless request body is form encoded or json ([72e551b](https://github.com/CaseMark/casedev-cli/commit/72e551bee1115cc80c456f1aa60090837f064c8f))
* better support passing client args in any position ([1abc117](https://github.com/CaseMark/casedev-cli/commit/1abc1174fd9e3f4bfd069c139e88d485bd2666fd))
* bump casedev-go for chat file commands ([e4ce095](https://github.com/CaseMark/casedev-cli/commit/e4ce095152faa5fa95483066b34d7a60e5bf09d7))
* bump casedev-go from v0.8.0 to v0.9.0 ([#36](https://github.com/CaseMark/casedev-cli/issues/36)) ([e370249](https://github.com/CaseMark/casedev-cli/commit/e37024979013b8479d16ed24e36fdfad27bbd60f))
* bump casedev-go to v0.19.0 for CLI build ([7845550](https://github.com/CaseMark/casedev-cli/commit/7845550be0483eb08ab398da3d9b37074ffe653d))
* bump casedev-go to v0.3.0 for TrademarkSearch support ([f39a0e3](https://github.com/CaseMark/casedev-cli/commit/f39a0e3179e469c416e273d28dade87146c8bbff))
* bump casedev-go to v0.4.0 to fix CI build failures ([fafab21](https://github.com/CaseMark/casedev-cli/commit/fafab211a854923b7e041d6838d89332bbd352eb))
* clear quarantine for homebrew installs ([18af47f](https://github.com/CaseMark/casedev-cli/commit/18af47f8fb8aeefde6aefae39613637f450c65fa))
* deduplicate CI Slack alerts at workflow level, not PR level ([#26](https://github.com/CaseMark/casedev-cli/issues/26)) ([686a825](https://github.com/CaseMark/casedev-cli/commit/686a825f6a39455c31763430203519bd1a9e42f3))
* fix for encoding arrays with `any` type items ([66aca04](https://github.com/CaseMark/casedev-cli/commit/66aca04587d2e606a8c90ff5e10f0b64dea4b3b2))
* fix for test cases with newlines in YAML and better error reporting ([8735c70](https://github.com/CaseMark/casedev-cli/commit/8735c70b6a32e7abf9252c94a14d76f0a70204d3))
* improve linking behavior when developing on a branch not in the Go SDK ([5cae562](https://github.com/CaseMark/casedev-cli/commit/5cae5621bd05cdd2ed4501626a54d556e7106842))
* improved workflow for developing on branches ([561bc6e](https://github.com/CaseMark/casedev-cli/commit/561bc6e0671fb1b79d86a8e59f3847edac60fcf3))
* more gracefully handle empty stdin input ([53c41d4](https://github.com/CaseMark/casedev-cli/commit/53c41d4fbaf3f47c90eb4b0e43c2aadc621c0801))
* no longer require an API key when building on production repos ([27607fe](https://github.com/CaseMark/casedev-cli/commit/27607fecc4a04348461621afd8abf95ca74260d5))
* only alert on CI failure for PRs targeting main ([d342c99](https://github.com/CaseMark/casedev-cli/commit/d342c997e9a2c7671c45cda992286d105106a86e))
* only alert Slack on CI failure for main branch ([435b6d5](https://github.com/CaseMark/casedev-cli/commit/435b6d59171c04c26e8be50ab9842c4d86886b40))
* only set client options when the corresponding CLI flag or env var is explicitly set ([fd1ab05](https://github.com/CaseMark/casedev-cli/commit/fd1ab052cd8127b05b159aa2a1b0ab931cdd9d62))
* pin formatting for headers to always use repeat/dot formats ([a33f7f4](https://github.com/CaseMark/casedev-cli/commit/a33f7f4d269575b54b159c24ee0689b3f4ce134b))
* prevent duplicate Slack alerts from release-please branches ([e72bd51](https://github.com/CaseMark/casedev-cli/commit/e72bd5166ad6d84573be5f76cabaffcb707da72d))
* set dummy CASEDEV_API_KEY for mock server tests ([9701a85](https://github.com/CaseMark/casedev-cli/commit/9701a85649f1d6c215a2caec5983b7c94d7089f6))
* skip sumdb for sibling CaseMark modules ([e2839eb](https://github.com/CaseMark/casedev-cli/commit/e2839ebb80f36deaff2625c4a32e97718ab01126))
* target macOS builds for notarization ([2059ddb](https://github.com/CaseMark/casedev-cli/commit/2059ddb4b126d6eff36e5fc9baee9e15400974ee))
* update casedev-go SDK to v0.6.0 to add Agent V1 Chat service support ([cb7bf0d](https://github.com/CaseMark/casedev-cli/commit/cb7bf0de41e8b3c979688f3df0fe6a88ff44acf9))


### Chores

* add macOS release notarization ([7b74b03](https://github.com/CaseMark/casedev-cli/commit/7b74b035e6c8dae769e3684f47315b513ce9df46))
* **ci:** skip uploading artifacts on stainless-internal branches ([d938a04](https://github.com/CaseMark/casedev-cli/commit/d938a04191c420b733bb99b03b0b5985e535c12a))
* **internal:** codegen related update ([efe2292](https://github.com/CaseMark/casedev-cli/commit/efe229244b0a53368a9b47d2ca0386d85113eab0))
* **internal:** codegen related update ([66a3173](https://github.com/CaseMark/casedev-cli/commit/66a31733024c44f38b0e6ab46e0e4d635c4dd458))
* **internal:** codegen related update ([05a58cd](https://github.com/CaseMark/casedev-cli/commit/05a58cd1393c8798cd1d1bb391894321f3a0c314))
* **internal:** codegen related update ([d5f0216](https://github.com/CaseMark/casedev-cli/commit/d5f02164bdf8d0f0b8b36db44df5dfa5d814ae5f))
* **internal:** codegen related update ([dc4b3bb](https://github.com/CaseMark/casedev-cli/commit/dc4b3bb3fa3c271b252b3fe0219f4368c2f5daf2))
* **internal:** codegen related update ([f29b016](https://github.com/CaseMark/casedev-cli/commit/f29b016b102709b1d699ca891e1d18400a0690d7))
* **internal:** codegen related update ([f991970](https://github.com/CaseMark/casedev-cli/commit/f991970d49115232651c9785d02e590cd366bdda))
* **internal:** codegen related update ([d7dee7d](https://github.com/CaseMark/casedev-cli/commit/d7dee7d7e67a99d072e82b4a2745e13c53e2de7f))
* **internal:** codegen related update ([cb9f807](https://github.com/CaseMark/casedev-cli/commit/cb9f807ae0e253dabefbf7dc659d2354eee6b6f4))
* **internal:** codegen related update ([2e8f723](https://github.com/CaseMark/casedev-cli/commit/2e8f72335f3fc89aa3821fcb826af32eb88bd974))
* **internal:** codegen related update ([a27a6d2](https://github.com/CaseMark/casedev-cli/commit/a27a6d23a0d78a1b09264c26a826ca9015a8f439))
* **internal:** remove mock server code ([6b046c7](https://github.com/CaseMark/casedev-cli/commit/6b046c779afbab408f53509c75d006e01d9bea96))
* **internal:** tweak CI branches ([684f1eb](https://github.com/CaseMark/casedev-cli/commit/684f1eb5404e4849e964b8b96491623bfed72125))
* replace PR open Slack alert with CI failure alert ([b414a29](https://github.com/CaseMark/casedev-cli/commit/b414a29ba634fe75e5fdf2b8c33b4e32f9d55f23))
* **test:** do not count install time for mock server timeout ([04d9879](https://github.com/CaseMark/casedev-cli/commit/04d9879e22b8a8cdcf113b63167ee38415f4a348))
* update mock server docs ([5eefc0f](https://github.com/CaseMark/casedev-cli/commit/5eefc0ff576f9fc46026740219fd20f0198fd0f1))
* update readme with better instructions for installing with homebrew ([90b772a](https://github.com/CaseMark/casedev-cli/commit/90b772a0393b3eba09af6e85334462f831990006))
* update SDK settings ([c780277](https://github.com/CaseMark/casedev-cli/commit/c780277e2e5aebd28af7e123305e06d3c2f0c233))
* update SDK settings ([e79e380](https://github.com/CaseMark/casedev-cli/commit/e79e38056f07c5a67d0f340fef97b829a99a2629))
* update SDK settings ([80009a7](https://github.com/CaseMark/casedev-cli/commit/80009a7b0313730d8f6e2ca366fc66aed0b304b0))
* update SDK settings ([5c433ee](https://github.com/CaseMark/casedev-cli/commit/5c433eef255aa1bdea5b63113a2f3b4bebe72c03))
* update SDK settings ([b0396d5](https://github.com/CaseMark/casedev-cli/commit/b0396d5e5f6d4525e1d8bb0969543616b9b5be92))
* zip READMEs as part of build artifact ([e825863](https://github.com/CaseMark/casedev-cli/commit/e825863966a1910c8761141fe7bfc82ed95ba0e7))

## 0.21.1 (2026-03-19)

Full Changelog: [v0.21.0...v0.21.1](https://github.com/CaseMark/casedev-cli/compare/v0.21.0...v0.21.1)

### Bug Fixes

* improve linking behavior when developing on a branch not in the Go SDK ([5cae562](https://github.com/CaseMark/casedev-cli/commit/5cae5621bd05cdd2ed4501626a54d556e7106842))

## 0.21.0 (2026-03-19)

Full Changelog: [v0.20.2...v0.21.0](https://github.com/CaseMark/casedev-cli/compare/v0.20.2...v0.21.0)

### Features

* **api:** api update ([302e01a](https://github.com/CaseMark/casedev-cli/commit/302e01af3df9fe604bfcde198c03f1beaca17771))


### Bug Fixes

* clear quarantine for homebrew installs ([18af47f](https://github.com/CaseMark/casedev-cli/commit/18af47f8fb8aeefde6aefae39613637f450c65fa))
* target macOS builds for notarization ([2059ddb](https://github.com/CaseMark/casedev-cli/commit/2059ddb4b126d6eff36e5fc9baee9e15400974ee))


### Chores

* **internal:** codegen related update ([efe2292](https://github.com/CaseMark/casedev-cli/commit/efe229244b0a53368a9b47d2ca0386d85113eab0))

## 0.20.2 (2026-03-18)

Full Changelog: [v0.20.1...v0.20.2](https://github.com/CaseMark/casedev-cli/compare/v0.20.1...v0.20.2)

### Chores

* add macOS release notarization ([7b74b03](https://github.com/CaseMark/casedev-cli/commit/7b74b035e6c8dae769e3684f47315b513ce9df46))

## 0.20.1 (2026-03-18)

Full Changelog: [v0.20.0...v0.20.1](https://github.com/CaseMark/casedev-cli/compare/v0.20.0...v0.20.1)

### Bug Fixes

* avoid reading from stdin unless request body is form encoded or json ([72e551b](https://github.com/CaseMark/casedev-cli/commit/72e551bee1115cc80c456f1aa60090837f064c8f))

## 0.20.0 (2026-03-17)

Full Changelog: [v0.19.0...v0.20.0](https://github.com/CaseMark/casedev-cli/compare/v0.19.0...v0.20.0)

### Features

* **api:** api update ([9abcbc3](https://github.com/CaseMark/casedev-cli/commit/9abcbc3ac32c890b8e800100ec1179a910634421))

## 0.19.0 (2026-03-17)

Full Changelog: [v0.18.1...v0.19.0](https://github.com/CaseMark/casedev-cli/compare/v0.18.1...v0.19.0)

### Features

* **api:** api update ([55398aa](https://github.com/CaseMark/casedev-cli/commit/55398aaee864618bcbbe0823c8e283475b060a5b))


### Bug Fixes

* better support passing client args in any position ([1abc117](https://github.com/CaseMark/casedev-cli/commit/1abc1174fd9e3f4bfd069c139e88d485bd2666fd))
* improved workflow for developing on branches ([561bc6e](https://github.com/CaseMark/casedev-cli/commit/561bc6e0671fb1b79d86a8e59f3847edac60fcf3))
* no longer require an API key when building on production repos ([27607fe](https://github.com/CaseMark/casedev-cli/commit/27607fecc4a04348461621afd8abf95ca74260d5))


### Chores

* **internal:** codegen related update ([66a3173](https://github.com/CaseMark/casedev-cli/commit/66a31733024c44f38b0e6ab46e0e4d635c4dd458))
* **internal:** tweak CI branches ([684f1eb](https://github.com/CaseMark/casedev-cli/commit/684f1eb5404e4849e964b8b96491623bfed72125))
* update SDK settings ([c780277](https://github.com/CaseMark/casedev-cli/commit/c780277e2e5aebd28af7e123305e06d3c2f0c233))

## 0.18.1 (2026-03-14)

Full Changelog: [v0.18.0...v0.18.1](https://github.com/CaseMark/casedev-cli/compare/v0.18.0...v0.18.1)

### Bug Fixes

* only set client options when the corresponding CLI flag or env var is explicitly set ([fd1ab05](https://github.com/CaseMark/casedev-cli/commit/fd1ab052cd8127b05b159aa2a1b0ab931cdd9d62))

## 0.18.0 (2026-03-13)

Full Changelog: [v0.17.1...v0.18.0](https://github.com/CaseMark/casedev-cli/compare/v0.17.1...v0.18.0)

### Features

* **api:** api update ([7d0fdb9](https://github.com/CaseMark/casedev-cli/commit/7d0fdb98e3e83a7c66da614d49e8f04b132490c1))

## 0.17.1 (2026-03-13)

Full Changelog: [v0.17.0...v0.17.1](https://github.com/CaseMark/casedev-cli/compare/v0.17.0...v0.17.1)

### Bug Fixes

* add casedev-go checksum entries ([#46](https://github.com/CaseMark/casedev-cli/issues/46)) ([11c0b42](https://github.com/CaseMark/casedev-cli/commit/11c0b424578eca073b5b73b54df9f4aa50fe74ee))

## 0.17.0 (2026-03-13)

Full Changelog: [v0.16.1...v0.17.0](https://github.com/CaseMark/casedev-cli/compare/v0.16.1...v0.17.0)

### Features

* **api:** api update ([e06c732](https://github.com/CaseMark/casedev-cli/commit/e06c7324a2defa3ff645a8a7d83cf6b30be22b20))

## 0.16.1 (2026-03-13)

Full Changelog: [v0.16.0...v0.16.1](https://github.com/CaseMark/casedev-cli/compare/v0.16.0...v0.16.1)

### Chores

* **internal:** codegen related update ([05a58cd](https://github.com/CaseMark/casedev-cli/commit/05a58cd1393c8798cd1d1bb391894321f3a0c314))

## 0.16.0 (2026-03-12)

Full Changelog: [v0.15.1...v0.16.0](https://github.com/CaseMark/casedev-cli/compare/v0.15.1...v0.16.0)

### Features

* **api:** api update ([f5c04cd](https://github.com/CaseMark/casedev-cli/commit/f5c04cdd99d24af359d313d85c5124b14bde4d8b))

## 0.15.1 (2026-03-12)

Full Changelog: [v0.15.0...v0.15.1](https://github.com/CaseMark/casedev-cli/compare/v0.15.0...v0.15.1)

### Bug Fixes

* fix for test cases with newlines in YAML and better error reporting ([8735c70](https://github.com/CaseMark/casedev-cli/commit/8735c70b6a32e7abf9252c94a14d76f0a70204d3))

## 0.15.0 (2026-03-12)

Full Changelog: [v0.14.0...v0.15.0](https://github.com/CaseMark/casedev-cli/compare/v0.14.0...v0.15.0)

### Features

* **api:** api update ([0673986](https://github.com/CaseMark/casedev-cli/commit/0673986c650e889d56636668b7b7434838b279f4))


### Chores

* **internal:** codegen related update ([d5f0216](https://github.com/CaseMark/casedev-cli/commit/d5f02164bdf8d0f0b8b36db44df5dfa5d814ae5f))

## 0.14.0 (2026-03-11)

Full Changelog: [v0.13.0...v0.14.0](https://github.com/CaseMark/casedev-cli/compare/v0.13.0...v0.14.0)

### Features

* add `--max-items` flag for paginated/streaming endpoints ([161d0f2](https://github.com/CaseMark/casedev-cli/commit/161d0f2f88a18632f6b01edb2c1a10ad8f5186aa))
* **api:** api update ([bbf3531](https://github.com/CaseMark/casedev-cli/commit/bbf3531a2bddc2d903a3ceb8c1bd9972220826a4))
* **api:** api update ([d530243](https://github.com/CaseMark/casedev-cli/commit/d5302438f10ebf09d244939e0a2f906fb7e75e3e))


### Bug Fixes

* fix for encoding arrays with `any` type items ([66aca04](https://github.com/CaseMark/casedev-cli/commit/66aca04587d2e606a8c90ff5e10f0b64dea4b3b2))


### Chores

* **ci:** skip uploading artifacts on stainless-internal branches ([d938a04](https://github.com/CaseMark/casedev-cli/commit/d938a04191c420b733bb99b03b0b5985e535c12a))
* **internal:** codegen related update ([dc4b3bb](https://github.com/CaseMark/casedev-cli/commit/dc4b3bb3fa3c271b252b3fe0219f4368c2f5daf2))
* **internal:** codegen related update ([f29b016](https://github.com/CaseMark/casedev-cli/commit/f29b016b102709b1d699ca891e1d18400a0690d7))
* **test:** do not count install time for mock server timeout ([04d9879](https://github.com/CaseMark/casedev-cli/commit/04d9879e22b8a8cdcf113b63167ee38415f4a348))

## 0.13.0 (2026-03-07)

Full Changelog: [v0.12.1...v0.13.0](https://github.com/CaseMark/casedev-cli/compare/v0.12.1...v0.13.0)

### Features

* support passing required body params through pipes ([e61b278](https://github.com/CaseMark/casedev-cli/commit/e61b27882931978ef068b50f759b2c22c0fa965d))

## 0.12.1 (2026-03-07)

Full Changelog: [v0.12.0...v0.12.1](https://github.com/CaseMark/casedev-cli/compare/v0.12.0...v0.12.1)

### Chores

* **internal:** codegen related update ([f991970](https://github.com/CaseMark/casedev-cli/commit/f991970d49115232651c9785d02e590cd366bdda))

## 0.12.0 (2026-03-06)

Full Changelog: [v0.11.0...v0.12.0](https://github.com/CaseMark/casedev-cli/compare/v0.11.0...v0.12.0)

### Features

* **api:** api update ([cc9a197](https://github.com/CaseMark/casedev-cli/commit/cc9a197be9209d744372909c690b222232b48949))
* **api:** api update ([57dc9a8](https://github.com/CaseMark/casedev-cli/commit/57dc9a8f52e1a0ffc0219d6d7cc69323d1fd57f7))

## 0.11.0 (2026-03-05)

Full Changelog: [v0.10.0...v0.11.0](https://github.com/CaseMark/casedev-cli/compare/v0.10.0...v0.11.0)

### Features

* **api:** api update ([c3b8f51](https://github.com/CaseMark/casedev-cli/commit/c3b8f5128945bc7eaff19e42659eeea0f84f7e5a))


### Bug Fixes

* bump casedev-go from v0.8.0 to v0.9.0 ([#36](https://github.com/CaseMark/casedev-cli/issues/36)) ([e370249](https://github.com/CaseMark/casedev-cli/commit/e37024979013b8479d16ed24e36fdfad27bbd60f))

## 0.10.0 (2026-03-05)

Full Changelog: [v0.9.0...v0.10.0](https://github.com/CaseMark/casedev-cli/compare/v0.9.0...v0.10.0)

### Features

* **api:** api update ([a99754f](https://github.com/CaseMark/casedev-cli/commit/a99754fd54fe7104c2eebba99af7b70318c7adab))

## 0.9.0 (2026-03-04)

Full Changelog: [v0.8.1...v0.9.0](https://github.com/CaseMark/casedev-cli/compare/v0.8.1...v0.9.0)

### Features

* **api:** api update ([fc663ad](https://github.com/CaseMark/casedev-cli/commit/fc663adddf3eca77a8e658de11de42eb4952c79d))

## 0.8.1 (2026-03-04)

Full Changelog: [v0.8.0...v0.8.1](https://github.com/CaseMark/casedev-cli/compare/v0.8.0...v0.8.1)

### Bug Fixes

* avoid printing usage errors twice ([1f49bd9](https://github.com/CaseMark/casedev-cli/commit/1f49bd9c3a000f057be6ba88b400b2bd11dea74a))

## 0.8.0 (2026-03-04)

Full Changelog: [v0.7.0...v0.8.0](https://github.com/CaseMark/casedev-cli/compare/v0.7.0...v0.8.0)

### Features

* add support for file downloads from binary response endpoints ([ca496e8](https://github.com/CaseMark/casedev-cli/commit/ca496e865692771ab3dfb1f99f97382e25ac3fc6))

## 0.7.0 (2026-03-04)

Full Changelog: [v0.6.0...v0.7.0](https://github.com/CaseMark/casedev-cli/compare/v0.6.0...v0.7.0)

### Features

* improved documentation and flags for client options ([94e1cb9](https://github.com/CaseMark/casedev-cli/commit/94e1cb9ba8b19d54e2729ed89b9869659ff1e62f))


### Chores

* **internal:** codegen related update ([d7dee7d](https://github.com/CaseMark/casedev-cli/commit/d7dee7d7e67a99d072e82b4a2745e13c53e2de7f))
* **internal:** codegen related update ([cb9f807](https://github.com/CaseMark/casedev-cli/commit/cb9f807ae0e253dabefbf7dc659d2354eee6b6f4))

## 0.6.0 (2026-03-03)

Full Changelog: [v0.5.2...v0.6.0](https://github.com/CaseMark/casedev-cli/compare/v0.5.2...v0.6.0)

### Features

* **api:** api update ([9c3c3ca](https://github.com/CaseMark/casedev-cli/commit/9c3c3ca2cc84fed8d734ac8b876332b8c94c2b58))

## 0.5.2 (2026-03-03)

Full Changelog: [v0.5.1...v0.5.2](https://github.com/CaseMark/casedev-cli/compare/v0.5.1...v0.5.2)

### Chores

* update SDK settings ([e79e380](https://github.com/CaseMark/casedev-cli/commit/e79e38056f07c5a67d0f340fef97b829a99a2629))

## 0.5.1 (2026-03-03)

Full Changelog: [v0.5.0...v0.5.1](https://github.com/CaseMark/casedev-cli/compare/v0.5.0...v0.5.1)

### Bug Fixes

* deduplicate CI Slack alerts at workflow level, not PR level ([#26](https://github.com/CaseMark/casedev-cli/issues/26)) ([686a825](https://github.com/CaseMark/casedev-cli/commit/686a825f6a39455c31763430203519bd1a9e42f3))

## 0.5.0 (2026-03-03)

Full Changelog: [v0.4.2...v0.5.0](https://github.com/CaseMark/casedev-cli/compare/v0.4.2...v0.5.0)

### Features

* **api:** api update ([ebfe266](https://github.com/CaseMark/casedev-cli/commit/ebfe266a1b37a444e5beea911f8098ce97893d5e))


### Chores

* update SDK settings ([80009a7](https://github.com/CaseMark/casedev-cli/commit/80009a7b0313730d8f6e2ca366fc66aed0b304b0))

## 0.4.2 (2026-02-27)

Full Changelog: [v0.4.1...v0.4.2](https://github.com/CaseMark/casedev-cli/compare/v0.4.1...v0.4.2)

### Bug Fixes

* more gracefully handle empty stdin input ([53c41d4](https://github.com/CaseMark/casedev-cli/commit/53c41d4fbaf3f47c90eb4b0e43c2aadc621c0801))

## 0.4.1 (2026-02-27)

Full Changelog: [v0.4.0...v0.4.1](https://github.com/CaseMark/casedev-cli/compare/v0.4.0...v0.4.1)

### Chores

* zip READMEs as part of build artifact ([e825863](https://github.com/CaseMark/casedev-cli/commit/e825863966a1910c8761141fe7bfc82ed95ba0e7))

## 0.4.0 (2026-02-26)

Full Changelog: [v0.3.6...v0.4.0](https://github.com/CaseMark/casedev-cli/compare/v0.3.6...v0.4.0)

### Features

* **api:** api update ([7c7c979](https://github.com/CaseMark/casedev-cli/commit/7c7c9795e927b6d31077647494c4f9f11db86357))


### Bug Fixes

* bump casedev-go to v0.4.0 to fix CI build failures ([fafab21](https://github.com/CaseMark/casedev-cli/commit/fafab211a854923b7e041d6838d89332bbd352eb))

## 0.3.6 (2026-02-25)

Full Changelog: [v0.3.5...v0.3.6](https://github.com/CaseMark/casedev-cli/compare/v0.3.5...v0.3.6)

### Bug Fixes

* pin formatting for headers to always use repeat/dot formats ([a33f7f4](https://github.com/CaseMark/casedev-cli/commit/a33f7f4d269575b54b159c24ee0689b3f4ce134b))


### Chores

* **internal:** codegen related update ([2e8f723](https://github.com/CaseMark/casedev-cli/commit/2e8f72335f3fc89aa3821fcb826af32eb88bd974))
* update readme with better instructions for installing with homebrew ([90b772a](https://github.com/CaseMark/casedev-cli/commit/90b772a0393b3eba09af6e85334462f831990006))

## 0.3.5 (2026-02-24)

Full Changelog: [v0.3.4...v0.3.5](https://github.com/CaseMark/casedev-cli/compare/v0.3.4...v0.3.5)

### Chores

* update SDK settings ([5c433ee](https://github.com/CaseMark/casedev-cli/commit/5c433eef255aa1bdea5b63113a2f3b4bebe72c03))

## 0.3.4 (2026-02-24)

Full Changelog: [v0.3.3...v0.3.4](https://github.com/CaseMark/casedev-cli/compare/v0.3.3...v0.3.4)

### Bug Fixes

* prevent duplicate Slack alerts from release-please branches ([e72bd51](https://github.com/CaseMark/casedev-cli/commit/e72bd5166ad6d84573be5f76cabaffcb707da72d))

## 0.3.3 (2026-02-23)

Full Changelog: [v0.3.2...v0.3.3](https://github.com/CaseMark/casedev-cli/compare/v0.3.2...v0.3.3)

### Chores

* update SDK settings ([b0396d5](https://github.com/CaseMark/casedev-cli/commit/b0396d5e5f6d4525e1d8bb0969543616b9b5be92))

## 0.3.2 (2026-02-23)

Full Changelog: [v0.3.1...v0.3.2](https://github.com/CaseMark/casedev-cli/compare/v0.3.1...v0.3.2)

### Bug Fixes

* only alert on CI failure for PRs targeting main ([d342c99](https://github.com/CaseMark/casedev-cli/commit/d342c997e9a2c7671c45cda992286d105106a86e))
* only alert Slack on CI failure for main branch ([435b6d5](https://github.com/CaseMark/casedev-cli/commit/435b6d59171c04c26e8be50ab9842c4d86886b40))

## 0.3.1 (2026-02-23)

Full Changelog: [v0.3.0...v0.3.1](https://github.com/CaseMark/casedev-cli/compare/v0.3.0...v0.3.1)

### Chores

* replace PR open Slack alert with CI failure alert ([b414a29](https://github.com/CaseMark/casedev-cli/commit/b414a29ba634fe75e5fdf2b8c33b4e32f9d55f23))

## 0.3.0 (2026-02-21)

Full Changelog: [v0.2.1...v0.3.0](https://github.com/CaseMark/casedev-cli/compare/v0.2.1...v0.3.0)

### Features

* **api:** api update ([25967a9](https://github.com/CaseMark/casedev-cli/commit/25967a98543354995c77341905c1d05f8eca53cb))
* **api:** api update ([822ccc7](https://github.com/CaseMark/casedev-cli/commit/822ccc73492432fe86d11e7f8b2ed704d91a8d6d))


### Bug Fixes

* bump casedev-go to v0.3.0 for TrademarkSearch support ([f39a0e3](https://github.com/CaseMark/casedev-cli/commit/f39a0e3179e469c416e273d28dade87146c8bbff))
* set dummy CASEDEV_API_KEY for mock server tests ([9701a85](https://github.com/CaseMark/casedev-cli/commit/9701a85649f1d6c215a2caec5983b7c94d7089f6))

## 0.2.1 (2026-02-20)

Full Changelog: [v0.2.0...v0.2.1](https://github.com/CaseMark/casedev-cli/compare/v0.2.0...v0.2.1)

## 0.2.0 (2026-02-20)

Full Changelog: [v0.1.0...v0.2.0](https://github.com/CaseMark/casedev-cli/compare/v0.1.0...v0.2.0)

### Features

* **api:** api update ([0e0fd94](https://github.com/CaseMark/casedev-cli/commit/0e0fd946aad66fe7b61eab40f2f58786bc5f4bde))


### Chores

* **internal:** codegen related update ([a27a6d2](https://github.com/CaseMark/casedev-cli/commit/a27a6d23a0d78a1b09264c26a826ca9015a8f439))
* **internal:** remove mock server code ([6b046c7](https://github.com/CaseMark/casedev-cli/commit/6b046c779afbab408f53509c75d006e01d9bea96))
* update mock server docs ([5eefc0f](https://github.com/CaseMark/casedev-cli/commit/5eefc0ff576f9fc46026740219fd20f0198fd0f1))

## 0.1.0 (2026-02-19)

Full Changelog: [v0.0.1...v0.1.0](https://github.com/CaseMark/casedev-cli/compare/v0.0.1...v0.1.0)

### Features

* **api:** api update ([f8e26f5](https://github.com/CaseMark/casedev-cli/commit/f8e26f51d21ca18956b62c140c783189907620e2))
