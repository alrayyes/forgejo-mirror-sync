# Changelog

## [0.4.18](https://github.com/alrayyes/forgejo-mirror-sync/compare/v0.4.17...v0.4.18) (2027-01-01)


### Bug Fixes

* read the config from ~/.config on macOS ([0fd8f4b](https://github.com/alrayyes/forgejo-mirror-sync/commit/0fd8f4bec7afb413c5c68358ee9489793f6f4ca0))

## [0.4.17](https://github.com/alrayyes/forgejo-mirror-sync/compare/v0.4.16...v0.4.17) (2027-01-01)


### Bug Fixes

* cancel the run on Ctrl-C and SIGTERM ([fcd24b8](https://github.com/alrayyes/forgejo-mirror-sync/commit/fcd24b86dfbede1385f06771f29a11bd9e08156c))

## [0.4.16](https://github.com/alrayyes/forgejo-mirror-sync/compare/v0.4.15...v0.4.16) (2027-01-01)


### Bug Fixes

* **deps:** Bump golang.org/x/vuln ([#176](https://github.com/alrayyes/forgejo-mirror-sync/issues/176)) ([32a1846](https://github.com/alrayyes/forgejo-mirror-sync/commit/32a18469ea22fe207afc957c72dc7ed7eefe67e9))

## [0.4.15](https://github.com/alrayyes/forgejo-mirror-sync/compare/v0.4.14...v0.4.15) (2027-01-01)


### Bug Fixes

* print diagnostics to stderr ([f7bb4df](https://github.com/alrayyes/forgejo-mirror-sync/commit/f7bb4df6d13fb33801f418d5e033c6341852bc08))

## [0.4.14](https://github.com/alrayyes/forgejo-mirror-sync/compare/v0.4.13...v0.4.14) (2027-01-01)


### Bug Fixes

* stop on a config file that can't be reached ([475022f](https://github.com/alrayyes/forgejo-mirror-sync/commit/475022f7c663c9e41aa20fb3e86f7f64081768dc))

## [0.4.13](https://github.com/alrayyes/forgejo-mirror-sync/compare/v0.4.12...v0.4.13) (2027-01-01)


### Bug Fixes

* refuse config file parts viper drops ([18937ab](https://github.com/alrayyes/forgejo-mirror-sync/commit/18937abb1b1b834e5fdf1a9892e2cd720981fbab))

## [0.4.12](https://github.com/alrayyes/forgejo-mirror-sync/compare/v0.4.11...v0.4.12) (2027-01-01)


### Bug Fixes

* check that a write happened, and keep tea's error ([fe3f3cc](https://github.com/alrayyes/forgejo-mirror-sync/commit/fe3f3cc33ddb18371511a7219ee537ee6cdc3630))
* check the config file's own keys ([dcdb567](https://github.com/alrayyes/forgejo-mirror-sync/commit/dcdb567cd292cb17aece467ef94d83c53cf6d977))
* **deps:** Bump debian ([#156](https://github.com/alrayyes/forgejo-mirror-sync/issues/156)) ([788127c](https://github.com/alrayyes/forgejo-mirror-sync/commit/788127cdfc7c1a251d63e5f08390405d1bb6dd56))
* fail when Forgejo rejects a request ([0453855](https://github.com/alrayyes/forgejo-mirror-sync/commit/04538559a797984a7c95d57025c3a3a88798edd1))
* fail when Forgejo rejects a request ([a70c6fa](https://github.com/alrayyes/forgejo-mirror-sync/commit/a70c6fa7db7e737c3299f5b12fcefda0c8fc3a5d)), refs [#132](https://github.com/alrayyes/forgejo-mirror-sync/issues/132)
* reject a mistyped boolean or owner ([b35bc48](https://github.com/alrayyes/forgejo-mirror-sync/commit/b35bc48b76bd411c0c548ab83b64d15c42624f9b))
* reject a mistyped boolean or owner ([6ee709f](https://github.com/alrayyes/forgejo-mirror-sync/commit/6ee709fa050adc111fe16ea7714e5fa091ec5a37)), refs [#133](https://github.com/alrayyes/forgejo-mirror-sync/issues/133)
* stop on a config key that isn't a setting ([32b162e](https://github.com/alrayyes/forgejo-mirror-sync/commit/32b162e6794dabf89fb10ba8f58810154e37ed1d))
* stop on a config key that isn't a setting ([a3bd4a6](https://github.com/alrayyes/forgejo-mirror-sync/commit/a3bd4a6c3d28300d8055ebb76c3abe4baaabe4f8)), refs [#150](https://github.com/alrayyes/forgejo-mirror-sync/issues/150)
* test a false boolean and report mistakes in a fixed order ([9ec14ea](https://github.com/alrayyes/forgejo-mirror-sync/commit/9ec14eaffe5c1eecd05b52071147a729eb6ece1c))

## [0.4.11](https://github.com/alrayyes/forgejo-mirror-sync/compare/v0.4.10...v0.4.11) (2027-01-01)


### Bug Fixes

* **ci:** arm the Dependabot merge with RELEASE_TOKEN ([#128](https://github.com/alrayyes/forgejo-mirror-sync/issues/128)) ([687edd0](https://github.com/alrayyes/forgejo-mirror-sync/commit/687edd0844cc5b0818088a909393ab698183edfc)), refs [#126](https://github.com/alrayyes/forgejo-mirror-sync/issues/126)

## [0.4.10](https://github.com/alrayyes/forgejo-mirror-sync/compare/v0.4.9...v0.4.10) (2027-01-01)


### Bug Fixes

* **deps:** Bump golang.org/x/text from 0.28.0 to 0.39.0 ([#125](https://github.com/alrayyes/forgejo-mirror-sync/issues/125)) ([032b163](https://github.com/alrayyes/forgejo-mirror-sync/commit/032b163fe352001d17e3dd8e18e55796db6219a7))

## [0.4.9](https://github.com/alrayyes/forgejo-mirror-sync/compare/v0.4.8...v0.4.9) (2026-12-25)


### Bug Fixes

* **ci:** keep the go bump test out of the real repo ([#119](https://github.com/alrayyes/forgejo-mirror-sync/issues/119)) ([281e14b](https://github.com/alrayyes/forgejo-mirror-sync/commit/281e14b0ead936ae2ca2476dec253e7d5753c89b)), refs [#118](https://github.com/alrayyes/forgejo-mirror-sync/issues/118)

## [0.4.8](https://github.com/alrayyes/forgejo-mirror-sync/compare/v0.4.7...v0.4.8) (2026-12-25)


### Bug Fixes

* **deps:** build with go 1.26.12 ([#117](https://github.com/alrayyes/forgejo-mirror-sync/issues/117)) ([d44915c](https://github.com/alrayyes/forgejo-mirror-sync/commit/d44915ca2b4b3f5f3e7236e706f521fa30d32322))

## [0.4.7](https://github.com/alrayyes/forgejo-mirror-sync/compare/v0.4.6...v0.4.7) (2026-12-17)


### Bug Fixes

* **deps:** Bump golang.org/x/term ([#99](https://github.com/alrayyes/forgejo-mirror-sync/issues/99)) ([8591cea](https://github.com/alrayyes/forgejo-mirror-sync/commit/8591ceae8724ea1ed2775a87bf58027109e652d3))

## [0.4.6](https://github.com/alrayyes/forgejo-mirror-sync/compare/v0.4.5...v0.4.6) (2026-12-06)


### Bug Fixes

* **ci:** name the Pages artifact per attempt so a re-run can deploy ([#96](https://github.com/alrayyes/forgejo-mirror-sync/issues/96)) ([46ad533](https://github.com/alrayyes/forgejo-mirror-sync/commit/46ad533526e7107f8dce18812c13e2086e27a74f))

## [0.4.5](https://github.com/alrayyes/forgejo-mirror-sync/compare/v0.4.4...v0.4.5) (2026-12-03)


### Bug Fixes

* **deps:** Bump go.yaml.in/yaml/v3 ([#85](https://github.com/alrayyes/forgejo-mirror-sync/issues/85)) ([b4a51c9](https://github.com/alrayyes/forgejo-mirror-sync/commit/b4a51c9cc90273c2afcc61cfb13cafa429c87692))

## [0.4.4](https://github.com/alrayyes/forgejo-mirror-sync/compare/v0.4.3...v0.4.4) (2026-11-16)


### Bug Fixes

* **deps:** Bump golang.org/x/term ([#67](https://github.com/alrayyes/forgejo-mirror-sync/issues/67)) ([53f724a](https://github.com/alrayyes/forgejo-mirror-sync/commit/53f724a49b37c287404ff85e8272ac94a22530cc))

## [0.4.3](https://github.com/alrayyes/forgejo-mirror-sync/compare/v0.4.2...v0.4.3) (2026-11-12)


### Bug Fixes

* **deps:** Bump github.com/spf13/pflag ([#63](https://github.com/alrayyes/forgejo-mirror-sync/issues/63)) ([042c9b7](https://github.com/alrayyes/forgejo-mirror-sync/commit/042c9b7429366e9d8957f3ff6d8635d6d9aca0fc))
* **deps:** Bump golang.org/x/term ([#57](https://github.com/alrayyes/forgejo-mirror-sync/issues/57)) ([76f9926](https://github.com/alrayyes/forgejo-mirror-sync/commit/76f9926b934c6a7970f69de127c9bba3fc508f4f))

## [0.4.2](https://github.com/alrayyes/forgejo-mirror-sync/compare/v0.4.1...v0.4.2) (2026-10-16)


### Bug Fixes

* **deps:** bump Go to 1.26.9 for the standard-library advisories ([#48](https://github.com/alrayyes/forgejo-mirror-sync/issues/48)) ([877e049](https://github.com/alrayyes/forgejo-mirror-sync/commit/877e0496cc5248bc541829fa6ea00ccd9691d3ba)), closes [#46](https://github.com/alrayyes/forgejo-mirror-sync/issues/46)

## [0.4.1](https://github.com/alrayyes/forgejo-mirror-sync/compare/v0.4.0...v0.4.1) (2026-10-15)


### Bug Fixes

* **ci:** run release-auto-merge when the autorelease label is added ([#41](https://github.com/alrayyes/forgejo-mirror-sync/issues/41)) ([6a694b2](https://github.com/alrayyes/forgejo-mirror-sync/commit/6a694b271c477395097f4fe4cd9aa9601710aebc)), closes [#40](https://github.com/alrayyes/forgejo-mirror-sync/issues/40)

## [0.4.0](https://github.com/alrayyes/forgejo-mirror-sync/compare/v0.3.1...v0.4.0) (2026-10-09)


### Features

* **ci:** publish test and coverage reports to Pages ([#26](https://github.com/alrayyes/forgejo-mirror-sync/issues/26)) ([5b21cda](https://github.com/alrayyes/forgejo-mirror-sync/commit/5b21cda66f80a853863d3068008cc7cef4d81278))

## [0.3.1](https://github.com/alrayyes/forgejo-mirror-sync/compare/v0.3.0...v0.3.1) (2026-09-10)


### Bug Fixes

* **ci:** report_type is underscore-separated, not report-type ([#17](https://github.com/alrayyes/forgejo-mirror-sync/issues/17)) ([d6d18c6](https://github.com/alrayyes/forgejo-mirror-sync/commit/d6d18c62b5b8cb9181550b9b95f31f977ef658aa))

## [0.3.0](https://github.com/alrayyes/forgejo-mirror-sync/compare/v0.2.0...v0.3.0) (2026-09-10)


### Features

* **cli:** adopt cobra/viper config layering, init, XDG paths, and a Docker image ([#14](https://github.com/alrayyes/forgejo-mirror-sync/issues/14)) ([61bf81d](https://github.com/alrayyes/forgejo-mirror-sync/commit/61bf81d5a76b212d18f13a274485ce36049b918c)), closes [#7](https://github.com/alrayyes/forgejo-mirror-sync/issues/7)

## [0.2.0](https://github.com/alrayyes/forgejo-mirror-sync/compare/v0.1.0...v0.2.0) (2026-09-10)


### Features

* mirror public GitHub repos to Forgejo and reconcile archived state ([1aff7d3](https://github.com/alrayyes/forgejo-mirror-sync/commit/1aff7d33f3450a125acf87749f5f3e24dfe49fb3))
* mirror public GitHub repos to Forgejo and reconcile archived state ([80df794](https://github.com/alrayyes/forgejo-mirror-sync/commit/80df794f544e0b718f4003f72772553d3ba1efed)), closes [#1](https://github.com/alrayyes/forgejo-mirror-sync/issues/1)
