# Changelog

## [0.33.0](https://github.com/justereseau/immich-go/compare/v0.32.1...v0.33.0) (2026-12-05)


### Features

* **upload:** --review-choices, empty-directory takeout fix, cleaner --no-ui output ([#3](https://github.com/justereseau/immich-go/issues/3)) ([4e27427](https://github.com/justereseau/immich-go/commit/4e27427d64543367e281a959a1da4aaa9b20243c))

## [0.32.1](https://github.com/justereseau/immich-go/compare/v0.32.0...v0.32.1) (2026-11-29)


### Bug Fixes

* **filetypes:** accept Nikon .nrw as a supported image ([e71a78b](https://github.com/justereseau/immich-go/commit/e71a78be24135866e3584436626271cf3281489e))
* **filetypes:** accept Nikon .nrw as a supported image ([cb76b42](https://github.com/justereseau/immich-go/commit/cb76b421eb764271465e81c93ad137b408389432)), closes [#1476](https://github.com/justereseau/immich-go/issues/1476)
* **folder:** check Picasa.ini before the banned and useless filters ([6ee7ad5](https://github.com/justereseau/immich-go/commit/6ee7ad550dfcdd89b3ee0a52bc3052c2d0aa3ffd))
* **folder:** honor --ignore-sidecar-files for XMP sidecars ([#1456](https://github.com/justereseau/immich-go/issues/1456)) ([bc54ad2](https://github.com/justereseau/immich-go/commit/bc54ad2485b3e9c9b7c751445a28083950ffec60))
* **fromimmich:** populate NameInfo so archive uses original filename ([#1429](https://github.com/justereseau/immich-go/issues/1429)) ([72d02d9](https://github.com/justereseau/immich-go/commit/72d02d987c9ac937a0dd155dd65539011c2b6514)), closes [#1412](https://github.com/justereseau/immich-go/issues/1412)
* google photos stopping discovery when a symbolic link is present ([#1352](https://github.com/justereseau/immich-go/issues/1352)) ([3b5fec7](https://github.com/justereseau/immich-go/commit/3b5fec74f1065e4c3bf47fb54d77174ce06e5d45))
* **google-takeout:** match a Live Photo's video to its still image's sidecar ([#1432](https://github.com/justereseau/immich-go/issues/1432)) ([73acb63](https://github.com/justereseau/immich-go/commit/73acb6318e3a9782ade9e0639af1946f8dbf0358))
* **immich:** drop idle connections before the server closes them ([#1421](https://github.com/justereseau/immich-go/issues/1421)) ([6f25c9c](https://github.com/justereseau/immich-go/commit/6f25c9caa43387686cc8c37bea126f053a4a3262))
* keep accumulated errors when rejecting tgz archives in ParsePath ([#1387](https://github.com/justereseau/immich-go/issues/1387)) ([1227db3](https://github.com/justereseau/immich-go/commit/1227db3d5e062cce0129680f83724703ea337097))
* **lint:** resolve the 22 golangci-lint findings ([8db875c](https://github.com/justereseau/immich-go/commit/8db875cab0a1f462fa30239dc3721e04ec78c76f))
* **upload:** apply --tag and --session-tag to replacement uploads too ([#1424](https://github.com/justereseau/immich-go/issues/1424)) ([72d3185](https://github.com/justereseau/immich-go/commit/72d3185c43bad9bebe48bcfb22bdbb878467872b))
* **upload:** don't take a group sibling or a replaced server asset for a server copy of a photo ([#1423](https://github.com/justereseau/immich-go/issues/1423)) ([032f2e6](https://github.com/justereseau/immich-go/commit/032f2e672655eef7c5641f2ac802dbdc24610330))
* **upload:** ignore duplicate closed-pipe writer errors ([#1391](https://github.com/justereseau/immich-go/issues/1391)) ([95c9b22](https://github.com/justereseau/immich-go/commit/95c9b222bc1529e0bd020c513e8a1a46a348a619))
* **upload:** resume only the Immich jobs this run paused ([#1425](https://github.com/justereseau/immich-go/issues/1425)) ([c1a41c8](https://github.com/justereseau/immich-go/commit/c1a41c8540458811d4192c52868b20e574cb9793))
* **upload:** stack a takeout edit over the server's version of the photo ([#1471](https://github.com/justereseau/immich-go/issues/1471)) ([c0148aa](https://github.com/justereseau/immich-go/commit/c0148aab72f72b307cc7b458fc0b4e4dc0fa2617))
* **xmp:** read tag lists with several items and single-Description sidecars ([#1431](https://github.com/justereseau/immich-go/issues/1431)) ([0382dd9](https://github.com/justereseau/immich-go/commit/0382dd9d06a4238569b75a8fb4a8769c34e88c3b))
* **xmpsidecar:** skip empty keyword values in XMP sidecars ([#1472](https://github.com/justereseau/immich-go/issues/1472)) ([0bdbf49](https://github.com/justereseau/immich-go/commit/0bdbf49dddaf55bd086ba16128a90ebbeaa93909)), closes [#1451](https://github.com/justereseau/immich-go/issues/1451)
