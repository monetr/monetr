# Changelog

## [1.24.0](https://github.com/monetr/monetr/compare/v1.23.0...v1.24.0) (2027-01-01)


### Features

* **ui:** show transactions spent from a goal on its details page ([#3893](https://github.com/monetr/monetr/issues/3893)) ([04a8c08](https://github.com/monetr/monetr/commit/04a8c08bcbb02787c72cbee9e1a43a663500bdb9))


### Bug Fixes

* **build:** Allow build and other tasks to work on windows ([222b160](https://github.com/monetr/monetr/commit/222b1606bce062129e2135ffe02c9dc26495405a))
* **deps:** Resolving some dependabot alerts ([b751254](https://github.com/monetr/monetr/commit/b751254a2a690d40059ac572d44927fe26385554))
* Fixed unbuffered pubsub ([dcff7b3](https://github.com/monetr/monetr/commit/dcff7b330389f861202cfdd173fce0410c340735))
* Fixing local dev ([59950c8](https://github.com/monetr/monetr/commit/59950c8f4639dafc5874a35033a82a2ec3b5307c))
* Fixing local dev cleanup ([77b2ab3](https://github.com/monetr/monetr/commit/77b2ab3dfece9676229427d6265ad987d8df9903))
* Fixing local dev permissions ([f8ceb9c](https://github.com/monetr/monetr/commit/f8ceb9c690b5e2dd9d40c6dad3dd72f15d6cfafa))
* More accurate fourier transform ([9f2cdfe](https://github.com/monetr/monetr/commit/9f2cdfe391df4d56f739ef44ec9ff7b9522ab7db))
* **test:** Fixing unnecessary code ([b291124](https://github.com/monetr/monetr/commit/b29112415253f24adf7b50fb7871905fe021f869))


### Miscellaneous

* Updating dictionary ([44e67c5](https://github.com/monetr/monetr/commit/44e67c57e43822d18c04a535168a796f7093a683))


### Documentation

* Improving privacy policy ([89c7516](https://github.com/monetr/monetr/commit/89c75165893360aeb892db8414ea3a7c1d1cdecf))
* More privacy policy improvements ([f1426b2](https://github.com/monetr/monetr/commit/f1426b2e4ae8cd21797095fd09745c1d83dbb876))
* Tweaking local development docs ([00325d1](https://github.com/monetr/monetr/commit/00325d192e90cd46902d9f4ea77836c9631a6c50))


### Dependencies

* **api:** update module github.com/andybalholm/brotli to v1.2.7 [security] ([#3906](https://github.com/monetr/monetr/issues/3906)) ([6695a68](https://github.com/monetr/monetr/commit/6695a68eca1ab82fd728ee51018a869bfdf607d3))
* **api:** update module github.com/labstack/echo/v5 to v5.5.0 ([#3898](https://github.com/monetr/monetr/issues/3898)) ([b62b306](https://github.com/monetr/monetr/commit/b62b30632f990a156a1a7a73981f732aa46c7c03))
* **api:** update module github.com/micahparks/jwkset to v0.13.0 ([#3899](https://github.com/monetr/monetr/issues/3899)) ([4d3e246](https://github.com/monetr/monetr/commit/4d3e2466e211d53600f1ea719c1c7777265c09e5))
* **renovate:** update dependency babashka to v1.13.232 ([#3904](https://github.com/monetr/monetr/issues/3904)) ([da5901e](https://github.com/monetr/monetr/commit/da5901e9becce442c10face1b72ccd7f34f4c169))
* **ui:** update dependency downshift to v9.6.0 ([#3888](https://github.com/monetr/monetr/issues/3888)) ([1c7aaec](https://github.com/monetr/monetr/commit/1c7aaec401c161284883e68974848827b45ef38e))

## [1.23.0](https://github.com/monetr/monetr/compare/v1.22.5...v1.23.0) (2026-12-19)


### Features

* **ui:** list affected accounts before removing a link ([#3871](https://github.com/monetr/monetr/issues/3871)) ([c78a7ba](https://github.com/monetr/monetr/commit/c78a7bad56a1fca54b67a848b4766399076971de))
* **ui:** Show login ID on the overview settings page ([e66803d](https://github.com/monetr/monetr/commit/e66803d1f1b80b8da48e401a9c26ba83aed56372))


### Bug Fixes

* **api:** Discard unknown columns ([fe67736](https://github.com/monetr/monetr/commit/fe677366242d291f7d105d49b226a4f14323c26c))
* **api:** Fixing AWS environment variables ([3dfc07d](https://github.com/monetr/monetr/commit/3dfc07d472371a72d28ea40dc7fa8845d9e245a8))
* **api:** Fixing panic from billing api ([061365c](https://github.com/monetr/monetr/commit/061365c589bcfed0d262572359381bf26ca5e8eb))
* **api:** Invalidate sessions on MFA or password change ([#3877](https://github.com/monetr/monetr/issues/3877)) ([aff281c](https://github.com/monetr/monetr/commit/aff281c847e7bca3253c8b3ca38ea6b59f7e144e))
* **docs:** Fixing sidebar styles ([b8748fb](https://github.com/monetr/monetr/commit/b8748fbff6fe1cc33f803f74c40bfda0b98b229c))


### Miscellaneous

* Fixing bad test ([a65d460](https://github.com/monetr/monetr/commit/a65d4606ac90afeccdc9fcc6b0c59c62cdd5842b))


### Refactor

* **api:** Improving rate limiting code ([1f3c96c](https://github.com/monetr/monetr/commit/1f3c96c4c06c969856e5586357ee4cd3115dfd57))


### Documentation

* Updating outdated simplefin docs ([8b9890e](https://github.com/monetr/monetr/commit/8b9890e8fff3777921e93a878c335e012db1d48d))


### Dependencies

* **api:** update golang.org/x ([#3885](https://github.com/monetr/monetr/issues/3885)) ([36da63c](https://github.com/monetr/monetr/commit/36da63c9a8f346528d01e665d5146d18f55f34f6))
* **api:** update module github.com/brianvoe/gofakeit/v7 to v7.18.12 ([#3879](https://github.com/monetr/monetr/issues/3879)) ([7e682c8](https://github.com/monetr/monetr/commit/7e682c86f67fa7c65700022a49f3bd5e3a7309b0))
* **renovate:** update dependency @biomejs/biome to v2.6.10 ([#3874](https://github.com/monetr/monetr/issues/3874)) ([543f23c](https://github.com/monetr/monetr/commit/543f23caaea677f10395b25cc64764873dd393cd))
* **ui:** update dependency @rsbuild/plugin-sass to v2.1.0 ([#3865](https://github.com/monetr/monetr/issues/3865)) ([0a03a24](https://github.com/monetr/monetr/commit/0a03a245080c95d807e57b38f12382f2c32f4f6f))
* **ui:** update dependency @tanstack/react-query to v5.108.6 ([#3875](https://github.com/monetr/monetr/issues/3875)) ([4e86602](https://github.com/monetr/monetr/commit/4e8660289f40aa7238a1e9f40cfcab1d57bd3c44))
* **ui:** update dependency @tanstack/react-query to v5.108.7 ([#3881](https://github.com/monetr/monetr/issues/3881)) ([85c6dd4](https://github.com/monetr/monetr/commit/85c6dd439ae10543773842aa7146d0af9ca00f30))
* **ui:** update dependency @testing-library/user-event to v14.6.14 ([#3866](https://github.com/monetr/monetr/issues/3866)) ([5315094](https://github.com/monetr/monetr/commit/531509480ecef67f7a6bb7a6b035cdb6cb8f5f40))
* **ui:** update dependency juice to v12.2.8 ([#3864](https://github.com/monetr/monetr/issues/3864)) ([eb8d7f7](https://github.com/monetr/monetr/commit/eb8d7f74d49d35b15393898f43cdf2c4202d12af))
* **ui:** update dependency satori to v0.64.3 ([#3860](https://github.com/monetr/monetr/issues/3860)) ([7b6cf93](https://github.com/monetr/monetr/commit/7b6cf9341d7ea8bcf471494047e6a4fbe6f1cd41))
* **ui:** update fontsource monorepo to v5.3.1 ([#3878](https://github.com/monetr/monetr/issues/3878)) ([2fedbc5](https://github.com/monetr/monetr/commit/2fedbc51ab3535299bd8e6ee786c56965e97a890))
* **ui:** update radix-ui-primitives monorepo ([#3882](https://github.com/monetr/monetr/issues/3882)) ([53fd235](https://github.com/monetr/monetr/commit/53fd235a9e2acdd776f343645c6ebeffde2c676f))
* **ui:** update rspress to v2.1.6 ([#3868](https://github.com/monetr/monetr/issues/3868)) ([db3d3b2](https://github.com/monetr/monetr/commit/db3d3b23dafd229957048d2570a2ab2eb4b7f078))
* **ui:** update sass to v1.109.0 ([#3886](https://github.com/monetr/monetr/issues/3886)) ([602ed56](https://github.com/monetr/monetr/commit/602ed569f68616eaddbc1d6e38d2662c7bbfbf3d))
* **ui:** update sentry-javascript monorepo to v11.24.0 ([#3863](https://github.com/monetr/monetr/issues/3863)) ([0d71ed2](https://github.com/monetr/monetr/commit/0d71ed226d319a6a1eeba597cd1d7af1f396c5ad))

## [1.22.5](https://github.com/monetr/monetr/compare/v1.22.4...v1.22.5) (2026-12-14)


### Bug Fixes

* **api:** Rate limit TOTP attempts ([6c58f04](https://github.com/monetr/monetr/commit/6c58f04ed9b39f6356eb8d6a5d56a872a03b7b14))
* **build:** Fixing local development attaching ([97af962](https://github.com/monetr/monetr/commit/97af96218e953872514d2182617ceab55209b159))
* **ui:** Account for negative free-to-use in funding timeline forecast ([#3858](https://github.com/monetr/monetr/issues/3858)) ([7d6df8e](https://github.com/monetr/monetr/commit/7d6df8e404d27f339c3b4ad3f52279089afe39d1))
* **ui:** fixing dumb logout race condition spamming sentry ([1938a0b](https://github.com/monetr/monetr/commit/1938a0bd01c3941cfa04b262c7af84c954de7d1c))


### Miscellaneous

* Pnpm lockfile cleanup ([8aadaca](https://github.com/monetr/monetr/commit/8aadaca31f8da5d8a170700f2080104f7c22a07d))


### Dependencies

* **api:** update golang.org/x ([#3869](https://github.com/monetr/monetr/issues/3869)) ([2a8be87](https://github.com/monetr/monetr/commit/2a8be8763d42b25ab427b982ab0968659fed4a5d))
* **api:** update module github.com/alicebob/miniredis/v2 to v2.41.0 ([#3844](https://github.com/monetr/monetr/issues/3844)) ([e757256](https://github.com/monetr/monetr/commit/e7572568b847cd8fa05a077b308f294e97f8dd24))
* **api:** update module github.com/golang-jwt/jwt/v5 to v5.4.0 ([#3861](https://github.com/monetr/monetr/issues/3861)) ([c1c3239](https://github.com/monetr/monetr/commit/c1c32397c38f6aa89415bcb834c8f619b0bfd596))
* **api:** update module github.com/klauspost/compress to v1.20.2 [security] ([#3873](https://github.com/monetr/monetr/issues/3873)) ([844700c](https://github.com/monetr/monetr/commit/844700ce192b5a0a950f3ae7e57843e0c047a694))
* **api:** update module github.com/plaid/plaid-go/v50 to v51 ([#3833](https://github.com/monetr/monetr/issues/3833)) ([6baaf74](https://github.com/monetr/monetr/commit/6baaf74204d072fc2f12810d34633a5c2e638360))
* **containers:** update node to v24.22.3 ([#3788](https://github.com/monetr/monetr/issues/3788)) ([bb9d9b5](https://github.com/monetr/monetr/commit/bb9d9b55b5b83c1055969885c984601e7d715731))
* **containers:** update rustfs/rustfs docker tag to v1.0.7 ([#3847](https://github.com/monetr/monetr/issues/3847)) ([ba5b338](https://github.com/monetr/monetr/commit/ba5b338128be2f0f015db7053317a4c3536148fb))
* **renovate:** update dependency @biomejs/biome to v2.6.9 ([#3711](https://github.com/monetr/monetr/issues/3711)) ([d321215](https://github.com/monetr/monetr/commit/d321215a6747cf5960984213aa8be390967a6350))
* **ui:** update dependency @tanstack/react-virtual to v3.14.29 ([#3854](https://github.com/monetr/monetr/issues/3854)) ([97a78ad](https://github.com/monetr/monetr/commit/97a78adee62d726e061d060aaf8e3bffad945c96))
* **ui:** update dependency @testing-library/jest-dom to v8 ([#3834](https://github.com/monetr/monetr/issues/3834)) ([c19df8b](https://github.com/monetr/monetr/commit/c19df8bc3b579876f0f45d57dc5149502a0fd356))
* **ui:** update dependency @types/node to v24.19.4 ([#3841](https://github.com/monetr/monetr/issues/3841)) ([2464b31](https://github.com/monetr/monetr/commit/2464b31dc99f8ecba3cbb3150b40bd834647af33))
* **ui:** update dependency @types/node to v24.19.4 ([#3842](https://github.com/monetr/monetr/issues/3842)) ([ed05d5c](https://github.com/monetr/monetr/commit/ed05d5c491e8ba38cdd95c94f723957f55c7dde9))
* **ui:** update dependency @types/react to v19.3.3 ([#3840](https://github.com/monetr/monetr/issues/3840)) ([8108d63](https://github.com/monetr/monetr/commit/8108d63ea841f0bad18dc3f21f1187a9da8b5c61))
* **ui:** update dependency image-size to v2.2.0 ([#3850](https://github.com/monetr/monetr/issues/3850)) ([c40c8ec](https://github.com/monetr/monetr/commit/c40c8ec17d72341c45b44f840b3f083a9b06dad5))
* **ui:** update dependency image-size to v2.3.0 ([#3862](https://github.com/monetr/monetr/issues/3862)) ([aa760d0](https://github.com/monetr/monetr/commit/aa760d0af92cd2bacbc12240fe32ff90b2125865))
* **ui:** update dependency jsdom to v31 ([#3772](https://github.com/monetr/monetr/issues/3772)) ([d77fd09](https://github.com/monetr/monetr/commit/d77fd0909fe9e8a2587c4b50c1429240cb4e4e82))
* **ui:** update dependency pnpm to v12.24.0 ([#3851](https://github.com/monetr/monetr/issues/3851)) ([0facb3a](https://github.com/monetr/monetr/commit/0facb3af15849386c8471bcb4ef32dbbb55dd23d))
* **ui:** update dependency pnpm to v12.25.1 ([#3856](https://github.com/monetr/monetr/issues/3856)) ([0aa9cf3](https://github.com/monetr/monetr/commit/0aa9cf3d9bb53bf7ea5f118909b9358947c50a71))
* **ui:** update dependency sharp to v0.35.6 ([#3853](https://github.com/monetr/monetr/issues/3853)) ([abbd3dd](https://github.com/monetr/monetr/commit/abbd3dd7bdf19a12235f18f831fcdfabef48637f))
* **ui:** update rsbuild ([#3843](https://github.com/monetr/monetr/issues/3843)) ([2228ad0](https://github.com/monetr/monetr/commit/2228ad061020100428bffda0b65d9c55201e8790))
* **ui:** update rspress to v2.1.5 ([#3846](https://github.com/monetr/monetr/issues/3846)) ([57af376](https://github.com/monetr/monetr/commit/57af376e9b24e9e162250b75c66cdf5daf013783))
* **ui:** update sentry-javascript monorepo to v11.20.0 ([#3845](https://github.com/monetr/monetr/issues/3845)) ([e36595e](https://github.com/monetr/monetr/commit/e36595ebf3881098d1353cd8f5e259e27dcbf77a))
* Upgrading go to 1.27.4 ([230bef1](https://github.com/monetr/monetr/commit/230bef1c3239131d3d6045950d0148654ee19c8f))

## [1.22.4](https://github.com/monetr/monetr/compare/v1.22.3...v1.22.4) (2026-12-04)

This update includes a small change to how monetr issues it's authentication tokens or other tokens in general. These
tokens are used for authentication, resetting a forgotten password, verifying a users email address and more. Previously
these tokens were based on public private key cryptography which is under a bit more scrutiny as of late (or at least
the algorithms that monetr was using is). As such I've tweaked the tokens to be local tokens instead, this means the
tokens are still essentially the same content but are now symetrically encrypted instead of signed. This is more
suitable in a "post-quantum" environment given recent developments. The token secret is still derived from the key that
you have generated or stored and configured for monetr, so no action is required by you for this update. However upon
updating all existing login sessions will be invalidated and users will be required to simply re-authenticate.

More updates will follow for this type of stuff. Including a more secure form of secret management that will be rolling
out in the next few updates.

### Bug Fixes

* **api:** Moving tokens over to local from public ([#3848](https://github.com/monetr/monetr/issues/3848)) ([57bb085](https://github.com/monetr/monetr/commit/57bb0857902a9fdf266c6e41aa5233e5f3646e0f))


### Dependencies

* **api:** update module github.com/brianvoe/gofakeit/v7 to v7.18.11 ([#3839](https://github.com/monetr/monetr/issues/3839)) ([ef29202](https://github.com/monetr/monetr/commit/ef2920244abe06f021db77356ddc3670c4ed99ca))
* **api:** update module github.com/micahparks/jwkset to v0.12.0 ([#3831](https://github.com/monetr/monetr/issues/3831)) ([dcc220c](https://github.com/monetr/monetr/commit/dcc220c21aa1e0a6f0726dc84f7492e96c9c88c1))
* **ui:** update dependency @tanstack/react-query to v5.108.4 ([#3818](https://github.com/monetr/monetr/issues/3818)) ([ca5c559](https://github.com/monetr/monetr/commit/ca5c5594b82a09e13d437d0ee0fb92a19f4e4f4a))
* **ui:** update dependency @tanstack/react-virtual to v3.14.28 ([#3835](https://github.com/monetr/monetr/issues/3835)) ([56f1c69](https://github.com/monetr/monetr/commit/56f1c696d78b2f84d04480985d4d80887f292d19))
* **ui:** update dependency @testing-library/user-event to v14.6.13 ([#3813](https://github.com/monetr/monetr/issues/3813)) ([c74644f](https://github.com/monetr/monetr/commit/c74644fe36b7e1fe92ca611a69a83c3b04da70d0))
* **ui:** update dependency pnpm to v12.23.0 ([#3832](https://github.com/monetr/monetr/issues/3832)) ([924b03d](https://github.com/monetr/monetr/commit/924b03dd6de4f762b401f13f172f83e68a9a4f59))
* **ui:** update dependency spellchecker-cli to v7.0.6 ([#3801](https://github.com/monetr/monetr/issues/3801)) ([d9199c4](https://github.com/monetr/monetr/commit/d9199c4c20f27339be7b972d3401640eff606180))

## [1.22.3](https://github.com/monetr/monetr/compare/v1.22.2...v1.22.3) (2026-11-29)


### Bug Fixes

* **api:** Dont allow frequencies that dont make sense ([b982536](https://github.com/monetr/monetr/commit/b9825369a8b6dbfcb64fd4e63aa4ce362b5283f9))
* **api:** Fix CPU exhaustion issue with forecasting ([8a78e2a](https://github.com/monetr/monetr/commit/8a78e2a67dd4c00d44e1b49515a98a4eb79bbf88))
* **api:** Migrate to valkey-go client ([a766a1a](https://github.com/monetr/monetr/commit/a766a1a616bac575395c500f6e384fdf1f7f16fe))
* **build:** Don't hard code local dev AWS KMS keys ([0ba1aab](https://github.com/monetr/monetr/commit/0ba1aabe3aa8b84a278dd33cc90f66c8c159855a))
* **build:** Fixing local development on macOS ([#3824](https://github.com/monetr/monetr/issues/3824)) ([ba984b7](https://github.com/monetr/monetr/commit/ba984b7b5ffce56041122203b9c3061f2eccc5a3))
* **build:** Prompt for sudo less frequently for local dev ([3081ea6](https://github.com/monetr/monetr/commit/3081ea61d1579a8100d217924971034ff4c38948))
* **ui:** Handle outdated rulesets ([#3829](https://github.com/monetr/monetr/issues/3829)) ([547964c](https://github.com/monetr/monetr/commit/547964ca07728be2cdce6208aec040124c139362))


### Dependencies

* **api:** update golang.org/x ([#3817](https://github.com/monetr/monetr/issues/3817)) ([b53b76f](https://github.com/monetr/monetr/commit/b53b76f65e2cb194469a85aa2027b4be582ebf0c))
* **api:** update module github.com/brianvoe/gofakeit/v7 to v7.18.10 ([#3809](https://github.com/monetr/monetr/issues/3809)) ([4a9248d](https://github.com/monetr/monetr/commit/4a9248d1b7778a79ddf5374eb26c17a9cb3bb43b))
* **api:** update module github.com/brianvoe/gofakeit/v7 to v7.18.3 ([#3807](https://github.com/monetr/monetr/issues/3807)) ([6ec5833](https://github.com/monetr/monetr/commit/6ec5833a278442838fb3453607a12094edf26bab))
* **api:** update module github.com/labstack/echo/v5 to v5.4.5 ([#3802](https://github.com/monetr/monetr/issues/3802)) ([0911b99](https://github.com/monetr/monetr/commit/0911b992efabb9e07707aff214789f301f80840d))
* **api:** update module github.com/labstack/echo/v5 to v5.4.6 ([#3810](https://github.com/monetr/monetr/issues/3810)) ([d94648b](https://github.com/monetr/monetr/commit/d94648b9340fb53d39d96ffccef2381c1f233758))
* **api:** update module github.com/labstack/echo/v5 to v5.4.7 ([#3827](https://github.com/monetr/monetr/issues/3827)) ([c0c975d](https://github.com/monetr/monetr/commit/c0c975df9e1ca7513a984a363b1b3566ec57528a))
* **api:** update module github.com/micahparks/jwkset to v0.11.5 ([#3820](https://github.com/monetr/monetr/issues/3820)) ([7b3811d](https://github.com/monetr/monetr/commit/7b3811dad8e5776c999ca4136a88c2ff7870eb20))
* **api:** update module github.com/micahparks/keyfunc/v3 to v3.9.2 ([#3805](https://github.com/monetr/monetr/issues/3805)) ([c07d81d](https://github.com/monetr/monetr/commit/c07d81d3d57cab6819514fbdc995cd6820c14dfc))
* **api:** update module golang.org/x/crypto to v0.59.0 ([#3797](https://github.com/monetr/monetr/issues/3797)) ([732e640](https://github.com/monetr/monetr/commit/732e640e03bb4c37cf58915d0af264c29d7524b4))
* **containers:** update debian apt packages ([#3811](https://github.com/monetr/monetr/issues/3811)) ([1850cf3](https://github.com/monetr/monetr/commit/1850cf39957708e209bfa34d3bcee5380e9a38bf))
* **containers:** update rustfs/rustfs docker tag to v1.0.5 ([#3794](https://github.com/monetr/monetr/issues/3794)) ([886d506](https://github.com/monetr/monetr/commit/886d5067c0e7f68e0f6acc9bd142b997e6e354a9))
* **containers:** update rustfs/rustfs docker tag to v1.0.6 ([#3812](https://github.com/monetr/monetr/issues/3812)) ([dc5fce9](https://github.com/monetr/monetr/commit/dc5fce9cbd93bfc9190d85922bffbef302676018))
* **renovate:** update dependency monetr/hostess to v0.6.0 ([#3826](https://github.com/monetr/monetr/issues/3826)) ([646df71](https://github.com/monetr/monetr/commit/646df71a3005f113a0797d9f13e529ec53acdd4b))
* **ui:** update dependency @testing-library/user-event to v14.6.10 ([#3800](https://github.com/monetr/monetr/issues/3800)) ([2da3a53](https://github.com/monetr/monetr/commit/2da3a5321e558dfc4b5c8e8b5e0542505e93bccf))
* **ui:** update dependency @testing-library/user-event to v14.6.9 ([#3789](https://github.com/monetr/monetr/issues/3789)) ([92fd285](https://github.com/monetr/monetr/commit/92fd285a0dac166d8ac7c6b4c5ef46a9658b61f6))
* **ui:** update dependency juice to v12.2.3 ([#3792](https://github.com/monetr/monetr/issues/3792)) ([8a6bd72](https://github.com/monetr/monetr/commit/8a6bd7219e37bd3500999b078ef0cd12021b4954))
* **ui:** update dependency juice to v12.2.6 ([#3814](https://github.com/monetr/monetr/issues/3814)) ([1f0604f](https://github.com/monetr/monetr/commit/1f0604ff84802b05b032762e98181496ec15721d))
* **ui:** update dependency pnpm to v12.19.0 ([#3790](https://github.com/monetr/monetr/issues/3790)) ([22e10e0](https://github.com/monetr/monetr/commit/22e10e004f3d36e393b5fff4ee08e8e1e92e2bd0))
* **ui:** update dependency pnpm to v12.20.0 ([#3804](https://github.com/monetr/monetr/issues/3804)) ([f598326](https://github.com/monetr/monetr/commit/f598326f1338dec8618d4c1f08ff72960915a4d0))
* **ui:** update dependency pnpm to v12.21.0 ([#3808](https://github.com/monetr/monetr/issues/3808)) ([2a803ce](https://github.com/monetr/monetr/commit/2a803ce033ec1bf9013a611c785848059163dc41))
* **ui:** update dependency react-dropzone to v20.2.1 ([#3821](https://github.com/monetr/monetr/issues/3821)) ([b8763b2](https://github.com/monetr/monetr/commit/b8763b20ab2723b7c9943f3c45fd11f5a78249ac))
* **ui:** update dependency spellchecker-cli to v7.0.5 ([#3798](https://github.com/monetr/monetr/issues/3798)) ([ee3d3d0](https://github.com/monetr/monetr/commit/ee3d3d07048cc38310bc37b974652c46a33da6de))
* **ui:** update rsbuild to v2.3.2 ([#3793](https://github.com/monetr/monetr/issues/3793)) ([b5ea031](https://github.com/monetr/monetr/commit/b5ea0319f9f672f9cf14a00d6dc5d72cb8a1e3fa))
* **ui:** update rsbuild to v2.3.3 ([#3816](https://github.com/monetr/monetr/issues/3816)) ([d21732b](https://github.com/monetr/monetr/commit/d21732b80367bb3e6ecc0fadc8edcc4a711c23fd))
* **ui:** update rspress to v2.1.2 ([#3799](https://github.com/monetr/monetr/issues/3799)) ([6cee919](https://github.com/monetr/monetr/commit/6cee919bd9d4b88045ade21df096644e8839d995))
* **ui:** update rspress to v2.1.3 ([#3803](https://github.com/monetr/monetr/issues/3803)) ([d8ac9c8](https://github.com/monetr/monetr/commit/d8ac9c811828f2d66dd4d7133ea7e11adce02b44))
* **ui:** update rspress to v2.1.4 ([#3822](https://github.com/monetr/monetr/issues/3822)) ([6d215d6](https://github.com/monetr/monetr/commit/6d215d665205e7404a500d98a77d44edb64fa2bc))
* **ui:** update sass to v1.108.2 ([#3796](https://github.com/monetr/monetr/issues/3796)) ([f04c5e5](https://github.com/monetr/monetr/commit/f04c5e5f9788d3ab9cb5b5d6a4856131fd5adf85))
* **ui:** update sentry-javascript monorepo to v11.12.0 ([#3795](https://github.com/monetr/monetr/issues/3795)) ([4003c3f](https://github.com/monetr/monetr/commit/4003c3f9a0e9c78ccd24a032f66b2ecd6ab3c072))
* **ui:** update sentry-javascript monorepo to v11.14.0 ([#3815](https://github.com/monetr/monetr/issues/3815)) ([afb0d88](https://github.com/monetr/monetr/commit/afb0d8823fa58534c16a5a4ef48ccae27ebe9104))
* **ui:** update sentry-javascript monorepo to v11.16.0 ([#3823](https://github.com/monetr/monetr/issues/3823)) ([57d2c47](https://github.com/monetr/monetr/commit/57d2c47c43089da8f01f0adcb55acfad8329d3ea))

## [1.22.2](https://github.com/monetr/monetr/compare/v1.22.1...v1.22.2) (2026-11-16)


### Bug Fixes

* **api:** Don't allow redeletion of an already deleted transaction ([9306dd9](https://github.com/monetr/monetr/commit/9306dd90aacddf988943ec28477cb67c03ee9859))
* **api:** Fix issue causing some contributions to be skipped ([cb986a8](https://github.com/monetr/monetr/commit/cb986a8bc0839384edd729c4ac295a9624f589aa))
* **api:** Fixing kms migrate with active database ([670f8ab](https://github.com/monetr/monetr/commit/670f8abb9599e42a5337847a6e813098e07c3379))
* **api:** Limit length of filenames for uploads ([4500444](https://github.com/monetr/monetr/commit/45004442656a12b82df72664aed4ca453f6f06ec))
* **ui:** Fixed number formatting and removing fround ([09c58a3](https://github.com/monetr/monetr/commit/09c58a38e27fb51d693c9b0033568e8c0b883dc0))


### Dependencies

* **api:** update module github.com/plaid/plaid-go/v49 to v50 ([#3769](https://github.com/monetr/monetr/issues/3769)) ([bfd6585](https://github.com/monetr/monetr/commit/bfd6585db452ce6123d7a5e9666d663f8358b270))
* **api:** update module github.com/wneessen/go-mail to v0.8.2 ([#3784](https://github.com/monetr/monetr/issues/3784)) ([884cf79](https://github.com/monetr/monetr/commit/884cf798f6ee561264b57ebeed5bd6c25274f051))
* **api:** update module go.opentelemetry.io/otel/trace to v1.47.0 [security] ([#3781](https://github.com/monetr/monetr/issues/3781)) ([9aa3bdd](https://github.com/monetr/monetr/commit/9aa3bddd59ea67c224842a803f67a100805f7de0))
* **api:** update module golang.org/x/sys to v0.50.0 ([#3779](https://github.com/monetr/monetr/issues/3779)) ([026e799](https://github.com/monetr/monetr/commit/026e799b53b534caa3252610324d8d681b66efe8))
* **api:** update module golang.org/x/text to v0.44.0 ([#3787](https://github.com/monetr/monetr/issues/3787)) ([76d45d9](https://github.com/monetr/monetr/commit/76d45d911bfe21df0b8b334395e728d600d781bd))
* **containers:** update node to v24.22.2 ([#3670](https://github.com/monetr/monetr/issues/3670)) ([0ed5bc1](https://github.com/monetr/monetr/commit/0ed5bc1e1fb6dab727421a1039922e4da6a7afb7))
* **ui:** update dependency @tanstack/react-query to v5.107.1 ([#3766](https://github.com/monetr/monetr/issues/3766)) ([13c0d27](https://github.com/monetr/monetr/commit/13c0d272eb54d994f4d66065f5001fe1644563c6))
* **ui:** update dependency @tanstack/react-virtual to v3.14.26 ([#3760](https://github.com/monetr/monetr/issues/3760)) ([dad8e64](https://github.com/monetr/monetr/commit/dad8e64d34325ab60c5abf209e0deec8a5810603))
* **ui:** update dependency downshift to v9.4.1 ([#3782](https://github.com/monetr/monetr/issues/3782)) ([8d89ec1](https://github.com/monetr/monetr/commit/8d89ec17e149ca21f45292b5363ca72787d87bdf))
* **ui:** update dependency downshift to v9.5.0 ([#3785](https://github.com/monetr/monetr/issues/3785)) ([4fda761](https://github.com/monetr/monetr/commit/4fda7617751fefaaf44a646d39791634e496e35f))
* **ui:** update dependency hast-util-from-html to v2.1.0 ([#3775](https://github.com/monetr/monetr/issues/3775)) ([939eff1](https://github.com/monetr/monetr/commit/939eff1cc2139ea3c4588835546b2f67e632fef0))
* **ui:** update dependency image-size to v2.1.0 ([#3776](https://github.com/monetr/monetr/issues/3776)) ([4c87152](https://github.com/monetr/monetr/commit/4c8715291189f31b503b936b596093cdb5bee0c7))
* **ui:** update dependency juice to v12.2.2 ([#3786](https://github.com/monetr/monetr/issues/3786)) ([c996fa9](https://github.com/monetr/monetr/commit/c996fa95fd8ddc8eb216f64612e03220a7f4e381))
* **ui:** update dependency pnpm to v12.17.0 ([#3744](https://github.com/monetr/monetr/issues/3744)) ([544e1b8](https://github.com/monetr/monetr/commit/544e1b82b01fcab063e78771c93f7669b51f9e83))
* **ui:** update dependency pnpm to v12.18.0 ([#3768](https://github.com/monetr/monetr/issues/3768)) ([badc4c5](https://github.com/monetr/monetr/commit/badc4c50b799c712d818c490451a8691ed009e5c))
* **ui:** update dependency react-dropzone to v20.2.0 ([#3783](https://github.com/monetr/monetr/issues/3783)) ([b7aa326](https://github.com/monetr/monetr/commit/b7aa326be60261390e4c525bca717bbe61e12baa))
* **ui:** update rspress to v2.1.1 ([#3774](https://github.com/monetr/monetr/issues/3774)) ([681abfa](https://github.com/monetr/monetr/commit/681abfa44c9ff8270d3423fcbfa4614b7416d4c7))
* **ui:** update sass to v1.108.1 ([#3773](https://github.com/monetr/monetr/issues/3773)) ([05214fb](https://github.com/monetr/monetr/commit/05214fb2abf580b390a5e5fdeec0f8fde0facbe5))
* **ui:** update sentry-javascript monorepo to v11.11.0 ([#3771](https://github.com/monetr/monetr/issues/3771)) ([3dd233b](https://github.com/monetr/monetr/commit/3dd233be86bcfff021c0ae2b79b2cff782838dbc))

## [1.22.1](https://github.com/monetr/monetr/compare/v1.22.0...v1.22.1) (2026-11-11)


### Bug Fixes

* Actually exit if http listener fails to grab a port ([9c4b3ac](https://github.com/monetr/monetr/commit/9c4b3ac4af48f74fdb702b79f81c2e3785a7e88e))
* **api:** Adding read and write timeouts to valkey cache ([7870be6](https://github.com/monetr/monetr/commit/7870be64d5432693013787acbe920a9b0ce536de))
* **api:** Cap icon search name length via schema ([695df10](https://github.com/monetr/monetr/commit/695df10cd12c819a99bd4bc822feea87c8995293))
* **api:** Don't bump simplefin's last updated needlessly ([82c83c0](https://github.com/monetr/monetr/commit/82c83c02019590c567436ed44a9b2f63b4b52f04))
* **api:** Don't calculate funding or spending for deleted bank accounts ([1d514e4](https://github.com/monetr/monetr/commit/1d514e4644fc46772c1b67f188c4657f0fc95cbe))
* **api:** Dont bump last updated for lunch flow either ([95de4f8](https://github.com/monetr/monetr/commit/95de4f8c734f222e0b2a342f329327194ae2a2b7))
* **api:** Dont keep processing goals that have a past next target date ([3f7c225](https://github.com/monetr/monetr/commit/3f7c2250f1735217c6bb12634c83dde1b7454344))
* **api:** Dont return a 500 from the instituions endpoint without plaid ([87e56a2](https://github.com/monetr/monetr/commit/87e56a2ee1366dc0c00d03a02746901b392de372))
* **api:** Fixed 500 error on mixed case email ([d901e04](https://github.com/monetr/monetr/commit/d901e042bfb9a790bfee9f0c54d02d0578e11ad4))
* **api:** Fixed changing password without email enabled ([f19202e](https://github.com/monetr/monetr/commit/f19202e1592a952f36b601cdf82b62cc985b7f80))
* **api:** Fixed failure when removing already deleted file ([1f387c4](https://github.com/monetr/monetr/commit/1f387c4c72b9e18da6c4a6d997ea87cdc07ba62a))
* **api:** Fixed issue with storage path hashing ([c3cba39](https://github.com/monetr/monetr/commit/c3cba39a72270403cbd36e9ff3ecd10e28ba9778))
* **api:** Fixed parsing currency with leading + ([9b64e3a](https://github.com/monetr/monetr/commit/9b64e3aa01a0ce64a7303e5fb154a7ae53a2d530))
* **api:** Fixing currency parsing with symbol prefix and suffix ([4a35368](https://github.com/monetr/monetr/commit/4a353681ddb27e899b64e9debaecbd9472f872f9))
* **api:** Fixing login timing issue for non-existant users ([7bb8bf3](https://github.com/monetr/monetr/commit/7bb8bf37e2e1407b01401dc72c92a1749356dfd6))
* **api:** Fixing overflow handling in parsing currency ([9232f51](https://github.com/monetr/monetr/commit/9232f51bf0d5488051cae55e4881ed72ec332a8b))
* **api:** Prevent null json bodies ([f223790](https://github.com/monetr/monetr/commit/f223790e512bdea3784ae3e1a8b5f26257e136d1))
* **docs:** Moved images to be relative paths instead ([#3754](https://github.com/monetr/monetr/issues/3754)) ([4aeb894](https://github.com/monetr/monetr/commit/4aeb894e97ecc2376c6a80251ebe1c2dad6c705c))
* Fixed parse currency rounding ([b54a0d9](https://github.com/monetr/monetr/commit/b54a0d9abb00ae5117a961345e6315a5a9d4e20b))
* Fixing metrics HTTP methods ([7a049a7](https://github.com/monetr/monetr/commit/7a049a7dc2ceaad82a35dba7480d4798a94b30e8))
* MAking currency parsing even more accurate ([6dfacc8](https://github.com/monetr/monetr/commit/6dfacc8c29a1c20cffd4406b24b89bcf3cf57fe7))
* Prevent server from starting if migration fails ([119a074](https://github.com/monetr/monetr/commit/119a074e53f842d1e4f4f0fd0c3c2b143f947e3e))
* Prevent spam from resend verify email address endpoint ([9ab5211](https://github.com/monetr/monetr/commit/9ab52116521e12b2dfa983983db4e14e9eb8ed52))
* Removing a command that hasnt work in ages ([d0bb0c6](https://github.com/monetr/monetr/commit/d0bb0c65f27be7f6d7470708bbbcfc89943d6ee5))
* **test:** Fixing goofy test ([8e6f436](https://github.com/monetr/monetr/commit/8e6f4362be0ed5999795989c9bbcaeacc71dc1ac))
* **ui:** Migrate from imagemagick to sharp for PWA images ([0d79d41](https://github.com/monetr/monetr/commit/0d79d41bf5bb85a8cad67e4cc5cb608bf564112f))
* **ui:** Updating Apple PWA splash images ([4acf514](https://github.com/monetr/monetr/commit/4acf514e7835e8025c7f7af9c25ed9852276847d))


### Miscellaneous

* Adjust LRU cache max keys default to 1024 ([b91a4e7](https://github.com/monetr/monetr/commit/b91a4e777440a02d20a3571c13fbbda7bdeb9db8))
* Migrating to parse currency from old parsing code ([c5f55cb](https://github.com/monetr/monetr/commit/c5f55cbe3129e04a6717dd7a9c1c5cf64d823f70))


### Documentation

* Resize images on the docs to make pages more efficient ([#3756](https://github.com/monetr/monetr/issues/3756)) ([1d290d3](https://github.com/monetr/monetr/commit/1d290d35ffdb72119beea7321d92ff57720cca59))


### Dependencies

* **api:** update module github.com/brianvoe/gofakeit/v7 to v7.18.2 ([#3759](https://github.com/monetr/monetr/issues/3759)) ([e8b295b](https://github.com/monetr/monetr/commit/e8b295b6a8589f02d7634b1f4000acdc22de1084))
* **ui:** update dependency @imagemagick/magick-wasm to v0.0.46 ([#3761](https://github.com/monetr/monetr/issues/3761)) ([6c29cc4](https://github.com/monetr/monetr/commit/6c29cc4b09e397d381f275c9bccf3fede5b9bac6))
* **ui:** update dependency @tanstack/react-query to v5.105.3 ([#3746](https://github.com/monetr/monetr/issues/3746)) ([b8d7e11](https://github.com/monetr/monetr/commit/b8d7e11e572788b76578f513f446ec8541f59456))
* **ui:** update dependency rspress-plugin-mermaid to v2 ([#3751](https://github.com/monetr/monetr/issues/3751)) ([ab13fc0](https://github.com/monetr/monetr/commit/ab13fc0531ecf2bae3cf5ca46ef9b18e7dc44086))
* **ui:** update dependency rspress-plugin-reading-time to v1.0.2 ([#3758](https://github.com/monetr/monetr/issues/3758)) ([e891acb](https://github.com/monetr/monetr/commit/e891acb4ad44b03c10e0dd9925d0110ab5eb9183))
* **ui:** update rsbuild to v2.3.1 ([#3762](https://github.com/monetr/monetr/issues/3762)) ([e827d20](https://github.com/monetr/monetr/commit/e827d204b4d050b61191714a0ce2876536423ae4))
* **ui:** update rspress to v2.1.0 ([#3750](https://github.com/monetr/monetr/issues/3750)) ([ec2ff95](https://github.com/monetr/monetr/commit/ec2ff95bb5a47714e274d365ad9f7a65273c866c))
* **ui:** update rstest to v0.12.6 ([#3763](https://github.com/monetr/monetr/issues/3763)) ([0aa478e](https://github.com/monetr/monetr/commit/0aa478eec4a8ef5f3bb2ad596b69ce9edeb8afbc))

## [1.22.0](https://github.com/monetr/monetr/compare/v1.21.1...v1.22.0) (2026-11-09)

This release includes support for SimpleFIN on self-hosted instances of monetr! This is enabled by default for
self-hosted instances and you can setup your integration here: [SimpleFIN
Setup](https://monetr.app/documentation/use/simplefin).

This being the first release to include simplefin support means that there are likely some bugs with the integration, if
you experience any issues please reach out via Github issues.

### Features

* Adding manual syncing for simplefin ([a2d3928](https://github.com/monetr/monetr/commit/a2d3928bf3180e3fa263e7324011aefee549d0e0))
* Adding simple fin sync cron job ([a395867](https://github.com/monetr/monetr/commit/a3958674d4fd3b459847f4504e2e7954f2df10d6))
* Adding websocket for simplefin progress ([53baf50](https://github.com/monetr/monetr/commit/53baf50341861d4b8322c3bfdd04a230c711714f))
* **api:** Adding basic Simplefin api endpoints ([d3a20cf](https://github.com/monetr/monetr/commit/d3a20cfec830e368c71afd78be0e5aa36d83c2b1))
* **api:** Adding support for undeleting soft-deleted data ([efd64b4](https://github.com/monetr/monetr/commit/efd64b49367567a2174ab86674358c56957b688c))
* **api:** Allow simplefin links and bank accounts to be created ([#3714](https://github.com/monetr/monetr/issues/3714)) ([c5bc61e](https://github.com/monetr/monetr/commit/c5bc61e412e2828af0cd5ae1b4af889c5a239887))
* **api:** Cleanup simplefin links that didnt get fully setup ([e1cf49d](https://github.com/monetr/monetr/commit/e1cf49d7a13e2d19aadffba5b9a1cfe7ce2b7e79))
* **api:** Forecast initial amount for auto created expenses ([#3703](https://github.com/monetr/monetr/issues/3703)) ([77311b3](https://github.com/monetr/monetr/commit/77311b3b45558ce48738c0d05f023c2783cfbdbb))
* **api:** Progress on SimpleFIN integration, data repo things ([#3707](https://github.com/monetr/monetr/issues/3707)) ([72a06fa](https://github.com/monetr/monetr/commit/72a06faa2fdb0d36b6771e9bea3835dcdfcb60e2))
* **api:** Refresh simplefin bank accounts ([c71722f](https://github.com/monetr/monetr/commit/c71722f58880f02418ec061a1a20481ef561495e))
* Basic simplefin syncing ([#3721](https://github.com/monetr/monetr/issues/3721)) ([059abeb](https://github.com/monetr/monetr/commit/059abeb1c806b6c29fe8cd800148c32e4bdbd0f7))
* **cmd:** Adding a plaid command to debug accounts ([#3737](https://github.com/monetr/monetr/issues/3737)) ([7322cac](https://github.com/monetr/monetr/commit/7322cac50c5706151d2e54d956c7f9c75e93fbf8))
* SimpleFIN integration groundwork ([#3696](https://github.com/monetr/monetr/issues/3696)) ([e9f669d](https://github.com/monetr/monetr/commit/e9f669de16b6fd49ef14d4d024973012c8af1040))
* Simplefin transactions data repo things ([060e6f6](https://github.com/monetr/monetr/commit/060e6f692f111bfb2865bdffcdc0bacb272fd94b))
* Sync simplefin transactions ([#3742](https://github.com/monetr/monetr/issues/3742)) ([466a470](https://github.com/monetr/monetr/commit/466a470c0a0472566923d625670b257b33a18c31))
* **ui:** Adding frontend models for simplefin ([#3752](https://github.com/monetr/monetr/issues/3752)) ([7df3115](https://github.com/monetr/monetr/commit/7df31152a63c72362b1c022d3479a5f61ca19b2c))
* **ui:** Allow triggering a manual simplefin sync ([1ca9b7d](https://github.com/monetr/monetr/commit/1ca9b7df9e7924a930dd23a9d2883775b639766b))
* **ui:** Setup accounts view for simplefin ([ffd9628](https://github.com/monetr/monetr/commit/ffd9628f1e644892a107f31d96d78c1324b8f472))
* **ui:** Show simplefin errors in account setup ([d914aae](https://github.com/monetr/monetr/commit/d914aae08e64466d3b9faa1d30b82dfa0a02b67f))
* **ui:** Simplefin setup intro UI ([dca1a86](https://github.com/monetr/monetr/commit/dca1a86d59d6b0b8382941c7a8a19446a962a7d0))
* **ui:** Simplefin setup sync status ([762cda2](https://github.com/monetr/monetr/commit/762cda22d3454d6031a648cf650d6baf8f925ff3))


### Bug Fixes

* Adding simplefin to the setup screen ([e05057a](https://github.com/monetr/monetr/commit/e05057a91cd985d17fac4d0b5c28bbf03e0d634f))
* **ci:** Fixing github pages deploy being weird ([3068bb0](https://github.com/monetr/monetr/commit/3068bb00bee9118973289fec188e68650779d55d))
* Fixed tests ([3cdacbc](https://github.com/monetr/monetr/commit/3cdacbc1dbcf61eb4df899bc6001e603d07308e9))
* Fixing broken test ([cb72242](https://github.com/monetr/monetr/commit/cb72242a7cea283ae7bd58f5ef055340b815fc03))
* Getting sidebar things working for simplefin ([62eb112](https://github.com/monetr/monetr/commit/62eb112468046519f4c54b2820a5d952e3597fc0))
* Progress on simplefin ([88975d2](https://github.com/monetr/monetr/commit/88975d2534d023f68d63af64c0cd67db972c256c))
* Simplefin tweaks mirroring lunch flow ([360b387](https://github.com/monetr/monetr/commit/360b387b6bd46b6f40701b6cdaf7ae3b40cb8c96))
* Typo in documentation and UI ([#3745](https://github.com/monetr/monetr/issues/3745)) ([553aa63](https://github.com/monetr/monetr/commit/553aa63eabecb9ca18d826f528a245cc146254ea))


### Documentation

* Simplefin documentation ([#3753](https://github.com/monetr/monetr/issues/3753)) ([bbb496f](https://github.com/monetr/monetr/commit/bbb496f7f48b972201b42e8506bdb3f4bd20797b))


### Dependencies

* **api:** update aws ([#3726](https://github.com/monetr/monetr/issues/3726)) ([34cbbd6](https://github.com/monetr/monetr/commit/34cbbd6342a900b3492915fa05c5f91d53224207))
* **api:** update module github.com/brianvoe/gofakeit/v7 to v7.18.1 ([#3719](https://github.com/monetr/monetr/issues/3719)) ([b577108](https://github.com/monetr/monetr/commit/b577108ea5318a6b7533bafa1f812eca60a0d6f8))
* **api:** update module github.com/go-jose/go-jose/v4 to v4.1.6 [security] ([#3706](https://github.com/monetr/monetr/issues/3706)) ([e460729](https://github.com/monetr/monetr/commit/e460729ccf85f0d9358887174fd2870fccf53bfc))
* **api:** update module github.com/labstack/echo/v5 to v5.4.2 ([#3722](https://github.com/monetr/monetr/issues/3722)) ([9f7b2f9](https://github.com/monetr/monetr/commit/9f7b2f9fb5b24c7d871b8428dcd66ae4989f4519))
* **api:** update module github.com/labstack/echo/v5 to v5.4.4 ([#3743](https://github.com/monetr/monetr/issues/3743)) ([dd60e7a](https://github.com/monetr/monetr/commit/dd60e7a56c735a7884cc2a056e52100a7f2a3f45))
* **api:** update module github.com/micahparks/jwkset to v0.11.4 ([#3747](https://github.com/monetr/monetr/issues/3747)) ([eeb200e](https://github.com/monetr/monetr/commit/eeb200ede8d7d5085bc3ae222b32192948b95ba3))
* **api:** update module github.com/micahparks/keyfunc/v3 to v3.9.1 ([#3748](https://github.com/monetr/monetr/issues/3748)) ([155cb51](https://github.com/monetr/monetr/commit/155cb518923a933c936c9f793a2378c5a8ff6017))
* **api:** update module golang.org/x/net to v0.62.0 ([#3735](https://github.com/monetr/monetr/issues/3735)) ([563d7b5](https://github.com/monetr/monetr/commit/563d7b525fde1d95b04de268ce73fe619fa8be5d))
* **containers:** update rustfs/rustfs docker tag to v1.0.4 ([#3728](https://github.com/monetr/monetr/issues/3728)) ([f003658](https://github.com/monetr/monetr/commit/f003658ecff649eabac6d5e6a2d648d8a1d53dd9))
* **renovate:** update dependency unicode-org/cldr-json to v49 ([#3717](https://github.com/monetr/monetr/issues/3717)) ([4a6fb1c](https://github.com/monetr/monetr/commit/4a6fb1ce376098f84a35e6f8ff0b078ebb55ab02))
* **ui:** update dependency @tanstack/react-query to v5.105.0 ([#3730](https://github.com/monetr/monetr/issues/3730)) ([53842a8](https://github.com/monetr/monetr/commit/53842a87cb5524a3affad7e8437ec5da2b064552))
* **ui:** update dependency @tanstack/react-virtual to v3.14.22 ([#3718](https://github.com/monetr/monetr/issues/3718)) ([1fae512](https://github.com/monetr/monetr/commit/1fae5125b60e2a10bdf30ab497cc26e31f98e2d7))
* **ui:** update dependency @tanstack/react-virtual to v3.14.25 ([#3731](https://github.com/monetr/monetr/issues/3731)) ([b8d46a2](https://github.com/monetr/monetr/commit/b8d46a2f4c6a413f3c3205721af95165988d3dd9))
* **ui:** update dependency juice to v12.2.1 ([#3729](https://github.com/monetr/monetr/issues/3729)) ([133785b](https://github.com/monetr/monetr/commit/133785baa9b082388fec9a526348faa5efb7399c))
* **ui:** update dependency katex to v0.19.1 ([#3724](https://github.com/monetr/monetr/issues/3724)) ([41f2f2a](https://github.com/monetr/monetr/commit/41f2f2abf4495626080ef55da30712edf0fe05de))
* **ui:** update dependency lucide-react to v1.61.0 ([#3727](https://github.com/monetr/monetr/issues/3727)) ([7c67b51](https://github.com/monetr/monetr/commit/7c67b51b9abb63a706eb92716d1f57e74d3d97fe))
* **ui:** update dependency pnpm to v12.15.0 ([#3712](https://github.com/monetr/monetr/issues/3712)) ([84e5912](https://github.com/monetr/monetr/commit/84e59121d415d53de69345298e4a761e5a7d4312))
* **ui:** update dependency pnpm to v12.16.1 ([#3732](https://github.com/monetr/monetr/issues/3732)) ([7359028](https://github.com/monetr/monetr/commit/7359028d09b207cd2708aa2d76a2aadc978b3ace))
* **ui:** update dependency react-dropzone to v20.1.4 ([#3693](https://github.com/monetr/monetr/issues/3693)) ([a7b242a](https://github.com/monetr/monetr/commit/a7b242a082ddb27cf584f4ce256ed0e02d2fa1e3))
* **ui:** update dependency satori to v0.63.2 ([#3685](https://github.com/monetr/monetr/issues/3685)) ([22552b4](https://github.com/monetr/monetr/commit/22552b4d1df79ab2caea3da62ebbdf89289147fa))
* **ui:** update dependency unist-util-visit to v5.2.0 ([#3725](https://github.com/monetr/monetr/issues/3725)) ([67c35d9](https://github.com/monetr/monetr/commit/67c35d9ba3532ca1766de5268cd9088b27547f9d))
* **ui:** update rsbuild to v2.3.0 ([#3741](https://github.com/monetr/monetr/issues/3741)) ([7ddcc9a](https://github.com/monetr/monetr/commit/7ddcc9a193550a4b98c946897b17cba08400d8f5))
* **ui:** update rstest to v0.12.5 ([#3733](https://github.com/monetr/monetr/issues/3733)) ([91b469a](https://github.com/monetr/monetr/commit/91b469a1db321d66cda16211296288e62e424b56))
* **ui:** update sass to v1.106.0 ([#3710](https://github.com/monetr/monetr/issues/3710)) ([9ad5f95](https://github.com/monetr/monetr/commit/9ad5f95604d3c6ca025a62552dda2b2d3e1fa506))
* **ui:** update sass to v1.106.1 ([#3715](https://github.com/monetr/monetr/issues/3715)) ([b2600f7](https://github.com/monetr/monetr/commit/b2600f744854f4409f348b8dcb08760e8293b7e8))
* **ui:** update sass to v1.107.1 ([#3740](https://github.com/monetr/monetr/issues/3740)) ([f56a800](https://github.com/monetr/monetr/commit/f56a8007c7382a263405181015141f08fb16f3c1))
* **ui:** update sentry-javascript monorepo to v11.10.0 ([#3738](https://github.com/monetr/monetr/issues/3738)) ([82f2f1c](https://github.com/monetr/monetr/commit/82f2f1ce0ec2dbe8adb9a9a6ae2c42cd3377a22a))
* **ui:** update sentry-javascript monorepo to v11.9.0 ([#3720](https://github.com/monetr/monetr/issues/3720)) ([d815d58](https://github.com/monetr/monetr/commit/d815d584411f63fbc27ba400c8b0bdfce7c57bd0))

## [1.21.1](https://github.com/monetr/monetr/compare/v1.21.0...v1.21.1) (2026-10-26)


### Bug Fixes

* **api:** Adding mTLS support for S3 backends ([1de8e0f](https://github.com/monetr/monetr/commit/1de8e0f7876df9a47fca229dee2b9b32307226f1))
* **api:** Fixing how ruleset DTSTART is validated in the controller ([94f1e5c](https://github.com/monetr/monetr/commit/94f1e5c76f40378902f71bfba047c91126bff7b9))
* **api:** Make spending calculations more accurate by using last spent ([e13397e](https://github.com/monetr/monetr/commit/e13397ecf2e0b6af7676b66e9360bb2b6d2844b7))
* **api:** Makine last_spent_from work properly on spending objects ([4182118](https://github.com/monetr/monetr/commit/4182118fe1fba95c618f6d96227f4ebd236f438e))
* **api:** Making recurring transactions more deterministic ([561d9b9](https://github.com/monetr/monetr/commit/561d9b9ba617b661795a3872ffbc528c3d4fd6f5))


### Documentation

* Show when monetr is under maintenance ([90846a0](https://github.com/monetr/monetr/commit/90846a03bfaebebca1917a705ba0ac3c99e486d0))
* Updating docs on recurrence rules ([f7eed0e](https://github.com/monetr/monetr/commit/f7eed0e3e75c521056211a41f6426b31bb0b1376))


### Dependencies

* **containers:** update rustfs/rustfs docker tag to v1.0.3 ([#3694](https://github.com/monetr/monetr/issues/3694)) ([f2f8277](https://github.com/monetr/monetr/commit/f2f8277785135a2f40262775fb075a0a543a603c))
* **ui:** update dependency @imagemagick/magick-wasm to v0.0.45 ([#3697](https://github.com/monetr/monetr/issues/3697)) ([22fbf4e](https://github.com/monetr/monetr/commit/22fbf4e8d5e7c6702606d18ad72af88ba1e45cc9))
* **ui:** update dependency @rsbuild/core to v2.2.14 ([#3700](https://github.com/monetr/monetr/issues/3700)) ([0bc4457](https://github.com/monetr/monetr/commit/0bc4457d7973c0e08157c7ab8f277cc6146d5cdc))
* **ui:** update dependency @tanstack/react-query to v5.104.5 ([#3695](https://github.com/monetr/monetr/issues/3695)) ([acdedd9](https://github.com/monetr/monetr/commit/acdedd9405fa75ba6f804d96e51a4c734cbb2417))
* **ui:** update rstest to v0.12.4 ([#3701](https://github.com/monetr/monetr/issues/3701)) ([32f6992](https://github.com/monetr/monetr/commit/32f699279edee1d4c40c8cac8bbd1f71919c72e5))

## [1.21.0](https://github.com/monetr/monetr/compare/v1.20.0...v1.21.0) (2026-10-24)


### Features

* Allow users to archive inactive plaid bank accounts ([#3690](https://github.com/monetr/monetr/issues/3690)) ([89cf28d](https://github.com/monetr/monetr/commit/89cf28d85b9eda0633d957974aeabf17b11d6aea))
* **ui:** Include expense/goal icon in select spending dropdown ([7cf4bcd](https://github.com/monetr/monetr/commit/7cf4bcde4dfc81bd734aedf09795929aec31fb9d))
* **ui:** Use numeric font variants for amounts ([278d103](https://github.com/monetr/monetr/commit/278d103ce0e854920712a1aab84952a7d507bf46))


### Miscellaneous

* Migrate self hosted docker compose from valkey to in-memory ([146604b](https://github.com/monetr/monetr/commit/146604bb300b4171b0a2868d00bc9290102126c7))


### Dependencies

* **api:** update module github.com/labstack/echo/v5 to v5.4.1 [security] ([#3692](https://github.com/monetr/monetr/issues/3692)) ([70a0602](https://github.com/monetr/monetr/commit/70a060252841310e5404e1d83b91f6d995401e81))
* **api:** update module github.com/plaid/plaid-go/v48 to v49 ([#3684](https://github.com/monetr/monetr/issues/3684)) ([c6615f4](https://github.com/monetr/monetr/commit/c6615f4e9627aa1748d737ccc2f636037959d2ab))
* **containers:** update rustfs/rustfs docker tag to v1.0.2 ([#3689](https://github.com/monetr/monetr/issues/3689)) ([16fdfe6](https://github.com/monetr/monetr/commit/16fdfe6ac117f0655d6060d69b0bebd7d1038e32))
* **ui:** lock file maintenance ([#3679](https://github.com/monetr/monetr/issues/3679)) ([5125e03](https://github.com/monetr/monetr/commit/5125e0382f152005893512f18579989d16ec32e9))
* **ui:** update dependency @tanstack/react-query to v5.104.3 ([#3674](https://github.com/monetr/monetr/issues/3674)) ([cc1c207](https://github.com/monetr/monetr/commit/cc1c207108fd841401b4b5fb5f0d1220d4c45791))
* **ui:** update dependency @tanstack/react-virtual to v3.14.20 ([#3676](https://github.com/monetr/monetr/issues/3676)) ([0e46f47](https://github.com/monetr/monetr/commit/0e46f4794f049467eb6567d00f709b8ad7f17493))
* **ui:** update dependency @tanstack/react-virtual to v3.14.21 ([#3687](https://github.com/monetr/monetr/issues/3687)) ([8a8c498](https://github.com/monetr/monetr/commit/8a8c4988f3a633fc4635365b9ddeec086deb2b62))
* **ui:** update dependency pnpm to v12.14.0 ([#3677](https://github.com/monetr/monetr/issues/3677)) ([fc32f3f](https://github.com/monetr/monetr/commit/fc32f3fda460d6d4d43319a03253389f73c5dc50))
* **ui:** update dependency satori to v0.60.0 ([#3681](https://github.com/monetr/monetr/issues/3681)) ([86eae0a](https://github.com/monetr/monetr/commit/86eae0a3585f855fec81500a6c32becd0a5ff278))
* **ui:** update sass to v1.105.2 ([#3686](https://github.com/monetr/monetr/issues/3686)) ([8705500](https://github.com/monetr/monetr/commit/8705500358d13d22ea83aba3940fd45e364929b1))
* **ui:** update sentry-javascript monorepo to v11.8.0 ([#3682](https://github.com/monetr/monetr/issues/3682)) ([d364804](https://github.com/monetr/monetr/commit/d36480476b9ccfb850ad8b6d7324d28255de6326))

## [1.20.0](https://github.com/monetr/monetr/compare/v1.19.0...v1.20.0) (2026-10-22)

This release includes several UX improvements. The sidebar can now be opened by swiping from the left to right on mobile
instead of needing to tap the button to toggle at the top of the screen, it can also be swiped to be closed. The
settings pages have also gotten a bit of a UX layout shift and more settings will be available there in the future,
including the ability to update your user's name and hopefully soon their email address. Among the UX improvements, I've
also improved the header at the top of the transaction details pages, this is based on the UX added in the recurring
transactions interface. Other improvements include proper floating action buttons on the expense, goal, and funding
schedule pages such that there is no longer an akward button to create them on mobile versus on desktop.

This release also includes some changes to help make self-hosting easier in the near future for monetr. A Valkey/Redis
instance is no longer required (though previously monetr would use [miniredis](https://github.com/alicebob/miniredis)
when one was not configured, this is intended for testing, not for actual use though). The docker compose provided will
be updated after this release to exclude the valkey instance to make the overall install simpler for users. This is part
of an ongoing effort to add support for SQLite as well, with the end goal of having monetr be so simple to install for
users that it can be done in a single docker run command someday. As part of this change though, you may see warnings in
your logs when monetr first starts, nothing should break for you and you can follow the documentation
[here](https://monetr.app/documentation/configure/cache) to resolve those warnings.

### Features

* Add built in in-memory cache when redis/valkey is not configured ([cbfba82](https://github.com/monetr/monetr/commit/cbfba8286f02e01ae1c4240de71633a6fb5c3d46))
* Allow creating an expense from a transaction in the select spending dropdown/drawer ([05a3429](https://github.com/monetr/monetr/commit/05a34294e69ef060e45fc3963fb330543ded072d))
* Alternative pubsub system for sqlite ([#3663](https://github.com/monetr/monetr/issues/3663)) ([c9b28f3](https://github.com/monetr/monetr/commit/c9b28f305d1d2266c297afcdc82272bba5e535cf))
* **api:** New cache implementation ([#3656](https://github.com/monetr/monetr/issues/3656)) ([cbfba82](https://github.com/monetr/monetr/commit/cbfba8286f02e01ae1c4240de71633a6fb5c3d46))
* Settings pages have been redesigned to make them a bit more consistent and pleasant to use, as well as making them more maintainable going forward. ([6107260](https://github.com/monetr/monetr/commit/6107260a3469da1ee0031b703b8a3824d48a4797))
* Suggest expense for recurring transactions in the spending dropdown/drawer ([05a3429](https://github.com/monetr/monetr/commit/05a34294e69ef060e45fc3963fb330543ded072d))
* **ui:** Allow sidebar to be opened by swiping on mobile ([#3680](https://github.com/monetr/monetr/issues/3680)) ([fd2b572](https://github.com/monetr/monetr/commit/fd2b572cfcd753bde0529377ceda49922e948285))
* **ui:** Improving transaction details page UI ([fe81fbf](https://github.com/monetr/monetr/commit/fe81fbf9109974722c2e1b68b01b4198abe88df1))
* **ui:** Redesigned the settings pages ([#3637](https://github.com/monetr/monetr/issues/3637)) ([6107260](https://github.com/monetr/monetr/commit/6107260a3469da1ee0031b703b8a3824d48a4797))
* **ui:** Spending recommendations ([#3643](https://github.com/monetr/monetr/issues/3643)) ([05a3429](https://github.com/monetr/monetr/commit/05a34294e69ef060e45fc3963fb330543ded072d))
* Use a proper floating action button ([897156c](https://github.com/monetr/monetr/commit/897156c6d0aeda7675241267fc78a623ab747d61))


### Bug Fixes

* **api:** Deprecating some utility functions ([dbd2d46](https://github.com/monetr/monetr/commit/dbd2d46197baeac73ccbe0028136c624b847310a))
* **api:** Fixed recurring transaction next date calculation ([572031a](https://github.com/monetr/monetr/commit/572031a0ff7fa6d2507c1cbfbb422258bf0991f4))
* **api:** Removing unused code for bank accounts ([93752bb](https://github.com/monetr/monetr/commit/93752bbd38fec1444482c653cd86ddf6842b5b55))
* **api:** Tweaking lunch flow refresh accounts endpoint ([fe107f0](https://github.com/monetr/monetr/commit/fe107f037af5c3b8d3183f70c5f8a465e7cee193))
* Failing test ([e2916f5](https://github.com/monetr/monetr/commit/e2916f5ac9616543fb72747f405a48656ce7ec51))
* **ui:** Fixed issue with models showing wrong on small screens ([96f6077](https://github.com/monetr/monetr/commit/96f607757e9dae0c5527a9f40baf743dddedbd3b))
* **ui:** Fixing iOS back swipe navigation ([6b1ce99](https://github.com/monetr/monetr/commit/6b1ce995066432b0fc564a472b1abd6c9577bf31))
* **ui:** Fixing issue with links requiring two taps on mobile ([a6db113](https://github.com/monetr/monetr/commit/a6db11380818bb8aa6dbabdd8cf72245f0a408ef))
* **ui:** Fixing transaction header styles ([380ffb7](https://github.com/monetr/monetr/commit/380ffb79638e8a4acc7627614c7515511abdca86))
* **ui:** More consistent recurring header UI ([fb4c08e](https://github.com/monetr/monetr/commit/fb4c08ebc024f0ad1a3842563e831cdb68de4f4f))
* **ui:** Moving funding details action items out of the top nav ([c2358ab](https://github.com/monetr/monetr/commit/c2358ab72a3c428a7b68812d341411f880d32aa7))
* **ui:** Removing unnecessary original name field from txn details ([7df8c81](https://github.com/monetr/monetr/commit/7df8c81c691243475d30497ba7fd433b9949f91a))
* **ui:** Trying to improve dropdown menu things ([399e1e9](https://github.com/monetr/monetr/commit/399e1e9426d6a71f2ffbd478cb2a609c0c3fc0fa))


### Documentation

* Fix image sizes to prevent layout shifts in docs site ([ec30113](https://github.com/monetr/monetr/commit/ec30113f74280b5150c99ed0dfba20497685b089))
* Update documentation on proof of work ([1beead5](https://github.com/monetr/monetr/commit/1beead514904f242fbcd3ccf33dddf035f8763fb))


### Dependencies

* **api:** update aws ([#3678](https://github.com/monetr/monetr/issues/3678)) ([3a4b0af](https://github.com/monetr/monetr/commit/3a4b0af691c31f2bd7708f99edece422bc346843))
* **api:** update golang.org/x ([#3650](https://github.com/monetr/monetr/issues/3650)) ([3e6a6c6](https://github.com/monetr/monetr/commit/3e6a6c664954d177059f99b5ff9f63dad8e483bf))
* **api:** update module github.com/alicebob/miniredis/v2 to v2.40.0 ([#3655](https://github.com/monetr/monetr/issues/3655)) ([578b88e](https://github.com/monetr/monetr/commit/578b88e019389d747099edec4650b62ffc4900ca))
* **api:** update module github.com/brianvoe/gofakeit/v7 to v7.18.0 ([#3660](https://github.com/monetr/monetr/issues/3660)) ([e0f0e1e](https://github.com/monetr/monetr/commit/e0f0e1e40dd0eb6c35ea9af842f52911e8b8443f))
* **api:** update module github.com/getsentry/sentry-go to v0.50.0 ([#3642](https://github.com/monetr/monetr/issues/3642)) ([9bd46d4](https://github.com/monetr/monetr/commit/9bd46d4bd5274aa08f49bc2a55b4f9c73c0c2b2a))
* **api:** update module github.com/prometheus/client_golang to v1.25.0 ([#3645](https://github.com/monetr/monetr/issues/3645)) ([c02bbf3](https://github.com/monetr/monetr/commit/c02bbf3404f4c4506e93c7f5894fd5f560fad0f9))
* **api:** update module golang.org/x/net to v0.60.0 ([#3646](https://github.com/monetr/monetr/issues/3646)) ([d34d00f](https://github.com/monetr/monetr/commit/d34d00fbaeebf4a84cc1c3c35f475bc193ee3b5e))
* **api:** update module golang.org/x/tools to v0.52.0 ([#3657](https://github.com/monetr/monetr/issues/3657)) ([a5f6da1](https://github.com/monetr/monetr/commit/a5f6da1198a47af14a4351477b6c36e48e9a6f7b))
* **renovate:** update golang to v1.27.2 ([#3640](https://github.com/monetr/monetr/issues/3640)) ([6e75ef6](https://github.com/monetr/monetr/commit/6e75ef6dd4e852a50e30bd037d0fa513f1ac105a))
* **ui:** update dependency @tanstack/react-query to v5.104.2 ([#3661](https://github.com/monetr/monetr/issues/3661)) ([0b025ad](https://github.com/monetr/monetr/commit/0b025adb0aedc546d2d60b72c46492467d78d1aa))
* **ui:** update dependency @tanstack/react-virtual to v3.14.14 ([#3649](https://github.com/monetr/monetr/issues/3649)) ([6dfec68](https://github.com/monetr/monetr/commit/6dfec682a630613d1e83d61a8efb21b339b49b04))
* **ui:** update dependency @tanstack/react-virtual to v3.14.17 ([#3659](https://github.com/monetr/monetr/issues/3659)) ([23e9c90](https://github.com/monetr/monetr/commit/23e9c909ff27022c3a3dbba37c331a5863235e03))
* **ui:** update dependency @tanstack/react-virtual to v3.14.18 ([#3664](https://github.com/monetr/monetr/issues/3664)) ([3c3541b](https://github.com/monetr/monetr/commit/3c3541b5a9f4250a9f209fedf2c17afc12f73b8b))
* **ui:** update dependency @tanstack/react-virtual to v3.14.19 ([#3668](https://github.com/monetr/monetr/issues/3668)) ([68b6f51](https://github.com/monetr/monetr/commit/68b6f51aaf57195579c552b02d3a42be370a6870))
* **ui:** update dependency @testing-library/user-event to v14.6.8 ([#3665](https://github.com/monetr/monetr/issues/3665)) ([8399e6e](https://github.com/monetr/monetr/commit/8399e6eef824e9e60f41aa84b8ec07dc165c671a))
* **ui:** update dependency @types/node to v24.19.2 ([#3651](https://github.com/monetr/monetr/issues/3651)) ([551e79f](https://github.com/monetr/monetr/commit/551e79f7bbdf4672990f392a6cb8ad392d9f7d7b))
* **ui:** update dependency @types/node to v24.19.2 ([#3652](https://github.com/monetr/monetr/issues/3652)) ([d8f8fd9](https://github.com/monetr/monetr/commit/d8f8fd9c7d64d5c37b94d1900f207420ca38d041))
* **ui:** update dependency pnpm to v12.11.1 ([#3648](https://github.com/monetr/monetr/issues/3648)) ([3dbfa83](https://github.com/monetr/monetr/commit/3dbfa83df7a46b67f46e25d8531a29f7f7675eac))
* **ui:** update dependency pnpm to v12.11.2 ([#3653](https://github.com/monetr/monetr/issues/3653)) ([f66056e](https://github.com/monetr/monetr/commit/f66056eeb1de316ed6927275c72d3d76317b12f6))
* **ui:** update dependency pnpm to v12.12.1 ([#3658](https://github.com/monetr/monetr/issues/3658)) ([99607c4](https://github.com/monetr/monetr/commit/99607c4e7a2dff8f1dab1374ba883e2dcacf7259))
* **ui:** update dependency pnpm to v12.13.0 ([#3669](https://github.com/monetr/monetr/issues/3669)) ([78c7d89](https://github.com/monetr/monetr/commit/78c7d89c5318b0a37a826a3c3dfaee0c47315d42))
* **ui:** update dependency react-dropzone to v20.1.3 ([#3654](https://github.com/monetr/monetr/issues/3654)) ([08728e3](https://github.com/monetr/monetr/commit/08728e39c549f4db528f86acdd6ce48a5b852fc1))
* **ui:** update dependency satori to v0.56.1 ([#3635](https://github.com/monetr/monetr/issues/3635)) ([32a6809](https://github.com/monetr/monetr/commit/32a680996c4441f2272aa08496d85a2d31c2fc80))
* **ui:** update dependency satori to v0.56.2 ([#3671](https://github.com/monetr/monetr/issues/3671)) ([f70efa5](https://github.com/monetr/monetr/commit/f70efa5228f1cdfb4361d857596e12e6d91defa6))
* **ui:** update dependency satori to v0.57.2 ([#3673](https://github.com/monetr/monetr/issues/3673)) ([912e9d0](https://github.com/monetr/monetr/commit/912e9d035a421f2f168292d3f9cac4d82c85223d))
* **ui:** update radix-ui-primitives monorepo ([#3662](https://github.com/monetr/monetr/issues/3662)) ([0c68ecf](https://github.com/monetr/monetr/commit/0c68ecf56a3a9ff7c90b11e505a8ea71eecc2849))
* **ui:** update radix-ui-primitives monorepo ([#3666](https://github.com/monetr/monetr/issues/3666)) ([ba6df3b](https://github.com/monetr/monetr/commit/ba6df3b396f723ce5bf2e4480b8369464bac1e20))
* **ui:** update react monorepo to v19.3.1 ([#3672](https://github.com/monetr/monetr/issues/3672)) ([a4434e1](https://github.com/monetr/monetr/commit/a4434e1a397b5578cd2d95d0c7e51cce6cc7b328))
* **ui:** update rsbuild ([#3667](https://github.com/monetr/monetr/issues/3667)) ([4948ff0](https://github.com/monetr/monetr/commit/4948ff00ffb580ec12f4861415ff1b85ae5d4430))
* **ui:** update sentry-javascript monorepo to v11.7.0 ([#3636](https://github.com/monetr/monetr/issues/3636)) ([775a5cc](https://github.com/monetr/monetr/commit/775a5cc50db5b5954ee0e40e6ac0fccec7047777))

## [1.19.0](https://github.com/monetr/monetr/compare/v1.18.1...v1.19.0) (2026-10-14)


### Features

* Add cache metrics ([f19789e](https://github.com/monetr/monetr/commit/f19789ef332e0d7cf2ed48942ddf65d758eec40b))
* Adding certificate metrics ([45cc8fb](https://github.com/monetr/monetr/commit/45cc8fb7a7ff0210f9aeb594b314010ac9f0809b))
* Allow a transaction to be marked as not recurring ([#3613](https://github.com/monetr/monetr/issues/3613)) ([7fbb9db](https://github.com/monetr/monetr/commit/7fbb9db9400ca5445d0732c6b1f7eedca494aa1f))
* Auto spend recurring transactions ([#3616](https://github.com/monetr/monetr/issues/3616)) ([5c39c27](https://github.com/monetr/monetr/commit/5c39c27f4354c6314655dd310bab2982fba16830))
* Revamp link details page ([#3620](https://github.com/monetr/monetr/issues/3620)) ([37e2596](https://github.com/monetr/monetr/commit/37e2596e6fe6abc4bc8629dc878ef506a44a2b80))
* **ui:** Allow lunch flow links to be manually synced ([185e630](https://github.com/monetr/monetr/commit/185e630832e9b7d63587841804ea209683dc812a)), closes [#3605](https://github.com/monetr/monetr/issues/3605)


### Bug Fixes

* **api:** Adding some better indexes ([d65ad43](https://github.com/monetr/monetr/commit/d65ad43d502d271d5714ba86bf508d611eff1270))
* **api:** Fixed bug with monthly recurring detection ([c5377ad](https://github.com/monetr/monetr/commit/c5377ad2d8262ac479a4ea99620578fa0303d8aa))
* **build:** Fixing local dev ([29aa69c](https://github.com/monetr/monetr/commit/29aa69c9d24d90553b5080ec959d54d9ce192659))
* **docs:** Fixing spelling issue ([1f21032](https://github.com/monetr/monetr/commit/1f2103208cac5bfd432457f7626a17979f58d33e))
* Fix job queue metrics ([ca7cdf1](https://github.com/monetr/monetr/commit/ca7cdf122412123eedf01357d9ef8bca1395fb32))
* Fixing metrics actually seeding with a 0 ([10d34aa](https://github.com/monetr/monetr/commit/10d34aa737015803562efbc6cc7079f404967e89))
* Fixing renovate warning ([77ba683](https://github.com/monetr/monetr/commit/77ba68354fcff415c681efda9951ee42d516863b))
* **lint:** Fixing more biome things ([2fcf6a4](https://github.com/monetr/monetr/commit/2fcf6a4f9cbcc4f35bca05fdeffa7ff976c55cc4))
* **lint:** Fixing various linting issues ([8c2bf10](https://github.com/monetr/monetr/commit/8c2bf102a6bb556cfe067f21f9b0d7837c3a8790))
* Reworked how monetr exposes metrics ([d3ef6e2](https://github.com/monetr/monetr/commit/d3ef6e29f2dd9c5ed4d0d7ecb828434d3a3706a2))
* **ui:** Fixing font bundle issue ([0b7bc89](https://github.com/monetr/monetr/commit/0b7bc896e21e6d6a8898afc284a617a8e2e0efbb))
* **ui:** Fixing required select form elements ([d927466](https://github.com/monetr/monetr/commit/d92746653da29b356ba3e1a03c12fb150e226701))
* **ui:** Making monetr's forms typesafe ([c00a705](https://github.com/monetr/monetr/commit/c00a7050df816cad8cfe1dd7e8b5d5eecbb3c518))


### Miscellaneous

* Do lockfile upkeep monthly ([e06be2f](https://github.com/monetr/monetr/commit/e06be2f7825f1c5963ce7dfb101d237519083f3a))
* Even more metrics ([c2f3046](https://github.com/monetr/monetr/commit/c2f304698e25db7e4782e9b1521f8898e372f3a5))
* Even more metrics! ([90b2cbe](https://github.com/monetr/monetr/commit/90b2cbeaac4d1986a92f7f56adf114ff66997caf))
* Make metric units clear ([af014d0](https://github.com/monetr/monetr/commit/af014d05fc62871d5dec28b765397c2aa18a4657))
* Update lucide-react monthly ([ce6527c](https://github.com/monetr/monetr/commit/ce6527cc66509d580c8940da78553cf09ccf7fcf))
* Updating readme screenshot ([7f17dd6](https://github.com/monetr/monetr/commit/7f17dd66261935907a84a2386bb9d2c23f207986))


### Documentation

* Begin database config migration ([f08cbd6](https://github.com/monetr/monetr/commit/f08cbd6c66cf3363ddc855b817fbccc28e922179))
* Make my og-image script a proper plugin ([1e3d387](https://github.com/monetr/monetr/commit/1e3d387ea8b154e95a677d083ef5fef9706c557a))
* Making release please bump versions in docs ([1e56c05](https://github.com/monetr/monetr/commit/1e56c05e21e9ab5144391358018cc6dc5dca289d))
* Trying to fix google ranking things ([ef8921f](https://github.com/monetr/monetr/commit/ef8921f7be0e51c3836e8f3af40370baba5272e1))
* Updating password reset docs ([472bf96](https://github.com/monetr/monetr/commit/472bf96017c680318cbdb847171ad0a1353a6818))
* Use og-image plugin for blog too ([1b10ad7](https://github.com/monetr/monetr/commit/1b10ad70718182eb055e4947a89007f7d45fbd59))


### Dependencies

* **api:** update bun to v1.3.0 ([#3600](https://github.com/monetr/monetr/issues/3600)) ([f1b1761](https://github.com/monetr/monetr/commit/f1b176145d28fa860dc116f7afdcc70166f9a8d1))
* **api:** update module github.com/brianvoe/gofakeit/v7 to v7.17.1 ([#3622](https://github.com/monetr/monetr/issues/3622)) ([b621a33](https://github.com/monetr/monetr/commit/b621a3385c5dbd3c8f10daabf66e705de3763db6))
* **api:** update module github.com/getsentry/sentry-go to v0.49.0 ([#3508](https://github.com/monetr/monetr/issues/3508)) ([4374ef7](https://github.com/monetr/monetr/commit/4374ef7e7f51f90671124401cf0531e1659deff7))
* **api:** update module github.com/plaid/plaid-go/v47 to v48 ([#3615](https://github.com/monetr/monetr/issues/3615)) ([2d7d550](https://github.com/monetr/monetr/commit/2d7d5509b59d58771b3cd4a68ee3538c7eaff856))
* **api:** update module golang.org/x/sys to v0.49.0 ([#3632](https://github.com/monetr/monetr/issues/3632)) ([66826cc](https://github.com/monetr/monetr/commit/66826ccd244491ec3a7b565bd8d248465b757e0b))
* **api:** update module golang.org/x/tools to v0.51.0 ([#3617](https://github.com/monetr/monetr/issues/3617)) ([c723d01](https://github.com/monetr/monetr/commit/c723d017fa1356e16137f1ccd15857c75916e5cd))
* **containers:** update debian:13-slim docker digest to a29215f ([#3625](https://github.com/monetr/monetr/issues/3625)) ([54854bd](https://github.com/monetr/monetr/commit/54854bd4ffced2d38176590892798b7fbd02a7c6))
* **containers:** update hashicorp/vault docker tag to v1.21.4 ([#2849](https://github.com/monetr/monetr/issues/2849)) ([57761ff](https://github.com/monetr/monetr/commit/57761ff8afc6cb6e2b06daf56af83d1600ae8954))
* **containers:** update node.js to 173f125 ([#3626](https://github.com/monetr/monetr/issues/3626)) ([a0d9b0d](https://github.com/monetr/monetr/commit/a0d9b0d9751811d78b294a4037dbc69f724801f8))
* **containers:** update rustfs/rustfs docker tag to v1.0.1 ([#3618](https://github.com/monetr/monetr/issues/3618)) ([88efefa](https://github.com/monetr/monetr/commit/88efefa66f79981088e5cf144ae0e268637bafa3))
* Lockfile refresh ([f490cf8](https://github.com/monetr/monetr/commit/f490cf8ded04db616a783b042ef114e0dbed56b1))
* Removing radix avatar dependency ([dcec743](https://github.com/monetr/monetr/commit/dcec743aa09b690fe7be88474c6af66461307a05))
* Removing radix react-checkbox dependency ([8506644](https://github.com/monetr/monetr/commit/850664495b347fd3c373005155a66910f34dfc4b))
* Removing radix switch dependency ([2f79c63](https://github.com/monetr/monetr/commit/2f79c631687e8a0af10f3054b16b02dc8b572c29))
* **renovate:** update dependency @biomejs/biome to v2.5.15 ([#3441](https://github.com/monetr/monetr/issues/3441)) ([7576f05](https://github.com/monetr/monetr/commit/7576f05f0f64b746914b46beafdfdc62db871c7e))
* **ui:** update dependency @rsbuild/core to v2.2.12 ([#3627](https://github.com/monetr/monetr/issues/3627)) ([2b0752e](https://github.com/monetr/monetr/commit/2b0752e01d2e00f4c4c3e2f273753519269d25cc))
* **ui:** update dependency @shikijs/transformers to v4.5.0 ([#3386](https://github.com/monetr/monetr/issues/3386)) ([481610b](https://github.com/monetr/monetr/commit/481610b0b7f65cb245f5e4a14e50c59e596d07c1))
* **ui:** update dependency @tanstack/react-query to v5.104.1 ([#3610](https://github.com/monetr/monetr/issues/3610)) ([1d6d54d](https://github.com/monetr/monetr/commit/1d6d54d5bb6597382049d2dc515e3ed756cd2864))
* **ui:** update dependency @types/node to v24.19.1 ([#3566](https://github.com/monetr/monetr/issues/3566)) ([d3e91ea](https://github.com/monetr/monetr/commit/d3e91eac201df33d669b0a17988e301e32fda68f))
* **ui:** update dependency @types/node to v24.19.1 ([#3567](https://github.com/monetr/monetr/issues/3567)) ([82a778a](https://github.com/monetr/monetr/commit/82a778a119970196d24d7b89327874860b3c92f0))
* **ui:** update dependency lucide-react to v1.50.0 ([#3611](https://github.com/monetr/monetr/issues/3611)) ([3888171](https://github.com/monetr/monetr/commit/388817114fe812869badc33badc8cbc61e696233))
* **ui:** update dependency lucide-react to v1.51.0 ([#3619](https://github.com/monetr/monetr/issues/3619)) ([eb101d2](https://github.com/monetr/monetr/commit/eb101d2e1194d5a9189e289085658502f73318fe))
* **ui:** update dependency lucide-react to v1.52.0 ([#3621](https://github.com/monetr/monetr/issues/3621)) ([70f269d](https://github.com/monetr/monetr/commit/70f269d99b2f400134a60f9b725ea76ccf1b94a6))
* **ui:** update dependency pnpm to v12 ([#3502](https://github.com/monetr/monetr/issues/3502)) ([8d22b3d](https://github.com/monetr/monetr/commit/8d22b3d7d396fa5ecd9adf4d973e9824a626434f))
* **ui:** update dependency pnpm to v12.10.0 ([#3629](https://github.com/monetr/monetr/issues/3629)) ([884cd8a](https://github.com/monetr/monetr/commit/884cd8a9dee1ea2441140ae18c01f0c1a40058f3))
* **ui:** update dependency pnpm to v12.10.1 ([#3630](https://github.com/monetr/monetr/issues/3630)) ([e0db462](https://github.com/monetr/monetr/commit/e0db4627d4c25d30bec8316a8488e2551707c31c))
* **ui:** update dependency react-day-picker to v10.0.2 ([#3587](https://github.com/monetr/monetr/issues/3587)) ([6c5e7a8](https://github.com/monetr/monetr/commit/6c5e7a8010c0ebefbb9b1ef365fd3d84597f5c27))
* **ui:** update dependency react-plaid-link to v5 ([#3472](https://github.com/monetr/monetr/issues/3472)) ([6c05560](https://github.com/monetr/monetr/commit/6c05560601cb1b6c353e3d06d9be6fbfc69ee0b9))
* **ui:** update dependency satori to v0.35.0 ([#3609](https://github.com/monetr/monetr/issues/3609)) ([7369506](https://github.com/monetr/monetr/commit/7369506c524bdfc18dd63ce1f38564593704601e))
* **ui:** update dependency satori to v0.35.1 ([#3631](https://github.com/monetr/monetr/issues/3631)) ([180537e](https://github.com/monetr/monetr/commit/180537e54df965a3de43bb87b325a203df7e527c))
* **ui:** update radix-ui-primitives monorepo ([#3624](https://github.com/monetr/monetr/issues/3624)) ([a1b2d29](https://github.com/monetr/monetr/commit/a1b2d2916088d12cddaf5af2db364445412c887c))
* **ui:** update rspress to v2.0.23 ([#3576](https://github.com/monetr/monetr/issues/3576)) ([eb60c5b](https://github.com/monetr/monetr/commit/eb60c5ba3c268f353182a7d027cd901429a0cde4))
* **ui:** update sentry-javascript monorepo to v11.4.0 ([#3612](https://github.com/monetr/monetr/issues/3612)) ([4533b2f](https://github.com/monetr/monetr/commit/4533b2fc651007f41d0af9970bd2c75ebe1c99a0))
* Upgrade to gofakeit v7 ([f25670f](https://github.com/monetr/monetr/commit/f25670fbc87f56b961ea28fdce4e5a03a2245c81))

## [1.18.1](https://github.com/monetr/monetr/compare/v1.18.0...v1.18.1) (2026-10-09)


### Bug Fixes

* **api:** Fixing bad recurring rule detection ([6dc720a](https://github.com/monetr/monetr/commit/6dc720a31ed22f74cda9a88276a9f108a83af5c6)), closes [#3595](https://github.com/monetr/monetr/issues/3595)
* **api:** Use sparse vector for transaction similarity ([#3599](https://github.com/monetr/monetr/issues/3599)) ([4782c03](https://github.com/monetr/monetr/commit/4782c03ffe6c4b4d9d1e52371841a7772b81edb5))
* **lunchflow:** You can now update lunch flow account types ([122452f](https://github.com/monetr/monetr/commit/122452f08aad31f981342a1a6526f9192f724288)), closes [#3601](https://github.com/monetr/monetr/issues/3601)
* **ui:** Fixing bug in query client for network errors ([b507f17](https://github.com/monetr/monetr/commit/b507f175648be85683c0871d6144e7cd77c3589e)), closes [#3596](https://github.com/monetr/monetr/issues/3596)
* **ui:** Replacing browser alert with proper modals ([4b0c448](https://github.com/monetr/monetr/commit/4b0c448ee8c8e583da30c9b3882080e44c7478ce))


### Miscellaneous

* Fixing uptrace/bun renovate PRs ([afe92d5](https://github.com/monetr/monetr/commit/afe92d544c4f6375aa9368c7b9813d04e79a3b7e))


### Documentation

* Adding umbrelOS as community self-host option ([cc3c2f6](https://github.com/monetr/monetr/commit/cc3c2f6a8fbd964aa092fa30870f525e5d85261c))
* Format some patch endpoints better ([ab25439](https://github.com/monetr/monetr/commit/ab254393fde650625b4442611118fdb3ab310fe9))
* Make it more clear what can be patched on bank acocunts ([1f9aad1](https://github.com/monetr/monetr/commit/1f9aad19bf4189ac2d7ad42640aa580fd941eae2))
* Update documentation screenshots ([#3608](https://github.com/monetr/monetr/issues/3608)) ([e1d189b](https://github.com/monetr/monetr/commit/e1d189bd56163846ba0e947ec33b7e7dde74db67))


### Dependencies

* **api:** update module github.com/openbao/openbao/api/v2 to v2.7.1 ([#3593](https://github.com/monetr/monetr/issues/3593)) ([f2fd731](https://github.com/monetr/monetr/commit/f2fd731edc7bc0d945ff24c7d6e93f699c30a003))
* **ui:** update dependency @rsbuild/core to v2.2.11 ([#3575](https://github.com/monetr/monetr/issues/3575)) ([cb77d99](https://github.com/monetr/monetr/commit/cb77d996d2291c71d612cb414c415779acdc349c))
* **ui:** update dependency katex to v0.19.0 ([#3598](https://github.com/monetr/monetr/issues/3598)) ([12a50da](https://github.com/monetr/monetr/commit/12a50da375b4e5c8c895f6b248e9b47b0041ee01))
* **ui:** update sentry-javascript monorepo to v11.2.0 ([#3606](https://github.com/monetr/monetr/issues/3606)) ([545bac7](https://github.com/monetr/monetr/commit/545bac70714db7c0ab5a6feec2411260c7eb48d5))

## [1.18.0](https://github.com/monetr/monetr/compare/v1.17.1...v1.18.0) (2026-10-07)

This release includes monetr's new recurring transaction feature, available for all monetr data sources. This feature
allows monetr to detect recurring transactions offline and help you automatically create your budget around them. This
release contains the very first MVP of this feature so there will likely be many changes coming soon and more
functionality available in following releases!

The next time you upload an OFX file, or Plaid or Lunch Flow sync your account data, monetr will automatically detect
recurring transactions and add an indicator to them.

To help reduce the noise from this, monetr will also try to match detected recurring transactions to existing expenses
so you can see what might be missing in your budget.

Thank you for using monetr!

### Features

* Allow funding schedules to be created from transactions ([4d6b58e](https://github.com/monetr/monetr/commit/4d6b58e132b55ccfad947cd43839153d5248f28e))
* **api:** Adding recurring transaction mvp ([#3565](https://github.com/monetr/monetr/issues/3565)) ([a8401b4](https://github.com/monetr/monetr/commit/a8401b415e4ce1a20ef8acf6898ef3f4460b62fc))
* **api:** Adding similar transactions list API ([#3563](https://github.com/monetr/monetr/issues/3563)) ([71e623d](https://github.com/monetr/monetr/commit/71e623dbf67ac515fb86da7d7a87b9259f2b21b4))
* **api:** Allow expenses to be associated with recurring txns ([f2a77e7](https://github.com/monetr/monetr/commit/f2a77e70bdb2019d317efe711ba37c8a5db8d9b7))
* Indicate when a recurring transaction is auto matched ([b950627](https://github.com/monetr/monetr/commit/b95062726a8bb28f30ceb729934d501314f1733d))
* Recurring transactions view ([#3580](https://github.com/monetr/monetr/issues/3580)) ([34d7929](https://github.com/monetr/monetr/commit/34d7929a3738b6d5d371420f5554cd585d9051fa))
* Trying to match recurring to existing expenses ([5cf1228](https://github.com/monetr/monetr/commit/5cf12286f66a68a41f55ee533b716b4f3177c77e))
* **ui:** Add recurring transaction rich tooltip ([99b4d11](https://github.com/monetr/monetr/commit/99b4d1195378f6e40df91220dbe1a243471add8f))
* **ui:** Allow expenses to be created from transactions ([#3571](https://github.com/monetr/monetr/issues/3571)) ([7500140](https://github.com/monetr/monetr/commit/750014024683651c8751fef0f74271b6b9a9b535))
* **ui:** Get to recurring transaction from transaction itself ([07cd2bd](https://github.com/monetr/monetr/commit/07cd2bd4a0099a39d2de6115126787126ca6424b))


### Bug Fixes

* **api:** Better trusting of X-Request-Id ([28395ea](https://github.com/monetr/monetr/commit/28395ea18a13caad858e7ff82f6c74f7cea0708a))
* **api:** Dont embed cluster in recurring txn object ([1aeac84](https://github.com/monetr/monetr/commit/1aeac84a97377b12a1e540737b5221d13f26640a))
* **api:** Fix potential bug in OFX tokenizer/parser ([da891d7](https://github.com/monetr/monetr/commit/da891d7886771d12163b4bd2521786748edd026d))
* **api:** Fixing redirect ([61fc64f](https://github.com/monetr/monetr/commit/61fc64f439030d3929bf75cd5498a9ef49b661b1))
* **api:** Fixing similar transaction clustering bug ([a83af7b](https://github.com/monetr/monetr/commit/a83af7b95d21c14cbbb527d406a1b61d3e130f4d))
* **api:** Tweak sensitivity for recurring membership ([27c7ce6](https://github.com/monetr/monetr/commit/27c7ce66ddcbc321e71af25ddc47f4f397e4500c))
* **build:** Generate PWA images for local dev ([ae13927](https://github.com/monetr/monetr/commit/ae13927243c44637fc4f0753fcd0c1110ebbbd3b))
* **docker:** Fixing docker compose status check ([65492ea](https://github.com/monetr/monetr/commit/65492eafd585c7a879f8f38de8c4a12f63e1fb6d))
* Invert recurring relationship ([#3577](https://github.com/monetr/monetr/issues/3577)) ([75e0e93](https://github.com/monetr/monetr/commit/75e0e9324a7c0e9fe1aca0031a343b9ee19b5f8b))
* **ui:** Better format date relative strings ([88162ab](https://github.com/monetr/monetr/commit/88162ab03e516d70102a7444a7115ca3f6491809))
* **ui:** Disable funding dropdown when submitting ([e663746](https://github.com/monetr/monetr/commit/e66374630ff527d3898ee0f0feda9250f021aadd))
* **ui:** Don't wrap the "This One" badge on similar txns ([385fff9](https://github.com/monetr/monetr/commit/385fff910f1ead0eb702a0f435b69b8c9ff3afd9))
* **ui:** Enable spend from expense by default ([29463d1](https://github.com/monetr/monetr/commit/29463d1af8b6e96ba8ae083aab55db1a2ef0ba31))
* **ui:** Fix clicking funding rows or goal rows ([c731691](https://github.com/monetr/monetr/commit/c7316919cca5b6ff5d0fe22f03cbbb0684730091))
* **ui:** Fix scroll restoration when navigating back via breadcrumb ([0e1a210](https://github.com/monetr/monetr/commit/0e1a2109f972f970f66915554a1778a2a8c14ea4)), closes [#1601](https://github.com/monetr/monetr/issues/1601)
* **ui:** Fixed bug with creating spending before its queried ([2b24ef6](https://github.com/monetr/monetr/commit/2b24ef64db42565c1b421b7e8dabc2a3d38dda44))
* **ui:** Fixing dates not showing year properly ([c3f0102](https://github.com/monetr/monetr/commit/c3f010265eb8d1f073bab4a658b7d5cff100b10c))
* **ui:** Make expense items clickable too ([4b503b5](https://github.com/monetr/monetr/commit/4b503b5150f513a4ffd0578ab7a7beec652c2b34))
* **ui:** Make transactions clickable ([6d6b027](https://github.com/monetr/monetr/commit/6d6b0275f4e98f5fdf6c59f066554ebe2b829962))
* **ui:** Migrating away from formcheckbox entirely ([6c677eb](https://github.com/monetr/monetr/commit/6c677ebfddc70eb38f7c3dfe4b2398f17f25f704))
* **ui:** More migration to the form switch component ([d68f2fa](https://github.com/monetr/monetr/commit/d68f2fa47981185f3380ccaf4308f88252f474e6))
* **ui:** Moving more UI elements over to switches ([2a44eae](https://github.com/monetr/monetr/commit/2a44eaea3c0d1bf85ce0a579c1cc6371893201ad))
* **ui:** Properly align amount for expected future txn item ([594e742](https://github.com/monetr/monetr/commit/594e742562e62136b2d087ae68f432af4ddb4c15))
* **ui:** Use percentage for confidence instead of decimal ([4465652](https://github.com/monetr/monetr/commit/4465652eb9dec8800806ffbde52d662c5e3a5d03))


### Miscellaneous

* Fixing dumb indentation ([93c0a65](https://github.com/monetr/monetr/commit/93c0a658e0fd1d36c6640ddec477de3a1e04b4c0))
* Preparing for release cleanup ([df861c1](https://github.com/monetr/monetr/commit/df861c1cedc9bef82abd4b12f3bc0e9324f6b8d5))


### Dependencies

* **renovate:** update dependency unicode-org/cldr-json to v48.2.3 ([#3585](https://github.com/monetr/monetr/issues/3585)) ([c04c94d](https://github.com/monetr/monetr/commit/c04c94dd033a8ed0a83f4db12b02fa8d3d077edd))
* **ui:** update dependency @imagemagick/magick-wasm to v0.0.44 ([#3583](https://github.com/monetr/monetr/issues/3583)) ([dd04237](https://github.com/monetr/monetr/commit/dd042376e49f0afd0cbb8bca42cf9dcfa9b43f3a))
* **ui:** update dependency katex to v0.18.10 ([#3586](https://github.com/monetr/monetr/issues/3586)) ([03f646b](https://github.com/monetr/monetr/commit/03f646b33bdc331b277b270bc8c2125713ebfb68))
* **ui:** update dependency katex to v0.18.9 ([#3552](https://github.com/monetr/monetr/issues/3552)) ([a19fe57](https://github.com/monetr/monetr/commit/a19fe57d4a6b5c5d90bbf1015221e9a8d8e16104))
* **ui:** update dependency lucide-react to v1.49.0 ([#3582](https://github.com/monetr/monetr/issues/3582)) ([5db0e14](https://github.com/monetr/monetr/commit/5db0e1455ce4448333845f3745b71714d3f7be65))
* **ui:** update dependency pnpm to v10.34.6 ([#3573](https://github.com/monetr/monetr/issues/3573)) ([78822b4](https://github.com/monetr/monetr/commit/78822b403e486c67a6decefbf1e0f519862c8997))
* **ui:** update dependency wouter to v3.12.0 ([#3578](https://github.com/monetr/monetr/issues/3578)) ([6fcc3c7](https://github.com/monetr/monetr/commit/6fcc3c7fec08e4d44a2852beed217cfd49516aef))
* **ui:** update dependency wouter to v3.13.0 ([#3590](https://github.com/monetr/monetr/issues/3590)) ([50eb4c2](https://github.com/monetr/monetr/commit/50eb4c20dd53269ed3993ade101833c5383ddf6b))
* **ui:** update rsbuild ([#3572](https://github.com/monetr/monetr/issues/3572)) ([371f195](https://github.com/monetr/monetr/commit/371f195862ba5717b523a492b5cb0d06a054fcff))
* **ui:** update rstest to v0.12.2 ([#3553](https://github.com/monetr/monetr/issues/3553)) ([995a804](https://github.com/monetr/monetr/commit/995a804aa598e3b7e3544304dac876fb67b7d382))
* **ui:** update rstest to v0.12.3 ([#3588](https://github.com/monetr/monetr/issues/3588)) ([1ffd562](https://github.com/monetr/monetr/commit/1ffd562856d19a07f1c1a5e900ca6489bb761a57))
* **ui:** update sass to v1.105.1 ([#3581](https://github.com/monetr/monetr/issues/3581)) ([c248d61](https://github.com/monetr/monetr/commit/c248d61fff3e0ed56a87119b587c2e518e40d3b9))
* **ui:** update sentry-javascript monorepo to v11.1.0 ([#3574](https://github.com/monetr/monetr/issues/3574)) ([4de6b71](https://github.com/monetr/monetr/commit/4de6b71b0db6e2aff1f8328888b9c71f78307d9e))

## [1.17.1](https://github.com/monetr/monetr/compare/v1.17.0...v1.17.1) (2026-10-04)


### Bug Fixes

* **api:** Adding yearly detection ([7c4d358](https://github.com/monetr/monetr/commit/7c4d3583047f87d21836f0a668381e175c2effc6))
* **api:** Improving fourier transform for recurring txns ([#3564](https://github.com/monetr/monetr/issues/3564)) ([c08cf86](https://github.com/monetr/monetr/commit/c08cf86f51fb7a5519e11b7aa0d329c045fa0042))
* **api:** Make recurring transaction detection more accurate ([9fd05c2](https://github.com/monetr/monetr/commit/9fd05c258079249b1ea8ed7bdea71e2b8eb8d0e6))
* **api:** Simplifying removing link data ([#3554](https://github.com/monetr/monetr/issues/3554)) ([4f399a9](https://github.com/monetr/monetr/commit/4f399a914ad29b3b16cfedbf666b765e4657b80e))
* **ui:** Dont allow pull to refresh when mobile sidebar is open ([0d09561](https://github.com/monetr/monetr/commit/0d095618bee1fcfada19d9dc181de2f9be6e0b26))
* **ui:** Fixed safe area inset on mobile sidebar ([adc72a1](https://github.com/monetr/monetr/commit/adc72a12b416626ff33c0ae0495358aaf181724e))
* **ui:** Fixing budget sidebar styles on mobile ([9df1715](https://github.com/monetr/monetr/commit/9df1715af9b47eb816778d4706e66ca44589cde5))
* **ui:** Fixing ios things even more ([8f5abd6](https://github.com/monetr/monetr/commit/8f5abd65a114c3829cada237c2a1843209de6b2b))
* **ui:** Fuck iOS 27 ([03a905c](https://github.com/monetr/monetr/commit/03a905cab14155365676300990ce30097fb3abea))
* **ui:** Fuck iOS 27 [#2](https://github.com/monetr/monetr/issues/2) ([8d039e3](https://github.com/monetr/monetr/commit/8d039e3b9d87522bc1288c7fe74b60d221e4dffc))
* **ui:** Improving fade blur for top navigation ([9abda3e](https://github.com/monetr/monetr/commit/9abda3ed8993bad0f2ef4d67cbf1087b502e3111))
* **ui:** Making blur better? ([12bf7a8](https://github.com/monetr/monetr/commit/12bf7a88e9f914130beab78755156232e5fdf38b))
* **ui:** More fighting iOS 27 ([d60fe57](https://github.com/monetr/monetr/commit/d60fe572a8f4b7c3a047f4b80a5722fa13d965fa))
* **ui:** More iOS 27 padding fixes? ([09fb755](https://github.com/monetr/monetr/commit/09fb7552c6592dbd2f63b3306869276657004e01))
* **ui:** Reverting things for styles ([25bfcb4](https://github.com/monetr/monetr/commit/25bfcb41076f2e557da81262a1ca7100d72e7fd5))
* **ui:** Trying to fix iOS 27 PWA things ([944ffb5](https://github.com/monetr/monetr/commit/944ffb56826581eaad35aa15cc46f1bae9c80f80))
* **ui:** Trying to fix virtualization flash on back nav ([89a5509](https://github.com/monetr/monetr/commit/89a5509eabc9eb5c95316f20d7ec30d2df97642e))
* **ui:** Virtualize the transactions list (finally) ([e4a88f4](https://github.com/monetr/monetr/commit/e4a88f43b05f620d26b1bee7eeba5a27eaa222cc))


### Dependencies

* **api:** update module github.com/labstack/echo/v5 to v5.4.0 ([#3557](https://github.com/monetr/monetr/issues/3557)) ([896410a](https://github.com/monetr/monetr/commit/896410a1baf319c574a735dfd59e839ae28f6e65))
* **api:** update module github.com/openbao/openbao/api/v2 to v2.7.0 ([#3559](https://github.com/monetr/monetr/issues/3559)) ([928eaac](https://github.com/monetr/monetr/commit/928eaac4d6c38e1973a053436e7df5f96beb93fe))
* **ui:** update dependency @tanstack/react-query to v5.104.0 ([#3568](https://github.com/monetr/monetr/issues/3568)) ([1b9a977](https://github.com/monetr/monetr/commit/1b9a9777d5ad82adb3401cba95c02ad67aff1000))
* **ui:** update dependency juice to v12.2.0 ([#3561](https://github.com/monetr/monetr/issues/3561)) ([2a868fd](https://github.com/monetr/monetr/commit/2a868fddb92978f613758bbaa8ff47f097fa4328))
* **ui:** update dependency lucide-react to v1.48.0 ([#3560](https://github.com/monetr/monetr/issues/3560)) ([90eaaea](https://github.com/monetr/monetr/commit/90eaaea75f9d406b30db0a0ba83cdbda2dc54581))
* **ui:** update rsbuild ([#3551](https://github.com/monetr/monetr/issues/3551)) ([55a4afc](https://github.com/monetr/monetr/commit/55a4afc2fc3fee0d19ee75daa12bde9ecbba1bec))
* **ui:** update sentry-javascript monorepo to v11 ([#3562](https://github.com/monetr/monetr/issues/3562)) ([e2cd570](https://github.com/monetr/monetr/commit/e2cd570b21ed81358f7ee8b1bab171e20b11b479))

## [1.17.0](https://github.com/monetr/monetr/compare/v1.16.0...v1.17.0) (2026-09-29)


### Features

* **api:** Adding a way to store link order for sidebar ([#3548](https://github.com/monetr/monetr/issues/3548)) ([634206d](https://github.com/monetr/monetr/commit/634206d46dae5a1cc6f9b6b9c6455bb16d943532))
* **api:** Adding mTLS support for cache ([6730e69](https://github.com/monetr/monetr/commit/6730e6989620a8640a623837da6c1aeed5f0a862))
* **api:** Adding new TLS certificate rotation hings ([5899934](https://github.com/monetr/monetr/commit/5899934132e13be95b1774fab29eeb462cdf78b7))
* **api:** Adding proper support for X-Forwarded-For ([16f1709](https://github.com/monetr/monetr/commit/16f1709bc038b7d641ba966fec9aa29466f7c252))
* **api:** Auto rotate API TLS certificates ([#3529](https://github.com/monetr/monetr/issues/3529)) ([cec2de0](https://github.com/monetr/monetr/commit/cec2de04998c472f5624a29e3d257cac1fe7818f))
* **api:** Making database migrations PostgreSQL specific ([#3531](https://github.com/monetr/monetr/issues/3531)) ([4f49b2a](https://github.com/monetr/monetr/commit/4f49b2a2c34342bc38dccaa43334cee3ce876e76))
* **api:** Migrate entirely to bun ([#3518](https://github.com/monetr/monetr/issues/3518)) ([5899934](https://github.com/monetr/monetr/commit/5899934132e13be95b1774fab29eeb462cdf78b7))
* **api:** Notify via email when API key is created ([642f2b5](https://github.com/monetr/monetr/commit/642f2b52ec286610856aa037ba0db9cf5f56a8c7))
* **api:** Significantly improve similar transactions ([#3054](https://github.com/monetr/monetr/issues/3054)) ([c232dcd](https://github.com/monetr/monetr/commit/c232dcd2f448fbe82e3df7363701909495ba2519))
* **cmd:** Adding `status` command for health checks ([#3530](https://github.com/monetr/monetr/issues/3530)) ([0227204](https://github.com/monetr/monetr/commit/022720466dc1fa378195331130e04494475584ec))
* **locale:** Migrating to CLDR as a locale datasource ([#2449](https://github.com/monetr/monetr/issues/2449)) ([eb8243d](https://github.com/monetr/monetr/commit/eb8243d08ba56d083cbf850836a9af5f060a85d0))
* **ui:** Adding hook to update user link order ([26b59e9](https://github.com/monetr/monetr/commit/26b59e9e8ac2e9153509ab08f5a011c55bb16f81))
* **ui:** Adding tooltips to sidebar badges ([ce87826](https://github.com/monetr/monetr/commit/ce8782687c66ce13f0bf8e265aebe85646173a72)), closes [#2313](https://github.com/monetr/monetr/issues/2313)
* **ui:** Allow sidebar items to be reordered ([b2cd842](https://github.com/monetr/monetr/commit/b2cd84256cebb9635f0263a7b92fb5bd71171c6f))
* **ui:** Allow the account type and sub type to be changed ([1a3c38c](https://github.com/monetr/monetr/commit/1a3c38c417def899569ad08d8ba9fcd9c4073e62))
* **ui:** Allow updating mask on bank accounts + ui improvements ([1aa9557](https://github.com/monetr/monetr/commit/1aa9557012660db391dee8c961c50c424ac3d0a3))
* **ui:** Significantly improve pull to refresh experience ([c0984de](https://github.com/monetr/monetr/commit/c0984de77daed4d37963187b0dc8c51e81ea4961))


### Bug Fixes

* Allow expenses to be paused ([22df9ca](https://github.com/monetr/monetr/commit/22df9ca5f552c2e8c84f234cef254ce64f934eb8))
* **api:** Added VZEROUPPER on functions where it was missing ([e5586cb](https://github.com/monetr/monetr/commit/e5586cbafa586e3bf5b055ff340019d1f89ae38c))
* **api:** Allow expenses to be paused via the REST API ([22df9ca](https://github.com/monetr/monetr/commit/22df9ca5f552c2e8c84f234cef254ce64f934eb8))
* **api:** Fixed bug in patching funding schedules ([0d16413](https://github.com/monetr/monetr/commit/0d1641351db9b6f18752b84e42ddba58a1afa4c7))
* **api:** Fixed slow start time due to icons ([8de308a](https://github.com/monetr/monetr/commit/8de308ad48bf22d6b26727d61963ff5534416738))
* **api:** Fixing N+1 queries in background job processing ([#3546](https://github.com/monetr/monetr/issues/3546)) ([91e2610](https://github.com/monetr/monetr/commit/91e26100d5b9ea122e5b289d67fe09af26ada254)), closes [#3545](https://github.com/monetr/monetr/issues/3545)
* **api:** Fixing orphan similar transaction clusters ([#3543](https://github.com/monetr/monetr/issues/3543)) ([bf9a6f6](https://github.com/monetr/monetr/commit/bf9a6f6187ead6548c9e0308b64d81417a11bdad))
* **api:** Fixing panic when request is canceled ([5899934](https://github.com/monetr/monetr/commit/5899934132e13be95b1774fab29eeb462cdf78b7))
* **build:** Fixed local development email preview not working ([642f2b5](https://github.com/monetr/monetr/commit/642f2b52ec286610856aa037ba0db9cf5f56a8c7))
* **build:** Fixing ci local dev test? ([a60a03c](https://github.com/monetr/monetr/commit/a60a03cd2861095c467f3810862c2229058d251c))
* **build:** Make release please maintain docker compose ([706f0a0](https://github.com/monetr/monetr/commit/706f0a0c35494a6cf10c54807a6dac90756251b7))
* **test:** Fixed failing test from pausing expenses ([9bc463a](https://github.com/monetr/monetr/commit/9bc463a2c504dd379d7093ddd2003b96c87b39c0))
* **ui:** Adding tooltip to pending transactions ([ab91bad](https://github.com/monetr/monetr/commit/ab91bad6bdf8d7d9d62d0b9d85769fc179e06780))
* **ui:** Allow expensesd to be paused via the UI ([22df9ca](https://github.com/monetr/monetr/commit/22df9ca5f552c2e8c84f234cef254ce64f934eb8))
* **ui:** Allow Lunch Flow bank accounts to be archived ([16b10de](https://github.com/monetr/monetr/commit/16b10de5dc5c13e01146014974139f40a78d6d8b))
* **ui:** Close mobile sidebar on selection ([a519f76](https://github.com/monetr/monetr/commit/a519f7601af40c48e60d644f06baf8202556477b))
* **ui:** Fix transaction item spending selector ([de3bf39](https://github.com/monetr/monetr/commit/de3bf39749284edff09b418b08f1b64c8469389b))
* **ui:** Fixed avatar fallback character ([4d460fb](https://github.com/monetr/monetr/commit/4d460fb73d9c9e3a10b6141730275d9c8eea86fe))
* **ui:** Fixed avatar on transaction details page indicating pending ([19c1c1c](https://github.com/monetr/monetr/commit/19c1c1cf84494242572e18066bd36c3b46a710a3))
* **ui:** Fixed budget sidebare width inconsistency ([cb7b922](https://github.com/monetr/monetr/commit/cb7b922ce0a2a65d352f24c066c3454f4eb6f5c8))
* **ui:** Fixed funding schedule empty state view ([e6c0c33](https://github.com/monetr/monetr/commit/e6c0c332f0e904551dc22d869501d242781f2fbe))
* **ui:** Fixing scroll position on forward navigation ([9323fb8](https://github.com/monetr/monetr/commit/9323fb826ebccf074cbd3ae56304d7e5196895a0))
* **ui:** Improve bundle splitting for UI ([08466f4](https://github.com/monetr/monetr/commit/08466f4a17519675a2fb51b096587840ec5457cd))
* **ui:** Improve transactions view empty state ([5f52952](https://github.com/monetr/monetr/commit/5f5295256e692c7fce2c87dd84d82db4a7b74d71))
* **ui:** Indicate which similar transaction is the current one ([08c873e](https://github.com/monetr/monetr/commit/08c873e79e1b4f14a291c2d0aab265b405f30c6c))
* **ui:** Make pull to refresh icon rotate correctly ([429a797](https://github.com/monetr/monetr/commit/429a7973ec1920cb481387792cb397d3311e5967))
* **ui:** Preload the monospace font to prevent flashes ([32eaa14](https://github.com/monetr/monetr/commit/32eaa14205aeed94a398c9ca21a221bfceae78ac))
* **ui:** Prevent layout shift when loading deposit transaction details ([b72341a](https://github.com/monetr/monetr/commit/b72341aacfff1a9b7cd9ba02b880a7a1cedd80df))
* **ui:** Show last updated timestamp for Lunch Flow links ([bf52573](https://github.com/monetr/monetr/commit/bf52573bed4a01295b05c219597a5d9a3affa21d))
* **ui:** Still allow very nice overscroll on mobile ([006a5c2](https://github.com/monetr/monetr/commit/006a5c23cc9228d8e2dc7bfdd5018b937a882209))
* **ui:** Use sidebar order for initial load ([0f4bfad](https://github.com/monetr/monetr/commit/0f4bfadbb33bda49a31c20e23e27df1a7b1fdd75))


### Miscellaneous

* **api:** Adding test to prove bug ([a7c074a](https://github.com/monetr/monetr/commit/a7c074aeadb35b271ce457ad8a3bc76fc00f124a))
* **deps:** Bump github.com/gorilla/websocket from 1.5.0 to 1.5.3 ([#3496](https://github.com/monetr/monetr/issues/3496)) ([9699f2b](https://github.com/monetr/monetr/commit/9699f2b79d3ccd9fa0a4c81aa733a8d24a670e1d))
* Fixing tests ([e9e97cc](https://github.com/monetr/monetr/commit/e9e97cc381558023769887bf7ccc4db197d014d2))
* Removing go scorecard from readme ([8740bd6](https://github.com/monetr/monetr/commit/8740bd690e80b48c7fb57e6f085d7de56b07784e))


### Documentation

* Adding similar transaction api references ([f176a51](https://github.com/monetr/monetr/commit/f176a5128aaee7720d2a1bd7afa815dbbe8b5026))
* Updating Kubernetes references for self-hosting ([7c9fd9b](https://github.com/monetr/monetr/commit/7c9fd9bce7c9a00dd009cdd0c8ba6b01303e26bb))


### Dependencies

* **api:** update aws ([#3524](https://github.com/monetr/monetr/issues/3524)) ([ca3d2c1](https://github.com/monetr/monetr/commit/ca3d2c195090f8d7da4a26e5a54658cf8ebb5ca1))
* **api:** update module github.com/alicebob/miniredis/v2 to v2.39.0 ([#3534](https://github.com/monetr/monetr/issues/3534)) ([be15620](https://github.com/monetr/monetr/commit/be15620d76107a1f80b2faf0b0f7f50f38fa54a3))
* **api:** update module github.com/micahparks/keyfunc/v3 to v3.8.2 ([#3462](https://github.com/monetr/monetr/issues/3462)) ([1a22279](https://github.com/monetr/monetr/commit/1a22279c1587bcdbc08f8fc4d041483babc3572a))
* **api:** update module github.com/plaid/plaid-go/v45 to v47 ([#3541](https://github.com/monetr/monetr/issues/3541)) ([a97da80](https://github.com/monetr/monetr/commit/a97da80b6c9706c6e7c7e65c66516cc73bb0d503))
* **containers:** update debian:13-slim docker digest to a99cfc5 ([#3532](https://github.com/monetr/monetr/issues/3532)) ([020fc1c](https://github.com/monetr/monetr/commit/020fc1c5b0f96c53854d775cec329188ed73af3f))
* **containers:** update golang:1.27.1-trixie docker digest to 433790e ([#3533](https://github.com/monetr/monetr/issues/3533)) ([5621210](https://github.com/monetr/monetr/commit/5621210569b1ac7f1479fdcdd99943c8ea9bf917))
* **containers:** update node to v24.21.0 ([#3535](https://github.com/monetr/monetr/issues/3535)) ([8016dd2](https://github.com/monetr/monetr/commit/8016dd2c12e5b672679281d015449c9b3dc5339d))
* **renovate:** update dependency monetr/mkcert to v1.4.6 ([#3517](https://github.com/monetr/monetr/issues/3517)) ([a801bd9](https://github.com/monetr/monetr/commit/a801bd94a94acef5b955da614457e1891fdc771e))
* **ui:** update dependency @imagemagick/magick-wasm to v0.0.43 ([#3504](https://github.com/monetr/monetr/issues/3504)) ([d2da848](https://github.com/monetr/monetr/commit/d2da848a9294cc54894b2a21d03522da75b38c22))
* **ui:** update dependency @tanstack/react-query to v5.103.1 ([#3525](https://github.com/monetr/monetr/issues/3525)) ([9fbd93c](https://github.com/monetr/monetr/commit/9fbd93c049e00f90061177c95f3ee46fbc63e429))
* **ui:** update dependency @tanstack/react-query to v5.103.2 ([#3536](https://github.com/monetr/monetr/issues/3536)) ([5f325f4](https://github.com/monetr/monetr/commit/5f325f4ae3cce694d6c8eba1207212a681863eb4))
* **ui:** update dependency @types/node to v24.13.6 ([#3519](https://github.com/monetr/monetr/issues/3519)) ([2c9fdda](https://github.com/monetr/monetr/commit/2c9fdda1b35fcbf40c8bb14e587d9e2266bee9ff))
* **ui:** update dependency @types/node to v24.13.6 ([#3520](https://github.com/monetr/monetr/issues/3520)) ([cc5a286](https://github.com/monetr/monetr/commit/cc5a28632da2e4a9b3100be9c118398fbcd85744))
* **ui:** update dependency input-otp to v1.5.0 ([#3537](https://github.com/monetr/monetr/issues/3537)) ([4a3c8f1](https://github.com/monetr/monetr/commit/4a3c8f152cc17bef06dd451682c030a0739b72d7))
* **ui:** update dependency juice to v12 ([#3301](https://github.com/monetr/monetr/issues/3301)) ([8bd2ce6](https://github.com/monetr/monetr/commit/8bd2ce603f46549abad2d8bdd4f46efef086903e))
* **ui:** update dependency lucide-react to v1.47.0 ([#3538](https://github.com/monetr/monetr/issues/3538)) ([a219a3b](https://github.com/monetr/monetr/commit/a219a3b19ac334db815fbd244cc94589943dd64b))
* **ui:** update dependency react-dropzone to v20 ([#3475](https://github.com/monetr/monetr/issues/3475)) ([9d98357](https://github.com/monetr/monetr/commit/9d98357c98cc7314b80f023e2aec2e16af873278))
* **ui:** update dependency satori to v0.33.4 ([#3539](https://github.com/monetr/monetr/issues/3539)) ([a4f0803](https://github.com/monetr/monetr/commit/a4f0803bfd858f56e7c42d65b8ac16ba0296bd53))
* **ui:** update dependency satori to v0.33.5 ([#3547](https://github.com/monetr/monetr/issues/3547)) ([6024467](https://github.com/monetr/monetr/commit/60244677195bbc8d254de9046f161d19c3e78a47))
* **ui:** update dependency wouter to v3.11.0 ([#3526](https://github.com/monetr/monetr/issues/3526)) ([6afcfd4](https://github.com/monetr/monetr/commit/6afcfd4cbca71b6f120c07d65f815209807c369c))
* **ui:** update dependency wouter to v3.11.1 ([#3550](https://github.com/monetr/monetr/issues/3550)) ([64bc6ca](https://github.com/monetr/monetr/commit/64bc6cab6cb64807e8c83ea6795fa45d7732e096))
* **ui:** update react monorepo to v19.3.0 ([#3505](https://github.com/monetr/monetr/issues/3505)) ([6e36177](https://github.com/monetr/monetr/commit/6e36177e0deeb71f0f3a6468c43280f4fc925657))
* **ui:** update rsbuild ([#3527](https://github.com/monetr/monetr/issues/3527)) ([bbb4414](https://github.com/monetr/monetr/commit/bbb441430e4e6b3bcbce08547ed93278f9729e1e))
* **ui:** update rspress ([#3521](https://github.com/monetr/monetr/issues/3521)) ([d26e09b](https://github.com/monetr/monetr/commit/d26e09baae41c7921b27a1d03e85c27c9d358959))
* **ui:** update rstest to v0.12.0 ([#3513](https://github.com/monetr/monetr/issues/3513)) ([3e2acd1](https://github.com/monetr/monetr/commit/3e2acd1d34621bc59132e4bce47c37f8b7e66e34))
* **ui:** update sass to v1.104.1 ([#3528](https://github.com/monetr/monetr/issues/3528)) ([af53f05](https://github.com/monetr/monetr/commit/af53f056567ef59ca73596bc355c96e182758f66))
* **ui:** update sass to v1.105.0 ([#3549](https://github.com/monetr/monetr/issues/3549)) ([c6c91db](https://github.com/monetr/monetr/commit/c6c91db4be091ded7c9efd6417774d54222e44bd))
* **ui:** update sentry-javascript monorepo to v10.75.1 ([#3540](https://github.com/monetr/monetr/issues/3540)) ([864abda](https://github.com/monetr/monetr/commit/864abda2668f8a6b2d2255f121423d2be34ee580))
* **ui:** update sentry-javascript monorepo to v10.75.2 ([#3544](https://github.com/monetr/monetr/issues/3544)) ([af9b0a7](https://github.com/monetr/monetr/commit/af9b0a7f5d7bc229a60d006e9d54f5003dfd2c66))
* **ui:** update testing-library monorepo ([#3477](https://github.com/monetr/monetr/issues/3477)) ([99142a9](https://github.com/monetr/monetr/commit/99142a924fef6e0431c49a355a91621ab5ba05e7))

## [1.16.0](https://github.com/monetr/monetr/compare/v1.15.3...v1.16.0) (2026-09-24)


### Features

* **api:** Support API Key authentication ([#3390](https://github.com/monetr/monetr/issues/3390)) ([650f62a](https://github.com/monetr/monetr/commit/650f62a1fc9e4da399651bb64e334245f5fadd22))
* **docs:** Adding API documentation ([#3461](https://github.com/monetr/monetr/issues/3461)) ([a5b5372](https://github.com/monetr/monetr/commit/a5b5372141459b4ce808d6e6aa79373a03664960))
* **ui:** Adding UI for managing API Keys ([#3410](https://github.com/monetr/monetr/issues/3410)) ([91c0d5b](https://github.com/monetr/monetr/commit/91c0d5bc7f1996dd886678775d6a5c9960025495))


### Bug Fixes

* **api:** Fixed bug when removing a broken plaid link ([4b2de2d](https://github.com/monetr/monetr/commit/4b2de2dfbb376038564b641de7ecde83aee9db3b))
* **api:** Fixed bug with proof of work failing after valkey restart ([5dae387](https://github.com/monetr/monetr/commit/5dae387ddda075702426315f4df67032a884e2be))
* **api:** Fixed spending contribution bug ([#3457](https://github.com/monetr/monetr/issues/3457)) ([8ed7dca](https://github.com/monetr/monetr/commit/8ed7dcade939ec280dcfd4de5d471ddb84e7413b))
* **api:** Fixing golang pointer semantics ([63a773f](https://github.com/monetr/monetr/commit/63a773f4f56ec2331bcac640696b519ebbf0e580))
* **build:** Allow flakey tests to retry automatically in CI ([925270c](https://github.com/monetr/monetr/commit/925270c1f383c7c4081df71945ee1e3f3375b7d4))
* **build:** Fixing pnpm error in local development ([#3499](https://github.com/monetr/monetr/issues/3499)) ([5c7c72a](https://github.com/monetr/monetr/commit/5c7c72a7d315a206d82393d77b8c8f73962301d3))
* **build:** Switching to RustFS over minio for local dev ([e10dfc5](https://github.com/monetr/monetr/commit/e10dfc517682e5eb055d0206477f911c5d286516))
* **renovate:** Fixing how renovate managed golang prs ([888216f](https://github.com/monetr/monetr/commit/888216f922b87fa46981d52da319842c564909cc))
* **server:** Enable proof of work by default ([28996f8](https://github.com/monetr/monetr/commit/28996f85d462382d0a68bbc6292582d1b2498681))
* **server:** Fixed not loading config if -C is not specified ([b0f05f0](https://github.com/monetr/monetr/commit/b0f05f0177f58f2da81145fc5dd1c1c69fcdc34f))
* **ui:** Fixed screen area inset on mobile ([6e265aa](https://github.com/monetr/monetr/commit/6e265aab33693b15d2aa4ce72db27c6925d5ffe7)), closes [#3458](https://github.com/monetr/monetr/issues/3458)
* **ui:** Fixing forgot password bug ([8c47c72](https://github.com/monetr/monetr/commit/8c47c72f8eb71847ef105bbe0311681560586dc7)), closes [#3437](https://github.com/monetr/monetr/issues/3437)


### Miscellaneous

* Updating to go 1.27 ([d761c46](https://github.com/monetr/monetr/commit/d761c461acac2acb412ed516a760613a8818f616))


### Dependencies

* **api:** update aws ([#3445](https://github.com/monetr/monetr/issues/3445)) ([0d6a402](https://github.com/monetr/monetr/commit/0d6a402fd6ddf95150d1bdc810226049c48303d6))
* **api:** update golang.org/x ([#3491](https://github.com/monetr/monetr/issues/3491)) ([cc0670c](https://github.com/monetr/monetr/commit/cc0670caae51b8a3f181352ff85ff8c395cf7d8e))
* **api:** update golang.org/x ([#3492](https://github.com/monetr/monetr/issues/3492)) ([34d8bed](https://github.com/monetr/monetr/commit/34d8bed812b49a74e44e756a05a073ae7cdb0c63))
* **api:** update golang.org/x ([#3514](https://github.com/monetr/monetr/issues/3514)) ([d4d651a](https://github.com/monetr/monetr/commit/d4d651a768c0e38e3070c0b43ed2051bdbe1fbce))
* **api:** update module github.com/getsentry/sentry-go to v0.48.0 ([#3417](https://github.com/monetr/monetr/issues/3417)) ([6fd6ac9](https://github.com/monetr/monetr/commit/6fd6ac9c0ddd0965badc2bfc0b5c25e8d7e9cbcd))
* **api:** update module github.com/jarcoal/httpmock to v1.4.2 ([#3459](https://github.com/monetr/monetr/issues/3459)) ([66d35f8](https://github.com/monetr/monetr/commit/66d35f8e0b135dfec39eb269440c77760657d9f7))
* **api:** update module github.com/labstack/echo/v5 to v5.3.0 ([#3414](https://github.com/monetr/monetr/issues/3414)) ([88ad0b9](https://github.com/monetr/monetr/commit/88ad0b90563aa0f3c989f8e8622845c2c3bac93f))
* **api:** update module github.com/labstack/echo/v5 to v5.3.1 ([#3444](https://github.com/monetr/monetr/issues/3444)) ([a77f732](https://github.com/monetr/monetr/commit/a77f73293f91e3ef026ca2a6f80f8a074bdc9151))
* **api:** update module github.com/micahparks/jwkset to v0.11.2 ([#3460](https://github.com/monetr/monetr/issues/3460)) ([f9b0d6f](https://github.com/monetr/monetr/commit/f9b0d6f5cba70bede07fe5b328a5419bf631553b))
* **api:** update module github.com/micahparks/jwkset to v0.11.3 ([#3473](https://github.com/monetr/monetr/issues/3473)) ([ad7453d](https://github.com/monetr/monetr/commit/ad7453de338488a45717edf27dddb5d505a555a7))
* **api:** update module github.com/oklog/ulid/v2 to v2.1.2 ([#3454](https://github.com/monetr/monetr/issues/3454)) ([233c3ff](https://github.com/monetr/monetr/commit/233c3ff4b259dabfe939a66b0ab881537f7dbac3))
* **api:** update module github.com/plaid/plaid-go/v43 to v45 ([#3470](https://github.com/monetr/monetr/issues/3470)) ([297f261](https://github.com/monetr/monetr/commit/297f261055f4e68458b96a0a0337c8fa3f4206a8))
* **api:** update module github.com/prometheus/client_golang to v1.24.0 ([#3436](https://github.com/monetr/monetr/issues/3436)) ([4010513](https://github.com/monetr/monetr/commit/40105139ed9f3ba6387606d966edfe84e8410055))
* **api:** update module github.com/prometheus/client_golang to v1.24.1 ([#3455](https://github.com/monetr/monetr/issues/3455)) ([7d60239](https://github.com/monetr/monetr/commit/7d60239a36c273174ef8d68f3971f7eaef506501))
* **api:** update module github.com/stretchr/testify to v1.12.0 ([#3488](https://github.com/monetr/monetr/issues/3488)) ([dbbd21e](https://github.com/monetr/monetr/commit/dbbd21e8fb849f8e8646d480c9467ed703b8d469))
* **api:** update module github.com/stretchr/testify to v1.12.1 ([#3497](https://github.com/monetr/monetr/issues/3497)) ([12a16b6](https://github.com/monetr/monetr/commit/12a16b68653bc521f68843f0c3c914e7e098cecd))
* **api:** update module github.com/wneessen/go-mail to v0.8.1 ([#3408](https://github.com/monetr/monetr/issues/3408)) ([9cdc6ba](https://github.com/monetr/monetr/commit/9cdc6ba9a5125a2092f2eded7c02ee64b4c58f77))
* **containers:** update debian apt packages ([#3510](https://github.com/monetr/monetr/issues/3510)) ([ba784e4](https://github.com/monetr/monetr/commit/ba784e43f70599ba2f22390ba80722188c7856fe))
* **containers:** update debian:13-slim docker digest to 020c0d2 ([#3394](https://github.com/monetr/monetr/issues/3394)) ([0ea1047](https://github.com/monetr/monetr/commit/0ea1047979c90c249dd9560d7aa02e6f8dec77d6))
* **containers:** update debian:13-slim docker digest to 3a39a05 ([#3480](https://github.com/monetr/monetr/issues/3480)) ([14b4612](https://github.com/monetr/monetr/commit/14b4612de8d8873ec285363e4a4f42c1ab1396af))
* **containers:** update debian:13-slim docker digest to d7e1218 ([#3498](https://github.com/monetr/monetr/issues/3498)) ([25ad805](https://github.com/monetr/monetr/commit/25ad805306f3e761e391e4012d8b24861e3bd30d))
* **containers:** update node.js to v24.20.0 ([#3503](https://github.com/monetr/monetr/issues/3503)) ([56ace07](https://github.com/monetr/monetr/commit/56ace079bf9719817327b536944bf8a0aa1288b1))
* **containers:** update postgres docker tag to v17 ([#3424](https://github.com/monetr/monetr/issues/3424)) ([ddeb603](https://github.com/monetr/monetr/commit/ddeb6033e48de933bf080b3ad76bca431c69b0b3))
* **renovate:** update dependency @biomejs/biome to v2.5.4 ([#3419](https://github.com/monetr/monetr/issues/3419)) ([7398c6e](https://github.com/monetr/monetr/commit/7398c6e68e06480eeb14f27b60ec4d8bab0d6c2a))
* **renovate:** update golang to v1.27.1 ([#3432](https://github.com/monetr/monetr/issues/3432)) ([d604b60](https://github.com/monetr/monetr/commit/d604b60edf2b99f3e67b10bb6ad83f60a9f64886))
* **ui:** Bumping node to v24 ([5acd175](https://github.com/monetr/monetr/commit/5acd1753c581d00331dfbcfd785bae067a49fc56))
* **ui:** update dependency @imagemagick/magick-wasm to v0.0.42 ([#3474](https://github.com/monetr/monetr/issues/3474)) ([774b128](https://github.com/monetr/monetr/commit/774b12879c8d0d0820e1a73d3a60045b4afb876f))
* **ui:** update dependency @rsbuild/core to v2.1.6 ([#3420](https://github.com/monetr/monetr/issues/3420)) ([13359d6](https://github.com/monetr/monetr/commit/13359d6b86832200c421b5334f98fcfd67b4719c))
* **ui:** update dependency @tanstack/react-query to v5.101.3 ([#3433](https://github.com/monetr/monetr/issues/3433)) ([6104e39](https://github.com/monetr/monetr/commit/6104e39043e4874c7b4f07c21d9743940c6d2be8))
* **ui:** update dependency @tanstack/react-query to v5.101.4 ([#3442](https://github.com/monetr/monetr/issues/3442)) ([2659ce2](https://github.com/monetr/monetr/commit/2659ce2917a3bff54e7e06a0b90542b2b8cada76))
* **ui:** update dependency @testing-library/jest-dom to v7 ([#3439](https://github.com/monetr/monetr/issues/3439)) ([2139da0](https://github.com/monetr/monetr/commit/2139da05795cdda1dc8010d44fe0b4b11a2cafd3))
* **ui:** update dependency @types/node to v24 ([#3501](https://github.com/monetr/monetr/issues/3501)) ([b98dba8](https://github.com/monetr/monetr/commit/b98dba878ca671947fc36fd613e84ae770cbc009))
* **ui:** update dependency html-to-text to v10.0.1 ([#3506](https://github.com/monetr/monetr/issues/3506)) ([203fa17](https://github.com/monetr/monetr/commit/203fa17ff648551b9a68838fc2ef631d8ac08264))
* **ui:** update dependency katex to v0.18.1 ([#3427](https://github.com/monetr/monetr/issues/3427)) ([22301bb](https://github.com/monetr/monetr/commit/22301bb3ac4b8abdae44cb1ef653b855169fa989))
* **ui:** update dependency katex to v0.18.4 ([#3486](https://github.com/monetr/monetr/issues/3486)) ([4e2f52e](https://github.com/monetr/monetr/commit/4e2f52e0a95e459a4336b696431238ac8c0f39ef))
* **ui:** update dependency katex to v0.18.7 ([#3511](https://github.com/monetr/monetr/issues/3511)) ([49c5437](https://github.com/monetr/monetr/commit/49c5437cf0794e723c412114627953d11a337d57))
* **ui:** update dependency lucide-react to v1.25.0 ([#3426](https://github.com/monetr/monetr/issues/3426)) ([b70eb25](https://github.com/monetr/monetr/commit/b70eb25675ab2d7aa1db8ae5fd1c4fbe33df92cb))
* **ui:** update dependency lucide-react to v1.26.0 ([#3451](https://github.com/monetr/monetr/issues/3451)) ([8918df3](https://github.com/monetr/monetr/commit/8918df367cca9f49a5cf017ddf4f67c851f4a493))
* **ui:** update dependency lucide-react to v1.28.0 ([#3468](https://github.com/monetr/monetr/issues/3468)) ([3567db4](https://github.com/monetr/monetr/commit/3567db4e2b54cfcb6f131088514f735ef1837c76))
* **ui:** update dependency lucide-react to v1.29.0 ([#3483](https://github.com/monetr/monetr/issues/3483)) ([888c4e9](https://github.com/monetr/monetr/commit/888c4e9bd39165d163265e6886b3093113d7d8c4))
* **ui:** update dependency lucide-react to v1.30.0 ([#3485](https://github.com/monetr/monetr/issues/3485)) ([e46b603](https://github.com/monetr/monetr/commit/e46b6032fe701d859296a71ce0770575168aae27))
* **ui:** update dependency lucide-react to v1.35.0 ([#3487](https://github.com/monetr/monetr/issues/3487)) ([e73563e](https://github.com/monetr/monetr/commit/e73563ecd94bdd9f68fca14101783e258c83472f))
* **ui:** update dependency react-dropzone to v17 ([#3415](https://github.com/monetr/monetr/issues/3415)) ([1ae2210](https://github.com/monetr/monetr/commit/1ae2210683ccb3b5a291f2da5cbb6e2fe4ae9a92))
* **ui:** update dependency react-plaid-link to v4.2.0 ([#3469](https://github.com/monetr/monetr/issues/3469)) ([35ad853](https://github.com/monetr/monetr/commit/35ad8530a636a59121131df3a056804395407231))
* **ui:** update dependency sass to v1.101.3 ([#3440](https://github.com/monetr/monetr/issues/3440)) ([679ce28](https://github.com/monetr/monetr/commit/679ce282a1a6bf24b8fe08d1f1516579b0ce0c1c))
* **ui:** update dependency sass to v1.102.0 ([#3450](https://github.com/monetr/monetr/issues/3450)) ([f3043ec](https://github.com/monetr/monetr/commit/f3043eca905bf3f03c68229fe1bbf4325bddae35))
* **ui:** update dependency satori to v0.28.0 ([#3418](https://github.com/monetr/monetr/issues/3418)) ([02c82cc](https://github.com/monetr/monetr/commit/02c82ccae8b0336dce5cc98ac8b69a3081daae22))
* **ui:** update dependency satori to v0.28.1 ([#3434](https://github.com/monetr/monetr/issues/3434)) ([0bbff05](https://github.com/monetr/monetr/commit/0bbff05f998dcfebf7fc593d85cdf775d56fc4f6))
* **ui:** update dependency satori to v0.29.0 ([#3446](https://github.com/monetr/monetr/issues/3446)) ([e3efd6c](https://github.com/monetr/monetr/commit/e3efd6c4b4094e321c74b46497448731d91bb8a1))
* **ui:** update dependency spellchecker-cli to v7.0.4 ([#3512](https://github.com/monetr/monetr/issues/3512)) ([ad1b20e](https://github.com/monetr/monetr/commit/ad1b20e5b321ff47faf953c3ab6f98506be854d5))
* **ui:** update dependency typescript to v7 ([#3402](https://github.com/monetr/monetr/issues/3402)) ([49b0838](https://github.com/monetr/monetr/commit/49b0838a20452003bb6740e31abe87f2a24ec754))
* **ui:** update fontsource monorepo to v5.3.0 ([#3430](https://github.com/monetr/monetr/issues/3430)) ([87e7cab](https://github.com/monetr/monetr/commit/87e7cabd4da9b7af8f9f5e661f8b15773d74b731))
* **ui:** update pnpm to v10.34.5 ([#3412](https://github.com/monetr/monetr/issues/3412)) ([56717fc](https://github.com/monetr/monetr/commit/56717fc65cd33d81530bf19fbad87ad7ba4a2a88))
* **ui:** update radix-ui-primitives monorepo ([#3431](https://github.com/monetr/monetr/issues/3431)) ([049c254](https://github.com/monetr/monetr/commit/049c254b7cfacf8319456524a6d8200741a8ee9a))
* **ui:** update radix-ui-primitives monorepo ([#3463](https://github.com/monetr/monetr/issues/3463)) ([1e857df](https://github.com/monetr/monetr/commit/1e857df701069d663a908acb8cb4f8b0d6950129))
* **ui:** update react monorepo ([#3471](https://github.com/monetr/monetr/issues/3471)) ([890f031](https://github.com/monetr/monetr/commit/890f031f90cdf6db5a280d91b43199731c8ebee9))
* **ui:** update react monorepo to v19.2.8 ([#3447](https://github.com/monetr/monetr/issues/3447)) ([422dc9c](https://github.com/monetr/monetr/commit/422dc9c78d83196eeef5a23adc3161b36b4b0fb8))
* **ui:** update rsbuild ([#3448](https://github.com/monetr/monetr/issues/3448)) ([7cc34a2](https://github.com/monetr/monetr/commit/7cc34a2bbca2af7006d84e2830073b7f5d4618e1))
* **ui:** update rsbuild ([#3456](https://github.com/monetr/monetr/issues/3456)) ([fcd0eaa](https://github.com/monetr/monetr/commit/fcd0eaa3d7250b0e6637e42ea6376169fd1d488a))
* **ui:** update rsbuild ([#3479](https://github.com/monetr/monetr/issues/3479)) ([0912726](https://github.com/monetr/monetr/commit/0912726e86b48c022845a8daa301fb9c89ab81f2))
* **ui:** update rsbuild ([#3490](https://github.com/monetr/monetr/issues/3490)) ([0c5ec3d](https://github.com/monetr/monetr/commit/0c5ec3d3738de6702b7444fe5af60bf34518066c))
* **ui:** update rsbuild ([#3494](https://github.com/monetr/monetr/issues/3494)) ([318d9e6](https://github.com/monetr/monetr/commit/318d9e636da2809a88eb31868c56f1e8b4ee984a))
* **ui:** update rsbuild to v2.1.4 ([#3416](https://github.com/monetr/monetr/issues/3416)) ([8a9b850](https://github.com/monetr/monetr/commit/8a9b8501baa0c0cb10ad712eb0879e772e5e27be))
* **ui:** update rspress to v2.0.18 ([#3425](https://github.com/monetr/monetr/issues/3425)) ([0cc8d07](https://github.com/monetr/monetr/commit/0cc8d07373a20832a0a31ff78ea57f052512f285))
* **ui:** update rspress to v2.0.21 ([#3465](https://github.com/monetr/monetr/issues/3465)) ([b5480dc](https://github.com/monetr/monetr/commit/b5480dc07d5d3ba8e71c1c4024f92ce17fd4e275))
* **ui:** update rstest to v0.11.1 ([#3409](https://github.com/monetr/monetr/issues/3409)) ([7e442a0](https://github.com/monetr/monetr/commit/7e442a0dc508db106819e983243a7e3f11524f5b))
* **ui:** update rstest to v0.11.10 ([#3495](https://github.com/monetr/monetr/issues/3495)) ([0954820](https://github.com/monetr/monetr/commit/0954820649e574b192f5b3cc86a3cd5497ef20da))
* **ui:** update rstest to v0.11.2 ([#3421](https://github.com/monetr/monetr/issues/3421)) ([5c28a4e](https://github.com/monetr/monetr/commit/5c28a4ef372dfce031381de0fd5a7c02b6c1114e))
* **ui:** update rstest to v0.11.3 ([#3449](https://github.com/monetr/monetr/issues/3449)) ([5a3d3c0](https://github.com/monetr/monetr/commit/5a3d3c03043966942d0829dccec623ed2f045607))
* **ui:** update rstest to v0.11.5 ([#3464](https://github.com/monetr/monetr/issues/3464)) ([286c220](https://github.com/monetr/monetr/commit/286c220890ea067d8a6d63a251883181659b7857))
* **ui:** update rstest to v0.11.6 ([#3482](https://github.com/monetr/monetr/issues/3482)) ([5225c01](https://github.com/monetr/monetr/commit/5225c0198a7e7061c3661ef5624c6a9875376903))
* **ui:** update sass to v1.103.1 ([#3493](https://github.com/monetr/monetr/issues/3493)) ([9626439](https://github.com/monetr/monetr/commit/9626439562420ff989b6fdf2e392a7368e5e0c9a))
* **ui:** update sentry-javascript monorepo to v10.65.0 ([#3411](https://github.com/monetr/monetr/issues/3411)) ([0c84888](https://github.com/monetr/monetr/commit/0c848884bb9aa828ff54f3b820a4d0e6a011968c))
* **ui:** update sentry-javascript monorepo to v10.66.0 ([#3422](https://github.com/monetr/monetr/issues/3422)) ([d15f3c4](https://github.com/monetr/monetr/commit/d15f3c4415cade78a5ee0b48c6def91f22b20c00))
* **ui:** update sentry-javascript monorepo to v10.69.0 ([#3438](https://github.com/monetr/monetr/issues/3438)) ([88b3d9b](https://github.com/monetr/monetr/commit/88b3d9b6c74aeb5aa2cc853bb9b039f763668fc2))
* **ui:** update sentry-javascript monorepo to v10.70.0 ([#3489](https://github.com/monetr/monetr/issues/3489)) ([b990a51](https://github.com/monetr/monetr/commit/b990a51179f202fbf460ee8ab371a3c432626a9c))

## [1.15.3](https://github.com/monetr/monetr/compare/v1.15.2...v1.15.3) (2026-07-16)


### Bug Fixes

* **api:** Fixing duplicate automatic transaction issue ([#3357](https://github.com/monetr/monetr/issues/3357)) ([3ea8ce3](https://github.com/monetr/monetr/commit/3ea8ce34b35368a76c9310d2c5a07797fd5e8c8f))
* **api:** Fixing PATCH spending endpoint ([#3389](https://github.com/monetr/monetr/issues/3389)) ([537ae3b](https://github.com/monetr/monetr/commit/537ae3b60491edf2413d2a43e9db0d619bd3eff6))
* **ui:** Migrating to using PATCH spending requests ([56064ad](https://github.com/monetr/monetr/commit/56064ad0c724a2194dbd6643056bafc6f4aa6ee3))


### Miscellaneous

* Moving dependencies to the end of the release notes ([013701b](https://github.com/monetr/monetr/commit/013701bd273e6dda2b10d4fcfd4034bfd7febc6c))
* Tweaking renovate config ([33d78c5](https://github.com/monetr/monetr/commit/33d78c562b589780bcd4878ed326a5cddc378121))


### Refactor

* **api:** Adding PATCH spending endpoint ([#3349](https://github.com/monetr/monetr/issues/3349)) ([d655e37](https://github.com/monetr/monetr/commit/d655e37552da9ea49aa3229f764d3883e2b32836))


### Documentation

* Fixed dark mode toggle bug ([ee5c6b0](https://github.com/monetr/monetr/commit/ee5c6b02bb9b7b9e2c57d9ea51ab8364f0e8fbbf)), closes [#3356](https://github.com/monetr/monetr/issues/3356)
* Fixing bad styling ([d80b471](https://github.com/monetr/monetr/commit/d80b47107a826a5c9d57ff3f814d487fc14972a1))
* Removing unnecessary dependency ([652e0c8](https://github.com/monetr/monetr/commit/652e0c8b53ca0d19f38ab8b694505d395396629f))


### Dependencies

* **api:** update golang.org/x ([#3368](https://github.com/monetr/monetr/issues/3368)) ([13346d4](https://github.com/monetr/monetr/commit/13346d4b55743b0d7eb500fc77aec8bef931fbd6))
* **api:** update golang.org/x ([#3401](https://github.com/monetr/monetr/issues/3401)) ([0caa4b9](https://github.com/monetr/monetr/commit/0caa4b91fa2ff79fd7ecc1bcb8069cebca2afce7))
* **api:** update module github.com/openbao/openbao/api/v2 to v2.6.0 ([#3367](https://github.com/monetr/monetr/issues/3367)) ([abe59cc](https://github.com/monetr/monetr/commit/abe59cc75aceb948c70d70b92072bf211a0eaa4a))
* **api:** update module github.com/plaid/plaid-go/v42 to v43 ([#3377](https://github.com/monetr/monetr/issues/3377)) ([79ca82a](https://github.com/monetr/monetr/commit/79ca82a3ffb05d7213b8c0578a8cd7af2e04a7fc))
* **api:** update module github.com/wneessen/go-mail to v0.8.0 ([#3388](https://github.com/monetr/monetr/issues/3388)) ([35fc4b8](https://github.com/monetr/monetr/commit/35fc4b802b87e93385d63db003867a774099af72))
* **api:** update module golang.org/x/net to v0.57.0 ([#3403](https://github.com/monetr/monetr/issues/3403)) ([468b01e](https://github.com/monetr/monetr/commit/468b01ef9f8d357e40d3e19f37c2a8d44eb26357))
* **api:** update module golang.org/x/tools to v0.48.0 ([#3404](https://github.com/monetr/monetr/issues/3404)) ([f157d24](https://github.com/monetr/monetr/commit/f157d24cb568ea87d2a60ddf003b566af6ccde88))
* **containers:** update golang:1.26.4-trixie docker digest to 68b7145 ([#3358](https://github.com/monetr/monetr/issues/3358)) ([cf78680](https://github.com/monetr/monetr/commit/cf7868046a62a76225876f343f323b2c80867451))
* **renovate:** update dependency @biomejs/biome to v2.5.1 ([#3335](https://github.com/monetr/monetr/issues/3335)) ([4eccc76](https://github.com/monetr/monetr/commit/4eccc762ae2911d2cfc187761976953ef25f3332))
* **renovate:** update dependency @biomejs/biome to v2.5.2 ([#3379](https://github.com/monetr/monetr/issues/3379)) ([563afb5](https://github.com/monetr/monetr/commit/563afb5a89e48e74cf27e2c8f6dfa9f41c5dc5f3))
* **renovate:** update dependency @biomejs/biome to v2.5.3 ([#3398](https://github.com/monetr/monetr/issues/3398)) ([211ea79](https://github.com/monetr/monetr/commit/211ea79a51872ab9bf18409eb7741c05841d2886))
* **renovate:** update dependency go to v1.26.5 ([#3393](https://github.com/monetr/monetr/issues/3393)) ([974ca81](https://github.com/monetr/monetr/commit/974ca814080aefe65c980dcc4d828c1c66be014b))
* **ui:** update dependency @imagemagick/magick-wasm to v0.0.41 ([#3360](https://github.com/monetr/monetr/issues/3360)) ([f63b777](https://github.com/monetr/monetr/commit/f63b777b56caa421a654d96e98d3f723b112d233))
* **ui:** update dependency @rsbuild/core to v2.1.4 ([#3384](https://github.com/monetr/monetr/issues/3384)) ([f1b8262](https://github.com/monetr/monetr/commit/f1b8262b533c94413702f2983017d7ba13647093))
* **ui:** update dependency @rsbuild/plugin-sass to v2 ([#3378](https://github.com/monetr/monetr/issues/3378)) ([f5c5150](https://github.com/monetr/monetr/commit/f5c515060ea9431428793dc59b3285d6e4253273))
* **ui:** update dependency @rsbuild/plugin-sass to v2.0.1 ([#3381](https://github.com/monetr/monetr/issues/3381)) ([c265b17](https://github.com/monetr/monetr/commit/c265b175f18ccb2b336bef925c3e3d4e79843e6a))
* **ui:** update dependency @shikijs/transformers to v4.3.0 ([#3369](https://github.com/monetr/monetr/issues/3369)) ([ce023bd](https://github.com/monetr/monetr/commit/ce023bdf1e652912d0a2f6f314659583218fb12f))
* **ui:** update dependency @tanstack/react-query to v5.101.2 ([#3361](https://github.com/monetr/monetr/issues/3361)) ([2e6c1aa](https://github.com/monetr/monetr/commit/2e6c1aa6a64918458be42598e370311697a4a3e7))
* **ui:** update dependency @types/hast to v3.0.5 ([#3405](https://github.com/monetr/monetr/issues/3405)) ([6b1ed6b](https://github.com/monetr/monetr/commit/6b1ed6b5a18ba5998d0ecfe106c3d08580fa1bef))
* **ui:** update dependency downshift to v9.4.0 ([#3370](https://github.com/monetr/monetr/issues/3370)) ([3997f73](https://github.com/monetr/monetr/commit/3997f73ae2eb888271bda9af2ce32575aafb2941))
* **ui:** update dependency lucide-react to v1.22.0 ([#3371](https://github.com/monetr/monetr/issues/3371)) ([82ea646](https://github.com/monetr/monetr/commit/82ea646bef6fb0da22ea1e43d2c3e73206fa4313))
* **ui:** update dependency lucide-react to v1.23.0 ([#3380](https://github.com/monetr/monetr/issues/3380)) ([abfa58b](https://github.com/monetr/monetr/commit/abfa58b42df02cb3a83bf73abde6a8adcce94401))
* **ui:** update dependency lucide-react to v1.24.0 ([#3406](https://github.com/monetr/monetr/issues/3406)) ([2dbcf54](https://github.com/monetr/monetr/commit/2dbcf54860d7accfc4d2fdccc43be1cec7209d11))
* **ui:** update pnpm to v10.34.4 ([#3363](https://github.com/monetr/monetr/issues/3363)) ([3bd51f6](https://github.com/monetr/monetr/commit/3bd51f66807359e4ca8523d3468f5ba4e3bc1bf7))
* **ui:** update radix-ui-primitives monorepo ([#3372](https://github.com/monetr/monetr/issues/3372)) ([d917a46](https://github.com/monetr/monetr/commit/d917a46200d3ca70bd9c3f365f8c81d972796316))
* **ui:** update radix-ui-primitives monorepo ([#3392](https://github.com/monetr/monetr/issues/3392)) ([c1d1f35](https://github.com/monetr/monetr/commit/c1d1f358edf088c436a601e46d92bc8e726b97b3))
* **ui:** update rsbuild ([#3373](https://github.com/monetr/monetr/issues/3373)) ([2775ce3](https://github.com/monetr/monetr/commit/2775ce3303de1fc56a5059b464b309800a87ae7f))
* **ui:** update rsbuild ([#3395](https://github.com/monetr/monetr/issues/3395)) ([9528a4b](https://github.com/monetr/monetr/commit/9528a4b2690c5038f6ab59f6eed0aa04b0189247))
* **ui:** update rspress to v2.0.15 ([#3364](https://github.com/monetr/monetr/issues/3364)) ([3229a00](https://github.com/monetr/monetr/commit/3229a00c10ca891c3a07f8d8f5571e634336ffc5))
* **ui:** update rspress to v2.0.16 ([#3385](https://github.com/monetr/monetr/issues/3385)) ([f1e05f6](https://github.com/monetr/monetr/commit/f1e05f670e8d870fe46e7c528c8dee652092c989))
* **ui:** update rspress to v2.0.17 ([#3399](https://github.com/monetr/monetr/issues/3399)) ([ff12747](https://github.com/monetr/monetr/commit/ff12747439d0239c6e6804c52d9a77a69466c4d6))
* **ui:** update rstest to v0.10.6 ([#3365](https://github.com/monetr/monetr/issues/3365)) ([5d98651](https://github.com/monetr/monetr/commit/5d98651caa7da222ae4d51651bb68046ced19cd3))
* **ui:** update rstest to v0.11.0 ([#3391](https://github.com/monetr/monetr/issues/3391)) ([95cceba](https://github.com/monetr/monetr/commit/95cceba9bfd268f2c0f4a279c0ea1ba408196ef6))
* **ui:** update sentry-javascript monorepo to v10.63.0 ([#3374](https://github.com/monetr/monetr/issues/3374)) ([14d7e7e](https://github.com/monetr/monetr/commit/14d7e7ec7926830f408ec5010ad1fb9b83a8fc08))
* **ui:** update sentry-javascript monorepo to v10.64.0 ([#3397](https://github.com/monetr/monetr/issues/3397)) ([6406689](https://github.com/monetr/monetr/commit/640668903402c1079befcebde703d8b2a3ceaa8c))

## [1.15.2](https://github.com/monetr/monetr/compare/v1.15.1...v1.15.2) (2026-06-30)


### Dependencies

* **api:** update golang.org/x to v0.46.0 ([#3329](https://github.com/monetr/monetr/issues/3329)) ([229d73a](https://github.com/monetr/monetr/commit/229d73ae5cfc2aa09f003ca0bca893c728655897))
* **api:** update module github.com/getsentry/sentry-go to v0.47.0 ([#3346](https://github.com/monetr/monetr/issues/3346)) ([d4a7cc1](https://github.com/monetr/monetr/commit/d4a7cc194bf3adc45bf964ff35f1df6897ee9db1))
* **api:** update module github.com/labstack/echo/v4 to v4.15.3 ([#3341](https://github.com/monetr/monetr/issues/3341)) ([8e13888](https://github.com/monetr/monetr/commit/8e138888f595d053355561245990f08faede4355))
* **renovate:** update dependency monetr/hostess to v0.5.4 ([#3353](https://github.com/monetr/monetr/issues/3353)) ([1b7330d](https://github.com/monetr/monetr/commit/1b7330d19f9bb42d3e126f3839d3f76e0e514194))
* **ui:** update lucide monorepo ([#3347](https://github.com/monetr/monetr/issues/3347)) ([164f484](https://github.com/monetr/monetr/commit/164f4848b904ace21e9943abb4596c277a2d98d5))
* **ui:** update lucide monorepo to v1.18.0 ([#3336](https://github.com/monetr/monetr/issues/3336)) ([e363be5](https://github.com/monetr/monetr/commit/e363be54c9ef8ba09eddfcafbe20098b029f15b6))
* **ui:** update pnpm to v10.34.3 ([#3331](https://github.com/monetr/monetr/issues/3331)) ([5fd7aff](https://github.com/monetr/monetr/commit/5fd7aff6c96917498aee3ffcc94be0b14947e7f4))
* **ui:** update radix-ui-primitives monorepo ([#3330](https://github.com/monetr/monetr/issues/3330)) ([4a12e7b](https://github.com/monetr/monetr/commit/4a12e7b14c94c74e9575e26f619f284236a7302e))
* **ui:** update rsbuild ([#3343](https://github.com/monetr/monetr/issues/3343)) ([9fc4571](https://github.com/monetr/monetr/commit/9fc457177fd9476d21e601d386e9dadd5880e9e6))
* **ui:** update rsbuild ([#3348](https://github.com/monetr/monetr/issues/3348)) ([8c0e9e1](https://github.com/monetr/monetr/commit/8c0e9e1b513c56766d7cba727665ed059e46ecdf))
* **ui:** update rsbuild to v2.0.12 ([#3327](https://github.com/monetr/monetr/issues/3327)) ([872714f](https://github.com/monetr/monetr/commit/872714f9c3a148e388c6ee4599f3f9be30bec0e4))
* **ui:** update rsbuild to v2.0.13 ([#3338](https://github.com/monetr/monetr/issues/3338)) ([6ccb7d2](https://github.com/monetr/monetr/commit/6ccb7d2d034b304ec56a777e0b8a4b5c6dc250d8))
* **ui:** update rsbuild to v2.0.14 ([#3340](https://github.com/monetr/monetr/issues/3340)) ([303b01b](https://github.com/monetr/monetr/commit/303b01b586a2af2cac5a90f40616ac863158d9e6))
* **ui:** update rstest to v0.10.4 ([#3334](https://github.com/monetr/monetr/issues/3334)) ([1960fa8](https://github.com/monetr/monetr/commit/1960fa83b76e3deb812f905dbe44a31a55e241de))
* **ui:** update rstest to v0.10.5 ([#3344](https://github.com/monetr/monetr/issues/3344)) ([3a92a88](https://github.com/monetr/monetr/commit/3a92a88f0414dbdc2195e4b64d61e8e2a1a6ee98))
* **ui:** update sass to v1.101.0 ([#3332](https://github.com/monetr/monetr/issues/3332)) ([db23177](https://github.com/monetr/monetr/commit/db231775c5043e865c3695a8433e8925e7ef1690))
* **ui:** update sentry-javascript monorepo to v10.59.0 ([#3275](https://github.com/monetr/monetr/issues/3275)) ([7efc147](https://github.com/monetr/monetr/commit/7efc147a1e813c7a0b7ea59c3521ece977a1f88f))


### Bug Fixes

* **container:** Fixing node version pinning in container build ([ee7f19e](https://github.com/monetr/monetr/commit/ee7f19ec86286d2637a769641782c238b264c12c))
* **container:** Pin APT dependencies ([61848aa](https://github.com/monetr/monetr/commit/61848aa42d7949e5e1f3af2f59850bc99baf66ed))
* enable balance editing for manual bank accounts ([#3337](https://github.com/monetr/monetr/issues/3337)) ([e44ab69](https://github.com/monetr/monetr/commit/e44ab69cc6825661ea39e94cb1c636055c197afa)), closes [#2311](https://github.com/monetr/monetr/issues/2311)
* Fixing renovate things ([af3ac66](https://github.com/monetr/monetr/commit/af3ac6600f9548dee6650bb08333b14426962dc8))
* Improve bank account edit page ([b1358bf](https://github.com/monetr/monetr/commit/b1358bfab1d629b5b9507d5914da914166147186))
* **ui:** Fixing placeholder text disabled color ([32bee7c](https://github.com/monetr/monetr/commit/32bee7c7beee93286999391af15d4e74a08f224d))
* **ui:** Fixing special characters in markup ([758f18b](https://github.com/monetr/monetr/commit/758f18bd588c3916619a12bde8db5d91f48b7645))


### Miscellaneous

* Updating renovate config ([15991b2](https://github.com/monetr/monetr/commit/15991b2359ab6e6d886d74589bae8dd13da84ed1))


### Refactor

* **api:** Adding more Link API schema validation ([5962b7d](https://github.com/monetr/monetr/commit/5962b7d660f6295524937aabe870173cfe4d51c6))
* **api:** Adding schema validation to challenge endpoint ([a4900a7](https://github.com/monetr/monetr/commit/a4900a755230724d10bf1c476d308f3db4a5b714))
* **api:** Code clean up ([501f246](https://github.com/monetr/monetr/commit/501f2464a99822fca739434e928d440463074ef9))
* **api:** Deprecating the PUT bank account endpoint ([240d9b5](https://github.com/monetr/monetr/commit/240d9b5d89690120cc122dc535533c0a583482e0))
* **api:** Improving PATCH link endpoint behavior ([4b67aaa](https://github.com/monetr/monetr/commit/4b67aaa129080fe06f6aec0ccbcb08e45c241110))
* **api:** Login API schema validation ([#3333](https://github.com/monetr/monetr/issues/3333)) ([000ae40](https://github.com/monetr/monetr/commit/000ae400b6a3c95ab15d0c2e09bd53b279e124ad))
* **api:** Migrating from `context.Background` to `t.Context` ([daf63c8](https://github.com/monetr/monetr/commit/daf63c8a27427b8ec845a96c334b31f26c9af6a5))
* **api:** More code quality cleanup ([23999b8](https://github.com/monetr/monetr/commit/23999b8fc98e215fff2a3e45ddf404805439d7c0))
* **api:** More code quality improvements ([c56709f](https://github.com/monetr/monetr/commit/c56709f217603cfea0f9f172f6c98296a4270f15))
* **api:** More deepsource cleanup ([c2eb4a7](https://github.com/monetr/monetr/commit/c2eb4a76f90a7d081aae33eeb564debec8521f72))
* **api:** Removing the PUT link endpoint ([87da5b2](https://github.com/monetr/monetr/commit/87da5b25e55507df8b4efb37ddbd1f1ad6ebeaa5))
* **api:** Removing the PUT transactions endpoint ([2e6d052](https://github.com/monetr/monetr/commit/2e6d052c4d967b0f2142f7912909756cba22c020))
* **api:** Resolving deepsource findings ([62cda4d](https://github.com/monetr/monetr/commit/62cda4d4112ed3593de28c6f02a725031a06a46c))
* **api:** Spending schema validation ([#3339](https://github.com/monetr/monetr/issues/3339)) ([0faa473](https://github.com/monetr/monetr/commit/0faa473baf5446e68c0d8251ec48e240f2666a9d))
* **api:** Upgrading from labstack echo v4 to v5 ([#3342](https://github.com/monetr/monetr/issues/3342)) ([d96ffcd](https://github.com/monetr/monetr/commit/d96ffcd25e574c6b162228ee19ec3b3d5a34314b))
* Moving frontend transaction details page to PATCH API ([e84ce35](https://github.com/monetr/monetr/commit/e84ce35f9177d92d07f1441240b520cb0773fe48))
* Moving some transaction updates to PATCH endpoint ([a690c5a](https://github.com/monetr/monetr/commit/a690c5a311262ed24607f88722722d2a77d192ae))
* **ui:** Cleaning up some messy async patterns ([81ad5b0](https://github.com/monetr/monetr/commit/81ad5b0a46b321aa9aca14fa536f7b806c7818db))


### Documentation

* Fixing miscommunication on proof of work docs ([c1f4d24](https://github.com/monetr/monetr/commit/c1f4d24151ed7b31cdbce035eb5475725797fc56))

## [1.15.1](https://github.com/monetr/monetr/compare/v1.15.0...v1.15.1) (2026-06-18)


### Dependencies

* **api:** update module github.com/go-viper/mapstructure/v2 to v2.5.0 ([#3326](https://github.com/monetr/monetr/issues/3326)) ([7ce5478](https://github.com/monetr/monetr/commit/7ce5478c1f814bb4fd60f50c446142c52e56f00e))


### Bug Fixes

* **api:** Improved how blocked email domains are handled ([62a38b1](https://github.com/monetr/monetr/commit/62a38b1eaa7804c60dcea77304e0222324b5d79e))
* Log number of blocked domains on startup ([7c1d1be](https://github.com/monetr/monetr/commit/7c1d1be39328e26582fbd4cb86c6443252b7057f))

## [1.15.0](https://github.com/monetr/monetr/compare/v1.14.3...v1.15.0) (2026-06-17)

### Breaking Changes

**This release finally removes ReCAPTCHA support within monetr**, as noted in [#2979](https://github.com/monetr/monetr/issues/2979). However in order to still help reduce spam on public facing endpoints within monetr, a [Proof of Work](https://monetr.app/documentation/configure/proof_of_work) feature has been added. This proof of work implementation is similar to what you would get out of mCaptcha or Anubis in terms of bot deterrence, however it is built into monetr directly and has no other dependencies that need to be run alongside it.

The new proof of work feature though does change how authentication works, if you are using monetr's login endpoint to get a token to make API calls through some other software; then the proof of work feature will likely break these workflows entirely.

That is why the proof of work feature is disabled by default in this initial release, however it will be enabled by default in a future release. But I will be sure to add first class API Key support to monetr _before_ it is enabled by default for self hosted instances.

Read up on the documentation for proof of work provided before enabling it for yourself as there are some gotchas if you are not running monetr over https. If you are primarily using monetr from much older or underpowered devices you may also need to reduce the proof of work difficulty or disable it entirely if you encounter problems.

This release also contains some other spam mitigation features, though this one is aimed more at the hosted version of monetr; you can now block domains from being able to register for a new account in monetr. Any existing logins for that domain are still able to sign in and use their account, or reset their password etc. But new users will not be able to be created with that domain while it is on the configured block list. This is to help reduce spam being observed in the hosted version of monetr.

### Features

* **api:** Allow email domains to be blocked by config ([#3320](https://github.com/monetr/monetr/issues/3320)) ([774a0cf](https://github.com/monetr/monetr/commit/774a0cf321d028bf1cd33ac701652ed60c352278))
* **api:** Spam protection for authentication APIs ([#3318](https://github.com/monetr/monetr/issues/3318)) ([927b74b](https://github.com/monetr/monetr/commit/927b74b1d6458c7b5c99375589f452cef116d7b1))


### Dependencies

* **api:** update golang.org/x ([#3316](https://github.com/monetr/monetr/issues/3316)) ([596e087](https://github.com/monetr/monetr/commit/596e087d96cdf89f16d43355fa17cb57d1f213a5))
* **api:** update golang.org/x to v0.56.0 ([#3319](https://github.com/monetr/monetr/issues/3319)) ([e843288](https://github.com/monetr/monetr/commit/e843288b39e71ca876d706647d166b1ca64321fa))
* **ui:** update dependency react-qr-code to v2.2.0 ([#3317](https://github.com/monetr/monetr/issues/3317)) ([a40e929](https://github.com/monetr/monetr/commit/a40e9295d9b8f45e1b1874df0b64c67976f0bb3c))
* **ui:** update pnpm to v10.34.2 ([#3322](https://github.com/monetr/monetr/issues/3322)) ([550df8d](https://github.com/monetr/monetr/commit/550df8dccea173b9250297f6afb43b28297a18c6))
* **ui:** update rsbuild to v2.0.7 ([#3321](https://github.com/monetr/monetr/issues/3321)) ([afe2cf5](https://github.com/monetr/monetr/commit/afe2cf502bb5810ca6bcc25789282a38e63fea19))
* **ui:** update rsbuild to v2.0.8 ([#3323](https://github.com/monetr/monetr/issues/3323)) ([dfa1dad](https://github.com/monetr/monetr/commit/dfa1dadefc75fa21acf8bee2a0e5a3be7e9a200f))
* **ui:** update rspress to v2.0.14 ([#3313](https://github.com/monetr/monetr/issues/3313)) ([e462524](https://github.com/monetr/monetr/commit/e462524e1e096eb17c2d45997e2d0594df749c46))


### Bug Fixes

* Improving proof of work API calls ([e62bfa6](https://github.com/monetr/monetr/commit/e62bfa66adceaec914ac09c78b5ab9504b0f6baf))


### Miscellaneous

* **deps:** Bump ws from 8.18.0 to 8.21.0 ([#3315](https://github.com/monetr/monetr/issues/3315)) ([d72a190](https://github.com/monetr/monetr/commit/d72a19071b098ea5d5b886a2c7d565ed6c83e246))


### Refactor

* **api:** Deprecate ReCAPTCHA ([#3198](https://github.com/monetr/monetr/issues/3198)) ([c9b8e6b](https://github.com/monetr/monetr/commit/c9b8e6b6ec2e6720f0ba13fcbfc3e626056a708c))


### Documentation

* Fixing ReCAPTCHA documentation page formatting ([eca7880](https://github.com/monetr/monetr/commit/eca78806a9549a2df290361ceee2890fab7eec54))

## [1.14.3](https://github.com/monetr/monetr/compare/v1.14.2...v1.14.3) (2026-06-15)


### Dependencies

* **api:** update golang.org/x to v0.46.0 ([#3291](https://github.com/monetr/monetr/issues/3291)) ([47200ee](https://github.com/monetr/monetr/commit/47200eedab039753cad93e4f192bb1a2aa07b1d8))
* **containers:** update golang to v1.26.4 ([#3297](https://github.com/monetr/monetr/issues/3297)) ([1aa2d45](https://github.com/monetr/monetr/commit/1aa2d456f34ac8138cb961b1770b81047c6d3f66))
* **renovate:** update golang to v1.26.4 ([#3293](https://github.com/monetr/monetr/issues/3293)) ([277c1ed](https://github.com/monetr/monetr/commit/277c1ed7e96ca09ed5200996055ce50e016b8d78))
* **ui:** update dependency @monetr/notify to v1.0.6 ([#3303](https://github.com/monetr/monetr/issues/3303)) ([ca115ee](https://github.com/monetr/monetr/commit/ca115eebc889efff9e0d04ab4113e9ab787c37ab))
* **ui:** update dependency @monetr/vaul to v1.2.6 ([#3304](https://github.com/monetr/monetr/issues/3304)) ([44b032b](https://github.com/monetr/monetr/commit/44b032b779648e1ef2883cb828872851dfd5d161))
* **ui:** update dependency date-fns to v4.4.0 ([#3285](https://github.com/monetr/monetr/issues/3285)) ([3ce14b9](https://github.com/monetr/monetr/commit/3ce14b9247cdabf2dd6eac5df665e86d9a84cdc0))
* **ui:** update dependency downshift to v9.3.4 ([#3288](https://github.com/monetr/monetr/issues/3288)) ([513ee87](https://github.com/monetr/monetr/commit/513ee874bd04e266c9f164fbbb3faed6f73e6743))
* **ui:** update dependency downshift to v9.3.6 ([#3300](https://github.com/monetr/monetr/issues/3300)) ([9f65d6f](https://github.com/monetr/monetr/commit/9f65d6fc2b88f05528f8b18410daf2a33442531d))
* **ui:** update dependency hast-util-from-html to v2.0.3 ([#3310](https://github.com/monetr/monetr/issues/3310)) ([8062f0d](https://github.com/monetr/monetr/commit/8062f0dea6b66bddb975ac8a3aa7b92745fa69d4))
* **ui:** update radix-ui-primitives monorepo ([#3308](https://github.com/monetr/monetr/issues/3308)) ([3e5f0d4](https://github.com/monetr/monetr/commit/3e5f0d4d65a94a37d9c9aff18da60025cda791a7))
* **ui:** update react monorepo ([#3305](https://github.com/monetr/monetr/issues/3305)) ([2c3f81f](https://github.com/monetr/monetr/commit/2c3f81fce72f9cfb62f25bf6c7fde3943eefed95))
* **ui:** update react monorepo to v18.3.30 ([#3292](https://github.com/monetr/monetr/issues/3292)) ([a08ce73](https://github.com/monetr/monetr/commit/a08ce73467c25d94208fce57489319049bdfcc6c))
* **ui:** update react monorepo to v19.2.17 ([#3306](https://github.com/monetr/monetr/issues/3306)) ([f87571b](https://github.com/monetr/monetr/commit/f87571b895d0ce007c6a88fabed3b2a688065523))
* **ui:** update rsbuild ([#3286](https://github.com/monetr/monetr/issues/3286)) ([eee6fa5](https://github.com/monetr/monetr/commit/eee6fa5c5c50670a44bc28887f7fbc283850e790))
* **ui:** update rstest to v0.10.3 ([#3284](https://github.com/monetr/monetr/issues/3284)) ([a819735](https://github.com/monetr/monetr/commit/a819735c0f6e9634629717760fe14655c1f27700))
* **ui:** update sass to v1.5.3 ([#3287](https://github.com/monetr/monetr/issues/3287)) ([015a425](https://github.com/monetr/monetr/commit/015a4251962715f683142e7db057c79a179c8e39))
* **ui:** update shiki monorepo to v4.2.0 ([#3298](https://github.com/monetr/monetr/issues/3298)) ([e016389](https://github.com/monetr/monetr/commit/e01638929236c44c86b5fe9a52465015bbc86b1a))
* **ui:** update tanstack-query monorepo to v5.101.0 ([#3296](https://github.com/monetr/monetr/issues/3296)) ([0074e2f](https://github.com/monetr/monetr/commit/0074e2f910625bf12384110bfce4d319d9926317))


### Bug Fixes

* **api:** Bank account schema validation at creation ([e10b248](https://github.com/monetr/monetr/commit/e10b248066b99e31a76db7cd807ece81dd598a57))
* **api:** Don't allow blank funding shcedule names ([4510658](https://github.com/monetr/monetr/commit/4510658a1734a0b2e9ee3db448dc8826dd195bd6))
* **api:** Fixed forgot password spam vector ([e4f0a37](https://github.com/monetr/monetr/commit/e4f0a37fffb3b408356c421a0a13883068333a01))
* **api:** Fixing some RRules allowing invalid by rules ([3f0a70e](https://github.com/monetr/monetr/commit/3f0a70ecb9fcad327bfc1e08f4d6be5f118cac31))
* **api:** Improving bank account API schema validation ([c7a1984](https://github.com/monetr/monetr/commit/c7a19843c30e5589020bd8c707ba88ee915b0325))
* **api:** Improving Lunch Flow API endpoints ([1cd072c](https://github.com/monetr/monetr/commit/1cd072c700a4fe95f7a1fb219bf246d4952786d7))
* **ui:** Handle 429 response codes for registration too ([981c086](https://github.com/monetr/monetr/commit/981c086f39c2b2d13e713ddf159856a0e2cc3ea7))
* **ui:** Handle 429 too many requests on use login ([c806d93](https://github.com/monetr/monetr/commit/c806d93c22ef695a656b2eed08f325259adba0b3))


### Refactor

* **api:** Adding PATCH endpoint for transactions ([c80f526](https://github.com/monetr/monetr/commit/c80f5265e508581bc1abb5fb26e1f996b240caa0))
* **api:** Deprecate the PUT funding schedules API endpoint ([68ca0cb](https://github.com/monetr/monetr/commit/68ca0cb2aa870601dea65b124c7edf8507b8df74))
* **api:** Improving API around lunch flow links schema validation ([7f3d7b9](https://github.com/monetr/monetr/commit/7f3d7b9bf6f7dce8ba127b4a57e4ee7aff53fae8))
* **docs:** Redesigning documentation site ([#3307](https://github.com/monetr/monetr/issues/3307)) ([25d597f](https://github.com/monetr/monetr/commit/25d597fe7b635fc583ae36493b2e3ac8a769dc9f))
* Migrating to react 19 ([#3289](https://github.com/monetr/monetr/issues/3289)) ([5580929](https://github.com/monetr/monetr/commit/55809297b68ecdc0263f4459816be518a9aeacc6))
* **ui:** Migrating to typescript v6 ([#3272](https://github.com/monetr/monetr/issues/3272)) ([70ae62e](https://github.com/monetr/monetr/commit/70ae62ef34914a53fff81f9a670952845f5b3b2f))

## [1.14.2](https://github.com/monetr/monetr/compare/v1.14.1...v1.14.2) (2026-06-08)


### Dependencies

* Actaully remove postcss ([9b9d934](https://github.com/monetr/monetr/commit/9b9d93460e55594ae4f81769b8d3d0ef45c71894))
* **api:** update golang.org/x ([#3256](https://github.com/monetr/monetr/issues/3256)) ([6302df5](https://github.com/monetr/monetr/commit/6302df5f96e94a92ac73fa6e3fd00fc6fd63f044))
* **api:** update module github.com/go-pg/pg/v10 to v10.15.1 ([#3266](https://github.com/monetr/monetr/issues/3266)) ([080ed08](https://github.com/monetr/monetr/commit/080ed085efdcbfa8fc36ca8aba7ad7489ae09c3e))
* **api:** update module github.com/monetr/validation to v1.0.6 ([#3227](https://github.com/monetr/monetr/issues/3227)) ([a318b0c](https://github.com/monetr/monetr/commit/a318b0cbef42627ec972a12381d170f439ba35c0))
* **renovate:** update dependency @biomejs/biome to v2.4.16 ([#3278](https://github.com/monetr/monetr/issues/3278)) ([c55f085](https://github.com/monetr/monetr/commit/c55f0857a4970de0e31df3550a3d6878ee62d231))
* **ui:** update dependency @date-fns/tz to v1.5.0 ([#3257](https://github.com/monetr/monetr/issues/3257)) ([2b2555e](https://github.com/monetr/monetr/commit/2b2555e14c75053c52e6f2a5659b15dc2b125a28))
* **ui:** update dependency @monetr/notify to v1.0.5 ([#3242](https://github.com/monetr/monetr/issues/3242)) ([b51ee7d](https://github.com/monetr/monetr/commit/b51ee7dd196fd809b8f030affb0d8c7bfa0a3990))
* **ui:** update dependency @monetr/vaul to v1.2.5 ([#3243](https://github.com/monetr/monetr/issues/3243)) ([f57d859](https://github.com/monetr/monetr/commit/f57d8595759d04cf5d29e7111f2c1f1a696b8968))
* **ui:** update dependency @rsbuild/core to v2.0.6 ([#3232](https://github.com/monetr/monetr/issues/3232)) ([521b754](https://github.com/monetr/monetr/commit/521b7544a31d0f6219d796d491e22971bc1c0886))
* **ui:** update dependency @shikijs/transformers to v4.1.0 ([#3248](https://github.com/monetr/monetr/issues/3248)) ([78b40e3](https://github.com/monetr/monetr/commit/78b40e300741a737f1cd82543e5e6f3412ac349a))
* **ui:** update dependency @tanstack/react-query to v5.100.11 ([#3247](https://github.com/monetr/monetr/issues/3247)) ([5197679](https://github.com/monetr/monetr/commit/51976795fd4c1110c940f860046850f8fdcbc17d))
* **ui:** update dependency @tanstack/react-query to v5.100.14 ([#3261](https://github.com/monetr/monetr/issues/3261)) ([0feeb82](https://github.com/monetr/monetr/commit/0feeb82d7f12dd7a96386c9c3d8df66a77180d77))
* **ui:** update dependency @types/react to v18.3.29 ([#3251](https://github.com/monetr/monetr/issues/3251)) ([4d78228](https://github.com/monetr/monetr/commit/4d78228127497438ed4620e59ca996c3c1b209c4))
* **ui:** update dependency date-fns to v4.2.1 ([#3246](https://github.com/monetr/monetr/issues/3246)) ([7b8bd3b](https://github.com/monetr/monetr/commit/7b8bd3b6c9192cffc9a9482cebb3f78e3892214d))
* **ui:** update dependency date-fns to v4.3.0 ([#3271](https://github.com/monetr/monetr/issues/3271)) ([17c26af](https://github.com/monetr/monetr/commit/17c26afbb66a2b813e6a287d1a01beff7309b19f))
* **ui:** update dependency downshift to v9.3.3 ([#3245](https://github.com/monetr/monetr/issues/3245)) ([66f7575](https://github.com/monetr/monetr/commit/66f7575a1fc000e824a3528a70a0035503a7ca7f))
* **ui:** update dependency katex to v0.16.46 ([#3236](https://github.com/monetr/monetr/issues/3236)) ([6cb91a1](https://github.com/monetr/monetr/commit/6cb91a10983ae0eb6f166e6e20bead0dd6ea45d6))
* **ui:** update dependency katex to v0.16.47 ([#3244](https://github.com/monetr/monetr/issues/3244)) ([5db03ad](https://github.com/monetr/monetr/commit/5db03adde53ec517c5e0312bb6708b700ebb9280))
* **ui:** update dependency katex to v0.17.0 ([#3259](https://github.com/monetr/monetr/issues/3259)) ([6df2683](https://github.com/monetr/monetr/commit/6df2683c59b739fe644588b154fd60f4afccae84))
* **ui:** update dependency lucide-react to v1.16.0 ([#3237](https://github.com/monetr/monetr/issues/3237)) ([5495f90](https://github.com/monetr/monetr/commit/5495f9076c73e414649c7a3d392bca0ce9fedb58))
* **ui:** update dependency react-day-picker to v10.0.1 ([#3239](https://github.com/monetr/monetr/issues/3239)) ([ab2e549](https://github.com/monetr/monetr/commit/ab2e54962395cbbb963d133b1ac1b1359c27387d))
* **ui:** update dependency wouter to v3.10.0 ([#3255](https://github.com/monetr/monetr/issues/3255)) ([4c20542](https://github.com/monetr/monetr/commit/4c205423ddece34fa7173b03c7942e9cb0c7355a))
* **ui:** update lucide monorepo to v1.17.0 ([#3283](https://github.com/monetr/monetr/issues/3283)) ([e1c8c07](https://github.com/monetr/monetr/commit/e1c8c0720b78f902e29b23ecd9ea4ae1985948e8))
* **ui:** update pnpm to v10.34.0 ([#3280](https://github.com/monetr/monetr/issues/3280)) ([e159e3a](https://github.com/monetr/monetr/commit/e159e3a3dc1ca193b794bca271a006658a69708b))
* **ui:** update pnpm to v10.34.1 ([#3281](https://github.com/monetr/monetr/issues/3281)) ([0215431](https://github.com/monetr/monetr/commit/0215431534e4a212ee2e7ca464925a23dea3b4ee))
* **ui:** update rsbuild ([#3254](https://github.com/monetr/monetr/issues/3254)) ([7961259](https://github.com/monetr/monetr/commit/7961259e2c013ee41f809aed1d7cd964722a9f45))
* **ui:** update rsbuild ([#3282](https://github.com/monetr/monetr/issues/3282)) ([19962f3](https://github.com/monetr/monetr/commit/19962f30f758d3bbe1420141c0d5c90ae0d83c90))
* **ui:** update rsbuild to v1.2.0 ([#3277](https://github.com/monetr/monetr/issues/3277)) ([24dc950](https://github.com/monetr/monetr/commit/24dc950e591d54392ec3e983079258bdd9fcf525))
* **ui:** update rspress to v2.0.12 ([#3250](https://github.com/monetr/monetr/issues/3250)) ([f5cc449](https://github.com/monetr/monetr/commit/f5cc4492df7146140ae223b363d88f36f8d7f2eb))
* **ui:** update rspress to v2.0.13 ([#3274](https://github.com/monetr/monetr/issues/3274)) ([5159c83](https://github.com/monetr/monetr/commit/5159c8342406fb59473efd514382327a68c7f9bd))
* **ui:** update rstest to v0.10.0 ([#3240](https://github.com/monetr/monetr/issues/3240)) ([2693da7](https://github.com/monetr/monetr/commit/2693da7df62796bce0e2d4a1b746de606f23cd6a))
* **ui:** update rstest to v0.10.1 ([#3252](https://github.com/monetr/monetr/issues/3252)) ([00eb8b9](https://github.com/monetr/monetr/commit/00eb8b94799ebbed9091a07c0ebf422de689a3d4))
* **ui:** update rstest to v0.10.2 ([#3264](https://github.com/monetr/monetr/issues/3264)) ([de37631](https://github.com/monetr/monetr/commit/de37631b5d02c0728e8ef8c263771e367a38915c))
* **ui:** update sass to v1.100.0 ([#3258](https://github.com/monetr/monetr/issues/3258)) ([b2b338c](https://github.com/monetr/monetr/commit/b2b338c8117592bd0111fc1cdb514a55bea6f708))


### Bug Fixes

* **api:** Fixing default lunch flow api URL ([fd2b6b0](https://github.com/monetr/monetr/commit/fd2b6b0b767288185c4238f947ec9690ea7a2d0f))
* **build:** Fixing container buildtype inference ([90f5938](https://github.com/monetr/monetr/commit/90f5938ec9e05a9c4cd09dcf0609a65c3f74ed38))
* **ui:** Fixed mobile styles for budget sidebar ([12ff294](https://github.com/monetr/monetr/commit/12ff2949f3ecc5611a54dcc1376b3ec31d9257e2))
* **ui:** Fixing disabled destructive button styles ([8a8d7d0](https://github.com/monetr/monetr/commit/8a8d7d0b7ccc33fb9992d73b562a8a8ae79bbc1e))
* **ui:** Fixing free-to-use mobile text again ([984d84e](https://github.com/monetr/monetr/commit/984d84e0a9241113b54947cda0d3d6e7377af94c))
* **ui:** Fixing free-to-use mobile UI issue ([5ff431d](https://github.com/monetr/monetr/commit/5ff431d0a4b7cde0d5320521e94601cd5ddc8361)), closes [#3263](https://github.com/monetr/monetr/issues/3263)


### Miscellaneous

* Fixing github action dependency tags ([07bb370](https://github.com/monetr/monetr/commit/07bb370c18216ded1e7d423c4172f85f966af87a))


### Refactor

* **api:** Improving transaction validation ([#3268](https://github.com/monetr/monetr/issues/3268)) ([95267f6](https://github.com/monetr/monetr/commit/95267f60664c048c420d8527ff2b945c62b6ed05))
* **api:** Self-managed database migrations ([#3234](https://github.com/monetr/monetr/issues/3234)) ([ba3dcb5](https://github.com/monetr/monetr/commit/ba3dcb5bf369225ab95e312c684c1341d02c2107))
* **ui:** Complete migration to scss ([#3260](https://github.com/monetr/monetr/issues/3260)) ([17a543c](https://github.com/monetr/monetr/commit/17a543c20924bca1b53d3c560edab8774c18ecdc))
* **ui:** Improve spending dropdown UX ([bf15858](https://github.com/monetr/monetr/commit/bf1585884ae352af2304aad6340efdd38c423420))
* **ui:** More scss module migrations ([#3238](https://github.com/monetr/monetr/issues/3238)) ([6ebf230](https://github.com/monetr/monetr/commit/6ebf230fd3adbb8c17b3a0dfb0b40605dd266759))
* **ui:** Moving action buttons on expense details page ([ce06130](https://github.com/monetr/monetr/commit/ce061304ee8c1de798f9ea6ab927aba8605462cd))
* **ui:** Moving switch card into its own component ([8a8d7d0](https://github.com/monetr/monetr/commit/8a8d7d0b7ccc33fb9992d73b562a8a8ae79bbc1e))
* **ui:** Tweaking transaction detail page layout slightly ([8a8d7d0](https://github.com/monetr/monetr/commit/8a8d7d0b7ccc33fb9992d73b562a8a8ae79bbc1e))

## [1.14.1](https://github.com/monetr/monetr/compare/v1.14.0...v1.14.1) (2026-05-19)


### Dependencies

* **api:** update aws ([#3224](https://github.com/monetr/monetr/issues/3224)) ([d795adc](https://github.com/monetr/monetr/commit/d795adca986ae3fc983f925d438a0eae94000812))
* **api:** update golang.org/x ([#3210](https://github.com/monetr/monetr/issues/3210)) ([3318de8](https://github.com/monetr/monetr/commit/3318de803ad602f0b4ff18aaf0cbf8a803a265a7))
* **api:** update module github.com/alicebob/miniredis/v2 to v2.38.0 ([#3229](https://github.com/monetr/monetr/issues/3229)) ([061f2b6](https://github.com/monetr/monetr/commit/061f2b66e289beb3c9d0eb363fc33c7bb3f50df5))
* **api:** update module github.com/plaid/plaid-go/v41 to v42 ([#3075](https://github.com/monetr/monetr/issues/3075)) ([10c41d6](https://github.com/monetr/monetr/commit/10c41d65efa70f1e359c9802b7deb89cfb134a6a))
* **api:** update module github.com/wneessen/go-mail to v0.7.3 ([#3230](https://github.com/monetr/monetr/issues/3230)) ([38d5280](https://github.com/monetr/monetr/commit/38d5280e147bfe9503496e6587f5fa41d6390c17))
* **api:** update module golang.org/x/text to v0.37.0 ([#3209](https://github.com/monetr/monetr/issues/3209)) ([680ad4c](https://github.com/monetr/monetr/commit/680ad4c3b913121e6a3bf7ed92a034e4cf834ede))
* **containers:** update golang docker tag to v1.26.3 ([#3204](https://github.com/monetr/monetr/issues/3204)) ([45fafd0](https://github.com/monetr/monetr/commit/45fafd05b5f213fabd214c0c93612df49e28e1c2))
* **renovate:** update codecov/codecov-action action to v6.0.1 ([#3219](https://github.com/monetr/monetr/issues/3219)) ([2a887a1](https://github.com/monetr/monetr/commit/2a887a1d0ac0191456f74c88e392cada928ac495))
* **renovate:** update codecov/codecov-action digest to e79a696 ([#3217](https://github.com/monetr/monetr/issues/3217)) ([db55358](https://github.com/monetr/monetr/commit/db553588b4b8ba8cf0e35683236d29de3253d55f))
* **renovate:** update dependency @biomejs/biome to v2.4.15 ([#3212](https://github.com/monetr/monetr/issues/3212)) ([d49436f](https://github.com/monetr/monetr/commit/d49436f4aae3e53bbf24378da321aa0a521e3a35))
* **renovate:** update dependency go to v1.26.3 ([#3201](https://github.com/monetr/monetr/issues/3201)) ([6a3b442](https://github.com/monetr/monetr/commit/6a3b44266d95b283c82dcc008fbf9edce67d8e5a))
* **renovate:** update github/codeql-action action to v4.35.4 ([#3206](https://github.com/monetr/monetr/issues/3206)) ([3d823c2](https://github.com/monetr/monetr/commit/3d823c2d534cc2fbedf242d8a232fef5ab3d6ddc))
* **renovate:** update github/codeql-action action to v4.35.5 ([#3220](https://github.com/monetr/monetr/issues/3220)) ([2a29155](https://github.com/monetr/monetr/commit/2a2915569550b68aded46897c0759c98835be12c))
* **renovate:** update sigstore/cosign-installer action to v4.1.2 ([#3202](https://github.com/monetr/monetr/issues/3202)) ([69ecf8c](https://github.com/monetr/monetr/commit/69ecf8c0c54719f6dc72168ee87eded7dd893e6c))
* **ui:** update dependency @monetr/notify to v1.0.4 ([#3223](https://github.com/monetr/monetr/issues/3223)) ([c731be4](https://github.com/monetr/monetr/commit/c731be43ca63a3b9c4aa9415347f3396f8e583e9))
* **ui:** update dependency @monetr/vaul to v1.2.4 ([#3225](https://github.com/monetr/monetr/issues/3225)) ([4833352](https://github.com/monetr/monetr/commit/48333524833df79c332b968d841ba9d7cf87abc9))
* **ui:** update dependency @rsbuild/core to v2.0.5 ([#3203](https://github.com/monetr/monetr/issues/3203)) ([945777f](https://github.com/monetr/monetr/commit/945777fb49ca6feacbc357b994dd1ac0ffddcebf))
* **ui:** update dependency @tanstack/react-query to v5.100.10 ([#3216](https://github.com/monetr/monetr/issues/3216)) ([ed0c411](https://github.com/monetr/monetr/commit/ed0c411f6e76d1aafa2ea13af09b6311903af8f4))
* **ui:** update dependency cssnano to v7.1.9 ([#3199](https://github.com/monetr/monetr/issues/3199)) ([8ef8159](https://github.com/monetr/monetr/commit/8ef8159a6dfa3ead43ccecc6854be9be26cb510b))
* **ui:** update dependency react-day-picker to v10 ([#3208](https://github.com/monetr/monetr/issues/3208)) ([eaf599b](https://github.com/monetr/monetr/commit/eaf599bdb85c0589530e01969adc23b46c468bdb))
* **ui:** update rsbuild to v2.0.3 ([#3228](https://github.com/monetr/monetr/issues/3228)) ([2f6b6bd](https://github.com/monetr/monetr/commit/2f6b6bdd8c5953ba535f172a099497f9fcbb376d))
* **ui:** update rspress to v2.0.11 ([#3226](https://github.com/monetr/monetr/issues/3226)) ([607745b](https://github.com/monetr/monetr/commit/607745bbbd1171032c4721837a70c4d3f24dde30))
* **ui:** update sentry-javascript monorepo to v10.52.0 ([#3205](https://github.com/monetr/monetr/issues/3205)) ([277e383](https://github.com/monetr/monetr/commit/277e38350a87c310e6a1aeb718c519df19ce9b68))
* **ui:** update sentry-javascript monorepo to v10.53.1 ([#3231](https://github.com/monetr/monetr/issues/3231)) ([e63e925](https://github.com/monetr/monetr/commit/e63e925a266fe5d5906fc7e2b5258cd53f03d86b))


### Bug Fixes

* **build:** Fix warnings for attestation metadata on release. ([ab245a9](https://github.com/monetr/monetr/commit/ab245a901970961cd8fbd1d530749dc251990afd))
* **build:** Fixing more dependency issues ([cedf0c1](https://github.com/monetr/monetr/commit/cedf0c1f3831a2f3be605cfff57f7ca5a61b248f))
* **build:** Fixing pnpm package trust ([ffa62a4](https://github.com/monetr/monetr/commit/ffa62a48611486ee09f995eecfbe40fc553336fb))
* **email:** Fixing message in trial expiry email ([b6df2d4](https://github.com/monetr/monetr/commit/b6df2d4595b1223d92489180b3f5852550944930))
* Exclude monetr internal packages from minimum release age ([#3221](https://github.com/monetr/monetr/issues/3221)) ([05c50e9](https://github.com/monetr/monetr/commit/05c50e9bf007dc5ac4b2ba6ff7c0694f51872748))
* Fixing last dependency issues ([18563ee](https://github.com/monetr/monetr/commit/18563eec53d16ac90d58a3a0d85df9a0a14d1685))
* **renovate:** Fixing renovate config ([808c443](https://github.com/monetr/monetr/commit/808c4430d0d281f54ad3ba105fcef4e006baa8bc))
* **renovate:** Update golang import paths during update ([63db61c](https://github.com/monetr/monetr/commit/63db61ca4c7ffd8548dcffe66561e9153a1bb62d))
* **test:** Fixing flakey background queue test ([28f375f](https://github.com/monetr/monetr/commit/28f375f1560db4262f71a020ab8175ea2160232f))
* **ui:** Enforce even more strict policies for dependencies ([743ec35](https://github.com/monetr/monetr/commit/743ec352dd09362b3912ff75f057ec8a60142417))
* **ui:** Fix padding on expense page empty state ([63baa1a](https://github.com/monetr/monetr/commit/63baa1abea8a77a60f760cffcd9d51cc44b3fe66))


### Miscellaneous

* Group rspress updates together ([6bf1563](https://github.com/monetr/monetr/commit/6bf1563a71f4361295212a0745db94a28cd2026d))
* Tweaking renovate commit message config ([fd9528d](https://github.com/monetr/monetr/commit/fd9528d6a81d7364931fce1a2a8bfd8bb0df9172))


### Refactor

* **ui:** Migrate away from notistack ([92da5a4](https://github.com/monetr/monetr/commit/92da5a4fceae76d6de261189b12ec6cab43535a1))
* **ui:** Migrating dialog to be scss modules ([e1819dd](https://github.com/monetr/monetr/commit/e1819dd4e1ab86a9e85effc7c16ece7bb7595317))
* **ui:** Migrating from react-router to wouter ([#3207](https://github.com/monetr/monetr/issues/3207)) ([4406b79](https://github.com/monetr/monetr/commit/4406b79ea7ea4afc67248449c4ab94c8a0472d51))
* **ui:** More migrations from tailwind to scss modules ([eb37900](https://github.com/monetr/monetr/commit/eb37900002e01682e0b36bc7e9a5c9eb5925accb))
* **ui:** More SCSS module migrations from tailwind ([#3211](https://github.com/monetr/monetr/issues/3211)) ([3f72771](https://github.com/monetr/monetr/commit/3f7277114353f659710e6847d243f19a9e9fb212))
* **ui:** More tailwindcss to scss module migrations ([7f98ec7](https://github.com/monetr/monetr/commit/7f98ec70bf396e0e1caf7bde7f507906265276c0))


### Documentation

* Adding an RSS feed for the blog ([09cbf36](https://github.com/monetr/monetr/commit/09cbf367d5432b9fe00c9409bfac7dfbf95dc0e8))
* Fixing .well-known website dir ([#3218](https://github.com/monetr/monetr/issues/3218)) ([a6b90de](https://github.com/monetr/monetr/commit/a6b90de00c979f410e38755e51a334434dc4bff0))
* Fixing issue with trailing slash on documentation intro ([f10b601](https://github.com/monetr/monetr/commit/f10b6017b2b9e024821575ecf1e1c9df5d21401e))
* Fixing trailing slash google search console issue ([51e912e](https://github.com/monetr/monetr/commit/51e912eed4cddf634f47a4d3293d9ddc6a1b9f34))
* Updating ReCAPTCHA deprecation timeline ([80b7009](https://github.com/monetr/monetr/commit/80b700919b1210a2a081271887dd0a68466edaff))


### Build Automation

* Do not use cache on release pipeline ([1bc57be](https://github.com/monetr/monetr/commit/1bc57bed8256dbaaf66ded2fc4bec6abd7f48a4f))
* Hardening CI/CD pipelines ([#3200](https://github.com/monetr/monetr/issues/3200)) ([1192690](https://github.com/monetr/monetr/commit/11926906cfef758868f9d4ddc91b7b58139e838e))
* **release:** Fixing release please issues ([155ced2](https://github.com/monetr/monetr/commit/155ced2cb602a2dcf1fd256826b1bfa4072f550e))

## [1.14.0](https://github.com/monetr/monetr/compare/v1.13.4...v1.14.0) (2026-05-09)


### Features

* **api:** Adding strict transport security headers ([abf3ac4](https://github.com/monetr/monetr/commit/abf3ac4a8794326c834ab2c26697a4c6468e97f8))
* **api:** Adding support for `.qbo` files ([dada9a8](https://github.com/monetr/monetr/commit/dada9a860987266b903304c4aa23abbac369ff57)), closes [#3130](https://github.com/monetr/monetr/issues/3130)
* **build:** Container signing ([#3173](https://github.com/monetr/monetr/issues/3173)) ([9bccc2e](https://github.com/monetr/monetr/commit/9bccc2ef637ed101d183e6fb2a96100839285a71))
* **cmd:** Adding password reset command line ([c0ba8ea](https://github.com/monetr/monetr/commit/c0ba8eae7e7d3d1eaa7825a307cbe81e13877b70)), closes [#1969](https://github.com/monetr/monetr/issues/1969)


### Dependencies

* **api:** update module golang.org/x/sys to v0.44.0 ([#3192](https://github.com/monetr/monetr/issues/3192)) ([2a8471d](https://github.com/monetr/monetr/commit/2a8471d5a4f33d9ce6322c49c601f1c86e4e18be))
* **renovate:** pin dependencies ([#3177](https://github.com/monetr/monetr/issues/3177)) ([7eace0c](https://github.com/monetr/monetr/commit/7eace0cadd49afed4b547829975f18008544ef8b))
* **renovate:** update actions/attest-build-provenance action to v4 ([#3175](https://github.com/monetr/monetr/issues/3175)) ([5735326](https://github.com/monetr/monetr/commit/5735326a82e20128ad7137022a0cf3e5c490721e))
* **renovate:** update actions/cache action to v5.0.5 ([#3178](https://github.com/monetr/monetr/issues/3178)) ([2f03105](https://github.com/monetr/monetr/commit/2f031054386f1cd293a4af675dffe5f70be2c037))
* **renovate:** update actions/checkout action to v6.0.2 ([#3179](https://github.com/monetr/monetr/issues/3179)) ([81bf7f3](https://github.com/monetr/monetr/commit/81bf7f330729f3334f85e6cb369b167aaa20a30b))
* **renovate:** update actions/download-artifact action to v8.0.1 ([#3180](https://github.com/monetr/monetr/issues/3180)) ([a5e5944](https://github.com/monetr/monetr/commit/a5e5944909a8241f32b891009443c4ff9df32992))
* **renovate:** update actions/upload-artifact action to v7.0.1 ([#3181](https://github.com/monetr/monetr/issues/3181)) ([6fbf2ae](https://github.com/monetr/monetr/commit/6fbf2ae1cb454eeddb9ab01935b33a70d5982226))
* **renovate:** update chrnorm/deployment-action action to v2.0.8 ([#3182](https://github.com/monetr/monetr/issues/3182)) ([eba1a74](https://github.com/monetr/monetr/commit/eba1a7410f8f46a781c1a2e53df3857847dedef6))
* **renovate:** update codecov/test-results-action action to v1.2.1 ([#3183](https://github.com/monetr/monetr/issues/3183)) ([fd9c228](https://github.com/monetr/monetr/commit/fd9c228354c5b6ce2e5ff56e13782baafb0a19e6))
* **renovate:** update docker/login-action action to v4.1.0 ([#3184](https://github.com/monetr/monetr/issues/3184)) ([e370eae](https://github.com/monetr/monetr/commit/e370eae12609f38b98d57d264c594389c10ebd3b))
* **renovate:** update getsentry/action-release action to v3.6.0 ([#3185](https://github.com/monetr/monetr/issues/3185)) ([2da6471](https://github.com/monetr/monetr/commit/2da6471b33e51b888bb542413c0c0488969ad098))
* **renovate:** update github/codeql-action action to v4.35.2 ([#3186](https://github.com/monetr/monetr/issues/3186)) ([9238915](https://github.com/monetr/monetr/commit/923891596180332a64c81f6de1975482ebe9fb93))
* **renovate:** update github/codeql-action action to v4.35.3 ([#3194](https://github.com/monetr/monetr/issues/3194)) ([45bf45c](https://github.com/monetr/monetr/commit/45bf45ce4d7dc4b2aa60f915611868125d784db5))
* **renovate:** update googlecloudplatform/release-please-action action to v3.7.13 ([#3187](https://github.com/monetr/monetr/issues/3187)) ([32c90ef](https://github.com/monetr/monetr/commit/32c90ef63605c3f2630264d61f895a53ce58df1a))
* **renovate:** update registry docker tag to v3 ([#3176](https://github.com/monetr/monetr/issues/3176)) ([a89e51f](https://github.com/monetr/monetr/commit/a89e51fe11a0f50fb698286bc9bc1518b0ce09d5))
* **renovate:** update sigstore/cosign-installer action to v3.10.1 ([#3188](https://github.com/monetr/monetr/issues/3188)) ([e145c27](https://github.com/monetr/monetr/commit/e145c27868f46877a00e77eb4cfc43fc009f5cab))
* **renovate:** update sigstore/cosign-installer action to v4 ([#3189](https://github.com/monetr/monetr/issues/3189)) ([7b114fe](https://github.com/monetr/monetr/commit/7b114fe0ae16817f4011b213b21743d43bf880e0))
* **ui:** update dependency @types/react to v18.3.28 ([#2841](https://github.com/monetr/monetr/issues/2841)) ([ec1fb28](https://github.com/monetr/monetr/commit/ec1fb28e1a82b36698a5dfdd622bcd372dbd430f))
* **ui:** update dependency autoprefixer to v10.5.0 ([#3114](https://github.com/monetr/monetr/issues/3114)) ([602ba9e](https://github.com/monetr/monetr/commit/602ba9e477e2180a48252238743db7376f70329d))
* **ui:** update dependency cssnano to v7.1.7 ([#2994](https://github.com/monetr/monetr/issues/2994)) ([18139c0](https://github.com/monetr/monetr/commit/18139c02cd9e915731398e1089b35cda01526215))
* **ui:** update dependency cssnano to v7.1.8 ([#3195](https://github.com/monetr/monetr/issues/3195)) ([f39707a](https://github.com/monetr/monetr/commit/f39707a99758e18a7ac4d7e11a48f41495dcf687))


### Bug Fixes

* **api:** Fixing flakey spending timing tests ([#3190](https://github.com/monetr/monetr/issues/3190)) ([69b3c22](https://github.com/monetr/monetr/commit/69b3c2284aeda653d0993cbb451a4fa94c18b764)), closes [#1599](https://github.com/monetr/monetr/issues/1599)
* **api:** Fixing lunch flow data corruption bug ([4d9df9c](https://github.com/monetr/monetr/commit/4d9df9c10e8b55337c368319933f466b77c13dc5))
* **api:** Prevent Lunch Flow client from following bad redirects ([3934bb3](https://github.com/monetr/monetr/commit/3934bb32860d4cff2b565464528d546840e618cd))
* **build:** Fixing dumb attestation bug ([e6bc2d1](https://github.com/monetr/monetr/commit/e6bc2d129f247aee37c439a3feaec823814ac90d))
* **build:** Fixing signing container pipeline on main ([5b84e3b](https://github.com/monetr/monetr/commit/5b84e3ba6fe5689b6b4cfc5bb5bb80c7bb5929e5))
* **ui:** Fixed UI cache time issue ([13cfb79](https://github.com/monetr/monetr/commit/13cfb79b8cf4bb6a17222130afd29218ec9a0b09))


### Refactor

* **api:** Plaid link status is now a string instead of a number ([1c1c488](https://github.com/monetr/monetr/commit/1c1c488bb2ce10d272b80dabb5f77d4bbd33b764))
* **cmd:** Refactor password reset command ([95ad6a4](https://github.com/monetr/monetr/commit/95ad6a409102ace60a2f3fc8e6bc577da6f08352))
* **ui:** Migrate to forked vaul version ([31c3372](https://github.com/monetr/monetr/commit/31c3372701567816e4b1b32da832d798b312916e))
* Update renovate config ([4466f0c](https://github.com/monetr/monetr/commit/4466f0c36c9d47730f26f8e20f25bff0e4b9da78))


### Documentation

* Adding quay.io registry to docker documentation ([2d73115](https://github.com/monetr/monetr/commit/2d731151d26cefbed4531dbcac603ade6b543f09))
* **install:** Adding documentation on verifying container images ([91ce861](https://github.com/monetr/monetr/commit/91ce861fa29d7feb7257942ecbab049839483002))

## [1.13.4](https://github.com/monetr/monetr/compare/v1.13.3...v1.13.4) (2026-05-06)


### Dependencies

* **api:** update module github.com/fsnotify/fsnotify to v1.10.1 ([#3159](https://github.com/monetr/monetr/issues/3159)) ([f30a3e3](https://github.com/monetr/monetr/commit/f30a3e35ed3459c1b5c3a7380f2990fadc4c9e61))
* **api:** update module github.com/getsentry/sentry-go to v0.46.2 ([#3169](https://github.com/monetr/monetr/issues/3169)) ([2c295f4](https://github.com/monetr/monetr/commit/2c295f46c7bf01c0b9c9f85c2fcb476dd5c0a5ab))
* **ui:** update dependency postcss to v8.5.14 ([#2983](https://github.com/monetr/monetr/issues/2983)) ([760de57](https://github.com/monetr/monetr/commit/760de57f9b7adf0f38288fc0ad533e80bd979ff2))
* **ui:** update dependency satori to v0.26.0 ([#2998](https://github.com/monetr/monetr/issues/2998)) ([2fdb2c3](https://github.com/monetr/monetr/commit/2fdb2c351082b69fdb2da47ce05a777847b7869c))
* **ui:** update rsbuild ([#3171](https://github.com/monetr/monetr/issues/3171)) ([aa98a58](https://github.com/monetr/monetr/commit/aa98a588edd6cd5d052ad3cf61bc652320cfa8f9))


### Miscellaneous

* **build:** Push container images to quay.io as well ([8d33215](https://github.com/monetr/monetr/commit/8d3321571031fdd303e545986dfdb7f3a230a303))
* Updating readme ([1fa9bb6](https://github.com/monetr/monetr/commit/1fa9bb60505eb3195b240ffb0b8a50ca903725f0))


### Refactor

* **api:** Adding transaction import groundwork ([#3152](https://github.com/monetr/monetr/issues/3152)) ([7df0e86](https://github.com/monetr/monetr/commit/7df0e86d57217325fe383e452ffca5d56f49e0c6))


### Documentation

* Add storage configuration to related pages on uploads ([2dfb363](https://github.com/monetr/monetr/commit/2dfb3638aced2a99d76b02dfaec9fc14369a3db8))
* Adding asset verification signature ([d11f313](https://github.com/monetr/monetr/commit/d11f313b7fc4f9cbbc58d0f28a579bc5642e89cd))
* Adding Lunch Flow to getting started document ([ea63891](https://github.com/monetr/monetr/commit/ea638913b2078f166d390bad194e56e6d932e2ca))
* Logging documentation improvement + fixing bad link ([affdbc6](https://github.com/monetr/monetr/commit/affdbc647a6572b7def9fad7f2aa935a3d9e8316))

## [1.13.3](https://github.com/monetr/monetr/compare/v1.13.2...v1.13.3) (2026-05-03)


### Dependencies

* **ui:** update dependency @tanstack/react-query to v5.100.9 ([#3168](https://github.com/monetr/monetr/issues/3168)) ([a94b537](https://github.com/monetr/monetr/commit/a94b5370a3f5cac2801379d150cc3d2135a6287a))


### Bug Fixes

* **plaid:** Fixed plaid sync trampling custom names ([93463df](https://github.com/monetr/monetr/commit/93463df11fedcbad41a14b3cb9688556ca7fa76a)), closes [#3167](https://github.com/monetr/monetr/issues/3167)
* **test:** Reduce noise in frontend tests ([529e8fe](https://github.com/monetr/monetr/commit/529e8fe2af33f0d1d988afd3990581f7a77db777))
* **ui:** Fix some cancel buttons being treated as destructive ([04266b6](https://github.com/monetr/monetr/commit/04266b6131fd89fc8bd9eb83d83e3bbf64e197d0))
* **ui:** Fixed transfer modal cancel button being disabled ([e98e2ce](https://github.com/monetr/monetr/commit/e98e2ce7653b3b7a8f439464aa96c3e81486e621))


### Refactor

* **test:** Shorten really long test names ([ca712e7](https://github.com/monetr/monetr/commit/ca712e7b1f16e8335f521030502b10170bc0e456))

## [1.13.2](https://github.com/monetr/monetr/compare/v1.13.1...v1.13.2) (2026-05-02)


### Dependencies

* **api:** update module github.com/aws/smithy-go to v1.25.1 ([#3120](https://github.com/monetr/monetr/issues/3120)) ([b8dc6bd](https://github.com/monetr/monetr/commit/b8dc6bdd53175db798c9f9641e629cc84349b23c))
* **api:** update module github.com/getsentry/sentry-go to v0.46.0 ([#3142](https://github.com/monetr/monetr/issues/3142)) ([9a20c0a](https://github.com/monetr/monetr/commit/9a20c0a7909fa1ac3e6efe4dd6f7ccbfbf3763f6))
* **api:** update module github.com/getsentry/sentry-go to v0.46.1 ([#3153](https://github.com/monetr/monetr/issues/3153)) ([534d145](https://github.com/monetr/monetr/commit/534d14576a95179a04ccc7212d0c5caae72945e2))
* **api:** update module github.com/labstack/echo/v4 to v4.15.2 ([#3161](https://github.com/monetr/monetr/issues/3161)) ([dc028fb](https://github.com/monetr/monetr/commit/dc028fb8f85d805db21af311a2e1a2484a68a83c))
* **renovate:** update dependency @biomejs/biome to v2.4.14 ([#3162](https://github.com/monetr/monetr/issues/3162)) ([db1cf33](https://github.com/monetr/monetr/commit/db1cf3316484a3f7e0591ebd76a17e220d19c3ff))
* **ui:** update dependency @rsbuild/core to v2.0.2 ([#3147](https://github.com/monetr/monetr/issues/3147)) ([7cc4fd3](https://github.com/monetr/monetr/commit/7cc4fd34ff388b9725cc4067603e64675ea8bc02))
* **ui:** update dependency @rsbuild/plugin-sass to v1.5.2 ([#3149](https://github.com/monetr/monetr/issues/3149)) ([570fd98](https://github.com/monetr/monetr/commit/570fd9806c911cc3cdc82b7259556aa06b46edff))
* **ui:** update dependency @rspress/core to v2.0.10 ([#3151](https://github.com/monetr/monetr/issues/3151)) ([064bdf9](https://github.com/monetr/monetr/commit/064bdf981727a86a3d25977da82c5aa310f04b7c))
* **ui:** update dependency @rspress/plugin-sitemap to v2.0.10 ([#3154](https://github.com/monetr/monetr/issues/3154)) ([f39f972](https://github.com/monetr/monetr/commit/f39f972b419b1b486cbce394c78a20ff8b120533))
* **ui:** update dependency @rstest/core to v0.9.10 ([#3156](https://github.com/monetr/monetr/issues/3156)) ([fc4f4de](https://github.com/monetr/monetr/commit/fc4f4dec1bd10c935beeb033636d832cf190bcb3))
* **ui:** update dependency @sentry/utils to v8.55.2 ([#3150](https://github.com/monetr/monetr/issues/3150)) ([b2f5010](https://github.com/monetr/monetr/commit/b2f501005ac398a439bc8ae55fcbb2fe53938db5))
* **ui:** update dependency @tanstack/react-query to v5.100.5 ([#3143](https://github.com/monetr/monetr/issues/3143)) ([a2ba74c](https://github.com/monetr/monetr/commit/a2ba74c46c2f1b2f99b5b36368856c7ee4583c21))
* **ui:** update dependency @tanstack/react-query to v5.100.6 ([#3155](https://github.com/monetr/monetr/issues/3155)) ([cb8fde7](https://github.com/monetr/monetr/commit/cb8fde78e77d828e0e805a41c5a7244b347b0c85))
* **ui:** update dependency @tanstack/react-query to v5.100.8 ([#3163](https://github.com/monetr/monetr/issues/3163)) ([97451be](https://github.com/monetr/monetr/commit/97451be95c02e0c43fbbbbab7eb9a07f57ebc2af))
* **ui:** update dependency html-to-text to v10 ([#3165](https://github.com/monetr/monetr/issues/3165)) ([510e0ff](https://github.com/monetr/monetr/commit/510e0ff2557ff1033a4bc4b4b55714fad743ad89))
* **ui:** update dependency lucide-react to v1.11.0 ([#3144](https://github.com/monetr/monetr/issues/3144)) ([5233e5a](https://github.com/monetr/monetr/commit/5233e5a8adbf251684927f77527a531ae6bd3e2e))
* **ui:** update dependency lucide-react to v1.14.0 ([#3160](https://github.com/monetr/monetr/issues/3160)) ([a7db72c](https://github.com/monetr/monetr/commit/a7db72c14b1093c59432fab58393356ad34f4ac7))
* **ui:** update dependency react-qr-code to v2.0.21 ([#3157](https://github.com/monetr/monetr/issues/3157)) ([56be0c5](https://github.com/monetr/monetr/commit/56be0c5b42ccb269d71bcf00fcd66ad8eb3a5753))
* **ui:** update rsbuild ([#3158](https://github.com/monetr/monetr/issues/3158)) ([64d1702](https://github.com/monetr/monetr/commit/64d1702dbffb2129ea7a32f3d34ece8eb67f3c36))
* **ui:** update sentry-javascript monorepo to v10.51.0 ([#3164](https://github.com/monetr/monetr/issues/3164)) ([0ab74a8](https://github.com/monetr/monetr/commit/0ab74a861b0bbb5f2a6a086b2b2e1bc765fc0a0a))


### Bug Fixes

* **api:** Fixed incorrect logging around cron schedules ([3cc3e5f](https://github.com/monetr/monetr/commit/3cc3e5fa2ca1b5772b43218b1b64a422fde551e7)), closes [#3128](https://github.com/monetr/monetr/issues/3128)
* **build:** Fixing typecheck things + tailwind goofiness ([c9ff595](https://github.com/monetr/monetr/commit/c9ff59525920f7cd223bfad2baab8e9ebef56ce0))
* **build:** Fixing working directory for spellchecker ([85a3bed](https://github.com/monetr/monetr/commit/85a3bedce500fc616976c142a82b3a19aa116bd0))
* **build:** No more .npmrc for local development! ([7b27be5](https://github.com/monetr/monetr/commit/7b27be5b0c2939312e2556eff61125c3ecdff17a))
* **lint:** Fixing lint error from biome ([b65ebc8](https://github.com/monetr/monetr/commit/b65ebc861cf358539df79ea7fa98b0e69693ed75))
* **ui/api:** Add preconnect tag for sentry if its configured ([3207d12](https://github.com/monetr/monetr/commit/3207d12430f6db182e10cfe4944d309021f06f4e))
* **ui:** Add integrity reporting header ([c6bd4be](https://github.com/monetr/monetr/commit/c6bd4beade88dd321db8d74d6d3754adbfb970f4))
* **ui:** Adding `Content-Security-Policy-Report-Only` header ([b116b72](https://github.com/monetr/monetr/commit/b116b7259a77c9959e65e0988842684f2fc159a5))
* **ui:** Fix autocomplete attributes on login and register ([d860ca4](https://github.com/monetr/monetr/commit/d860ca489ac374a8cc36ecfd2918a8e4307b907d))
* **ui:** Fix integrity header style error ([3495db6](https://github.com/monetr/monetr/commit/3495db66e4cfd0c5545dee21231701f01109c3ad))
* **ui:** Fix limit balance icon wrapping incorrectly ([efd24f4](https://github.com/monetr/monetr/commit/efd24f4fd0211bd5102ded159a9670aab8da70ad))
* **ui:** Hashed UI assets should be marked as immutable in cache ([1de378f](https://github.com/monetr/monetr/commit/1de378f92367dd903f3efc173211118595755b30))
* **ui:** Improving content security policy for frontend ([031c3e4](https://github.com/monetr/monetr/commit/031c3e42ef2306d2cf3d1cc41b40d1be8b8c3857))


### Miscellaneous

* Fixing renovate config for AWS packages ([768199b](https://github.com/monetr/monetr/commit/768199b76d6fa785317884773e77b1f458ea32e7))
* **ui:** Linting ([ab954d2](https://github.com/monetr/monetr/commit/ab954d2577dad451e22eceafac790a835f4a5a11))


### Refactor

* **api:** Laying groundwork for CSV imports ([#3132](https://github.com/monetr/monetr/issues/3132)) ([86e0bc2](https://github.com/monetr/monetr/commit/86e0bc21863f7f89532d109fe9d9b2b4ecaac1e5))

## [1.13.1](https://github.com/monetr/monetr/compare/v1.13.0...v1.13.1) (2026-04-25)


### Dependencies

* **api:** update aws-sdk-go-v2 monorepo ([#3131](https://github.com/monetr/monetr/issues/3131)) ([96d2821](https://github.com/monetr/monetr/commit/96d28212ad70c1d9d023067af13b08084c2ee047))
* **containers:** update ghcr.io/openbao/openbao docker tag to v2.5.3 ([#3136](https://github.com/monetr/monetr/issues/3136)) ([68cad73](https://github.com/monetr/monetr/commit/68cad7336a1c8919b3407c00a64978a48b4c61d6))
* **renovate:** update dependency @biomejs/biome to v2.4.13 ([#3138](https://github.com/monetr/monetr/issues/3138)) ([af53d7b](https://github.com/monetr/monetr/commit/af53d7bd4f33b5b51929e799dc7b6cd047629e61))
* **ui:** update dependency postcss to v8.5.10 [security] ([#3135](https://github.com/monetr/monetr/issues/3135)) ([6fad415](https://github.com/monetr/monetr/commit/6fad415bcef44ecc9868c6ba6067d5d4af281f84))
* **ui:** update rsbuild ([#3139](https://github.com/monetr/monetr/issues/3139)) ([69897b2](https://github.com/monetr/monetr/commit/69897b2275f445df552c734115ac17ab35fadbe5))
* **ui:** update rstest ([#3141](https://github.com/monetr/monetr/issues/3141)) ([a8baefb](https://github.com/monetr/monetr/commit/a8baefb1886302762abc9db8a14c1b05ed6dc792))
* **ui:** update sentry-javascript monorepo to v10.50.0 ([#3121](https://github.com/monetr/monetr/issues/3121)) ([02e2b0f](https://github.com/monetr/monetr/commit/02e2b0f5a79390dcc16a5575d4520a73c791dd7d))


### Refactor

* **build:** Shard tests in CI/CD ([#3140](https://github.com/monetr/monetr/issues/3140)) ([b4d3f8f](https://github.com/monetr/monetr/commit/b4d3f8fe6ee61c485d5508c98f2fb3341b425d92))


### Documentation

* Fix canonical URLs in docs site ([f62620d](https://github.com/monetr/monetr/commit/f62620d00deb63f523c6be768e790ee027c1755a))
* Fixed author not showing properly on blog index ([#3133](https://github.com/monetr/monetr/issues/3133)) ([7845520](https://github.com/monetr/monetr/commit/7845520b68fd81a95a54e21eaef003c977223b9a))

## [1.13.0](https://github.com/monetr/monetr/compare/v1.12.5...v1.13.0) (2026-04-22)


### Features

* Automated expense/funding transactions ([#3127](https://github.com/monetr/monetr/issues/3127)) ([859a7b5](https://github.com/monetr/monetr/commit/859a7b5912133157a3a0e083e6de44b1b36f6875))


### Dependencies

* **ui:** Upgrading to react-day-picker@v9 ([afd2cb5](https://github.com/monetr/monetr/commit/afd2cb516e862f3d6cf10275def5ba2ce4f22fa0))


### Bug Fixes

* **api:** Enforce minimum TLS versions for internal services ([e121954](https://github.com/monetr/monetr/commit/e121954fe0739e609459bb91320e96d610a1d971))
* **api:** Fixed issue with transaction mutation during pagination ([#3126](https://github.com/monetr/monetr/issues/3126)) ([0da52bc](https://github.com/monetr/monetr/commit/0da52bc1330304ba0068ea61a9be4034861070fd))
* **api:** Fixing auto create transaction bug ([b982c7c](https://github.com/monetr/monetr/commit/b982c7c81fb3857e5ad2bc951e370ca5549e5626)), closes [#3129](https://github.com/monetr/monetr/issues/3129)
* **api:** Prevent spending amount from being corrupted ([542a721](https://github.com/monetr/monetr/commit/542a721f685db3e52187fa801b044a6ab3209130))
* **ui:** Fix calendar styles from migration ([7c6158c](https://github.com/monetr/monetr/commit/7c6158c245ffca1ee2983b7ba7c0ab0aa1cd0fd5))
* **ui:** Fixing links from the interface ([9bd8db8](https://github.com/monetr/monetr/commit/9bd8db8a3e75b026eaa9d17bcb8dffe755636d7f))


### Refactor

* **api:** Code cleanup of backend ([014bd78](https://github.com/monetr/monetr/commit/014bd78e908c9ab735347722ebd097337c7c0575))
* **api:** Linting and code smell cleanup ([eac24b3](https://github.com/monetr/monetr/commit/eac24b36d02de050f6b5503ef6b3c087c7f6f88b))
* **ui:** Cleaning up frontend antipatterns ([bb532d6](https://github.com/monetr/monetr/commit/bb532d6186b5c1a4fe9a81fe3010e2b5b72a8a37))
* **ui:** Migrating from old to new Typography component ([732074c](https://github.com/monetr/monetr/commit/732074c3352550946c80b467c04c2d0ac797b2e3))

## [1.12.5](https://github.com/monetr/monetr/compare/v1.12.4...v1.12.5) (2026-04-18)

This patch includes a fix for [GHSA-29v9-frvh-c426](https://github.com/monetr/monetr/security/advisories/GHSA-29v9-frvh-c426). Which now prevents potential an issue where GET requests could be made to arbitrary urls during monetr's Lunch Flow setup process.

Thank you to [wooseokdotkim](https://github.com/wooseokdotkim) for reporting this!

### Dependencies

* **api:** update golang.org/x ([#3109](https://github.com/monetr/monetr/issues/3109)) ([643a8f0](https://github.com/monetr/monetr/commit/643a8f0327736c18b9359299cbbd4d1c6a27b12f))
* **api:** update module github.com/aws/aws-sdk-go-v2/service/s3 to v1.99.0 ([#3103](https://github.com/monetr/monetr/issues/3103)) ([beb643a](https://github.com/monetr/monetr/commit/beb643ac232339909265b642727706419b81f074))
* **api:** update module github.com/getsentry/sentry-go to v0.45.1 ([#3113](https://github.com/monetr/monetr/issues/3113)) ([efc73f9](https://github.com/monetr/monetr/commit/efc73f980a00be8f98db27048a89d774065d2b08))
* **api:** update module github.com/hashicorp/vault/api to v1.23.0 ([#3052](https://github.com/monetr/monetr/issues/3052)) ([8df0b26](https://github.com/monetr/monetr/commit/8df0b26c0dd191d8af068612a61f510e7f8008e0))
* **api:** update module golang.org/x/crypto to v0.50.0 ([#3104](https://github.com/monetr/monetr/issues/3104)) ([b93d9a1](https://github.com/monetr/monetr/commit/b93d9a100884c278c0b2d6302151dc88273ef52e))
* **renovate:** update actions/deploy-pages action to v5 ([#3097](https://github.com/monetr/monetr/issues/3097)) ([bc82a71](https://github.com/monetr/monetr/commit/bc82a71598001ecdb3c6df6bd7dc4a87746829c1))
* **renovate:** update actions/upload-pages-artifact action to v4 ([#3098](https://github.com/monetr/monetr/issues/3098)) ([718da88](https://github.com/monetr/monetr/commit/718da88c21bc50bfc68f973845196d421601542c))
* **renovate:** update actions/upload-pages-artifact action to v5 ([#3115](https://github.com/monetr/monetr/issues/3115)) ([93e9c5f](https://github.com/monetr/monetr/commit/93e9c5fd2f8241dccef4d69fbb08030057270eaf))
* **renovate:** update dependency @biomejs/biome to v2.4.12 ([#3117](https://github.com/monetr/monetr/issues/3117)) ([f92ab9b](https://github.com/monetr/monetr/commit/f92ab9bf135e1fff84807b638f3b4032a8556acd))
* **renovate:** update module golang.org/x/tools/cmd/stringer to v0.44.0 ([#3107](https://github.com/monetr/monetr/issues/3107)) ([300db73](https://github.com/monetr/monetr/commit/300db7365e202d25074c800a509dc2561b5a37ee))
* **ui:** update dependency @imagemagick/magick-wasm to v0.0.40 ([#3119](https://github.com/monetr/monetr/issues/3119)) ([436153e](https://github.com/monetr/monetr/commit/436153e0f195fa055cadce15becc1370cd9102d9))
* **ui:** update dependency @rsbuild/core to v2.0.0-rc.2 ([#3102](https://github.com/monetr/monetr/issues/3102)) ([21ade9c](https://github.com/monetr/monetr/commit/21ade9c20087cec73229c54e7a67ee0dffd6d378))
* **ui:** update dependency @tanstack/react-query to v5.99.0 ([#3096](https://github.com/monetr/monetr/issues/3096)) ([47923b1](https://github.com/monetr/monetr/commit/47923b1cf68874196ca8522503586714d2b5970e))
* **ui:** update dependency juice to v11.1.1 ([#3108](https://github.com/monetr/monetr/issues/3108)) ([4f498e5](https://github.com/monetr/monetr/commit/4f498e557d9a71b671612f6d5fdd77d4503791fa))
* **ui:** update dependency katex to v0.16.45 ([#3091](https://github.com/monetr/monetr/issues/3091)) ([f6056cb](https://github.com/monetr/monetr/commit/f6056cb4156317b6115f2c64023c07ff727a9ef3))
* **ui:** update dependency sass to v1.99.0 ([#3110](https://github.com/monetr/monetr/issues/3110)) ([03fdf3a](https://github.com/monetr/monetr/commit/03fdf3a2247653af44ea104a159a7cec2d1b249f))
* **ui:** update rsbuild ([#3116](https://github.com/monetr/monetr/issues/3116)) ([213e375](https://github.com/monetr/monetr/commit/213e3755b6d2ffe72f428d4fb466c98d929c74c3))
* **ui:** update rstest ([#3095](https://github.com/monetr/monetr/issues/3095)) ([eaacd5d](https://github.com/monetr/monetr/commit/eaacd5df4e200ed07f9cb51884e3c09a9f493945))
* **ui:** update sentry-javascript monorepo to v10.48.0 ([#3112](https://github.com/monetr/monetr/issues/3112)) ([195a0c9](https://github.com/monetr/monetr/commit/195a0c94cad26105dc1e9ee9d5ed902af41ed46c))


### Bug Fixes

* **api:** Don't set AWS KMS encryption context to nil ([59185c1](https://github.com/monetr/monetr/commit/59185c1c8d6e19f91df64581b67df6fbcf24be8e))
* **api:** Fixed issue where transactions could be held too long ([0842062](https://github.com/monetr/monetr/commit/08420621e588a23bcd65c45c122877a95fd65574))
* **api:** Fixed issue with TOTP recovery code generation ([8956594](https://github.com/monetr/monetr/commit/8956594e920c607933f7c8e70c118a73b237c824))
* **api:** Fixed permissions used for filesystem storage ([99d9ac9](https://github.com/monetr/monetr/commit/99d9ac94f56cfa8b0f59792bb79a8343236dd54a))
* **api:** Fixed Plaid webhook `iat` age check ([fcc152a](https://github.com/monetr/monetr/commit/fcc152a171acbee43df4c8a522bebacd2bc7e4d2))
* **api:** Fixed SSRF via Lunch Flow onboarding ([#3122](https://github.com/monetr/monetr/issues/3122)) ([c260caa](https://github.com/monetr/monetr/commit/c260caa3c573a4a396ec2d264c7641a5d958385b))
* **api:** Fixing filesystem permissions for generated certificate ([8d16467](https://github.com/monetr/monetr/commit/8d16467c74f77ceabff981670dfc3f1b18209c02))
* **api:** Instrument hard timeouts at a listener level ([4f2d4fa](https://github.com/monetr/monetr/commit/4f2d4fad8da85086c9612a2ec8dda0e14eb8085b))
* **api:** Move some security headers to be returned on all requests ([1e4d5b8](https://github.com/monetr/monetr/commit/1e4d5b8bcc14e69b07e01951becb51384f33e65e))
* **ci:** Build documentation and test concurrently ([667312d](https://github.com/monetr/monetr/commit/667312dc89c795577c3ddfb70c9d1e0b43d616e1))
* **container:** Fixed group membership of monetr user in container ([8f9bf96](https://github.com/monetr/monetr/commit/8f9bf96ffd20212ec16569b8e1878e069bd247d2))
* **email:** Use padding instead of margin for buttons ([990a834](https://github.com/monetr/monetr/commit/990a83426226ce95cd36e54dbe6abd48c83f9dc4))
* **ui:** Fixing peer dependency warnings ([e4cc946](https://github.com/monetr/monetr/commit/e4cc94604d334020499e093ee6c7a6fb477e29fb))


### Miscellaneous

* **deps:** Fixing email dependencies ([7c84a70](https://github.com/monetr/monetr/commit/7c84a70a9340d4681a10cd11e2dfd5f2a91bb034))
* **deps:** Fixing pnpm package overrides ([d060b14](https://github.com/monetr/monetr/commit/d060b14c2f58f4756f8ee315c00f8e6537d40b1a))
* **deps:** Group golang.org/x dependencies in the future ([6cfffaa](https://github.com/monetr/monetr/commit/6cfffaaab41d96cdaa3aadedbfcb3893b6d345c2))
* Updating README ([c42f194](https://github.com/monetr/monetr/commit/c42f194d611a4dde24144bc095de3b1821b10278))


### Refactor

* **docs:** Convert doc styles to scss modules ([#3099](https://github.com/monetr/monetr/issues/3099)) ([6ef4a5d](https://github.com/monetr/monetr/commit/6ef4a5de55ecf304d751226bb5660d55310224b7))
* **docs:** Migrate documentation from nextra to rspress ([#3081](https://github.com/monetr/monetr/issues/3081)) ([12dd2ba](https://github.com/monetr/monetr/commit/12dd2babb5e86afb37f9d0c46db853230988619e))
* **email:** Email templates without react-email ([#3101](https://github.com/monetr/monetr/issues/3101)) ([f80613f](https://github.com/monetr/monetr/commit/f80613fd52c3752d798426fa822ea8200f8b5831))

## [1.12.4](https://github.com/monetr/monetr/compare/v1.12.3...v1.12.4) (2026-04-11)

This patch includes a fix for [GHSA-v7xq-3wx6-fqc2](https://github.com/monetr/monetr/security/advisories/GHSA-v7xq-3wx6-fqc2). Which now prevents potential denial of service that could have been caused by sending massive request bodies to the Stripe webhook endpoint when both Stripe and Stripe webhooks were enabled on the monetr server.

Thank you to [Jvr2022](https://github.com/Jvr2022) for reporting this!

### Dependencies

* **api:** update module github.com/getsentry/sentry-go to v0.45.0 ([#3085](https://github.com/monetr/monetr/issues/3085)) ([2241c63](https://github.com/monetr/monetr/commit/2241c63f4348710cc156b06fae5bf05e358fc778))
* **api:** update module golang.org/x/sys to v0.43.0 ([#3086](https://github.com/monetr/monetr/issues/3086)) ([14d5e70](https://github.com/monetr/monetr/commit/14d5e70afd59dc97fcaf8224391d49a9d6f71d4a))
* **api:** update module golang.org/x/text to v0.36.0 ([#3087](https://github.com/monetr/monetr/issues/3087)) ([89fbf50](https://github.com/monetr/monetr/commit/89fbf509ff46fc1bcc8f67df90d164410697229c))
* **api:** update module golang.org/x/tools to v0.43.0 ([#3018](https://github.com/monetr/monetr/issues/3018)) ([d8d6983](https://github.com/monetr/monetr/commit/d8d698376e6e8c42d1772ae9e94c80b6385e7a54))
* **containers:** update golang docker tag to v1.26.2 ([#3082](https://github.com/monetr/monetr/issues/3082)) ([c6bdb8f](https://github.com/monetr/monetr/commit/c6bdb8f9e432adb1d7b04990d4bd0a966d1f141b))
* **renovate:** update dependency @biomejs/biome to v2.4.11 ([#3090](https://github.com/monetr/monetr/issues/3090)) ([46a27b6](https://github.com/monetr/monetr/commit/46a27b6693b844d46c8e78d5c7922346b34c4dbf))
* **renovate:** update dependency go to v1.26.2 ([#3083](https://github.com/monetr/monetr/issues/3083)) ([f86fb8a](https://github.com/monetr/monetr/commit/f86fb8a67aea8ad1c8c39e6d9e0eb11a5dcfc3d1))
* **ui:** update dependency @tanstack/react-query to v5.97.0 ([#3088](https://github.com/monetr/monetr/issues/3088)) ([ca8cbf0](https://github.com/monetr/monetr/commit/ca8cbf073eaa4f4dc17623de476f16b5edddc77c))
* **ui:** update dependency lucide-react to v1.8.0 ([#3089](https://github.com/monetr/monetr/issues/3089)) ([a1351db](https://github.com/monetr/monetr/commit/a1351db66b2d2afd9188fe524f4b4c279c5346e9))


### Bug Fixes

* **api:** Constant time compare for plaid webhook signatures ([038c1c2](https://github.com/monetr/monetr/commit/038c1c25f56bd721830985158d11e3022370d0a9))
* **api:** Fix stripe webhook reading unbounded request body ([#3093](https://github.com/monetr/monetr/issues/3093)) ([cd31c80](https://github.com/monetr/monetr/commit/cd31c806eb680f85efc72f9385025d9323bc949f))
* **api:** Limit request body size in middleware ([788bf02](https://github.com/monetr/monetr/commit/788bf0238bc47ad40966d5c69b234cd415959aa5))
* **cli:** Fixed secret view CLI argument being mishandled ([b9a021f](https://github.com/monetr/monetr/commit/b9a021f66474871927e4978376b2d2026514677d))
* Improve plaid webhook signature handling ([dc1a822](https://github.com/monetr/monetr/commit/dc1a82298e731e87adcab50a21e9e3ff56961ca2))
* **ui:** Fixed overscroll bug on list pages ([5ef9dbe](https://github.com/monetr/monetr/commit/5ef9dbe4c67501cb0a3cf556204c836d3fddcb2c))
* **ui:** Get rid of `--size-*` css variable ([0ab31df](https://github.com/monetr/monetr/commit/0ab31df702c063e41e2cc49e1d1659e384263f1d))


### Refactor

* **ui:** More migrations to new typography component ([8a213f5](https://github.com/monetr/monetr/commit/8a213f50fa9649119a1c922e2991a92ca22cc8e4))

## [1.12.3](https://github.com/monetr/monetr/compare/v1.12.2...v1.12.3) (2026-04-07)

This patch includes a fix for
[GHSA-hqxq-hwqf-wg83](https://github.com/monetr/monetr/security/advisories/GHSA-hqxq-hwqf-wg83) which allowed
authenticated users to modify fields on transactions that were not intended to be modifiable via the PUT API.

Thank you to [QiaoNPC](https://github.com/QiaoNPC) for reporting this!

### Dependencies

* **api:** update aws-sdk-go-v2 monorepo ([#3065](https://github.com/monetr/monetr/issues/3065)) ([d1f6f9e](https://github.com/monetr/monetr/commit/d1f6f9e21458c75f70467052b1429b4a413c5bf4))
* **api:** update module github.com/aws/smithy-go to v1.24.3 ([#3066](https://github.com/monetr/monetr/issues/3066)) ([5e58555](https://github.com/monetr/monetr/commit/5e58555c0685051924885826830b8be5e2b22cee))
* **containers:** update ghcr.io/openbao/openbao docker tag to v2.5.2 ([#2960](https://github.com/monetr/monetr/issues/2960)) ([02ec55e](https://github.com/monetr/monetr/commit/02ec55e490dc6130754a9a4642867d2360219fb7))
* **renovate:** update codecov/codecov-action action to v6 ([#3077](https://github.com/monetr/monetr/issues/3077)) ([f9406df](https://github.com/monetr/monetr/commit/f9406df73465732184d84a63398114a0ca5d8d20))
* **renovate:** update dependency simple-icons to v14.15.0 ([#2565](https://github.com/monetr/monetr/issues/2565)) ([531745a](https://github.com/monetr/monetr/commit/531745a4d34623b0b050ee9b0f247bbc0aa08d6e))
* **renovate:** update docker/login-action action to v4 ([#3021](https://github.com/monetr/monetr/issues/3021)) ([c0dc9f8](https://github.com/monetr/monetr/commit/c0dc9f863fb4320b809832dac6f53a2e3e7591aa))
* **ui:** update dependency @tanstack/react-query to v5.96.1 ([#3060](https://github.com/monetr/monetr/issues/3060)) ([d8e2416](https://github.com/monetr/monetr/commit/d8e2416be5b0085f443157c6a56874c944c23572))
* **ui:** update dependency @tanstack/react-query to v5.96.2 ([#3071](https://github.com/monetr/monetr/issues/3071)) ([9c456b0](https://github.com/monetr/monetr/commit/9c456b0cd9c06ae4a25ebb46bcf0f11cef5a4521))
* **ui:** update dependency katex to v0.16.44 ([#2995](https://github.com/monetr/monetr/issues/2995)) ([20e6e21](https://github.com/monetr/monetr/commit/20e6e21a725537b4beac3553fa355ee246de192a))
* **ui:** update dependency lucide-react to v1 ([#3072](https://github.com/monetr/monetr/issues/3072)) ([19be1cd](https://github.com/monetr/monetr/commit/19be1cd96776b3b8d82e4962829b9df129d83b62))
* **ui:** update dependency react-dropzone to v15 ([#3073](https://github.com/monetr/monetr/issues/3073)) ([56a6823](https://github.com/monetr/monetr/commit/56a6823fc63932f890ece860298b4c8718d8edb1))
* **ui:** update rstest ([#3074](https://github.com/monetr/monetr/issues/3074)) ([d136a80](https://github.com/monetr/monetr/commit/d136a80c7f18feb075cd2c8f274f5f7ee86b67ee))
* **ui:** update sass to v1.99.0 ([#3067](https://github.com/monetr/monetr/issues/3067)) ([4ebfddf](https://github.com/monetr/monetr/commit/4ebfddfe8d8442298b0e0277879c4f6f26c2c829))
* **ui:** update sentry-javascript monorepo to v10.47.0 ([#3064](https://github.com/monetr/monetr/issues/3064)) ([6addccb](https://github.com/monetr/monetr/commit/6addccb16395a0ff21879301d2d189bf6a4b7fd0))


### Bug Fixes

* **api:** Fix allowing PUTing unauthorized fields ([8881629](https://github.com/monetr/monetr/commit/8881629d3bcb8b82571b5b1a216ffa7544e861cc))


### Miscellaneous

* **deps:** bump github.com/go-jose/go-jose/v4 from 4.1.3 to 4.1.4 ([#3068](https://github.com/monetr/monetr/issues/3068)) ([0ea7b8f](https://github.com/monetr/monetr/commit/0ea7b8f2d1789fb16a871a2d6f805453930103f9))
* Fixing stray axios dependency ([238dc65](https://github.com/monetr/monetr/commit/238dc6588c03186fedd54120d19f0d9d650fb52f))
* Tweaking renovate config ([72d82ce](https://github.com/monetr/monetr/commit/72d82ce633502d5f75e0a4767b11e7e63ec396c1))


### Refactor

* **ui:** Adding tests for typechecking ([7c1f1b0](https://github.com/monetr/monetr/commit/7c1f1b09ebc52e8b557216e21924a4d04311757e))
* **ui:** Migrating from axios to fetch ([#3061](https://github.com/monetr/monetr/issues/3061)) ([43607c8](https://github.com/monetr/monetr/commit/43607c80b8b99695080b9b64f7498cab390aad94))

## [1.12.2](https://github.com/monetr/monetr/compare/v1.12.1...v1.12.2) (2026-04-01)


### Dependencies

* **api:** update module github.com/aws/aws-sdk-go-v2/service/s3 to v1.98.0 ([#3059](https://github.com/monetr/monetr/issues/3059)) ([cc58db9](https://github.com/monetr/monetr/commit/cc58db9fce6c1804c73b51828d2b8d68fc5f0538))
* **renovate:** update dependency @biomejs/biome to v2.4.10 ([#3032](https://github.com/monetr/monetr/issues/3032)) ([549987e](https://github.com/monetr/monetr/commit/549987ebde5d0207071d62ad3a5e4e82638dc201))
* **ui:** update rsbuild to v1.7.11 ([#3058](https://github.com/monetr/monetr/issues/3058)) ([69c89e9](https://github.com/monetr/monetr/commit/69c89e936c846147db664cccf284945347065e90))


### Bug Fixes

* **api:** Don't register all jobs all the time ([e53201a](https://github.com/monetr/monetr/commit/e53201a733e378ebb776048c6d71c86b92a44f3e))
* **api:** Fix go-pg logging ([569f108](https://github.com/monetr/monetr/commit/569f108ad8cf09d8f9a42652d2b822a91502c969))
* **api:** Fix queue wake notification spam ([604e273](https://github.com/monetr/monetr/commit/604e273cb41df92b245e7db14262e1d961d50446))
* **api:** Include stack trace for db transaction errors ([ff4f81a](https://github.com/monetr/monetr/commit/ff4f81aed1af95ac709263ca244560c5fd83a947))
* **ui:** Allow closing transaction modal when form is invalid ([#3057](https://github.com/monetr/monetr/issues/3057)) ([39b6bfa](https://github.com/monetr/monetr/commit/39b6bfa71bec4153070eafb86063665e5917c8af)), closes [#3056](https://github.com/monetr/monetr/issues/3056)
* **ui:** Fixing more bad cancel buttons ([df0262e](https://github.com/monetr/monetr/commit/df0262ec6335987733f1b8a6a07233de1dfd176b))

## [1.12.1](https://github.com/monetr/monetr/compare/v1.12.0...v1.12.1) (2026-03-31)


### Dependencies

* **api:** update aws-sdk-go-v2 monorepo ([#3050](https://github.com/monetr/monetr/issues/3050)) ([dbe1f4b](https://github.com/monetr/monetr/commit/dbe1f4bee62cf70e231e9fdc3420e72ab8e7f0c9))
* **api:** update module github.com/getsentry/sentry-go to v0.44.1 ([#3045](https://github.com/monetr/monetr/issues/3045)) ([c39a48b](https://github.com/monetr/monetr/commit/c39a48b927ac554ee1d7aed031ab9e148bb9741f))
* **ui:** update dependency @rsbuild/core to v1.7.5 ([#3051](https://github.com/monetr/monetr/issues/3051)) ([72c15e0](https://github.com/monetr/monetr/commit/72c15e0d86fb4d329a570c279598ee5ae1c7881c))


### Bug Fixes

* **api:** Adding tests to prove new cron behavior ([c5d44f1](https://github.com/monetr/monetr/commit/c5d44f133de2a1a26809c61b98ba61b26e4f40dd))
* **api:** Fix funding schedules processing being stuck ([5f536f2](https://github.com/monetr/monetr/commit/5f536f2fc0b0dda7b92aad0a5f4205b301121167)), closes [#3053](https://github.com/monetr/monetr/issues/3053)

## [1.12.0](https://github.com/monetr/monetr/compare/v1.11.0...v1.12.0) (2026-03-27)


### Features

* **api:** Improve SIMD performance ([#3034](https://github.com/monetr/monetr/issues/3034)) ([6067c29](https://github.com/monetr/monetr/commit/6067c296541dcbaede0e484d734b7b98848ee572))
* **api:** New background processing queue system ([#3006](https://github.com/monetr/monetr/issues/3006)) ([1f6dac5](https://github.com/monetr/monetr/commit/1f6dac5f04befcde6aa5cd253e8f0fec2e66fc0b))


### Dependencies

* **api:** update aws-sdk-go-v2 monorepo ([#3031](https://github.com/monetr/monetr/issues/3031)) ([d830ba3](https://github.com/monetr/monetr/commit/d830ba34ae79c1940a173660f92bca6c5d9cbbd8))
* **api:** update module github.com/aws/aws-sdk-go-v2/service/s3 to v1.97.0 ([#3013](https://github.com/monetr/monetr/issues/3013)) ([5bf6ee1](https://github.com/monetr/monetr/commit/5bf6ee1685582090a7fbd73ca6f8bc9bf280ebb9))
* **api:** update module github.com/aws/aws-sdk-go-v2/service/s3 to v1.97.2 ([#3037](https://github.com/monetr/monetr/issues/3037)) ([062215c](https://github.com/monetr/monetr/commit/062215c761a9d6030e3a770aed1a47f63b4d1444))
* **api:** update module golang.org/x/crypto to v0.49.0 ([#3014](https://github.com/monetr/monetr/issues/3014)) ([3d22cea](https://github.com/monetr/monetr/commit/3d22cea4a927eef7714e7cb58c8993f9594a3fcc))
* **api:** update module golang.org/x/net to v0.52.0 ([#3015](https://github.com/monetr/monetr/issues/3015)) ([2bfafb3](https://github.com/monetr/monetr/commit/2bfafb3fd03ea09d5efad599e3b80fc9e96e3841))
* **renovate:** update docker/setup-buildx-action action to v4 ([#3022](https://github.com/monetr/monetr/issues/3022)) ([f0d4279](https://github.com/monetr/monetr/commit/f0d42792a5c16540734f60c34dc327676ed85d11))
* **renovate:** update docker/setup-qemu-action action to v4 ([#3023](https://github.com/monetr/monetr/issues/3023)) ([83f0c7a](https://github.com/monetr/monetr/commit/83f0c7a11f15433b192d786c749493fec3881e2b))
* **renovate:** update module golang.org/x/tools/cmd/stringer to v0.43.0 ([#3019](https://github.com/monetr/monetr/issues/3019)) ([13a6e5f](https://github.com/monetr/monetr/commit/13a6e5f94634c663c345d4faa317ddd10ef1a169))
* **ui:** update dependency @imagemagick/magick-wasm to v0.0.39 ([#3033](https://github.com/monetr/monetr/issues/3033)) ([9429e21](https://github.com/monetr/monetr/commit/9429e21b397df5a8704d33452f1da9d7f425c631))
* **ui:** update dependency @rstest/core to v0.9.5 ([#3044](https://github.com/monetr/monetr/issues/3044)) ([e26b46c](https://github.com/monetr/monetr/commit/e26b46c17cff80ef3f18fc31ae85d44f6992be9b))
* **ui:** update dependency @swc/core to v1.15.21 ([#3035](https://github.com/monetr/monetr/issues/3035)) ([ed8b6fa](https://github.com/monetr/monetr/commit/ed8b6faf240acc4c248690b29351286bf0c7b7ee))
* **ui:** update dependency @tanstack/react-query to v5.95.2 ([#3046](https://github.com/monetr/monetr/issues/3046)) ([74c2539](https://github.com/monetr/monetr/commit/74c2539c10928c21c3d2e197204205636c24c49b))
* **ui:** update dependency axios to v1.13.6 ([#2967](https://github.com/monetr/monetr/issues/2967)) ([dc0b835](https://github.com/monetr/monetr/commit/dc0b835465049d98c89200dbf5149a65baeb5b91))
* **ui:** update dependency next to v15.5.14 [security] ([#3029](https://github.com/monetr/monetr/issues/3029)) ([a70363b](https://github.com/monetr/monetr/commit/a70363bb4a9b331322a606cc6a5c75c90e16ad92))
* **ui:** update dependency react-number-format to v5.4.5 ([#3036](https://github.com/monetr/monetr/issues/3036)) ([1253a5a](https://github.com/monetr/monetr/commit/1253a5ab8aa34683a0623c004b5bf5a8fd6d838f))
* **ui:** update rsbuild ([#3042](https://github.com/monetr/monetr/issues/3042)) ([96263a6](https://github.com/monetr/monetr/commit/96263a61c981a6432a7c63a9257c10e141f6900c))
* **ui:** update sentry-javascript monorepo ([#3047](https://github.com/monetr/monetr/issues/3047)) ([50a5b76](https://github.com/monetr/monetr/commit/50a5b76368fd34ee60052fdbec47b9fc5f36cceb))
* **ui:** update sentry-javascript monorepo to v10.43.0 ([#3020](https://github.com/monetr/monetr/issues/3020)) ([911175d](https://github.com/monetr/monetr/commit/911175d02531c419138f6605394356adaef06688))


### Bug Fixes

* **api:** AWS Logs are not properly formatted ([0f3f9d0](https://github.com/monetr/monetr/commit/0f3f9d044986e6d3e0a4c0a6bc8954ab7367d6fa)), closes [#3026](https://github.com/monetr/monetr/issues/3026)
* **api:** Finish upgrading to aws sdk v2 ([#3027](https://github.com/monetr/monetr/issues/3027)) ([ae407c0](https://github.com/monetr/monetr/commit/ae407c019cc8a1e07c5f03e37adf1e188678413c))
* **api:** Fixing OFX upload websocket ([513c5a6](https://github.com/monetr/monetr/commit/513c5a6aa47b73c0e29676a9afdac97e6d57170d))
* **ui:** Fix new bank account modal test ([45310d9](https://github.com/monetr/monetr/commit/45310d91b0576496cbcd6543518b4a20e8cc4469))
* **ui:** Fix over requesting the pre-load assets ([92f819b](https://github.com/monetr/monetr/commit/92f819bdf7894bf2d74d7fbdd6371316768a8316))
* **ui:** Removing dead code + dependency ([7d86a5d](https://github.com/monetr/monetr/commit/7d86a5d1f447a55467fa3833e1972ee3fc66d1c0))
* **ui:** Removing infinite scroll dependency ([463136e](https://github.com/monetr/monetr/commit/463136ef014aca74b12f354c86f006255011eb6e))
* **ui:** Upgrading to the latest jest version ([#3030](https://github.com/monetr/monetr/issues/3030)) ([6217e0c](https://github.com/monetr/monetr/commit/6217e0c4dc6b54e5aac20bb30bfe0bd731692c25))


### Refactor

* **api:** Adding more tests to the controller ([#3007](https://github.com/monetr/monetr/issues/3007)) ([cd2a1e9](https://github.com/monetr/monetr/commit/cd2a1e9173b0af7d6a55c4f1b4c2346372a7926f))
* **api:** Cleaning up dead code ([0514996](https://github.com/monetr/monetr/commit/051499612a5d31f2515d42ac67d68466d4f9849f))
* **api:** Improved CSP header behavior ([b27723b](https://github.com/monetr/monetr/commit/b27723bd4d53dfa7f9e61985e7fa8fff2140952d))
* **api:** Improving performance of vector normalization ([b7c20ca](https://github.com/monetr/monetr/commit/b7c20caaa924129826eb8b84ea9976d19575e2b7))
* **api:** More dependency trimming, removing google/uuid ([2b90a3f](https://github.com/monetr/monetr/commit/2b90a3f38bd1e490e6bf183b6046152387bda056))
* **api:** Removing go-linq as a dependency ([8e8bbb7](https://github.com/monetr/monetr/commit/8e8bbb752db1d2927c87c67c0878ebab2d6e4042))
* **ui:** Fixing more page styles ([2603350](https://github.com/monetr/monetr/commit/26033500fce0d66eeeff9825aee1ca323d007022))
* **ui:** Improve flash of missing font ([7474cf4](https://github.com/monetr/monetr/commit/7474cf449533514e12f75193649c0638e46b1505))
* **ui:** Migrating frontend to use rstest ([#3043](https://github.com/monetr/monetr/issues/3043)) ([4f5da4c](https://github.com/monetr/monetr/commit/4f5da4ce4072f6697ffea29f39a1553bc6a74865))
* **ui:** More progress on UI refactor ([821ab4d](https://github.com/monetr/monetr/commit/821ab4d876cbac163f859b618635446b42ccd1a6))

## [1.11.0](https://github.com/monetr/monetr/compare/v1.10.4...v1.11.0) (2026-03-13)


### Features

* **api:** Persist similar transactions between calculations ([#3003](https://github.com/monetr/monetr/issues/3003)) ([3a4963c](https://github.com/monetr/monetr/commit/3a4963cff79eb82b65d0ad0a387ca508b3609618))


### Dependencies

* **ui:** update dependency @react-email/components to v1.0.9 ([#3009](https://github.com/monetr/monetr/issues/3009)) ([9cb089c](https://github.com/monetr/monetr/commit/9cb089c96c1eb7be775795a81bf035f85fe45ce2))
* **ui:** update rsbuild ([#3008](https://github.com/monetr/monetr/issues/3008)) ([082070b](https://github.com/monetr/monetr/commit/082070b5ea14bb05fcca90d0b9bda03bd89f26ad))
* **ui:** update sass ([#3010](https://github.com/monetr/monetr/issues/3010)) ([1a3769e](https://github.com/monetr/monetr/commit/1a3769ecf0c9dd84121b26fdb2aed64aa13ecebd))


### Bug Fixes

* **api:** Fixed Lunch Flow syncing + transaction bug ([#3012](https://github.com/monetr/monetr/issues/3012)) ([ae7c7ab](https://github.com/monetr/monetr/commit/ae7c7ab7dea81ba6938c08a953ca3c39771fe4c8))
* **api:** Fixing transaction cluster bug ([#3005](https://github.com/monetr/monetr/issues/3005)) ([b8e5786](https://github.com/monetr/monetr/commit/b8e5786c541642906ad483918d46224ea0132a70))
* **ui:** Fixed top navigation text color ([8ab2b1a](https://github.com/monetr/monetr/commit/8ab2b1a05ee56a03dc80a3d978facbd8c918b170))


### Miscellaneous

* fixing weird unicode character? ([d4f7645](https://github.com/monetr/monetr/commit/d4f764509e1b65d7e1b53f3921f4d793cef52c16))


### Refactor

* **api:** Migrating from logrus to slog ([#3002](https://github.com/monetr/monetr/issues/3002)) ([97f9db8](https://github.com/monetr/monetr/commit/97f9db80036f0031a704bd5910be3d11c1482699))
* **ui:** More migrations away from tailwind ([c1647a9](https://github.com/monetr/monetr/commit/c1647a93b53a7ec3014a878792655baf406247f2))

## [1.10.4](https://github.com/monetr/monetr/compare/v1.10.3...v1.10.4) (2026-03-07)


### Dependencies

* **api:** update module github.com/alicebob/miniredis/v2 to v2.37.0 ([#2984](https://github.com/monetr/monetr/issues/2984)) ([e3482b2](https://github.com/monetr/monetr/commit/e3482b268819694202a7083224ffa389a558fe75))
* **api:** update module github.com/getsentry/sentry-go to v0.43.0 ([#2988](https://github.com/monetr/monetr/issues/2988)) ([3382dd0](https://github.com/monetr/monetr/commit/3382dd0987f1ac8d380d531f09cadf7366bd2d20))
* **api:** update module github.com/golang-jwt/jwt/v4 to v5 ([#2951](https://github.com/monetr/monetr/issues/2951)) ([af2c2ca](https://github.com/monetr/monetr/commit/af2c2cae460303ad6061640eed1c2b740cd4367e))
* **api:** update module github.com/plaid/plaid-go/v30 to v41 ([#2999](https://github.com/monetr/monetr/issues/2999)) ([c8263c8](https://github.com/monetr/monetr/commit/c8263c8ecd562697e71459bb02be4eebe46ca4a7))
* **api:** update module golang.org/x/net to v0.51.0 ([#2992](https://github.com/monetr/monetr/issues/2992)) ([f945514](https://github.com/monetr/monetr/commit/f945514c465827a9b36e6d35a2223027705a2637))
* **containers:** update golang docker tag to v1.26.1 ([#2989](https://github.com/monetr/monetr/issues/2989)) ([1139401](https://github.com/monetr/monetr/commit/11394016f3cd43d36ec68ebb58aab5077e4827a9))
* **renovate:** update actions/checkout action to v6 ([#2986](https://github.com/monetr/monetr/issues/2986)) ([4464a34](https://github.com/monetr/monetr/commit/4464a348b4d848032a409846473da595b0b00fb7))
* **renovate:** update dependency @biomejs/biome to v2.4.6 ([#2974](https://github.com/monetr/monetr/issues/2974)) ([1e1eac6](https://github.com/monetr/monetr/commit/1e1eac66ae612527aba4ae562ecc7315a9b8c2f9))
* **renovate:** update dependency go to v1.26.1 ([#2990](https://github.com/monetr/monetr/issues/2990)) ([0ce40b5](https://github.com/monetr/monetr/commit/0ce40b5bfd0cc41030dea7958f225f5dd114dc55))
* **ui:** update dependency downshift to v9.3.2 ([#2982](https://github.com/monetr/monetr/issues/2982)) ([c3ae4be](https://github.com/monetr/monetr/commit/c3ae4be56eec3e3bcab7b2d566f1638459b0fc67))
* **ui:** update dependency lucide-react to v0.577.0 ([#2954](https://github.com/monetr/monetr/issues/2954)) ([7181d94](https://github.com/monetr/monetr/commit/7181d94b48a1edfa41fea4a83a37bb2ad8b14054))
* **ui:** update dependency spellchecker-cli to v7.0.3 ([#2991](https://github.com/monetr/monetr/issues/2991)) ([d8c0cbb](https://github.com/monetr/monetr/commit/d8c0cbb7c1027c00eeaea5292f8d376822b6688f))
* **ui:** update react-email monorepo ([#2987](https://github.com/monetr/monetr/issues/2987)) ([eebf71e](https://github.com/monetr/monetr/commit/eebf71e4f1a8290fa364479cae634f582b542fc1))
* **ui:** update rsbuild ([#2931](https://github.com/monetr/monetr/issues/2931)) ([6eb5030](https://github.com/monetr/monetr/commit/6eb503033587c4049ba534c4c849ed0fb59178e0))
* **ui:** update sentry-javascript monorepo to v10.42.0 ([#2985](https://github.com/monetr/monetr/issues/2985)) ([50916ef](https://github.com/monetr/monetr/commit/50916ef7359962a56d781c3cb94cf4f395efd9b4))


### Bug Fixes

* **api:** Always generate certificate on startup if needed ([56ed71e](https://github.com/monetr/monetr/commit/56ed71e821a29bb7390d15ea70207b4ccc14b404))
* **test:** Fixing test in CI/CD ([3d0df39](https://github.com/monetr/monetr/commit/3d0df3935c918067cc1cb1515b09dba755bae805))
* **ui:** Fix disabled date picker styles on iOS ([de45a10](https://github.com/monetr/monetr/commit/de45a10ad878a835c338570e69d6fdc6ffdfa4d5)), closes [#1533](https://github.com/monetr/monetr/issues/1533)
* **ui:** Fixed mask showing incorrectly in bank account dropdown ([a68a849](https://github.com/monetr/monetr/commit/a68a849fd6d7c9b1d404e0061252926144938172))
* **ui:** Fixed scroll bug with drawer on iOS mobile ([d6d2634](https://github.com/monetr/monetr/commit/d6d2634af515329b8fcb9839a606a3d4eef0ec2a))
* **ui:** Fixed select button not acting as disabled ([ea03362](https://github.com/monetr/monetr/commit/ea03362a0dfb2e51c8e3b563199965bfbcd741e4)), closes [#3000](https://github.com/monetr/monetr/issues/3000)
* **ui:** Fixing outdated katex dependency ([d3b6867](https://github.com/monetr/monetr/commit/d3b68676f8a8eb6aa30233afd45003a386e97d47))
* **ui:** More fixes for iOS drawer behavior ([8c33399](https://github.com/monetr/monetr/commit/8c333995401570fedb104c35f453c7009b9d789b))


### Miscellaneous

* Adding an additional test ([332de03](https://github.com/monetr/monetr/commit/332de03bd621e765273d816e558303ce55013ac7))
* Adding deprecation warning for ReCAPTCHA ([1538eb0](https://github.com/monetr/monetr/commit/1538eb0d199eee15ebbc4951403efc9c6c452aa2))
* Linting ([55c086f](https://github.com/monetr/monetr/commit/55c086f7815f8f94565405c849faf135ac539356))
* Linting code base ([6341b39](https://github.com/monetr/monetr/commit/6341b39c91b09a49c3e2265e8fe1a32114a8a5af))
* More migrations ([b21afe4](https://github.com/monetr/monetr/commit/b21afe4d9e500dd7611c9448247131fa58aa9e3b))
* More test ([2a140df](https://github.com/monetr/monetr/commit/2a140df5608e7936ad1175bf482c3ca825343c1a))
* No hardcoded timezone? ([5bb0774](https://github.com/monetr/monetr/commit/5bb077465eb49370ccb0bb3e549c91211e087140))
* Progress ([25a1cdb](https://github.com/monetr/monetr/commit/25a1cdb1b1b9f0018be95d343632b15ca24164c4))


### Refactor

* **api:** Adding `centroid` to transaction cluster ([f78afb6](https://github.com/monetr/monetr/commit/f78afb66552c5555aeafc09e2831c015d6479b8f))
* **api:** Adding e2e JWKS tests for Plaid. ([#2997](https://github.com/monetr/monetr/issues/2997)) ([ce6ffd1](https://github.com/monetr/monetr/commit/ce6ffd1f069cc08bc36234087e1fec5675bcda38))
* **api:** Adding test for transaction cluster deduping ([626b07b](https://github.com/monetr/monetr/commit/626b07b74245b1350b048a8bf03d831ea4b39e04))
* **api:** Migrate to the most up to date S3 SDK ([#2996](https://github.com/monetr/monetr/issues/2996)) ([7d5cedd](https://github.com/monetr/monetr/commit/7d5cedd70ef5a24a1af5c5d1d43bac6090b99d16)), closes [#2835](https://github.com/monetr/monetr/issues/2835)
* **ui:** Cleaning up some code comments ([e02ab69](https://github.com/monetr/monetr/commit/e02ab6936cd74bdca3c5531bd32f90b8498f6df3))
* **ui:** Migrate Drawer component from tailwind to scss modules ([5ccc91f](https://github.com/monetr/monetr/commit/5ccc91f7809732b47fb0308f12c0065c461b04b9))
* **ui:** More migrations to scss modules ([ea1e148](https://github.com/monetr/monetr/commit/ea1e1486b4d6418b96c651b27c6b7d802712af63))
* **ui:** More progress on styles ([#2981](https://github.com/monetr/monetr/issues/2981)) ([e6f3d30](https://github.com/monetr/monetr/commit/e6f3d3096977a04c412db68646e21ead2b6cef98))
* **ui:** More style improvements ([786e1be](https://github.com/monetr/monetr/commit/786e1beca101f2d0dae815a017dfe5920af08f36))
* **ui:** Use `"type": "module"` in package.json ([#2993](https://github.com/monetr/monetr/issues/2993)) ([54971a0](https://github.com/monetr/monetr/commit/54971a05ba2f699eb4b9ee9ac8f3b5255850b71e))

## [1.10.3](https://github.com/monetr/monetr/compare/v1.10.2...v1.10.3) (2026-03-03)


### Dependencies

* **ui:** update dependency @swc/core to v1.15.18 ([6341973](https://github.com/monetr/monetr/commit/6341973e9d64b57f4fb622cb15a8f330987c4854))


### Bug Fixes

* **test:** Fixing tests that fail in CI but work locally? ([04354d8](https://github.com/monetr/monetr/commit/04354d896945b67400b6774d163369f7edd5a5ad))
* **test:** This is what I get for pushing to main ([63a1b0b](https://github.com/monetr/monetr/commit/63a1b0bb1d2d6514023588f8713b07189dd177d6))
* **ui:** Don't generate an invalid last day of month rule ([a62b50d](https://github.com/monetr/monetr/commit/a62b50df979debe218d60010bca2c9cf4dd5666c)), closes [#2972](https://github.com/monetr/monetr/issues/2972)


### Miscellaneous

* Disabling bad test for now ([1f5e192](https://github.com/monetr/monetr/commit/1f5e19220f0d0cb3246b5c69a45ad720bf632553))

## [1.10.2](https://github.com/monetr/monetr/compare/v1.10.1...v1.10.2) (2026-03-01)


### Dependencies

* **ui:** update dependency autoprefixer to v10.4.27 ([#2966](https://github.com/monetr/monetr/issues/2966)) ([4c400a4](https://github.com/monetr/monetr/commit/4c400a482fecefcc4a2023efafdfdb9771c19de4))


### Bug Fixes

* **api:** Fixed lunch flow links not syncing automatically ([c7336d9](https://github.com/monetr/monetr/commit/c7336d9ad4e317c035239d78ccd120cc041ac7f6)), closes [#2970](https://github.com/monetr/monetr/issues/2970)

## [1.10.1](https://github.com/monetr/monetr/compare/v1.10.0...v1.10.1) (2026-02-28)


### Dependencies

* **ui:** update dependency @swc/core to v1.15.17 ([#2964](https://github.com/monetr/monetr/issues/2964)) ([e6174b0](https://github.com/monetr/monetr/commit/e6174b035c852fee53d84011b69453edff59c5b5))
* **ui:** update dependency satori to v0.19.2 ([#2944](https://github.com/monetr/monetr/issues/2944)) ([2d0ab45](https://github.com/monetr/monetr/commit/2d0ab45599ed1e05c35506edea63be826bb0e27b))


### Bug Fixes

* **ui:** Fixed overflow-x for long transaction names ([2d1651a](https://github.com/monetr/monetr/commit/2d1651afde2c333ed721a95c900525cbd41f5b94))

## [1.10.0](https://github.com/monetr/monetr/compare/v1.9.2...v1.10.0) (2026-02-28)

This release adds support for EU/UK/Global institutions for **self-hosted** monetr instances via [Lunch
Flow](https://lunchflow.app).

After upgrading to this version of monetr you can follow the guide here to get started:
https://monetr.app/documentation/use/lunch_flow/

Please note that this integration is still considered "Beta", if you run into any issues with the integration please
provide feedback!

### ⚠ BREAKING CHANGES

* **api:** This changes the API to treat link type as a string instead of an int.

### Features

* **api:** Add support for Redis/Valkey credentials ([#2957](https://github.com/monetr/monetr/issues/2957)) ([14322a1](https://github.com/monetr/monetr/commit/14322a1343e74126cc9254dac0615e8d6f63bbee))
* **api:** Adding Lunch Flow as a datasource ([#2857](https://github.com/monetr/monetr/issues/2857)) ([c361e89](https://github.com/monetr/monetr/commit/c361e89f0b1b39d6806882a2bc311df17f82ab2f))


### Dependencies

* **api:** update module github.com/alicebob/miniredis/v2 to v2.36.1 ([b1d75aa](https://github.com/monetr/monetr/commit/b1d75aa5a10ca6bff9462ae6a68aed705bbfd325))
* **api:** update module github.com/getsentry/sentry-go to v0.42.0 ([9541d73](https://github.com/monetr/monetr/commit/9541d73da84f6b39d375cc8138b685ffedb128c9))
* **api:** update module github.com/labstack/echo/v4 to v4.15.1 ([#2959](https://github.com/monetr/monetr/issues/2959)) ([e6124d4](https://github.com/monetr/monetr/commit/e6124d47d95a89e81ce17b304d9f962c514fc968))
* **api:** update module golang.org/x/crypto to v0.48.0 ([5e41d86](https://github.com/monetr/monetr/commit/5e41d86a805312d0d4e2d33a0f5dbdd4d640245a))
* **api:** update module golang.org/x/net to v0.50.0 ([faea1b3](https://github.com/monetr/monetr/commit/faea1b3b05bede371cebb9a69c74d64a09298b4e))
* **api:** Upgrading to Go 1.26.0 ([#2945](https://github.com/monetr/monetr/issues/2945)) ([7261dce](https://github.com/monetr/monetr/commit/7261dcec3f215d5d78aa209bbdf3881011c0fffd))
* **containers:** update ghcr.io/openbao/openbao docker tag to v2.5.0 ([#2939](https://github.com/monetr/monetr/issues/2939)) ([2795292](https://github.com/monetr/monetr/commit/2795292f8eed6af49b416508d4d2f78b51bdd7e1))
* **renovate:** update actions/cache action to v5 ([#2961](https://github.com/monetr/monetr/issues/2961)) ([c0fca56](https://github.com/monetr/monetr/commit/c0fca56dc6fda1bdb962f6bd1a22cf74227043e9))
* **renovate:** update dependency @biomejs/biome to v2.3.15 ([e1afb31](https://github.com/monetr/monetr/commit/e1afb3183aa8988ebae74432aa21e1797bd2e20c))
* **renovate:** update dependency @biomejs/biome to v2.4.2 ([bc1a0d5](https://github.com/monetr/monetr/commit/bc1a0d5fd6e06dc9cf190bb9e9322d13c13de0aa))
* **renovate:** update dependency @biomejs/biome to v2.4.4 ([#2963](https://github.com/monetr/monetr/issues/2963)) ([222825c](https://github.com/monetr/monetr/commit/222825c94f1ad49dc777215581ebaf07b894d535))
* **renovate:** update dependency go to v1.26.0 ([#2677](https://github.com/monetr/monetr/issues/2677)) ([01e80e6](https://github.com/monetr/monetr/commit/01e80e6e834780e17475506de964422e8a5eb17a))
* **renovate:** update github artifact actions ([#2962](https://github.com/monetr/monetr/issues/2962)) ([b9ea1f1](https://github.com/monetr/monetr/commit/b9ea1f1df5f351e39833e27546f66b6d7e4c06de))
* **renovate:** update jamesives/github-pages-deploy-action action to v4.8.0 ([#2819](https://github.com/monetr/monetr/issues/2819)) ([69c9831](https://github.com/monetr/monetr/commit/69c9831cc65316bf3d4077117cecec65692e59de))
* **renovate:** update module golang.org/x/tools/cmd/stringer to v0.42.0 ([#2906](https://github.com/monetr/monetr/issues/2906)) ([e199e00](https://github.com/monetr/monetr/commit/e199e009270ef879c745cc78f5be012813faec62))
* **ui:** update dependency @swc/core to v1.15.11 ([#2923](https://github.com/monetr/monetr/issues/2923)) ([0c3c336](https://github.com/monetr/monetr/commit/0c3c336e6d66f7f4d9106d30616ce3e8eec643f9))
* **ui:** update dependency @tanstack/react-query to v5.90.21 ([12b5d5a](https://github.com/monetr/monetr/commit/12b5d5a2898847bb9dd0370ddbbe5286bfbd3f62))
* **ui:** update dependency @testing-library/react to v16.3.2 ([c62daf4](https://github.com/monetr/monetr/commit/c62daf40ab09a3d8f6020452b6485536878694d1))
* **ui:** update dependency autoprefixer to v10.4.24 ([#2872](https://github.com/monetr/monetr/issues/2872)) ([283c0d2](https://github.com/monetr/monetr/commit/283c0d2e2ce3269c5b4340f08ef43284b1fb642f))
* **ui:** update dependency axios to v1.13.5 [security] ([031085e](https://github.com/monetr/monetr/commit/031085e00f7d7bf2257c153a65bb068e45a17c99))
* **ui:** update dependency cheerio to v1.2.0 ([#2940](https://github.com/monetr/monetr/issues/2940)) ([1ee90b8](https://github.com/monetr/monetr/commit/1ee90b8b4395f94207185c62112ae8cf50414802))
* **ui:** update dependency downshift to v9.3.0 ([#2941](https://github.com/monetr/monetr/issues/2941)) ([44bef73](https://github.com/monetr/monetr/commit/44bef7344552b1f021a01e22c60b25680606ba09))
* **ui:** update dependency downshift to v9.3.1 ([#2946](https://github.com/monetr/monetr/issues/2946)) ([b55cada](https://github.com/monetr/monetr/commit/b55cada4c4d39638a2fd50873386eacadbceeb60))
* **ui:** update dependency form-data to v4.0.5 ([#2842](https://github.com/monetr/monetr/issues/2842)) ([f66813d](https://github.com/monetr/monetr/commit/f66813d9b4b7115b94f070dcc9e857770fba105c))
* **ui:** update dependency lucide-react to v0.564.0 ([44856ab](https://github.com/monetr/monetr/commit/44856abddcec6e3d8fcab2b52ab544b944df557b))
* **ui:** update dependency next to v15.5.10 [security] ([#2915](https://github.com/monetr/monetr/issues/2915)) ([54a720a](https://github.com/monetr/monetr/commit/54a720afc25c9bab593afa2235d7f6714fb518d0))
* **ui:** update dependency next to v15.5.12 ([0ff23fd](https://github.com/monetr/monetr/commit/0ff23fd0a313420f24f6ee4d5acac99b7caa9d17))
* **ui:** update dependency react-dropzone to v14.4.1 ([#2943](https://github.com/monetr/monetr/issues/2943)) ([9af299f](https://github.com/monetr/monetr/commit/9af299fc1d782a0d8e3bee7d4ccbe69ddf551e18))
* **ui:** update sass ([#2948](https://github.com/monetr/monetr/issues/2948)) ([b8fab8f](https://github.com/monetr/monetr/commit/b8fab8fc6ed92375102e681c914cfd8490b7ccb6))
* **ui:** update sentry-javascript monorepo to v10.38.0 ([#2950](https://github.com/monetr/monetr/issues/2950)) ([ac2b587](https://github.com/monetr/monetr/commit/ac2b5878b8e41321168e5459d1c8449b10033a18))
* **ui:** update sentry-javascript monorepo to v10.39.0 ([a03bc50](https://github.com/monetr/monetr/commit/a03bc50e11ae0dcf00fff468fa0cec611e014530))


### Bug Fixes

* **api:** Fix database migration for Lunch Flow ([de40ab3](https://github.com/monetr/monetr/commit/de40ab3c06fe269e98010416cd3ac00311ed0351))
* **api:** Set the original name on bank accounts from Lunch Flow ([e3e2314](https://github.com/monetr/monetr/commit/e3e231468c0b9c24539ad615b9c3e5e9bbeea695))
* **billing:** Don't log errors for context canceled in billing code ([e72bc48](https://github.com/monetr/monetr/commit/e72bc4873513f3cd3b194788b2d8455ea16b2367))
* **docs:** Fixed dollar examples rendering as MathJax ([489b1dc](https://github.com/monetr/monetr/commit/489b1dc88e84b3ddc9f86a5cbd49904a8e38256f)), closes [#2917](https://github.com/monetr/monetr/issues/2917)
* **test:** Fixing failing tests around certain timestamps ([bad51ba](https://github.com/monetr/monetr/commit/bad51ba9b5a5de02fc69f2a2381c2cbea2404a9a)), closes [#2884](https://github.com/monetr/monetr/issues/2884)
* **ui:** Fix width of transactions view on mobile ([739064e](https://github.com/monetr/monetr/commit/739064e99fc137e2d73498a7c09d65e0c1409a2a))
* **ui:** Fixed showing setup screen when links fail to load ([81e7fde](https://github.com/monetr/monetr/commit/81e7fde03ad816348f498f065e31b131105200e7))


### Miscellaneous

* release 1.10.0 ([730439a](https://github.com/monetr/monetr/commit/730439a86c0fcefc0655a82240a0c79ca9f9b8a3))
* **ui:** Cleaning up console.log code ([dd6524d](https://github.com/monetr/monetr/commit/dd6524d3bc0ad45a77408f57689383a93a6c142d))


### Refactor

* **api:** Make `mask` in API responses nullable ([27743fc](https://github.com/monetr/monetr/commit/27743fc93e8a04f8c7800f3fc1b16899de0a3d20))
* **api:** Refactoring storage code ([#2947](https://github.com/monetr/monetr/issues/2947)) ([9baecca](https://github.com/monetr/monetr/commit/9baecca621bc5b0ed1e98e1b85788003df4c48e5))

## [1.9.2](https://github.com/monetr/monetr/compare/v1.9.1...v1.9.2) (2026-02-07)


### Dependencies

* **ui:** update dependency @imagemagick/magick-wasm to v0.0.38 ([#2921](https://github.com/monetr/monetr/issues/2921)) ([5a3a99c](https://github.com/monetr/monetr/commit/5a3a99ce98167555043bb8f673e4bb1727997359))


### Bug Fixes

* **ui:** Fixed issue when updating an expense date ([5ed42aa](https://github.com/monetr/monetr/commit/5ed42aaec5121b4215526c05c49339a7d4a93241)), closes [#2918](https://github.com/monetr/monetr/issues/2918)

## [1.9.1](https://github.com/monetr/monetr/compare/v1.9.0...v1.9.1) (2026-02-06)


### Dependencies

* **api:** update module github.com/getsentry/sentry-go to v0.41.0 ([#2901](https://github.com/monetr/monetr/issues/2901)) ([335cc4d](https://github.com/monetr/monetr/commit/335cc4d5cdeb50dac58eff2ae3f614f54145aa31))
* **api:** update module github.com/openbao/openbao/api/v2 to v2.5.1 ([#2919](https://github.com/monetr/monetr/issues/2919)) ([9c75a67](https://github.com/monetr/monetr/commit/9c75a673c1647819e5078e96274c22e726a1a981))
* **api:** update module github.com/sirupsen/logrus to v1.9.4 ([#2898](https://github.com/monetr/monetr/issues/2898)) ([c45476f](https://github.com/monetr/monetr/commit/c45476f2be105d9f0e89f684cac39872f448d184))
* **api:** update module golang.org/x/crypto to v0.47.0 ([#2902](https://github.com/monetr/monetr/issues/2902)) ([34f89f9](https://github.com/monetr/monetr/commit/34f89f97e589d9a4295a96d4cc6d0f6176d2cac9))
* **renovate:** update dependency @biomejs/biome to v2.3.14 ([#2913](https://github.com/monetr/monetr/issues/2913)) ([78a7d7d](https://github.com/monetr/monetr/commit/78a7d7dfeb68d2c4270ac2f8f04eb5e4c75bfd58))
* **ui:** update dependency @swc/core to v1.15.10 ([#2893](https://github.com/monetr/monetr/issues/2893)) ([8943447](https://github.com/monetr/monetr/commit/89434471fc49a1f8978db9090d1bb1963597aa65))
* **ui:** update dependency @tanstack/react-query to v5.90.19 ([#2899](https://github.com/monetr/monetr/issues/2899)) ([d87b22e](https://github.com/monetr/monetr/commit/d87b22e694856617c6053ad75a552e849df7014f))
* **ui:** update dependency @testing-library/react to v16.3.1 ([#2871](https://github.com/monetr/monetr/issues/2871)) ([92a208d](https://github.com/monetr/monetr/commit/92a208d0e451ef3604eff9e00adbfea1841fdf61))
* **ui:** update dependency lucide-react to v0.562.0 ([#2907](https://github.com/monetr/monetr/issues/2907)) ([1c29d3d](https://github.com/monetr/monetr/commit/1c29d3df49d72ac2b0c6deb96e7b4d9090d94d99))
* **ui:** update dependency tailwindcss to v3.4.19 ([#2864](https://github.com/monetr/monetr/issues/2864)) ([2efdb3a](https://github.com/monetr/monetr/commit/2efdb3a606a78a838cc856b0db7acef511c9e61e))
* **ui:** update rsbuild ([#2908](https://github.com/monetr/monetr/issues/2908)) ([e5c84e3](https://github.com/monetr/monetr/commit/e5c84e349b7838d03ff07469150009b3bee7d9fb))
* **ui:** update sass ([#2900](https://github.com/monetr/monetr/issues/2900)) ([eec82b3](https://github.com/monetr/monetr/commit/eec82b3f736e0072053000150b6bd9a9808412b0))
* **ui:** update sentry-javascript monorepo to v10.35.0 ([#2909](https://github.com/monetr/monetr/issues/2909)) ([c15681a](https://github.com/monetr/monetr/commit/c15681a7e30d0b89e7d195cacceffe111a84fd24))


### Bug Fixes

* **api:** Re-adding fused-multiply-add x86 implementations ([#2911](https://github.com/monetr/monetr/issues/2911)) ([4761174](https://github.com/monetr/monetr/commit/476117479500200ef2652966ff8c638b49b1d0fa)), closes [#2695](https://github.com/monetr/monetr/issues/2695)
* **ui:** Don't let 1password autofill in combo boxes ([3d1d36d](https://github.com/monetr/monetr/commit/3d1d36d98c6e5bebd2dc13d0ce89d07eae24d9ec))
* **ui:** Fixed Add transaction button rendering wrong ([c79385b](https://github.com/monetr/monetr/commit/c79385beb6c101120437411658f9baaa70b388ac))
* **ui:** Fixed bug with select frequency dropdown ([c79385b](https://github.com/monetr/monetr/commit/c79385beb6c101120437411658f9baaa70b388ac))
* **ui:** Fixed logout button being too close to the bottom ([c79385b](https://github.com/monetr/monetr/commit/c79385beb6c101120437411658f9baaa70b388ac))
* **ui:** Fixed view height of manual setup wizard ([c79385b](https://github.com/monetr/monetr/commit/c79385beb6c101120437411658f9baaa70b388ac))
* **ui:** Handle logout with sentry user ([c8fa523](https://github.com/monetr/monetr/commit/c8fa523091b3075b688cd4c9838a6edd2da97aed))
* **ui:** Several UI improvements and bug fixes ([c79385b](https://github.com/monetr/monetr/commit/c79385beb6c101120437411658f9baaa70b388ac))


### Miscellaneous

* **build:** Updating staging container registry ([f4480b9](https://github.com/monetr/monetr/commit/f4480b9753cfa3fb1a07dcc43089db12deb44081))
* **deps:** Bump diff from 4.0.2 to 4.0.4 ([#2912](https://github.com/monetr/monetr/issues/2912)) ([3b821df](https://github.com/monetr/monetr/commit/3b821df48faa9983541a2ed981d7de47de13bf96))
* **deps:** Bump next from 15.5.9 to 15.5.10 in /docs ([#2920](https://github.com/monetr/monetr/issues/2920)) ([8b81c67](https://github.com/monetr/monetr/commit/8b81c67c5d4647bb3acaaec42893806dc11d8c32))
* **ui:** Lint link create file ([cee0d34](https://github.com/monetr/monetr/commit/cee0d342913e6b62d99b0360497d3b5587222473))


### Documentation

* Remove outdated documentation ([d84b70d](https://github.com/monetr/monetr/commit/d84b70d07145f0b8bafab8293fb95d00d6c6b2f2))

## [1.9.0](https://github.com/monetr/monetr/compare/v1.8.3...v1.9.0) (2026-01-13)


### Features

* **api:** Adding support for OpenBao as a KMS provider ([#2889](https://github.com/monetr/monetr/issues/2889)) ([b09f55f](https://github.com/monetr/monetr/commit/b09f55f04e7a1e9313722e3683f53e0c118bb26e))


### Dependencies

* **renovate:** update dependency @biomejs/biome to v2.3.11 ([#2891](https://github.com/monetr/monetr/issues/2891)) ([04907b3](https://github.com/monetr/monetr/commit/04907b3479a880a89c8c5dfe6f49c747cf3359bf))
* **renovate:** update module golang.org/x/tools/cmd/stringer to v0.40.0 ([6918ee5](https://github.com/monetr/monetr/commit/6918ee5f6ecf3b3f2e9d7de3082533894a7d4b55))
* **ui:** update dependency @tanstack/react-query to v5.90.16 ([#2874](https://github.com/monetr/monetr/issues/2874)) ([99b9099](https://github.com/monetr/monetr/commit/99b90992e1f8dea4f8abf9316bbe75ef8f910f5f))
* **ui:** update dependency react-router-dom to v6.30.3 ([#2895](https://github.com/monetr/monetr/issues/2895)) ([72f85d1](https://github.com/monetr/monetr/commit/72f85d1827ff31e401512b722b510702db1f871c))


### Refactor

* **ui:** Fixing lint issues ([d5a9c88](https://github.com/monetr/monetr/commit/d5a9c88d2441320e16fcfc2683700ced87d7f5b0))


### Documentation

* Bump security.txt expiration date ([1a7548e](https://github.com/monetr/monetr/commit/1a7548e23737807f8862dc1d980e43b7908d3bcd))
* Minor documentation improvements ([0058871](https://github.com/monetr/monetr/commit/00588718964f4456c70d34a0b8991c6125254c70))

## [1.8.3](https://github.com/monetr/monetr/compare/v1.8.2...v1.8.3) (2026-01-06)


### Dependencies

* **api:** update module github.com/getsentry/sentry-go to v0.40.0 ([#2876](https://github.com/monetr/monetr/issues/2876)) ([66d992a](https://github.com/monetr/monetr/commit/66d992a4e738e0bf45af4864752a58bc80f8cd51))


### Bug Fixes

* **api:** Improvements to API to remove links ([a5f7f34](https://github.com/monetr/monetr/commit/a5f7f34bc160f19c48dc014fb81691c1f717c13b))
* **build:** Fixed weird babel cache issue ([19cbe2f](https://github.com/monetr/monetr/commit/19cbe2f2b5039e11b0e91374e6499fc8d7c804e2))
* **ui:** Don't send errors to Sentry from browser extensions ([4f3fa38](https://github.com/monetr/monetr/commit/4f3fa38e12e18df8938686e1bf4c957533916753))
* **ui:** Fixed layout of email verification pages ([661f5dd](https://github.com/monetr/monetr/commit/661f5dd0b8c97f512ab442bacbb93368ed37fdb2))
* **ui:** Fixed layout of the forgot password page ([72954ef](https://github.com/monetr/monetr/commit/72954ef2dbda6344aef012db35c7613fbf47fcc4))

## [1.8.2](https://github.com/monetr/monetr/compare/v1.8.1...v1.8.2) (2026-01-04)


### Bug Fixes

* **ui:** Fix top nav buttons not rendering properly ([1a2a526](https://github.com/monetr/monetr/commit/1a2a526bf2258597dec0c5a9cec9f3cae9f36405))

## [1.8.1](https://github.com/monetr/monetr/compare/v1.8.0...v1.8.1) (2026-01-04)


### Dependencies

* **api:** update module github.com/labstack/echo/v4 to v4.15.0 ([#2877](https://github.com/monetr/monetr/issues/2877)) ([666acf2](https://github.com/monetr/monetr/commit/666acf2aadbfc56adacdf5126f8c0d3638f4f001))
* **ui:** update dependency @untitaker/hyperlink to v0.2.0 ([#2883](https://github.com/monetr/monetr/issues/2883)) ([cfd81a8](https://github.com/monetr/monetr/commit/cfd81a828d34850ba0ce307a3997584b748f5bbf))


### Bug Fixes

* **api:** Handle deadline exceeded errors from the database ([307173f](https://github.com/monetr/monetr/commit/307173fff06c4e8d2741706fb894ab59309ef6eb))
* **api:** Moving away from deprecated timeout middleware ([a220789](https://github.com/monetr/monetr/commit/a2207896e1101591a86a9d93cb189427bb5f0ebd))
* **ui:** Fixed styles of manual setup page ([31e7ae9](https://github.com/monetr/monetr/commit/31e7ae97320ef35f6fc504fcdcd62cee7e51759e))
* **ui:** Make the top navigation bar fixed ([1ae179a](https://github.com/monetr/monetr/commit/1ae179ad443f4e8159de3230c656d3b2e4a8f145))

## [1.8.0](https://github.com/monetr/monetr/compare/v1.7.0...v1.8.0) (2026-01-04)


### Features

* **api:** Adding way to update plaid webhook URL ([84a40d9](https://github.com/monetr/monetr/commit/84a40d99cd744433c2171491b302f1811f67fe3e))
* **ui:** Improve infinite scroll transactions ([af03713](https://github.com/monetr/monetr/commit/af0371326e4b4dbc496ef16975456a87b8e8ebae))


### Dependencies

* **api:** update module aidanwoods.dev/go-paseto to v1.6.0 ([#2875](https://github.com/monetr/monetr/issues/2875)) ([6b7a077](https://github.com/monetr/monetr/commit/6b7a07786de5f079a347605d7d85f0ba4892f5cb))
* **api:** update module github.com/getsentry/sentry-go to v0.37.0 ([#2832](https://github.com/monetr/monetr/issues/2832)) ([3ad5d08](https://github.com/monetr/monetr/commit/3ad5d0866676c812c9c2d30b63922eda7f60ab62))
* **api:** update module github.com/spf13/cobra to v1.10.2 ([#2853](https://github.com/monetr/monetr/issues/2853)) ([e973363](https://github.com/monetr/monetr/commit/e97336356b21bdc3eb75e285f5f1af4ce8aa6fe6))
* **api:** update module golang.org/x/crypto to v0.44.0 ([#2830](https://github.com/monetr/monetr/issues/2830)) ([f981cf1](https://github.com/monetr/monetr/commit/f981cf1f209c60b1a27f655f3e55e9c111acb3b5))
* **api:** update module golang.org/x/crypto to v0.45.0 [security] ([#2845](https://github.com/monetr/monetr/issues/2845)) ([cbaa498](https://github.com/monetr/monetr/commit/cbaa49842ba4b57ac39177047c4b12df63710105))
* **api:** update module golang.org/x/net to v0.47.0 ([#2834](https://github.com/monetr/monetr/issues/2834)) ([7923c2b](https://github.com/monetr/monetr/commit/7923c2b59bc7b58a3a0ed2e58f9500e56feecd26))
* **renovate:** update dependency @biomejs/biome to v2.3.10 ([#2870](https://github.com/monetr/monetr/issues/2870)) ([aab8bcf](https://github.com/monetr/monetr/commit/aab8bcf7dc792b4dc8e05a4ed31fc75aa9e0bde6))
* **renovate:** update dependency @biomejs/biome to v2.3.5 ([#2823](https://github.com/monetr/monetr/issues/2823)) ([9334c02](https://github.com/monetr/monetr/commit/9334c02ce0fb7cc06f14d5be9c6a73e930ebc145))
* **renovate:** update dependency @biomejs/biome to v2.3.6 ([#2839](https://github.com/monetr/monetr/issues/2839)) ([3845084](https://github.com/monetr/monetr/commit/3845084d27c71e43c2070548ee29655e4d2e709f))
* **renovate:** update dependency @biomejs/biome to v2.3.8 ([#2850](https://github.com/monetr/monetr/issues/2850)) ([70cc544](https://github.com/monetr/monetr/commit/70cc544c5d49cc001fd5aa1ee0f3f06bb1659dd4))
* **renovate:** update dependency @biomejs/biome to v2.3.9 ([#2867](https://github.com/monetr/monetr/issues/2867)) ([702b3f5](https://github.com/monetr/monetr/commit/702b3f52dd69eb65d485b3115fb409e673ac7fb2))
* **ui:** update dependency @imagemagick/magick-wasm to v0.0.37 ([#2824](https://github.com/monetr/monetr/issues/2824)) ([cecc7a6](https://github.com/monetr/monetr/commit/cecc7a6dfc171b9fa1af5d23ba6f18b54dbc0c6a))
* **ui:** update dependency @swc/core to v1.15.1 ([#2825](https://github.com/monetr/monetr/issues/2825)) ([01f8a39](https://github.com/monetr/monetr/commit/01f8a39c009cc1a2eeb14c6b6148bbb6934fc4bc))
* **ui:** update dependency @swc/core to v1.15.2 ([#2837](https://github.com/monetr/monetr/issues/2837)) ([be1f399](https://github.com/monetr/monetr/commit/be1f399ced179cca63a3ad9b6b7d0a7d44565b31))
* **ui:** update dependency @swc/core to v1.15.3 ([#2854](https://github.com/monetr/monetr/issues/2854)) ([ad722b5](https://github.com/monetr/monetr/commit/ad722b5ca16925cefbeee9adeadc0098a6847a30))
* **ui:** update dependency @swc/core to v1.15.7 ([#2869](https://github.com/monetr/monetr/issues/2869)) ([25745ef](https://github.com/monetr/monetr/commit/25745eff441aefcf93054df41122b0584cbe7527))
* **ui:** update dependency @tanstack/react-query to v5.90.10 ([#2840](https://github.com/monetr/monetr/issues/2840)) ([1e584d3](https://github.com/monetr/monetr/commit/1e584d33a188ef7b6144ec77b8ff566bfae4bc33))
* **ui:** update dependency @tanstack/react-query to v5.90.12 ([#2855](https://github.com/monetr/monetr/issues/2855)) ([02c809c](https://github.com/monetr/monetr/commit/02c809c78011b45cb3797ccec6e87404fc3266f7))
* **ui:** update dependency @tanstack/react-query to v5.90.8 ([#2826](https://github.com/monetr/monetr/issues/2826)) ([e0dadcf](https://github.com/monetr/monetr/commit/e0dadcf047777cc65f2a1be96b3c94b6c2701a04))
* **ui:** update dependency autoprefixer to v10.4.22 ([#2827](https://github.com/monetr/monetr/issues/2827)) ([c8265ff](https://github.com/monetr/monetr/commit/c8265ff04c9a5a71345f9b208edc3f281f0aa06c))
* **ui:** update dependency axios to v1.13.2 ([#2813](https://github.com/monetr/monetr/issues/2813)) ([e8981b8](https://github.com/monetr/monetr/commit/e8981b8708db8c6ff0aab67aec418ee847bbcacb))
* **ui:** update dependency downshift to v9.0.13 ([#2856](https://github.com/monetr/monetr/issues/2856)) ([5947845](https://github.com/monetr/monetr/commit/59478450dadb98354d0b6b9d414c2625c702c4de))
* **ui:** update dependency formik to v2.4.9 ([#2828](https://github.com/monetr/monetr/issues/2828)) ([e85a161](https://github.com/monetr/monetr/commit/e85a1612c6ef2f3736754f9f7791f796a062b754))
* **ui:** update dependency lucide-react to v0.553.0 ([#2807](https://github.com/monetr/monetr/issues/2807)) ([71da89c](https://github.com/monetr/monetr/commit/71da89c3727e63fa41746194fceed6112688cf72))
* **ui:** update dependency next to v15.5.7 [security] ([#2852](https://github.com/monetr/monetr/issues/2852)) ([f0cea49](https://github.com/monetr/monetr/commit/f0cea49e653687eddd113257a177f7464fa271fd))
* **ui:** update dependency next to v15.5.8 [security] ([#2859](https://github.com/monetr/monetr/issues/2859)) ([d12df62](https://github.com/monetr/monetr/commit/d12df62aa05270948495cb4e81b86db9b12ba649))
* **ui:** update dependency next to v15.5.9 ([#2861](https://github.com/monetr/monetr/issues/2861)) ([49f634e](https://github.com/monetr/monetr/commit/49f634e61f0b8d6afbda61129aca6433ce1abb88))
* **ui:** update dependency react-router-dom to v6.30.2 ([#2843](https://github.com/monetr/monetr/issues/2843)) ([150172e](https://github.com/monetr/monetr/commit/150172ee5b8ceab8a452b6e1eaca568ef5e7951d))
* **ui:** update dependency spellchecker-cli to v7.0.2 ([#2862](https://github.com/monetr/monetr/issues/2862)) ([435a67e](https://github.com/monetr/monetr/commit/435a67e7b08d26abd5375b04bb29ce365f473927))
* **ui:** update rsbuild ([#2829](https://github.com/monetr/monetr/issues/2829)) ([516a95b](https://github.com/monetr/monetr/commit/516a95b91f8bedff999511c308f463b51174115f))
* **ui:** update rsbuild ([#2865](https://github.com/monetr/monetr/issues/2865)) ([dfc5e47](https://github.com/monetr/monetr/commit/dfc5e47fcfd16345e526e7fddc494608d6c26deb))
* **ui:** update rsbuild ([#2873](https://github.com/monetr/monetr/issues/2873)) ([aaa5c41](https://github.com/monetr/monetr/commit/aaa5c418858f49aad777224bd092b264f9e151fe))


### Bug Fixes

* **api:** Don't recalculate neighbors on noisy points ([a44122f](https://github.com/monetr/monetr/commit/a44122f0276bf3d0471bd42a35ba71b611cfcb37))
* **api:** Don't report non-actionable errors to sentry ([c045e85](https://github.com/monetr/monetr/commit/c045e854df034940f501e605b07f24eb889f7ea4))
* **api:** Fixed OFX imports with some missing amounts ([fe72fc9](https://github.com/monetr/monetr/commit/fe72fc9ba5632f05a51188aa335ecbe22d37a08d)), closes [#2838](https://github.com/monetr/monetr/issues/2838)
* **api:** Fixed round tripper error handling ([0730f48](https://github.com/monetr/monetr/commit/0730f48a0944bb12a977e1033f960806720884ff))
* **api:** Fixed sentry no instrumentation warning ([aed650d](https://github.com/monetr/monetr/commit/aed650daf5bd781eb69409db253b1e3b30c0bddf))
* **api:** Fixing dumb mistake in similar transactions ([a14b48d](https://github.com/monetr/monetr/commit/a14b48dca99a89bd3bd70bcd2c2a7d1986496ac3))
* **api:** Fixing how spans are finished for background jobs ([022cda6](https://github.com/monetr/monetr/commit/022cda6d9ec0a5d9ca10e77b14326a9f27ad4c96))
* **api:** Fixing similar transaction panic ([5f45349](https://github.com/monetr/monetr/commit/5f45349bb1a4e4ce71b25d6cd550708c258ff4d8)), closes [#2833](https://github.com/monetr/monetr/issues/2833)
* **api:** Reduce number of queries needed for similar transactions ([cf43d8b](https://github.com/monetr/monetr/commit/cf43d8b2cce4021ec25ea1c6ca9c476c4523b636))
* **api:** Throw out stopwords at the tokenization stage ([d5936f0](https://github.com/monetr/monetr/commit/d5936f016f727563e3e7a0a02d86fe0bd2ad632c))
* **api:** Use additional original name for similar transactions ([e0dd6ec](https://github.com/monetr/monetr/commit/e0dd6ec2722165ee5cd5e1d53b12507868ae06e3))
* **test:** Fixing mobile sidebar breaking tests ([4add086](https://github.com/monetr/monetr/commit/4add08665a0e1e2d290998290d8e502eaa93a03a))
* **test:** Fixing weird test failures? ([f776cca](https://github.com/monetr/monetr/commit/f776cca36a9563794facf87769dd581703308427))
* **ui:** Actually fix text wrapping for real ([d75e384](https://github.com/monetr/monetr/commit/d75e384e2dc190f7b5670234039625ac757b13da))
* **ui:** Adding iOS status bar meta tag ([1f10f28](https://github.com/monetr/monetr/commit/1f10f287c9ad637005578aeeadace5b1800f65b8))
* **ui:** Fix free-to-use amount wrapping on mobile ([edbded5](https://github.com/monetr/monetr/commit/edbded5921c15533169b9c23531dfaab140048a2))
* **ui:** Fix login page styles in new view ([b011841](https://github.com/monetr/monetr/commit/b011841847ead5647a5c542ed8f64010d174c46f))
* **ui:** Fix mobile modal buttons being offscreen ([bddf1d8](https://github.com/monetr/monetr/commit/bddf1d8cff2b0b36e7d1dc60834a7db8518e2c25))
* **ui:** Fix sidebar issues with new styles ([add787d](https://github.com/monetr/monetr/commit/add787d1033bf1320ab3a65367834d8bb38cd1a3))
* **ui:** Fixed a few small issues in the UI ([442001e](https://github.com/monetr/monetr/commit/442001ea83426c9a6d67f8ad5bec090a8be1c3b0))
* **ui:** Fixed bad logo import ([52efdc8](https://github.com/monetr/monetr/commit/52efdc85965ad682753d95bb34e13e38f9d8ab2a))
* **ui:** Fixed drawer padding on mobile ([75f52ee](https://github.com/monetr/monetr/commit/75f52ee00cf42e0be9ab7cc55ce3ffaf3dc111b2))
* **ui:** Fixed issue with sidebar not hiding after navigation ([25bad3b](https://github.com/monetr/monetr/commit/25bad3b261a60891cc71593b95a24fd4e1c06de3))
* **ui:** Fixed layout bugs on register pages + ngrok local dev ([3b7cc61](https://github.com/monetr/monetr/commit/3b7cc614023770646cee502c3c5080c07d44ae97))
* **ui:** Fixing issue with sanitizing locale names ([1c7bd20](https://github.com/monetr/monetr/commit/1c7bd20261b50edf120aaf63d5cb2dcb1d54e8c0))
* **ui:** Fixing loading state of avatar on transaction details ([6390ff6](https://github.com/monetr/monetr/commit/6390ff665f0258ac41263e21284202dcdfa07de1))
* **ui:** Fixing more layout issues with the new styles ([f004931](https://github.com/monetr/monetr/commit/f00493183829d35464021a42ceda0008d49862c1))
* **ui:** Fixing viewport fit attribute ([3dbf261](https://github.com/monetr/monetr/commit/3dbf2614e40670eb675ceffe33d11b22a347631c))
* **ui:** Handle authentication errors properly ([304c37c](https://github.com/monetr/monetr/commit/304c37cec9d1c7e1e4210f40f50fe525a5d45a0a))
* **ui:** Trying another fix for iOS and drawer issues ([2751657](https://github.com/monetr/monetr/commit/27516576141a4d1e82aeb71b5a1039ca64ee94f2))
* **ui:** Trying to fix drawer flicker behavior on iOS ([643b148](https://github.com/monetr/monetr/commit/643b14866f86cfaa2e2054849d0456cfcd649ebb))
* **ui:** Trying to fix how modals work on mobile ([91281af](https://github.com/monetr/monetr/commit/91281afe2737959adeb00849d1d997ed9102aeb3))
* **ui:** Trying to fix scroll container for new page ([2840902](https://github.com/monetr/monetr/commit/2840902916ed41f1977de07fe49fb0a898cff307))
* **ui:** Tweaking env safe inset area for drawer ([118fb37](https://github.com/monetr/monetr/commit/118fb3751430fe6663bed93e71c0a0cbed0a701b))
* **ui:** Undoing something for testing on mobile ([2b0067f](https://github.com/monetr/monetr/commit/2b0067ffce0339da293d46481659e88af6284d6f))


### Miscellaneous

* **api:** Adding more transaction validation ([eb483b4](https://github.com/monetr/monetr/commit/eb483b4b88bdda21cfe3dd2903ef8e2b164e165c))
* **api:** Tweak what words are used in similar calculations ([3334d7b](https://github.com/monetr/monetr/commit/3334d7bf64d727be73132e4814a370c438e8b6af))
* **api:** Tweaked database address string ([2acec71](https://github.com/monetr/monetr/commit/2acec711f917df46b0be1e4c5b559c64e73ef4f1))
* **api:** Tweaking similarity again ([97e1ccb](https://github.com/monetr/monetr/commit/97e1ccb49c3d1bf48e7e466ad2893282200d16e2))
* Fixing lint warnings ([43f3568](https://github.com/monetr/monetr/commit/43f35689bb8b204c784e1aa8bedcba6f15c65517))
* Fixing linting issues ([e8f6dc6](https://github.com/monetr/monetr/commit/e8f6dc67bbd73b22b7230c0c8100855e54a6cb53))
* Removing unused http client code ([3bf40df](https://github.com/monetr/monetr/commit/3bf40df4de621905f4317afb35103a0ab5194614))
* Tweaking sidebar styles ([f413081](https://github.com/monetr/monetr/commit/f4130819da73b54572b0c3cabdc964229fe8752f))
* **ui:** Cleaning up old eslint comments ([87bf157](https://github.com/monetr/monetr/commit/87bf157838aca9f146536acf9e9b3fee559f7e2e))
* **ui:** Testing ios drawer scroll bug ([65afc7d](https://github.com/monetr/monetr/commit/65afc7d316303581f79e31dac4347c514e3431de))
* Undoing a test for the drawer component ([2372503](https://github.com/monetr/monetr/commit/23725033a5bb091acbf439a872e218d780fc8e1e))
* Updating deepsource badge in readme ([5147710](https://github.com/monetr/monetr/commit/5147710c52cdd7ed40c051965407d5e801e20ed7))
* Updating README ([1656728](https://github.com/monetr/monetr/commit/1656728578cf2ce3ed49695de1a13ee318470e86))


### Refactor

* **api:** Adding new method of parsing amounts ([77f230e](https://github.com/monetr/monetr/commit/77f230e2452aa3ad1ae9f252cdc9dc3043c7ec43))
* **api:** Tweaking transaction similarity again ([027e180](https://github.com/monetr/monetr/commit/027e1807f094f1032637a118e5efeab32eb50eed))
* **ui:** Adding basic layout CSS modules ([986b967](https://github.com/monetr/monetr/commit/986b967d16bc181ce3a489379e5cdd3d6a0c82a0))
* **ui:** Change sticky transaction date headers ([7399eee](https://github.com/monetr/monetr/commit/7399eeece59e82bb21af083c10ad0ce9c787d212))
* **ui:** Improving calendar month picker buttons ([e211ae4](https://github.com/monetr/monetr/commit/e211ae43d3854dc08d213cc5b69954c7d5de4242))
* **ui:** Migrating more things to Typography component ([83e879c](https://github.com/monetr/monetr/commit/83e879cc3d9340a624eee808bb8ebb1df3afc26e))
* **ui:** More UI improvements as I move away from tailwind ([65f27e6](https://github.com/monetr/monetr/commit/65f27e6d9a9816cafccaa6ca94a16b73a1b1967c))
* **ui:** Move recurrence code out of components ([773edd9](https://github.com/monetr/monetr/commit/773edd971405cca1a6e627c9f8353515c70ace98))
* **ui:** Movinng more components to CSS modules ([97bbd1c](https://github.com/monetr/monetr/commit/97bbd1c6c9a38e5b4af198982a35b16dcdf9477a))
* **ui:** Rebuilding scroll containers in order to improve mobile ([aa9f572](https://github.com/monetr/monetr/commit/aa9f572603ae1599a4b0784bd35c2163df13af4a))
* **ui:** Tweaking safe area inset for bank sidebar ([5ab5d08](https://github.com/monetr/monetr/commit/5ab5d08b7f80cd0e12fc299713ea2d1bc98be192))
* **ui:** Updating biome config ([d085d5d](https://github.com/monetr/monetr/commit/d085d5d85efa8cbbd677a8d462900978fa0bee67))


### Documentation

* **blog:** Blog post on monetr's similar transactions ([#2509](https://github.com/monetr/monetr/issues/2509)) ([5824ca7](https://github.com/monetr/monetr/commit/5824ca7626dbfdb392cab6ea186f8c4c4afe045c))
* **blog:** Fix spelling mistake ([fc124a1](https://github.com/monetr/monetr/commit/fc124a140e053297e308b69bed90ff9ca2ad7d4a))
* **configure:** Adding frontmatter for Plaid configuration ([b6d5a91](https://github.com/monetr/monetr/commit/b6d5a910e65504d00ab18a3a4577ae4050cb881c))
* Fix typo in kubernetes configmap example ([761131f](https://github.com/monetr/monetr/commit/761131f24159946c44cb19d92a8f95900392d38c))
* Fixed typo in example configuration yaml ([#2846](https://github.com/monetr/monetr/issues/2846)) ([efec895](https://github.com/monetr/monetr/commit/efec895ff8b2fbb0c44965106b105707fd7bd733))
* Removing customer support chat bubble ([a621341](https://github.com/monetr/monetr/commit/a621341d65a04ea461db19e13736e1434d0dd7bc))

## [1.7.0](https://github.com/monetr/monetr/compare/v1.6.0...v1.7.0) (2025-11-12)


### Features

* **api:** Improve similar transaction calculations ([603748a](https://github.com/monetr/monetr/commit/603748a09b76f66c665bd36245ba9e13e9da9c1c))
* **ui:** Add react-compiler to frontend build ([7f0a92e](https://github.com/monetr/monetr/commit/7f0a92e2b65bde5ed4aafd83a087195735c5493d))
* **ui:** Adding transactions to expense details view ([acd4dda](https://github.com/monetr/monetr/commit/acd4ddab12efb666ca6b631b97f492af81e52a5d))
* **ui:** Implemented some Locale based date formatting ([73cfaef](https://github.com/monetr/monetr/commit/73cfaef593d31add8e57f69319d34bd66c16f3de))
* **ui:** Improving loading state of transaction details view ([b130bad](https://github.com/monetr/monetr/commit/b130bad67aac6380200216e9f40c65d0df5e7dd0))
* **ui:** More date formatting improvements ([b216027](https://github.com/monetr/monetr/commit/b216027de060a3321d43c785e1a4a8d2028bb6df))
* **ui:** Move TOTP modal into its own lazy loading ([37b4f04](https://github.com/monetr/monetr/commit/37b4f043d8313a7af10d05469560defd4e187611))
* **ui:** Splitting out some components asynchronously ([15aa904](https://github.com/monetr/monetr/commit/15aa904e9a8953824b6d01b6c21076e488ca3978))


### Dependencies

* **renovate:** update dependency @biomejs/biome to v2.3.4 ([#2811](https://github.com/monetr/monetr/issues/2811)) ([32925c8](https://github.com/monetr/monetr/commit/32925c85cba241c27074b20bdbbc52ccaa17531e))
* **renovate:** update getsentry/action-release action to v3 ([#2784](https://github.com/monetr/monetr/issues/2784)) ([91a08ae](https://github.com/monetr/monetr/commit/91a08ae5f9f12d414fc0a47a85e648153899f76c))
* **ui:** update dependency @swc/core to v1.15.0 ([#2817](https://github.com/monetr/monetr/issues/2817)) ([6f03f6f](https://github.com/monetr/monetr/commit/6f03f6f4a61805e01ba3cb4d44b30bde6c213d15))
* **ui:** update dependency @tanstack/react-query to v5.90.7 ([#2812](https://github.com/monetr/monetr/issues/2812)) ([e7e00a8](https://github.com/monetr/monetr/commit/e7e00a82e36125dea149211e41749ab5be60b0f8))
* **ui:** update radix-ui-primitives monorepo ([#2814](https://github.com/monetr/monetr/issues/2814)) ([7dd630a](https://github.com/monetr/monetr/commit/7dd630a20ead4437d8a7ab469791e89cbe446948))
* **ui:** update rsbuild ([#2815](https://github.com/monetr/monetr/issues/2815)) ([61ad7fe](https://github.com/monetr/monetr/commit/61ad7fe9baacdd4e1d0b29b585ccc64de8489fb1))
* **ui:** update sass to v1.93.3 ([#2816](https://github.com/monetr/monetr/issues/2816)) ([9984274](https://github.com/monetr/monetr/commit/99842749f07df936641ef3042b626c432cc2146a))
* **ui:** update sentry-javascript monorepo to v10.23.0 ([#2818](https://github.com/monetr/monetr/issues/2818)) ([ec87cc8](https://github.com/monetr/monetr/commit/ec87cc82b41fcb075abda802fc8958edbc7e4fd1))


### Bug Fixes

* **api:** Fixed similar transaction hash consistency ([bc64ea2](https://github.com/monetr/monetr/commit/bc64ea2950fa5f7591e199cf8d312a1d7d2146a8))
* **lint:** Fixing linting issues ([42641dd](https://github.com/monetr/monetr/commit/42641dd55a00f856bb80468f7115e94d9e2326e9))
* **ui:** Bundle size optimizations ([320f1d9](https://github.com/monetr/monetr/commit/320f1d9f2a3edc487fe6c7eaec8f33800eaac779))
* **ui:** Fix badge text color ([e41551b](https://github.com/monetr/monetr/commit/e41551bd14681b462b0f2247ed59fcb9f9965b4c))
* **ui:** Fix how icons appear in badge components ([f1d0fbd](https://github.com/monetr/monetr/commit/f1d0fbd57b505d4966c768e8b8d2dffbdbfe6b2d))
* **ui:** Fix positioning of setup cards for new links ([52deb23](https://github.com/monetr/monetr/commit/52deb23a2efc6f6c6a4d3dfe03cfd5555b712d75))
* **ui:** Fix transaction spent from styles ([aa1f2ac](https://github.com/monetr/monetr/commit/aa1f2ac95d62ec89b793d3f35b0ec9f197b5166a))
* **ui:** Fixed bad prop passing for typography component ([4a62a77](https://github.com/monetr/monetr/commit/4a62a77a757dbf1a4a980be126748aa046ee7adb))
* **ui:** Fixed checkbox description text styles ([eb562c0](https://github.com/monetr/monetr/commit/eb562c09ea4245f26161e39c9db1ea34ff27fd93)), closes [#2820](https://github.com/monetr/monetr/issues/2820)
* **ui:** Fixed loading state of of transaction select item ([34adffd](https://github.com/monetr/monetr/commit/34adffd8365e87b5f21533b27368be09157d0000))
* **ui:** Fixing budget sidebar text styles ([a182477](https://github.com/monetr/monetr/commit/a18247722509c69f4a705e3956c27f4557f3132f))
* **ui:** Improve transaction select spending component ([85422cb](https://github.com/monetr/monetr/commit/85422cbb216c1b0ec1318c7eb09caf76ddc1d67f))
* **ui:** Improved login form validation functions ([dbdefe6](https://github.com/monetr/monetr/commit/dbdefe65647526de6ced2fd728b68db748f93304))
* **ui:** Silence react-router warnings ([4ace68e](https://github.com/monetr/monetr/commit/4ace68e29de9883fd3c0e706103c81d2356c585e))


### Miscellaneous

* **api:** Fixing many linting errors ([2a0f873](https://github.com/monetr/monetr/commit/2a0f873b90cd7a1cf0822c9867c0d0b4c3bdf0b1))
* **api:** Tweaking funding schedules ([f7d8d1b](https://github.com/monetr/monetr/commit/f7d8d1b71f5a6ef541da3eb07fb3770964d61782))
* **ui:** Deduplicating pnpm dependencies ([d70ae8b](https://github.com/monetr/monetr/commit/d70ae8b9a18dc1a0448c75eb3de866c1750ae8c8))
* **ui:** Fixing package.json mistake ([0e2926e](https://github.com/monetr/monetr/commit/0e2926e8aebd0f7ef1728ae8d0e643868256312d))
* **ui:** Fixing typescript issues ([5dc7901](https://github.com/monetr/monetr/commit/5dc79010d820ff69fba1ac59138e09f3ce9002b8))
* **ui:** Linting ([b639f7c](https://github.com/monetr/monetr/commit/b639f7c8883a830a0a10fa830b35e18878a7a549))
* **ui:** Tweaks to tooltip styles ([62d38f4](https://github.com/monetr/monetr/commit/62d38f4b7a35bc0b3bff6c16bd812461939aa740))


### Refactor

* **api:** Removing unused repository funnction ([8d7f41e](https://github.com/monetr/monetr/commit/8d7f41e5f8cc91f62944289576cb5c589ee08157))
* **api:** Tweaking how API validators work a bit ([d389917](https://github.com/monetr/monetr/commit/d389917983f60a119276d32f113530518ef8939f))
* **ui:** Adding css modules to transaction items ([39519d2](https://github.com/monetr/monetr/commit/39519d2eabb736a4482492b68b712a1ee7198b43))
* **ui:** Adding new typography component ([eb5e9a4](https://github.com/monetr/monetr/commit/eb5e9a46c4ef0f54b5c3c42b7a65953cb588d2e3))
* **ui:** Cleaning up amount field input ([d5665dd](https://github.com/monetr/monetr/commit/d5665dd468a1bad36e97dd337d62675487f49d1f))
* **ui:** Improvements to transaction list item component ([ba778b7](https://github.com/monetr/monetr/commit/ba778b799875042b3fbe6f84b0918b8d00dd9054))
* **ui:** Migrate divider component to css modules ([5e4a7e0](https://github.com/monetr/monetr/commit/5e4a7e06155b681da8eef299b6273329389bc75a))
* **ui:** Migrating avatar component over to css modules ([0739196](https://github.com/monetr/monetr/commit/07391966876a0c4a2fa5753fcd9c47140daeed14))
* **ui:** Migrating badge to css modules ([c73d17d](https://github.com/monetr/monetr/commit/c73d17df7c512b85e2d188ce130393bf418c5eb6))
* **ui:** Migrating similar transaction item to css modules ([64ae7ba](https://github.com/monetr/monetr/commit/64ae7ba69872077a02ebfbc1f2091626828b0a2f))
* **ui:** More css module migration ([8e3b432](https://github.com/monetr/monetr/commit/8e3b4325a28734765e4b06776e99a8dd1fc09ca2))
* **ui:** More css module migrations ([bb48b45](https://github.com/monetr/monetr/commit/bb48b45a106f49cda2dba156cfe9d28ae480de10))
* **ui:** Moving away from react-select ([38c4cf4](https://github.com/monetr/monetr/commit/38c4cf4843a371846ff691eb99f959812201b46e))
* **ui:** Refactor login page to use css modules ([a13c001](https://github.com/monetr/monetr/commit/a13c001d5813c78de42e12472bfb77ea4f282b4d))
* **ui:** Removing last mui/material usages ([73f5e96](https://github.com/monetr/monetr/commit/73f5e967436f528be78418098fe09aed5ece4597))
* **ui:** Removing zustand, as it was only used for mobile sidebar ([b040bd3](https://github.com/monetr/monetr/commit/b040bd317e8aba41f92b8b6e3d87530cad3f95df))
* **ui:** Tweaking styles for various components ([e663556](https://github.com/monetr/monetr/commit/e663556c84b838a64274cefe8a0e00e0be25ef80))

## [1.6.0](https://github.com/monetr/monetr/compare/v1.5.3...v1.6.0) (2025-11-05)


### Features

* **ci:** Adding linting to the CI/CD pipeline ([#2766](https://github.com/monetr/monetr/issues/2766)) ([3cc84ee](https://github.com/monetr/monetr/commit/3cc84ee8ebf59cee7f3d69a4f008a94345006615))
* **ui:** New combobox/select component ([#2771](https://github.com/monetr/monetr/issues/2771)) ([9d79dcb](https://github.com/monetr/monetr/commit/9d79dcb8021c471532d7025532f88b47a8d144fe))


### Dependencies

* **api:** update module github.com/getsentry/sentry-go to v0.36.1 ([#2775](https://github.com/monetr/monetr/issues/2775)) ([99be280](https://github.com/monetr/monetr/commit/99be2801b1c520140ff1b68802fa681808f9f7dc))
* **api:** update module github.com/getsentry/sentry-go to v0.36.2 ([#2798](https://github.com/monetr/monetr/issues/2798)) ([1c14439](https://github.com/monetr/monetr/commit/1c14439ead9301501b9bd5dc7eeaecea66457549))
* **api:** update module github.com/prometheus/client_golang to v1.23.2 ([#2470](https://github.com/monetr/monetr/issues/2470)) ([326faf8](https://github.com/monetr/monetr/commit/326faf8a5e34b780dd530e6d10d82c046904b9f3))
* **api:** update module github.com/spf13/viper to v1.21.0 ([#2545](https://github.com/monetr/monetr/issues/2545)) ([c6336d1](https://github.com/monetr/monetr/commit/c6336d174db1c392507bd5369ef48cd4e6e03ade))
* **containers:** update ghcr.io/flipt-io/flipt docker tag to v2 ([#2748](https://github.com/monetr/monetr/issues/2748)) ([1746045](https://github.com/monetr/monetr/commit/1746045a8d4bbd54fb98de7d06b7f8bab219b573))
* **containers:** update hashicorp/vault docker tag to v1.21.0 ([#2781](https://github.com/monetr/monetr/issues/2781)) ([cdf1d45](https://github.com/monetr/monetr/commit/cdf1d4519a653291e8192376a0b7997a0aa8eaae))
* **containers:** update valkey/valkey docker tag to v9 ([#2780](https://github.com/monetr/monetr/issues/2780)) ([359fb6b](https://github.com/monetr/monetr/commit/359fb6ba2625df2e17ef6a7b249d67242272d3da))
* **docs:** Upgrading react-query for the documentation site ([3aad459](https://github.com/monetr/monetr/commit/3aad4593dc1855b2e1089d6ae62bbfb9e98b7755))
* **renovate:** update actions/download-artifact action to v5 ([#2782](https://github.com/monetr/monetr/issues/2782)) ([bbe100c](https://github.com/monetr/monetr/commit/bbe100c0ea3605cb80ad1024be801d4641f1c2f9))
* **renovate:** update dependency @biomejs/biome to v2.2.7 ([#2777](https://github.com/monetr/monetr/issues/2777)) ([47f9b85](https://github.com/monetr/monetr/commit/47f9b85815b67391f9142366426ab8e81fa8dc97))
* **renovate:** update dependency @biomejs/biome to v2.3.1 ([#2789](https://github.com/monetr/monetr/issues/2789)) ([428c7cc](https://github.com/monetr/monetr/commit/428c7cc7ce97570b77fa2e8e178dfde46d47c955))
* **renovate:** update dependency @biomejs/biome to v2.3.2 ([#2799](https://github.com/monetr/monetr/issues/2799)) ([7ca439b](https://github.com/monetr/monetr/commit/7ca439b768086d5d921fcfd476015b7c84d551b0))
* **renovate:** update github artifact actions ([#2794](https://github.com/monetr/monetr/issues/2794)) ([d848cef](https://github.com/monetr/monetr/commit/d848cef86428b4bc710752b1a8205dd98d3ca50b))
* **ui:** Removing some extra dependencies ([5e18291](https://github.com/monetr/monetr/commit/5e18291dd9204189204ca158e6914bfe815bcdc4))
* **ui:** update dependency @fontsource-variable/inter to v5.2.8 ([#2698](https://github.com/monetr/monetr/issues/2698)) ([b44865d](https://github.com/monetr/monetr/commit/b44865db939f6192f15f4af4121dcac494e76118))
* **ui:** update dependency @react-email/components to v0.5.7 ([#2760](https://github.com/monetr/monetr/issues/2760)) ([e241118](https://github.com/monetr/monetr/commit/e241118a920eb2561db92b604807526ea029043c))
* **ui:** update dependency @swc/core to v1.14.0 ([#2803](https://github.com/monetr/monetr/issues/2803)) ([e22a636](https://github.com/monetr/monetr/commit/e22a636ab27dec7c85bde8eac051504be30d2313))
* **ui:** update dependency @tanstack/react-query to v5.90.5 ([#2756](https://github.com/monetr/monetr/issues/2756)) ([428ccc7](https://github.com/monetr/monetr/commit/428ccc78ad64f94f94a3f8b1b3b00699cf6a84d7))
* **ui:** update dependency @testing-library/jest-dom to v6.9.1 ([#2744](https://github.com/monetr/monetr/issues/2744)) ([435003d](https://github.com/monetr/monetr/commit/435003d4d5831d9bc4696cfe8ad74f1c0e59b2bd))
* **ui:** update dependency @types/node to v20.19.22 ([#2761](https://github.com/monetr/monetr/issues/2761)) ([93e70c2](https://github.com/monetr/monetr/commit/93e70c2eb7caac252a679664288c1d214c42f218))
* **ui:** update dependency @types/node to v20.19.23 ([#2776](https://github.com/monetr/monetr/issues/2776)) ([4d42d08](https://github.com/monetr/monetr/commit/4d42d08c2be5fe514749c396388a8c25c2c493dc))
* **ui:** update dependency axios to v1.13.0 ([#2792](https://github.com/monetr/monetr/issues/2792)) ([e582071](https://github.com/monetr/monetr/commit/e582071365a9134c097a5ca16b3148c221b93d3d))
* **ui:** update dependency axios to v1.13.1 ([#2801](https://github.com/monetr/monetr/issues/2801)) ([efb4882](https://github.com/monetr/monetr/commit/efb4882643f2b051ded35e0662ea70989386f3ff))
* **ui:** update dependency cheerio to v1.1.2 ([#2745](https://github.com/monetr/monetr/issues/2745)) ([d1033fe](https://github.com/monetr/monetr/commit/d1033fe2e721cfd4cff62b0af2fbeaa476900417))
* **ui:** update dependency cmdk to v1.1.1 ([#2554](https://github.com/monetr/monetr/issues/2554)) ([7cf1ba5](https://github.com/monetr/monetr/commit/7cf1ba579fa701464e8a96200f6e49ee7592d44d))
* **ui:** update dependency cssnano to v7.1.1 ([#2735](https://github.com/monetr/monetr/issues/2735)) ([5336a71](https://github.com/monetr/monetr/commit/5336a710fff5a27d642f4c4989ab5c9b4f7939a0))
* **ui:** update dependency cssnano to v7.1.2 ([#2802](https://github.com/monetr/monetr/issues/2802)) ([5b385b1](https://github.com/monetr/monetr/commit/5b385b105aef5def441033249d19da68e33b663b))
* **ui:** update dependency lucide-react to v0.546.0 ([#2750](https://github.com/monetr/monetr/issues/2750)) ([a11043f](https://github.com/monetr/monetr/commit/a11043f05da13ae15cf035b360138119818c7472))
* **ui:** update dependency lucide-react to v0.548.0 ([#2790](https://github.com/monetr/monetr/issues/2790)) ([0fa793e](https://github.com/monetr/monetr/commit/0fa793e7fe93e9820462956e70870b3d6aefa05f))
* **ui:** update dependency next to v15.5.6 ([#2746](https://github.com/monetr/monetr/issues/2746)) ([e692406](https://github.com/monetr/monetr/commit/e692406d64de2d86e1818054e3dda4bb2acb45a0))
* **ui:** update dependency react-email to v4 ([#2751](https://github.com/monetr/monetr/issues/2751)) ([15b99ff](https://github.com/monetr/monetr/commit/15b99ff016e3e3c0e424dc53fe2225985db53bfd))
* **ui:** update dependency react-email to v4.3.1 ([#2763](https://github.com/monetr/monetr/issues/2763)) ([40a9098](https://github.com/monetr/monetr/commit/40a9098d95d15215ad657b4794bf5b5d4af745dd))
* **ui:** update dependency react-email to v4.3.2 ([#2788](https://github.com/monetr/monetr/issues/2788)) ([dec02fc](https://github.com/monetr/monetr/commit/dec02fc8bf92dad984c67448885b8ca5818b3379))
* **ui:** update dependency react-infinite-scroll-hook to v6 ([#2795](https://github.com/monetr/monetr/issues/2795)) ([59119de](https://github.com/monetr/monetr/commit/59119de5c1f69a9517e3767eda7dc09e88f57ae8))
* **ui:** update dependency react-plaid-link to v4 ([#2796](https://github.com/monetr/monetr/issues/2796)) ([04832b8](https://github.com/monetr/monetr/commit/04832b864f5e427b56823f208374d6f11a5d86f9))
* **ui:** update embla-carousel monorepo to v8.6.0 ([#2762](https://github.com/monetr/monetr/issues/2762)) ([7d0a525](https://github.com/monetr/monetr/commit/7d0a525d8fb18cbb8bb53ebdf782156304ac6c1d))
* **ui:** update rsbuild to v1.6.0 ([#2804](https://github.com/monetr/monetr/issues/2804)) ([465489f](https://github.com/monetr/monetr/commit/465489f1ce13953729b590e537bf7aac611f617d))
* **ui:** update sentry-javascript monorepo to v10.20.0 ([#2765](https://github.com/monetr/monetr/issues/2765)) ([bacebd1](https://github.com/monetr/monetr/commit/bacebd107097d95d44588b203d3a555296b8e2dd))
* **ui:** update sentry-javascript monorepo to v10.21.0 ([#2779](https://github.com/monetr/monetr/issues/2779)) ([62820d9](https://github.com/monetr/monetr/commit/62820d9f5daaaf08171b553901d45b3411e24bd0))
* **ui:** update sentry-javascript monorepo to v10.22.0 ([#2793](https://github.com/monetr/monetr/issues/2793)) ([b43b7ae](https://github.com/monetr/monetr/commit/b43b7aec07cbf12e7be99b70caba2e9d30287931))


### Bug Fixes

* **build:** Fixed vault in local development ([7d618b3](https://github.com/monetr/monetr/commit/7d618b3a0d06b5a38eb295e6e29640274ee98b65)), closes [#2787](https://github.com/monetr/monetr/issues/2787)
* **build:** Fixing local development setup ([#2797](https://github.com/monetr/monetr/issues/2797)) ([0a88510](https://github.com/monetr/monetr/commit/0a885107712c2cef98413423d060b675d3a69651))
* **build:** Set the min node version to 20.12.0 ([b7f6667](https://github.com/monetr/monetr/commit/b7f666726f6d27a3635533a442ab01653184c262)), closes [#2773](https://github.com/monetr/monetr/issues/2773)
* **build:** Updating renovate config to include biome schema ([2b7cbea](https://github.com/monetr/monetr/commit/2b7cbea7b2bc19ffb95b0b65c309f560404b456f))
* **ui:** Don't show "weekend avoided" incorrectly on funding schedules ([f55a348](https://github.com/monetr/monetr/commit/f55a348e69261db28ea23ad0b32e69ea60337ae8))
* **ui:** Fix mobile sidebar not auto-closing ([55fe490](https://github.com/monetr/monetr/commit/55fe490840ef143b3fdd1435ad0df12c34305d57))
* **ui:** Fixed 1password extension adding scrolling to some pages ([c2c511a](https://github.com/monetr/monetr/commit/c2c511aeb4a6871e09c73415f920d549737cff36))
* **ui:** Fixed broken transaction updates ([8a525c2](https://github.com/monetr/monetr/commit/8a525c26f738ae14201436f2912de9c8b7e037fe)), closes [#2774](https://github.com/monetr/monetr/issues/2774)
* **ui:** Fixed issue where expense details didnt show frequency ([ac1e3ef](https://github.com/monetr/monetr/commit/ac1e3ef45a8c0ead9d48fb554dcd17c67f9e03c5))
* **ui:** Fixed mobile padding for drawers on the bottom ([8be7f3b](https://github.com/monetr/monetr/commit/8be7f3b66aa4d27b226cf29560fbfdc8b216e8d6))
* **ui:** Fixing bad types for several generics ([488ba56](https://github.com/monetr/monetr/commit/488ba56ce5619a5b2b9ec88265d2069059dbe7fa))
* **ui:** Removed unnecessary console.log ([#2785](https://github.com/monetr/monetr/issues/2785)) ([4dc1af1](https://github.com/monetr/monetr/commit/4dc1af185118c860ff9a0feee7428c91598106e7)), closes [#2778](https://github.com/monetr/monetr/issues/2778)


### Miscellaneous

* **api:** Removing unused references to outdated configurations ([0bdc174](https://github.com/monetr/monetr/commit/0bdc174c393f63f5b4569500e7bc09823ec7af0a))
* **build:** Removing feature flag provider cmake preset ([fc8199b](https://github.com/monetr/monetr/commit/fc8199b90cb3abe0e2d00178ec9eec3e2644c349))
* **build:** Removing flipt from development environment ([16641db](https://github.com/monetr/monetr/commit/16641db74810180d77bf9a5fb6da02cdb9368221))
* **build:** Removing unused storybook variables ([c08fb83](https://github.com/monetr/monetr/commit/c08fb830342cd1ed1a225811232b9e6c0b9587c8))
* **ui:** Removing old storybook workspace ([8578214](https://github.com/monetr/monetr/commit/8578214b6163621b2a95317c2a326d6ce16d8728))


### Refactor

* **api:** Adding more test coverage for spending API endpoints ([1fa0363](https://github.com/monetr/monetr/commit/1fa0363164fd14ec664cef67a45ff39197fc9fd5))
* **ui:** Fix linter warnings in resend email verification page ([94fa068](https://github.com/monetr/monetr/commit/94fa06892bb36244e01d56de0aa56dcdc4384583))
* **ui:** Fixed all lintin errors ([4e7a3f3](https://github.com/monetr/monetr/commit/4e7a3f3b50b68e84f67674891464517e7b0fc365))
* **ui:** Fixing linter warnings in funding details ([fcfa18e](https://github.com/monetr/monetr/commit/fcfa18e834cc54667fe53a9e2fee4eb1989d4cf2))
* **ui:** Migrated part of tooltip component to css modules ([fbba57f](https://github.com/monetr/monetr/commit/fbba57f6f6ff7593b1b020080809a243abdeba72))
* **ui:** Migrating checkbox component to css modules ([42f2150](https://github.com/monetr/monetr/commit/42f21508d8e20edff1113e54d00ae10a22ac7f01))
* **ui:** Migrating more components to CSS modules ([#2809](https://github.com/monetr/monetr/issues/2809)) ([5c7d224](https://github.com/monetr/monetr/commit/5c7d22407007dc79594312afa4660cd70fde2a02))
* **ui:** Migrating to new label component for forms ([f5d6be6](https://github.com/monetr/monetr/commit/f5d6be64d5fd62dbe4b7f5feddef25c424081337))
* **ui:** More linting fixes ([4fd23b2](https://github.com/monetr/monetr/commit/4fd23b2d7f1245733080874bce7601380ebf7a5a))
* **ui:** Moving even more components over to css modules ([92e8075](https://github.com/monetr/monetr/commit/92e80750cd442bc3a3e0e6dffec2dfa7eed13d6a))
* **ui:** Moving more things to the new select component ([aa01c23](https://github.com/monetr/monetr/commit/aa01c2332b69169807b5c40d514c639626c2e410))
* **ui:** Moving to SCSS to improve compatability ([a5d2a89](https://github.com/monetr/monetr/commit/a5d2a89d2030e365a64253dad8e0219c84385da4))
* **ui:** Removing last mui/icon usages ([a9853ef](https://github.com/monetr/monetr/commit/a9853ef8cee06547138b2a5d61599b8542c0a902))
* **ui:** Removing more usages of mui/icons ([74a7fd0](https://github.com/monetr/monetr/commit/74a7fd09c45bd702fb0b0fbace2b76397df5358c))
* **ui:** Switched button component to CSS modules ([3da3e9e](https://github.com/monetr/monetr/commit/3da3e9ee7b633c5cbbf1697f7f6684d59359d6c6))
* **ui:** Switching to biome instead of eslint ([#2758](https://github.com/monetr/monetr/issues/2758)) ([6173df2](https://github.com/monetr/monetr/commit/6173df2df49e0754f0a2b902a433c712e034e1e2))
* **ui:** Updating label component for number inputs ([3179627](https://github.com/monetr/monetr/commit/31796278b735cfc8e1f4ca0123549a6b1ac69bed))

## [1.5.3](https://github.com/monetr/monetr/compare/v1.5.2...v1.5.3) (2025-10-16)


### Bug Fixes

* **api:** Fix handling of old timezone names ([#2754](https://github.com/monetr/monetr/issues/2754)) ([b0176d0](https://github.com/monetr/monetr/commit/b0176d0fe422c39fa6522e943549524e3b4650f0)), closes [#2741](https://github.com/monetr/monetr/issues/2741)
* **build:** Adding tzdata to local development environment ([a24c12f](https://github.com/monetr/monetr/commit/a24c12f70f78fa34426a91c3815c019626f05cc7))

## [1.5.2](https://github.com/monetr/monetr/compare/v1.5.1...v1.5.2) (2025-10-13)


### Features

* **api:** Adding new pattern for validating API requests ([23c629e](https://github.com/monetr/monetr/commit/23c629eb9b6ce203e5592bf8c13291247d7755ed))
* **api:** Adding PATCH functionality to API ([#2452](https://github.com/monetr/monetr/issues/2452)) ([23c629e](https://github.com/monetr/monetr/commit/23c629eb9b6ce203e5592bf8c13291247d7755ed))
* **api:** Adding support for patching Bank Accounts ([23c629e](https://github.com/monetr/monetr/commit/23c629eb9b6ce203e5592bf8c13291247d7755ed))
* **api:** Adding support for patching Funding Schedules ([23c629e](https://github.com/monetr/monetr/commit/23c629eb9b6ce203e5592bf8c13291247d7755ed))
* New CLI structure ([#2699](https://github.com/monetr/monetr/issues/2699)) ([66f635a](https://github.com/monetr/monetr/commit/66f635a97a1f240a0cc0e764785c8d4265585800))
* **ui:** Adding link details page ([#2714](https://github.com/monetr/monetr/issues/2714)) ([aeea1b5](https://github.com/monetr/monetr/commit/aeea1b5810da49a96a2c658bf3800d31f99e302d))
* **ui:** Allow currency to be selected for new bank accounts ([c73a6da](https://github.com/monetr/monetr/commit/c73a6da3064c350068d5bf0db8f04c5815171a8f))
* **ui:** Allow individual account names to be updated for Plaid links ([aeea1b5](https://github.com/monetr/monetr/commit/aeea1b5810da49a96a2c658bf3800d31f99e302d))
* **ui:** Allow links/budgets to be renamed ([aeea1b5](https://github.com/monetr/monetr/commit/aeea1b5810da49a96a2c658bf3800d31f99e302d))
* **ui:** Allow manual bank accounts to be archived ([e994297](https://github.com/monetr/monetr/commit/e994297fec141d841abab2723cf2624baa3ee56a))
* **ui:** Use the selected currency in the new bank account modal ([a6647cc](https://github.com/monetr/monetr/commit/a6647cc712b2d4855fd27b20984e3a7d6f6e4a6a))


### Dependencies

* **api:** update module github.com/getsentry/sentry-go to v0.35.3 ([#2697](https://github.com/monetr/monetr/issues/2697)) ([4a82b2f](https://github.com/monetr/monetr/commit/4a82b2fe7b94a5e0056b6b5f3c3b68b649440376))
* **api:** update module github.com/gomodule/redigo to v1.9.3 ([#2722](https://github.com/monetr/monetr/issues/2722)) ([3e1c05b](https://github.com/monetr/monetr/commit/3e1c05ba09ee56ee234eb0512c9989f4a6974fb4))
* **api:** update module github.com/spf13/cobra to v1.10.1 ([#2705](https://github.com/monetr/monetr/issues/2705)) ([e1d30b0](https://github.com/monetr/monetr/commit/e1d30b09e9477bd9699f1239f91be050668befef))
* **api:** update module github.com/stretchr/testify to v1.11.1 ([#2706](https://github.com/monetr/monetr/issues/2706)) ([03f14da](https://github.com/monetr/monetr/commit/03f14da32422446f3887ebce09e2e020b01b7c5f))
* **api:** update module github.com/stripe/stripe-go/v81 to v81.4.0 ([#2672](https://github.com/monetr/monetr/issues/2672)) ([af71ded](https://github.com/monetr/monetr/commit/af71ded5174c0de740eb33ace545a8e0dee2c169))
* **api:** update module github.com/wneessen/go-mail to v0.7.1 [security] ([#2715](https://github.com/monetr/monetr/issues/2715)) ([e248f9b](https://github.com/monetr/monetr/commit/e248f9b161dfbde4b5bdf8305c047ef81a5a6963))
* **api:** update module github.com/wneessen/go-mail to v0.7.2 ([#2690](https://github.com/monetr/monetr/issues/2690)) ([e3ac809](https://github.com/monetr/monetr/commit/e3ac809afe00f681df2480bebc9eb7541a6674c4))
* **api:** update module golang.org/x/crypto to v0.42.0 ([#2707](https://github.com/monetr/monetr/issues/2707)) ([f46984d](https://github.com/monetr/monetr/commit/f46984d48bc4a65b1d36a34fbeb3d3760807e56f))
* **api:** update module golang.org/x/crypto to v0.43.0 ([#2723](https://github.com/monetr/monetr/issues/2723)) ([5f98390](https://github.com/monetr/monetr/commit/5f98390b4351f47bb2660d1d0ea6b5cad29772ed))
* **api:** update module golang.org/x/net to v0.44.0 ([#2708](https://github.com/monetr/monetr/issues/2708)) ([4d8f8a8](https://github.com/monetr/monetr/commit/4d8f8a8dc0159ebd1579e3b8458d3688a83dc099))
* **api:** update module golang.org/x/net to v0.46.0 ([#2724](https://github.com/monetr/monetr/issues/2724)) ([d5f9876](https://github.com/monetr/monetr/commit/d5f9876aa339f59ca98de712d0c00d5b5d674090))
* **api:** update module golang.org/x/sys to v0.36.0 ([#2709](https://github.com/monetr/monetr/issues/2709)) ([d77dedf](https://github.com/monetr/monetr/commit/d77dedffb495c79065af8733286b966550d41f73))
* **api:** update module golang.org/x/text to v0.29.0 ([#2710](https://github.com/monetr/monetr/issues/2710)) ([2951de1](https://github.com/monetr/monetr/commit/2951de14476be997eb68879cd1f50303ec6903a7))
* **contaier:** Upgrading to debian 13 for container ([85861a7](https://github.com/monetr/monetr/commit/85861a775b315ab3ee61b113e0e19ff45c8808cd))
* **container:** More upgrading to debian 13 ([d2d2a1e](https://github.com/monetr/monetr/commit/d2d2a1ebca8c0e261766f87c252cd8cf84648e55))
* **renovate:** update actions/checkout action to v5 ([#2737](https://github.com/monetr/monetr/issues/2737)) ([f3bf5d4](https://github.com/monetr/monetr/commit/f3bf5d45433282f81feda9e7b8b74b8bd6a0b4d9))
* **renovate:** update module go.uber.org/mock to v0.6.0 ([#2725](https://github.com/monetr/monetr/issues/2725)) ([0a752f5](https://github.com/monetr/monetr/commit/0a752f58d564f0b207877b31aeb5cb471523c958))
* **renovate:** update module golang.org/x/tools/cmd/stringer to v0.38.0 ([#2731](https://github.com/monetr/monetr/issues/2731)) ([e9dba7a](https://github.com/monetr/monetr/commit/e9dba7a50d28194451c6d99e3977924fcb8313cb))
* **ui:** Removing lodash dependency ([4785e19](https://github.com/monetr/monetr/commit/4785e19a12f5becb18d83048ec5e644dd7cd977e))
* **ui:** update dependency @date-fns/tz to v1.4.1 ([#2729](https://github.com/monetr/monetr/issues/2729)) ([d9e01cd](https://github.com/monetr/monetr/commit/d9e01cd65e42902638b34859d3db52206c26e67f))
* **ui:** update dependency @imagemagick/magick-wasm to v0.0.36 ([#2701](https://github.com/monetr/monetr/issues/2701)) ([332441b](https://github.com/monetr/monetr/commit/332441b2bd3423ab807afcaefe96816275a15131))
* **ui:** update dependency @react-email/components to v0.5.6 ([#2733](https://github.com/monetr/monetr/issues/2733)) ([7017330](https://github.com/monetr/monetr/commit/7017330cd9d8c030fb61362dd3ad1f0303f74b99))
* **ui:** update dependency @tanstack/react-query to v4.41.0 ([#2711](https://github.com/monetr/monetr/issues/2711)) ([5b69062](https://github.com/monetr/monetr/commit/5b69062a511038ea1eedae52b0ad543bae966312))
* **ui:** update dependency axios to v1.12.2 ([#2702](https://github.com/monetr/monetr/issues/2702)) ([8469c6c](https://github.com/monetr/monetr/commit/8469c6cdf8246cf0faf6711c1da92928df4fe3f0))
* **ui:** update dependency react-qr-code to v2.0.18 ([#2657](https://github.com/monetr/monetr/issues/2657)) ([613abff](https://github.com/monetr/monetr/commit/613abff38549af261daf5cc83d9ffc93db132e5a))
* **ui:** update dependency tailwindcss to v3.4.18 ([#2719](https://github.com/monetr/monetr/issues/2719)) ([8b7973a](https://github.com/monetr/monetr/commit/8b7973a7e4114afb1553003c48e0840eaadc93ff))
* **ui:** update dependency typescript to v5.9.3 ([#2730](https://github.com/monetr/monetr/issues/2730)) ([9fa593e](https://github.com/monetr/monetr/commit/9fa593e49bb144e1c570d16fd08c45523742b77d))
* **ui:** update dependency zustand to v5.0.8 ([#2703](https://github.com/monetr/monetr/issues/2703)) ([09c33f0](https://github.com/monetr/monetr/commit/09c33f0c83cd75e3a5fd271cbb57aa5a5d86b60e))
* **ui:** update react monorepo ([#2570](https://github.com/monetr/monetr/issues/2570)) ([a355586](https://github.com/monetr/monetr/commit/a3555869cf74c50869331694006a778df2959187))
* **ui:** update rsbuild ([#2726](https://github.com/monetr/monetr/issues/2726)) ([de7ab06](https://github.com/monetr/monetr/commit/de7ab0614b883fb169b2c45b885764225a898425))
* **ui:** update sass ([#2727](https://github.com/monetr/monetr/issues/2727)) ([d60cb60](https://github.com/monetr/monetr/commit/d60cb6044040d3bfb84e7960b8559f13ab4bb126))
* **ui:** update sentry-javascript monorepo to v10 ([#2728](https://github.com/monetr/monetr/issues/2728)) ([8b9b3ff](https://github.com/monetr/monetr/commit/8b9b3ff5e1abf3893c40ffe6a8e10cb5a44eda55))
* **ui:** Upgrading to tanstack-query v5 ([#2720](https://github.com/monetr/monetr/issues/2720)) ([2a106cc](https://github.com/monetr/monetr/commit/2a106cc30e4453d93b0a8a4520d98d93dc972192))


### Bug Fixes

* **api:** Fixing error logs and bad backoff on retry ([107b39d](https://github.com/monetr/monetr/commit/107b39d9f109e2f476bbb3644ca2294c31e4a217))
* **api:** Fixing error logs on a retry for sync plaid ([ce3cd07](https://github.com/monetr/monetr/commit/ce3cd079828d732cbd620c0e29e5c57a5e44d63d))
* **background:** Fix job consumer dying if PostgreSQL fails over ([960ab70](https://github.com/monetr/monetr/commit/960ab70dc5ac0164d3fcb7acf65494e4cc4d8091)), closes [#2700](https://github.com/monetr/monetr/issues/2700)
* **sync:** Fixing how errors are reported for plaid sync ([270bd78](https://github.com/monetr/monetr/commit/270bd78b66fa00896996aaa9822dc06ed294478b))
* **ui:** Fixed currency selection issue on new manual budget ([db82455](https://github.com/monetr/monetr/commit/db82455f1e1a903787521a1a7c4ddb6356cba34f))


### Miscellaneous

* **api:** Removing unused API endpoint ([425e552](https://github.com/monetr/monetr/commit/425e5520f72217ee76eac5a578c4c0d6d3e7e3e5))
* **build:** Updating node references ([6d6074a](https://github.com/monetr/monetr/commit/6d6074ae2d29b471dfb3ef72e7692c3b202ad7af))
* release 1.5.2 ([3438dd5](https://github.com/monetr/monetr/commit/3438dd5243cd33667856afa6f7e986073a4de587))


### Refactor

* **db:** Refactoring the repository code ([2da52c7](https://github.com/monetr/monetr/commit/2da52c702da5058d83c012f3dc3ca3ade76a38d7))
* **ui:** Moving hooks into their own files in the UI ([4d23b0a](https://github.com/monetr/monetr/commit/4d23b0a3beea367d87ee695eac600ee80c769473))
* **ui:** Removinng more MUI components ([0d24d9d](https://github.com/monetr/monetr/commit/0d24d9d2b42a2b4a75fe361b6ce7f3d2744ce07a))
* **ui:** Tweaking comments on spending hook ([d3299c2](https://github.com/monetr/monetr/commit/d3299c2076cbd6ee9818260ebfdeddde375d7c98))

## [1.5.1](https://github.com/monetr/monetr/compare/v1.5.0...v1.5.1) (2025-09-20)


### Bug Fixes

* **api:** Fixing similarity calculations ([dd91683](https://github.com/monetr/monetr/commit/dd916835c0dc76ca4db79a73a3aab3daf71c129f))

## [1.5.0](https://github.com/monetr/monetr/compare/v1.4.3...v1.5.0) (2025-09-20)


### ⚠ BREAKING CHANGES

* **api:** Removing support for Google Cloud Storage and Google KMS.

### Features

* **api:** Improve similarity caluclations ([#2612](https://github.com/monetr/monetr/issues/2612)) ([ccd9218](https://github.com/monetr/monetr/commit/ccd9218e2318b0b83440a8ffc4966caf951ec074))


### Dependencies

* **api:** update module github.com/alicebob/miniredis/v2 to v2.35.0 ([#2662](https://github.com/monetr/monetr/issues/2662)) ([f7d8d8d](https://github.com/monetr/monetr/commit/f7d8d8d15f964c28aa099bf176f1d863ce70bd2a))
* **api:** update module github.com/fsnotify/fsnotify to v1.9.0 ([#2667](https://github.com/monetr/monetr/issues/2667)) ([1436bf8](https://github.com/monetr/monetr/commit/1436bf89ce4de2373cfb05f4fed2a0b280c5564a))
* **api:** update module github.com/getsentry/sentry-go to v0.33.0 ([#2639](https://github.com/monetr/monetr/issues/2639)) ([92b4d7d](https://github.com/monetr/monetr/commit/92b4d7d65ad90fd8dd1f4ecbbc636e82459db81d))
* **api:** update module github.com/getsentry/sentry-go to v0.34.1 ([#2668](https://github.com/monetr/monetr/issues/2668)) ([d755315](https://github.com/monetr/monetr/commit/d755315989e1ef5846e4b1b561d800e1007f3a81))
* **api:** update module github.com/getsentry/sentry-go to v0.35.1 ([#2679](https://github.com/monetr/monetr/issues/2679)) ([e9f122a](https://github.com/monetr/monetr/commit/e9f122a63dbc37ef7f3762a5ddd3b3e4389fa752))
* **api:** update module github.com/hashicorp/vault/api to v1.20.0 ([#2670](https://github.com/monetr/monetr/issues/2670)) ([f935b4a](https://github.com/monetr/monetr/commit/f935b4a9e90ab244ba864e8cb04e9cdc9ec8d11d))
* **api:** update module github.com/jarcoal/httpmock to v1.4.0 ([#2640](https://github.com/monetr/monetr/issues/2640)) ([2e2106f](https://github.com/monetr/monetr/commit/2e2106f280ed538a19010fa60cd3d40393d7b3ba))
* **api:** update module github.com/jarcoal/httpmock to v1.4.1 ([#2683](https://github.com/monetr/monetr/issues/2683)) ([8b230e5](https://github.com/monetr/monetr/commit/8b230e5ee829b8fee4371ffb6336cd3e0bfc5eee))
* **api:** update module github.com/labstack/echo/v4 to v4.13.4 ([#2630](https://github.com/monetr/monetr/issues/2630)) ([fcff5a5](https://github.com/monetr/monetr/commit/fcff5a50b0d9cf0bb3af95f34bc4167583a2b3c9))
* **api:** update module github.com/oklog/ulid/v2 to v2.1.1 ([#2631](https://github.com/monetr/monetr/issues/2631)) ([22cc5cd](https://github.com/monetr/monetr/commit/22cc5cd129ec4bdd3b5b7dc31e45c98bc26828b4))
* **api:** update module golang.org/x/crypto to v0.40.0 ([#2673](https://github.com/monetr/monetr/issues/2673)) ([e980051](https://github.com/monetr/monetr/commit/e9800518fa0331b6acf6de41564203084a71f2c3))
* **api:** update module golang.org/x/net to v0.40.0 ([#2625](https://github.com/monetr/monetr/issues/2625)) ([7372188](https://github.com/monetr/monetr/commit/737218809f638ec7144046d8023c13a76f0853f0))
* **api:** update module golang.org/x/net to v0.43.0 ([#2674](https://github.com/monetr/monetr/issues/2674)) ([024ff9f](https://github.com/monetr/monetr/commit/024ff9f968a71159299debab611c2b25367390ae))
* **api:** update module golang.org/x/text to v0.25.0 ([#2627](https://github.com/monetr/monetr/issues/2627)) ([acda4f6](https://github.com/monetr/monetr/commit/acda4f6f1102f8c482b14ece44356ef0fc0d8b48))
* **api:** Upgrading go-pg to the latest version ([6bb9590](https://github.com/monetr/monetr/commit/6bb9590bf4b88ffa4820508a8c60e21fcd62c438))
* **containers:** update golang docker tag to v1.24.5 ([#2646](https://github.com/monetr/monetr/issues/2646)) ([f551ba5](https://github.com/monetr/monetr/commit/f551ba57d821866b14d367bcd225099009b325f3))
* **containers:** update hashicorp/vault docker tag to v1.19.4 ([#2583](https://github.com/monetr/monetr/issues/2583)) ([321b587](https://github.com/monetr/monetr/commit/321b587eb7104baf093093411f93d973d4a39337))
* **containers:** update hashicorp/vault docker tag to v1.19.5 ([#2642](https://github.com/monetr/monetr/issues/2642)) ([a94aad5](https://github.com/monetr/monetr/commit/a94aad56a0fc241676ba029a1df6e2e87f7bc9d8))
* **renovate:** update dependency go to v1.24.5 ([#2651](https://github.com/monetr/monetr/issues/2651)) ([7abc474](https://github.com/monetr/monetr/commit/7abc474a968d336e5f5fe723a7011261487a593f))
* **security:** Fixed form-data dependency ([72f933c](https://github.com/monetr/monetr/commit/72f933c0bd0bd38b6edbe78c337876b1fa552278))
* **security:** Fixing nextjs security ([1eef9ae](https://github.com/monetr/monetr/commit/1eef9aed3f90326dabfc43fbc2aa28a067201f8a))
* **ui:** update dependency @fontsource-variable/inter to v5.2.6 ([#2652](https://github.com/monetr/monetr/issues/2652)) ([7217f24](https://github.com/monetr/monetr/commit/7217f243e4ad0c5a1e00bb135c202b4179e8ff35))
* **ui:** update dependency @react-email/components to v0.0.41 ([#2620](https://github.com/monetr/monetr/issues/2620)) ([a3b2bb5](https://github.com/monetr/monetr/commit/a3b2bb556e30839aaf0849531c0e080a648f9ca0))
* **ui:** update dependency @swc/core to v1.12.0 ([#2603](https://github.com/monetr/monetr/issues/2603)) ([5c3bc4d](https://github.com/monetr/monetr/commit/5c3bc4df365d75f6b28aa1f75c745070c670e872))
* **ui:** update dependency @swc/core to v1.13.2 ([#2663](https://github.com/monetr/monetr/issues/2663)) ([e1324e3](https://github.com/monetr/monetr/commit/e1324e3a18dbb4c3425ebf7793cf2c3a9acbb13a))
* **ui:** update dependency @swc/core to v1.13.3 ([#2671](https://github.com/monetr/monetr/issues/2671)) ([92dfeb8](https://github.com/monetr/monetr/commit/92dfeb8ed3c6fa03f5056520b27296f635dc35fc))
* **ui:** update dependency @swc/core to v1.13.5 ([#2684](https://github.com/monetr/monetr/issues/2684)) ([19af37c](https://github.com/monetr/monetr/commit/19af37cebc8b1878b13d67acbad2538abe8d855f))
* **ui:** update dependency axios to v1.12.0 [security] ([#2689](https://github.com/monetr/monetr/issues/2689)) ([c093a4c](https://github.com/monetr/monetr/commit/c093a4c8a032c5514e4d7edc4f6599aed05d7c58))
* **ui:** update dependency cssnano to v7.0.7 ([#2618](https://github.com/monetr/monetr/issues/2618)) ([b5e60cc](https://github.com/monetr/monetr/commit/b5e60ccd17b44e9b65708c01d6809bb084a8cdc1))
* **ui:** update dependency next to v15.3.2 ([#2628](https://github.com/monetr/monetr/issues/2628)) ([e9458ae](https://github.com/monetr/monetr/commit/e9458aee2ad7fc67a6029921a50e9762786012ed))
* **ui:** update dependency next to v15.3.3 ([#2644](https://github.com/monetr/monetr/issues/2644)) ([c8b3070](https://github.com/monetr/monetr/commit/c8b3070538b7a7556d591df0509f69e27d526d78))
* **ui:** update dependency next to v15.3.5 ([#2655](https://github.com/monetr/monetr/issues/2655)) ([1099480](https://github.com/monetr/monetr/commit/1099480854f95bf1d2e4384c485dfe21cfd1a811))
* **ui:** update dependency next to v15.4.7 [security] ([#2686](https://github.com/monetr/monetr/issues/2686)) ([4720701](https://github.com/monetr/monetr/commit/4720701b7e05f909093294d8103a5179cdbe0b92))
* **ui:** update dependency postcss to v8.5.6 ([#2656](https://github.com/monetr/monetr/issues/2656)) ([cde5238](https://github.com/monetr/monetr/commit/cde523811799d244f5f672ba3a389ceb8b3950c8))
* **ui:** update dependency react-router-dom to v6.30.1 ([#2632](https://github.com/monetr/monetr/issues/2632)) ([11d2530](https://github.com/monetr/monetr/commit/11d25300b1d634b175905986d382473b72edbd21))
* **ui:** update dependency react-select to v5.10.2 ([#2664](https://github.com/monetr/monetr/issues/2664)) ([577b5a6](https://github.com/monetr/monetr/commit/577b5a64afa51555929658cc525fc71728f39503))
* **ui:** update dependency renovate to v39.264.0 ([#2629](https://github.com/monetr/monetr/issues/2629)) ([7685945](https://github.com/monetr/monetr/commit/7685945d6cee00a2cdb4bfcf4faa455c73229a15))
* **ui:** update dependency renovate to v39.264.1 ([#2637](https://github.com/monetr/monetr/issues/2637)) ([0717537](https://github.com/monetr/monetr/commit/0717537de0c019caddce6e5a27ce46684b06fbb3))
* **ui:** update dependency zustand to v5.0.5 ([#2633](https://github.com/monetr/monetr/issues/2633)) ([11e0e34](https://github.com/monetr/monetr/commit/11e0e34bdee14944f026e51bdf8fa5439dca967f))
* **ui:** update dependency zustand to v5.0.6 ([#2658](https://github.com/monetr/monetr/issues/2658)) ([19d755d](https://github.com/monetr/monetr/commit/19d755d682d5b3f2ef939c509cb34c93a6727e25))
* **ui:** update dependency zustand to v5.0.7 ([#2678](https://github.com/monetr/monetr/issues/2678)) ([9939789](https://github.com/monetr/monetr/commit/99397891b90f52b0b62fbd7979fcdfc6e15205c0))
* **ui:** update rsbuild ([#2622](https://github.com/monetr/monetr/issues/2622)) ([279c8f2](https://github.com/monetr/monetr/commit/279c8f2ddf80a34087a6dea92f9a134fbccd669d))
* **ui:** update rsbuild ([#2634](https://github.com/monetr/monetr/issues/2634)) ([a8254dc](https://github.com/monetr/monetr/commit/a8254dc91db7b5729f3114a9854f0f3c5a7ca247))
* **ui:** update storybook monorepo ([#2608](https://github.com/monetr/monetr/issues/2608)) ([ce1babe](https://github.com/monetr/monetr/commit/ce1babe132612773adb0b30126e5b6361b0cb8a1))
* **ui:** update swc monorepo ([#2653](https://github.com/monetr/monetr/issues/2653)) ([70fb311](https://github.com/monetr/monetr/commit/70fb311573f66958302ecc22e15a12a558cc3721))
* **ui:** update testing-library monorepo ([#2669](https://github.com/monetr/monetr/issues/2669)) ([2ef8c94](https://github.com/monetr/monetr/commit/2ef8c9488864989d695384a0a74c3777b0f1eb1f))


### Bug Fixes

* **api:** Adding test for miscalculation in spending code ([0a5faf4](https://github.com/monetr/monetr/commit/0a5faf40baf1f23545793d7156fc19e596ba5e57)), closes [#2623](https://github.com/monetr/monetr/issues/2623)
* **api:** Reduce error logs when syncing with plaid ([7e29f51](https://github.com/monetr/monetr/commit/7e29f515d0f2c955b4f5ef94ada51ed4b020b76e))
* **build:** Improve how container images are labeled ([be26149](https://github.com/monetr/monetr/commit/be2614978e4a7c3473923057ddeda62fb6d71e2d))
* **build:** Remove deprecated config from rsbuild ([9a505d6](https://github.com/monetr/monetr/commit/9a505d68b5093f0549a045fdc05cdd84d8fd164c))
* **job:** Fixing trial notification expiry ([#2692](https://github.com/monetr/monetr/issues/2692)) ([016155d](https://github.com/monetr/monetr/commit/016155d0fd255285cd4c20947a877e2150c43559))
* **ofx:** Add support for non-UTF-8 encoded OFX files ([#2649](https://github.com/monetr/monetr/issues/2649)) ([09c76d5](https://github.com/monetr/monetr/commit/09c76d5fb9f6269e04d685ab17f5ff638a42f3df))
* **ofx:** Fixing sometimes inverted OFX amounts ([#2691](https://github.com/monetr/monetr/issues/2691)) ([872af27](https://github.com/monetr/monetr/commit/872af27b782422762c52f69ac71e4108ca79021a))
* **plaid:** Improving plaid webhook error handling ([9dd8fef](https://github.com/monetr/monetr/commit/9dd8fefa7722b5451f1b8762ecb7557b68949e33))
* **ui:** Fix spending hook that was returning null ([20a9156](https://github.com/monetr/monetr/commit/20a91564fe7aae5b7b991e94c5ddc308e4f8fee9))
* **ui:** Fixed expenses not showing up at all ([8cff8db](https://github.com/monetr/monetr/commit/8cff8db8355b2b0a3b08b102d09f35462c426bec))
* **ui:** Fixing bad package.json ([63df3c6](https://github.com/monetr/monetr/commit/63df3c658ea74800cf2c966da5b196ebd0b6e266))
* **ui:** Fixing spending hook ([4b95a82](https://github.com/monetr/monetr/commit/4b95a82bb47d4f386e15ce4115ec98e0c076588d))
* **ui:** Improve institution hooks ([1b42b39](https://github.com/monetr/monetr/commit/1b42b39f2432ef2baece2fc203ef36ecde2c1db4))
* **ui:** More timezone bug fixes ([#2635](https://github.com/monetr/monetr/issues/2635)) ([7a192f3](https://github.com/monetr/monetr/commit/7a192f34ce1f7b65b10b49d31940c8987e260fa1))
* **ui:** Use account timezone if available instead of browser timezone ([#2390](https://github.com/monetr/monetr/issues/2390)) ([0af5042](https://github.com/monetr/monetr/commit/0af5042731e1e09a723149eeb9be9a92e42d0bcc))


### Miscellaneous

* **api:** Removing Google Cloud Storage and Google KMS ([2507f93](https://github.com/monetr/monetr/commit/2507f935d9d4d06cbb3534095e2b3c165321386e))
* **build:** Adding refactor to release notes ([713bbf8](https://github.com/monetr/monetr/commit/713bbf816fc7ed2f8f1419ac79e8094431060d4f))
* **build:** Removing unused script commands from interface ([a2ec972](https://github.com/monetr/monetr/commit/a2ec972282b53d288f20bc53277f5ae9b720ca72))
* **deps:** Bump golang.org/x/oauth2 from 0.24.0 to 0.27.0 ([#2666](https://github.com/monetr/monetr/issues/2666)) ([a17b6f1](https://github.com/monetr/monetr/commit/a17b6f16d431545cc2f716e665ed7ccc58ad2321))
* **ui:** Fixed icon on expense details page ([c98ed1c](https://github.com/monetr/monetr/commit/c98ed1c18cbd056739d6c3b4f11b198284c7d70f))


### Refactor

* Cleaning up some messy code ([#2693](https://github.com/monetr/monetr/issues/2693)) ([a1702fc](https://github.com/monetr/monetr/commit/a1702fc25031ffa11bc0aa93d5a807c86df95e6b))
* **plaid:** Refactoring some of the Plaid code ([c4e5710](https://github.com/monetr/monetr/commit/c4e5710016564851428faaffcca83bf707895a4a))
* **ui:** Improving some hook implementations ([943e99b](https://github.com/monetr/monetr/commit/943e99b3a0f009dc59ccb886658c33fdb242f70e))
* **ui:** Improving the balance hooks ([73887d4](https://github.com/monetr/monetr/commit/73887d4b789719c8be760252e54ee88352dd76d0))


### Documentation

* **install:** Improved documentation around installing monetr ([1eef9ae](https://github.com/monetr/monetr/commit/1eef9aed3f90326dabfc43fbc2aa28a067201f8a))
* **testing:** Updating docs on how to run specific tests ([8a0cf43](https://github.com/monetr/monetr/commit/8a0cf431c4ee1635e714b9a79f77e9456bb5f654))

## [1.4.3](https://github.com/monetr/monetr/compare/v1.4.2...v1.4.3) (2025-05-14)


### Features

* **ui:** Allow the currency to be changed when creating a manual budget ([bd5fe33](https://github.com/monetr/monetr/commit/bd5fe33e75d32c3463d2b482242c67abb67639e8)), closes [#2312](https://github.com/monetr/monetr/issues/2312)


### Dependencies

* **api:** update gomock monorepo to v0.5.2 ([#2610](https://github.com/monetr/monetr/issues/2610)) ([9cc34ac](https://github.com/monetr/monetr/commit/9cc34ac6390526ad0d6fad0692118c83bb4a3d78))
* **api:** update module github.com/getsentry/sentry-go to v0.32.0 ([#2591](https://github.com/monetr/monetr/issues/2591)) ([5de67b8](https://github.com/monetr/monetr/commit/5de67b8ea0239448bc302eb44060628abb31aa6b))
* **api:** update module golang.org/x/net to v0.38.0 [security] ([#2596](https://github.com/monetr/monetr/issues/2596)) ([1671665](https://github.com/monetr/monetr/commit/1671665fdba053e063ecc9237ffbaf331a379d79))
* **containers:** update golang docker tag to v1.24.2 ([#2574](https://github.com/monetr/monetr/issues/2574)) ([ac0d418](https://github.com/monetr/monetr/commit/ac0d418033e201cc031a151ca8f6b9beccbc4cbb))
* **containers:** update golang docker tag to v1.24.3 ([#2611](https://github.com/monetr/monetr/issues/2611)) ([844bdb2](https://github.com/monetr/monetr/commit/844bdb23497bc4a4ee771b2cedf44c0209040854))
* **renovate:** update dependency go to v1.24.2 ([#2577](https://github.com/monetr/monetr/issues/2577)) ([2c9b503](https://github.com/monetr/monetr/commit/2c9b503078d630e81714f93971cdff6a570267da))
* **renovate:** update dependency go to v1.24.3 ([#2614](https://github.com/monetr/monetr/issues/2614)) ([7f41f40](https://github.com/monetr/monetr/commit/7f41f4066e75c238bcfb531d92f17ce2e88ace12))
* **renovate:** update module golang.org/x/tools/cmd/stringer to v0.33.0 ([#2613](https://github.com/monetr/monetr/issues/2613)) ([5e41b29](https://github.com/monetr/monetr/commit/5e41b29f39680708263c7cd758bcfad43b962dd5))
* **ui:** update dependency @imagemagick/magick-wasm to v0.0.35 ([#2602](https://github.com/monetr/monetr/issues/2602)) ([e847916](https://github.com/monetr/monetr/commit/e847916eb9d358e0fd1621adf367a324b4080407))
* **ui:** update dependency @react-email/components to v0.0.36 ([#2584](https://github.com/monetr/monetr/issues/2584)) ([591cf84](https://github.com/monetr/monetr/commit/591cf84553e0a19120cc76b582e5e2920c98b13e))
* **ui:** update dependency @react-email/components to v0.0.38 ([#2605](https://github.com/monetr/monetr/issues/2605)) ([1861946](https://github.com/monetr/monetr/commit/18619463756eaf72de8ca126c19d2d26c29076ee))
* **ui:** update dependency @react-email/components to v0.0.40 ([#2615](https://github.com/monetr/monetr/issues/2615)) ([7ad9e97](https://github.com/monetr/monetr/commit/7ad9e975f6a4ed7f88aca6d868097ad475f57713))
* **ui:** update dependency @rsbuild/core to v1.3.19 ([#2616](https://github.com/monetr/monetr/issues/2616)) ([dfce650](https://github.com/monetr/monetr/commit/dfce650c249c745f88269d7be97ffd82d599b5cb))
* **ui:** update dependency @rsbuild/core to v1.3.9 ([#2597](https://github.com/monetr/monetr/issues/2597)) ([7078104](https://github.com/monetr/monetr/commit/7078104b80b9621fc96eb0ba358294154b8560c3))
* **ui:** update dependency @swc/core to v1.11.18 ([#2585](https://github.com/monetr/monetr/issues/2585)) ([f5043ad](https://github.com/monetr/monetr/commit/f5043ad0ec30ba5d59fa3273203f31e46625fa3b))
* **ui:** update dependency eslint-plugin-react to v7.37.5 ([#2586](https://github.com/monetr/monetr/issues/2586)) ([e184650](https://github.com/monetr/monetr/commit/e1846501721f9fcfce7a6d857e14b2d3005b0dfb))
* **ui:** update dependency react-number-format to v5.4.4 ([#2589](https://github.com/monetr/monetr/issues/2589)) ([5d6d7ae](https://github.com/monetr/monetr/commit/5d6d7ae0d29cc7c2eb7e7dfba0af30d6d49b7b5b))
* **ui:** update dependency renovate to v39.251.0 ([#2592](https://github.com/monetr/monetr/issues/2592)) ([43587d4](https://github.com/monetr/monetr/commit/43587d4c21888e66118dc9a668376b2064b29f83))
* **ui:** update dependency typescript to v5.8.3 ([#2587](https://github.com/monetr/monetr/issues/2587)) ([2b7ee12](https://github.com/monetr/monetr/commit/2b7ee12f33fbc12277f972890027cc9c7091c12e))
* **ui:** update dependency zustand to v5.0.4 ([#2606](https://github.com/monetr/monetr/issues/2606)) ([4906f6f](https://github.com/monetr/monetr/commit/4906f6f7802593bea88c228c2fee7c7a88fbbb23))
* **ui:** update radix-ui-primitives monorepo ([#2590](https://github.com/monetr/monetr/issues/2590)) ([9c2be14](https://github.com/monetr/monetr/commit/9c2be149f314f387ea3206742bb51170ccb883fc))
* **ui:** update radix-ui-primitives monorepo ([#2599](https://github.com/monetr/monetr/issues/2599)) ([ced0095](https://github.com/monetr/monetr/commit/ced0095a2c06f3757e416b99140b57527d98d99e))
* **ui:** update radix-ui-primitives monorepo ([#2601](https://github.com/monetr/monetr/issues/2601)) ([ea604d9](https://github.com/monetr/monetr/commit/ea604d99601b3606e70cd5226a252d96b530e1c8))
* **ui:** update rsbuild ([#2593](https://github.com/monetr/monetr/issues/2593)) ([562c0e5](https://github.com/monetr/monetr/commit/562c0e502032ed159a58c8c40d809f8915085ec9))
* **ui:** update rsbuild ([#2607](https://github.com/monetr/monetr/issues/2607)) ([517eba7](https://github.com/monetr/monetr/commit/517eba7addcd72f9105d6f0cc5b8beb6cd6ca329))
* **ui:** update swc monorepo ([#2598](https://github.com/monetr/monetr/issues/2598)) ([6f9a808](https://github.com/monetr/monetr/commit/6f9a80871349db7fad48b1904f1e75c16f0cf018))


### Bug Fixes

* **api:** Fail gracefully if a Plaid bank account is missing ([bbffb4b](https://github.com/monetr/monetr/commit/bbffb4b2f7cd750068af97de4864424900c72e97)), closes [#2384](https://github.com/monetr/monetr/issues/2384)
* **api:** Fix handling OFX file with no transactions ([b6e835c](https://github.com/monetr/monetr/commit/b6e835ca4b8cf315a136a6822721081a33a7e521)), closes [#2581](https://github.com/monetr/monetr/issues/2581)
* **api:** Improve logging context for cron jobs ([95c0a28](https://github.com/monetr/monetr/commit/95c0a287615a78d5c1671971f8b92bead14a125b))
* **api:** Remove debug code that shouldn't be there ([5da6c4d](https://github.com/monetr/monetr/commit/5da6c4d57251767563b04886aedd9fa6a43b87b0)), closes [#2600](https://github.com/monetr/monetr/issues/2600)
* **plaid:** Fix rounding error in Plaid amounts ([0d3cc5b](https://github.com/monetr/monetr/commit/0d3cc5b80e70b810a71cf18c743f5b8663307c16)), closes [#2594](https://github.com/monetr/monetr/issues/2594)
* **renovate:** Updating renovate config to catch go generate commands ([cd0ecdb](https://github.com/monetr/monetr/commit/cd0ecdbc68915b8c71a32e9ffea316758c423cd6))
* **ui:** Fixed padding on expense, goal and funding schedule mobile views ([29d502a](https://github.com/monetr/monetr/commit/29d502ae140c773a56cd23c5a2d87eca5e382e99))


### Miscellaneous

* **api:** Small API improvements ([9f185ba](https://github.com/monetr/monetr/commit/9f185babeae8959d536b1fc74a749ad99657896f))
* **build:** Fix renovate config even more ([9380193](https://github.com/monetr/monetr/commit/9380193dd628e3b1e1c05158539aa59776e04f5b))
* **build:** Tweaking renovate config ([7ac38f9](https://github.com/monetr/monetr/commit/7ac38f9dc6748a26edbf9134e79769601b7fd764))
* release 1.4.3 ([b22ac1a](https://github.com/monetr/monetr/commit/b22ac1aeb1fb9a70043186530326580dcb9705c4))


### Documentation

* **home:** Tweaking the home page for documentation ([01e80fc](https://github.com/monetr/monetr/commit/01e80fc0ce06e4a156622e92c60798c72ab22f0b))

## [1.4.2](https://github.com/monetr/monetr/compare/v1.4.1...v1.4.2) (2025-04-05)


### Bug Fixes

* **api:** Upgrading to go1.24 proper ([8ae4add](https://github.com/monetr/monetr/commit/8ae4add3b331798dda9bfb7b9eac75b97a0b2a1b))
* **ui:** Making UI elements more consistent, more MUI removals ([eb702c5](https://github.com/monetr/monetr/commit/eb702c54b6f5b5f15fb755620931609f42a7150d))
* **ui:** Revert native date picker and fix bottom padding on mobile ([6e0f824](https://github.com/monetr/monetr/commit/6e0f82461dc8d2a5b45b00259a09065e340b8b93))

## [1.4.1](https://github.com/monetr/monetr/compare/v1.4.0...v1.4.1) (2025-04-04)


### Bug Fixes

* **api:** Fix importing an OFX file missing curdef ([#2576](https://github.com/monetr/monetr/issues/2576)) ([5b7e966](https://github.com/monetr/monetr/commit/5b7e966af3520a17e5ddee335c029147ab4b0690)), closes [#2575](https://github.com/monetr/monetr/issues/2575)
* **log:** Added trace and span IDs to log messages ([b87214f](https://github.com/monetr/monetr/commit/b87214fea3ac9ee99ca637e1080e7ea3ec308900))
* **ui:** Fix native date picker bugs ([0405d62](https://github.com/monetr/monetr/commit/0405d62bac2020bf3a130faa0139802698c55cd8))
* **ui:** Fix native date picker style issue ([c0234b8](https://github.com/monetr/monetr/commit/c0234b85f07f7d6cec9faa143ef7443298718603))


### Miscellaneous

* **deps:** Bump next from 15.2.3 to 15.2.4 ([#2571](https://github.com/monetr/monetr/issues/2571)) ([465fdd8](https://github.com/monetr/monetr/commit/465fdd85296a681ba3d7ec0a04eb6f92a420d7ee))

## [1.4.0](https://github.com/monetr/monetr/compare/v1.3.4...v1.4.0) (2025-03-30)


### Features

* **api:** Improving deleting transactions ([47f9d8c](https://github.com/monetr/monetr/commit/47f9d8c991ab74c1d64719cf343c3ff7acaa7e3c))
* **api:** Laying groundwork for camt.053 support ([a0fa5cf](https://github.com/monetr/monetr/commit/a0fa5cf2b91642a0a2455369249a9efba1cd360e))
* **ui:** Adding UX to remove transactions for manual links ([#2564](https://github.com/monetr/monetr/issues/2564)) ([f378265](https://github.com/monetr/monetr/commit/f37826561fecbfcba3c795bf1bd4d5be553cecf3))
* **ui:** Use native datepicker elements on mobile. ([83ecd6d](https://github.com/monetr/monetr/commit/83ecd6d260f35b48ee9c4b214b8a62275979afde))


### Dependencies

* **api:** update module github.com/golang-jwt/jwt/v4 to v4.5.2 [security] ([#2559](https://github.com/monetr/monetr/issues/2559)) ([62fff8d](https://github.com/monetr/monetr/commit/62fff8db7c212507065524d8822cdee20166fe32))
* **api:** update module google.golang.org/protobuf to v1.36.6 ([#2568](https://github.com/monetr/monetr/issues/2568)) ([8ce34b9](https://github.com/monetr/monetr/commit/8ce34b9d43449e18f60bd79a927747d0790c15a1))
* **containers:** update ghcr.io/flipt-io/flipt docker tag to v1.56.0 ([#2550](https://github.com/monetr/monetr/issues/2550)) ([24132ce](https://github.com/monetr/monetr/commit/24132ce3d14d280deaf06384c7ee66bd6fe885bb))
* **renovate:** update dependency simple-icons to v14.11.0 ([#2535](https://github.com/monetr/monetr/issues/2535)) ([a376706](https://github.com/monetr/monetr/commit/a37670678e4e9dca66a6ca52497966633ab98556))
* **ui:** update dependency @fontsource-variable/inter to v5.2.5 ([#2551](https://github.com/monetr/monetr/issues/2551)) ([101123d](https://github.com/monetr/monetr/commit/101123d3b2725b4a3d4cb67cd0effd056b746efa))
* **ui:** update dependency @react-email/components to v0.0.34 ([#2543](https://github.com/monetr/monetr/issues/2543)) ([ca6cbc4](https://github.com/monetr/monetr/commit/ca6cbc4b0afe1e57d5630dc6c3e1723f88674edc))
* **ui:** update dependency @swc/core to v1.11.10 ([#2544](https://github.com/monetr/monetr/issues/2544)) ([d12327e](https://github.com/monetr/monetr/commit/d12327eef8e772be221dd82ee8b603e39b35c8c4))
* **ui:** update dependency @swc/core to v1.11.11 ([#2549](https://github.com/monetr/monetr/issues/2549)) ([03f5b58](https://github.com/monetr/monetr/commit/03f5b585a481d70789fc9925b5980fb8068fe491))
* **ui:** update dependency @swc/core to v1.11.13 ([#2569](https://github.com/monetr/monetr/issues/2569)) ([4968c20](https://github.com/monetr/monetr/commit/4968c20e76486fa940cbcbbf5ede6c5304384574))
* **ui:** update dependency @types/react to v18.3.19 ([#2553](https://github.com/monetr/monetr/issues/2553)) ([c0fe2da](https://github.com/monetr/monetr/commit/c0fe2da9de054e0ae5ce1b456ef18cb6f7e9c9d2))
* **ui:** update dependency axios to v1.8.4 ([#2557](https://github.com/monetr/monetr/issues/2557)) ([21cfdad](https://github.com/monetr/monetr/commit/21cfdadb9c933b31b3529850be3c69c2a952ac49))
* **ui:** update dependency lucide-react to v0.484.0 ([#2560](https://github.com/monetr/monetr/issues/2560)) ([3d57e9f](https://github.com/monetr/monetr/commit/3d57e9f97b63d9784e0234877b378982a760a0b7))
* **ui:** update dependency next to v15.2.3 [security] ([#2556](https://github.com/monetr/monetr/issues/2556)) ([e928b99](https://github.com/monetr/monetr/commit/e928b99c7188aef8e40a2507f7c699c495724b7a))
* **ui:** update dependency renovate to v39.207.2 ([#2546](https://github.com/monetr/monetr/issues/2546)) ([393719a](https://github.com/monetr/monetr/commit/393719ac337408ee564f3216e87fec7f3cbda7b0))
* **ui:** update sass to v1.86.0 ([#2562](https://github.com/monetr/monetr/issues/2562)) ([c18ba4c](https://github.com/monetr/monetr/commit/c18ba4c5cb0e914dbc1619e5edadb9810be5dca5))
* **ui:** update storybook monorepo to v8.6.6 ([#2531](https://github.com/monetr/monetr/issues/2531)) ([f20a19b](https://github.com/monetr/monetr/commit/f20a19b06a45dca257c3028603fcd97d73e5ebab))
* **ui:** update storybook monorepo to v8.6.7 ([#2547](https://github.com/monetr/monetr/issues/2547)) ([51ff8f7](https://github.com/monetr/monetr/commit/51ff8f7ac384f5c4a188a99d8bc6d65c253fc860))


### Bug Fixes

* **api:** Better scrub sentry data ([421d438](https://github.com/monetr/monetr/commit/421d43829988409dca87607c026fb5bee3f4a05d))
* **build:** Fixing DNS issues with macOS and test suite locally ([4333fe4](https://github.com/monetr/monetr/commit/4333fe4c42b5ff1c494c3b23e519a972e662e3f2))
* **container:** Dockerfile cleanup ([52c9f30](https://github.com/monetr/monetr/commit/52c9f30c30eebe5736a284b77ecb66072e3e5887))
* **test:** Make sure camt.053 files aren't accepted on the old endpoint ([c7c2c81](https://github.com/monetr/monetr/commit/c7c2c81cd5d849aae70a3fa75936dc95066a7b26))
* **test:** Move CAMT fixture files to internal fixture package ([42bb5f4](https://github.com/monetr/monetr/commit/42bb5f4408053da6273032c8b1279b4b9b1c6b66))
* **ui:** Cleaning up unused code snippets in UI ([c5440ef](https://github.com/monetr/monetr/commit/c5440ef7a2c3860ef9efcb5472e28413b93faa27))
* **ui:** Fix padding due to corners on mobile devices ([a38b3b9](https://github.com/monetr/monetr/commit/a38b3b911fb6d702ca7e89147bce509a0474cf7a))
* **ui:** Fixed invalid interactive role on select button ([df52642](https://github.com/monetr/monetr/commit/df526426f399db01b5577125da33c391a21ddee6))
* **ui:** Fixed page crash when links load slowly ([4732f13](https://github.com/monetr/monetr/commit/4732f1341f437d3e07e68aad8b6fa2e96f507ca5)), closes [#2563](https://github.com/monetr/monetr/issues/2563)
* **ui:** More UI code cleanup ([1d92aef](https://github.com/monetr/monetr/commit/1d92aefeef5a566d9ef0073291ec3dfece302e5e))
* **ui:** More UI improvements from code quality ([4333fe4](https://github.com/monetr/monetr/commit/4333fe4c42b5ff1c494c3b23e519a972e662e3f2))
* **ui:** Removing unreachable code in UI ([b92137f](https://github.com/monetr/monetr/commit/b92137f8f9423b97ba759342e5bf3146c5c53684))


### Miscellaneous

* **api:** Tweak Plaid webhook logging ([5b74786](https://github.com/monetr/monetr/commit/5b74786a84fcfe2dec1aac4eb71709792a73932d))


### Documentation

* Remove unused waitlist code ([1d92aef](https://github.com/monetr/monetr/commit/1d92aefeef5a566d9ef0073291ec3dfece302e5e))

## [1.3.4](https://github.com/monetr/monetr/compare/v1.3.3...v1.3.4) (2025-03-15)


### Dependencies

* **api:** update module github.com/gavv/httpexpect/v2 to v2.17.0 ([#2530](https://github.com/monetr/monetr/issues/2530)) ([c1332df](https://github.com/monetr/monetr/commit/c1332df94398cd2b49f9ce54b2292ec8b6db76a4))
* **api:** update module golang.org/x/crypto to v0.36.0 ([#2517](https://github.com/monetr/monetr/issues/2517)) ([3c8b61a](https://github.com/monetr/monetr/commit/3c8b61a43c6c8fd8ce52cb5677763e1525135a19))
* **api:** update module golang.org/x/net to v0.36.0 [security] ([#2512](https://github.com/monetr/monetr/issues/2512)) ([b7135a6](https://github.com/monetr/monetr/commit/b7135a620593e6cc7a4254cce0ef2afdd18a86e9))
* **api:** update module golang.org/x/net to v0.37.0 ([#2518](https://github.com/monetr/monetr/issues/2518)) ([7bdae9e](https://github.com/monetr/monetr/commit/7bdae9e94b0bb82bc3cc84b74ceed470ae666727))
* **containers:** update ghcr.io/flipt-io/flipt docker tag to v1.55.1 ([#2515](https://github.com/monetr/monetr/issues/2515)) ([f782fd8](https://github.com/monetr/monetr/commit/f782fd8cfc34ef9470a6ec293bca561877a525c8))
* **containers:** update golang docker tag to v1.24.1 ([#2506](https://github.com/monetr/monetr/issues/2506)) ([10774ca](https://github.com/monetr/monetr/commit/10774ca68217338aaef4b7682d13042c51a9276d))
* **containers:** update hashicorp/vault docker tag to v1.18.5 ([#2477](https://github.com/monetr/monetr/issues/2477)) ([3275518](https://github.com/monetr/monetr/commit/3275518b12997302fec60a49e4b8da72dce1e5f0))
* **containers:** update hashicorp/vault docker tag to v1.19.0 ([#2533](https://github.com/monetr/monetr/issues/2533)) ([24daf94](https://github.com/monetr/monetr/commit/24daf94b482025cef7dddae5d70d55cbef492938))
* **renovate:** update dependency go to v1.24.1 ([#2507](https://github.com/monetr/monetr/issues/2507)) ([eb16179](https://github.com/monetr/monetr/commit/eb16179c0d5c045030dc02b82068de9b8f0aa3ef))
* **renovate:** update dependency simple-icons to v14.8.0 ([#2491](https://github.com/monetr/monetr/issues/2491)) ([694e1fb](https://github.com/monetr/monetr/commit/694e1fb1eb6c353a18f764374eefbfcaddefafac))
* **ui:** update dependency @rsbuild/core to v1.2.13 ([#2497](https://github.com/monetr/monetr/issues/2497)) ([3652187](https://github.com/monetr/monetr/commit/3652187a0e1bb09e2c37aefc710c3b7eb218f7fc))
* **ui:** update dependency @rsbuild/core to v1.2.14 ([#2502](https://github.com/monetr/monetr/issues/2502)) ([f9ba565](https://github.com/monetr/monetr/commit/f9ba565bc63cea4a243d913435be8b6b53642723))
* **ui:** update dependency @rsbuild/core to v1.2.19 ([#2524](https://github.com/monetr/monetr/issues/2524)) ([6ba4b04](https://github.com/monetr/monetr/commit/6ba4b04271e5ec01fd1f498541528aa2cda68e26))
* **ui:** update dependency @swc/core to v1.11.5 ([#2498](https://github.com/monetr/monetr/issues/2498)) ([2a2014d](https://github.com/monetr/monetr/commit/2a2014de0e95aca009b53aa7441e6c2508dba9b7))
* **ui:** update dependency @swc/core to v1.11.9 ([#2505](https://github.com/monetr/monetr/issues/2505)) ([f2c89cd](https://github.com/monetr/monetr/commit/f2c89cd980165b3356aee7072ce7f6311851cc3c))
* **ui:** update dependency autoprefixer to v10.4.21 ([#2516](https://github.com/monetr/monetr/issues/2516)) ([7f5e2bb](https://github.com/monetr/monetr/commit/7f5e2bbc26f6cf56ec6e6c561f4fe0aca11a507d))
* **ui:** update dependency axios to v1.8.1 ([#2494](https://github.com/monetr/monetr/issues/2494)) ([82a4db0](https://github.com/monetr/monetr/commit/82a4db03fac9dafdedbe5de59914be1c0eb5796c))
* **ui:** update dependency axios to v1.8.2 [security] ([#2513](https://github.com/monetr/monetr/issues/2513)) ([7b79ddc](https://github.com/monetr/monetr/commit/7b79ddcd573ea274a9fb5ced94d9b5c1d057137f))
* **ui:** update dependency lucide-react to v0.482.0 ([#2414](https://github.com/monetr/monetr/issues/2414)) ([30bf436](https://github.com/monetr/monetr/commit/30bf436a4c96affe358b9c05f10a0c54f3c3862c))
* **ui:** update dependency react-router-dom to v6.30.0 ([#2496](https://github.com/monetr/monetr/issues/2496)) ([5f391c2](https://github.com/monetr/monetr/commit/5f391c21cf2ab3a4f861361402f0a808a242adda))
* **ui:** update dependency react-select to v5.10.1 ([#2521](https://github.com/monetr/monetr/issues/2521)) ([8aa5c9f](https://github.com/monetr/monetr/commit/8aa5c9f1bb5765e3a76ac3986067e2b23ec01966))
* **ui:** update dependency typescript to v5.8.2 ([#2499](https://github.com/monetr/monetr/issues/2499)) ([5fbfa14](https://github.com/monetr/monetr/commit/5fbfa14459ca31d78ee57d03ba0c61dea7bd89d8))
* **ui:** update rsbuild ([#2503](https://github.com/monetr/monetr/issues/2503)) ([acbebcb](https://github.com/monetr/monetr/commit/acbebcb54889d2936e4f7ee5386653f0c01a5e6f))
* **ui:** update storybook monorepo to v8.6.2 ([#2490](https://github.com/monetr/monetr/issues/2490)) ([d4bdaa9](https://github.com/monetr/monetr/commit/d4bdaa9663a9821e42372fd0f559666eb3a94587))
* **ui:** update storybook monorepo to v8.6.4 ([#2504](https://github.com/monetr/monetr/issues/2504)) ([ecb6be8](https://github.com/monetr/monetr/commit/ecb6be8a40a58e910610f0081bbaf0d38c601059))


### Bug Fixes

* **api:** Allow manual bank accounts to be soft deleted ([1ebb466](https://github.com/monetr/monetr/commit/1ebb4667da780269e2a3a2a9f31f9f59ea98632b))
* **api:** Cleaning up unused code ([#2501](https://github.com/monetr/monetr/issues/2501)) ([5b56a00](https://github.com/monetr/monetr/commit/5b56a0091cf8dc63ca98e205204e801e5616cf9d))
* **api:** Rename old migrations embed data ([1dbe13f](https://github.com/monetr/monetr/commit/1dbe13f667ac5bf83b82aec796376218582b7536))
* **api:** Significantly improve logging ([#2536](https://github.com/monetr/monetr/issues/2536)) ([19bd78b](https://github.com/monetr/monetr/commit/19bd78b839fb9f3a6748b316a7420e5847ee072a))
* **deps:** Fixed axios dependency security alert ([e9b5cb4](https://github.com/monetr/monetr/commit/e9b5cb4d0ed076eba78d47ef6548f3bc0ea5d28c))
* **ui:** Don't allow refreshing a disconnected Plaid link ([a51a8fd](https://github.com/monetr/monetr/commit/a51a8fde5f3f75472cf63457fe7c69785d28dfdf))
* **ui:** Make expense amounts more evident ([9b1454c](https://github.com/monetr/monetr/commit/9b1454c4a7e2520c55c2cb278c61eec33ee872c4)), closes [#2526](https://github.com/monetr/monetr/issues/2526)
* **ui:** Show revoked Plaid connection on sidebar ([1b36a2d](https://github.com/monetr/monetr/commit/1b36a2d1eb4ab44ff36a3b2f986aa7f7f0d4089c)), closes [#2385](https://github.com/monetr/monetr/issues/2385)


### Miscellaneous

* **api:** Adding test for odd spending/funding ([#2523](https://github.com/monetr/monetr/issues/2523)) ([3d89c8b](https://github.com/monetr/monetr/commit/3d89c8b12417fe59ecede9995d98f9587283f8d8))
* **deps:** Bump axios from 1.8.1 to 1.8.2 ([#2514](https://github.com/monetr/monetr/issues/2514)) ([af54056](https://github.com/monetr/monetr/commit/af540562ae83cee6247c9b516d6034045f4d777c))
* **deps:** Bump golang.org/x/net from 0.35.0 to 0.36.0 ([#2511](https://github.com/monetr/monetr/issues/2511)) ([703a42b](https://github.com/monetr/monetr/commit/703a42b51c87bec4c821489945edec2370cb5f49))
* **test:** Improved test coverage for processing OFX files ([#2537](https://github.com/monetr/monetr/issues/2537)) ([52b5400](https://github.com/monetr/monetr/commit/52b54000561bde84aa4c11e82401fd041ef6bd18))


### Documentation

* **docker:** Add notes on resolving permission issues ([d60df33](https://github.com/monetr/monetr/commit/d60df33dbb688026f9f47272ea03fabd561c94a9))
* **email:** Improve documentation around emails ([777f6a8](https://github.com/monetr/monetr/commit/777f6a8bf7c77791b8651c5e1ca78de1d6bb49d0)), closes [#2461](https://github.com/monetr/monetr/issues/2461)
* Fix particles being slow on mobile ([bed3483](https://github.com/monetr/monetr/commit/bed3483a01a6ffff8ffc71ab598b44d6aaaa37a6))

## [1.3.3](https://github.com/monetr/monetr/compare/v1.3.2...v1.3.3) (2025-02-28)


### Dependencies

* **api:** update module golang.org/x/crypto to v0.35.0 ([#2485](https://github.com/monetr/monetr/issues/2485)) ([46ec6e4](https://github.com/monetr/monetr/commit/46ec6e4c2c664aabca83f25364a45be35e61c8c1))
* **ui:** update dependency @rsbuild/core to v1.2.12 ([#2488](https://github.com/monetr/monetr/issues/2488)) ([43948a9](https://github.com/monetr/monetr/commit/43948a9792c5031c537afbaa2c94b3fcfd11ffe5))
* **ui:** update dependency @swc/core to v1.11.1 ([#2463](https://github.com/monetr/monetr/issues/2463)) ([c119a37](https://github.com/monetr/monetr/commit/c119a371b0b6b0cc9a96d215e5e3d1ce338107d5))
* **ui:** update dependency @swc/core to v1.11.4 ([#2489](https://github.com/monetr/monetr/issues/2489)) ([4670f98](https://github.com/monetr/monetr/commit/4670f98ae7666066d7ff11f9616d54e13f320078))
* **ui:** update dependency react-dropzone to v14.3.8 ([#2480](https://github.com/monetr/monetr/issues/2480)) ([bac1cbb](https://github.com/monetr/monetr/commit/bac1cbbf9b63a64144183d262cbaa2ebbc3df73e))
* **ui:** update rsbuild to v1.2.6 ([#2481](https://github.com/monetr/monetr/issues/2481)) ([cd4520d](https://github.com/monetr/monetr/commit/cd4520ddc3ee4b718029fa7182181135c410fe83))
* **ui:** update sass to v1.85.1 ([#2482](https://github.com/monetr/monetr/issues/2482)) ([6bf6136](https://github.com/monetr/monetr/commit/6bf61363ec63e6bfd9dd24e52be6c981c385cd04))
* **ui:** update storybook monorepo to v8.6.0 ([#2433](https://github.com/monetr/monetr/issues/2433)) ([75e61fb](https://github.com/monetr/monetr/commit/75e61fb64ecc52a2bfce18de7d6edf917ba99b5e))


### Bug Fixes

* **api:** Fixed plaid links not deactivating properly ([3043db2](https://github.com/monetr/monetr/commit/3043db2b68d1203578113af5b84ad7dab2e88331)), closes [#2484](https://github.com/monetr/monetr/issues/2484)
* **api:** Fixed transaction clusters not having a name ([#2479](https://github.com/monetr/monetr/issues/2479)) ([e146ede](https://github.com/monetr/monetr/commit/e146edea1da61f8c41d536ef49ea3fcffcf0e50a)), closes [#2475](https://github.com/monetr/monetr/issues/2475)
* **ci:** Build multiarch containers on main, but only push amd64 ([6410f57](https://github.com/monetr/monetr/commit/6410f5704192141526a10ee772b8ae9155a5ab96))
* **ci:** Don't do multiarch build and push on main ([83d5aad](https://github.com/monetr/monetr/commit/83d5aad6f90d74c34511b521ed45bc5815ab7738))
* **ci:** Fix annotations on container push ([76fa24b](https://github.com/monetr/monetr/commit/76fa24b76f534d07a4f50600472ae2aff283c94a))
* **ci:** Fixed staging deployments not passing version properly ([7dbe89f](https://github.com/monetr/monetr/commit/7dbe89f8e64c8c3137e7df673b2a5cd622c78064))
* **ui:** Add estimated deposit and exclude weekends to new funding modal ([1ff4b20](https://github.com/monetr/monetr/commit/1ff4b20af8fb448c90b7d0765548f09f1ed0bd41)), closes [#2323](https://github.com/monetr/monetr/issues/2323)
* **ui:** Fixed `NaN` showing briefly when loading budget sidebar ([8a77ae2](https://github.com/monetr/monetr/commit/8a77ae26d16c3d4a4349f901ab319ddaf5620d82))


### Documentation

* Document getting monetr running on Kubernetes ([#2439](https://github.com/monetr/monetr/issues/2439)) ([daefda2](https://github.com/monetr/monetr/commit/daefda2a9ff004824b6b4f0a44a7f3cd42be0fef))

## [1.3.2](https://github.com/monetr/monetr/compare/v1.3.1...v1.3.2) (2025-02-25)


### Dependencies

* **api:** update module aidanwoods.dev/go-paseto to v1.5.4 ([#2462](https://github.com/monetr/monetr/issues/2462)) ([69d56f3](https://github.com/monetr/monetr/commit/69d56f3de0c7b2e0a4701dc70c914b0ec2dbe48a))
* **api:** update module github.com/monetr/validation to v1.0.3 ([#2455](https://github.com/monetr/monetr/issues/2455)) ([5b471c6](https://github.com/monetr/monetr/commit/5b471c624eb91f247b231322254d15db6db402b0))
* **api:** update module github.com/wneessen/go-mail to v0.6.2 ([#2044](https://github.com/monetr/monetr/issues/2044)) ([c3fb792](https://github.com/monetr/monetr/commit/c3fb7924e4ba810de54a17c293dcd97d928bb691))
* **renovate:** update jamesives/github-pages-deploy-action action to v4.7.3 ([#2467](https://github.com/monetr/monetr/issues/2467)) ([720beec](https://github.com/monetr/monetr/commit/720beec4fdd686b10c3d6011857f306a6eb5e14f))
* **ui:** update dependency @imagemagick/magick-wasm to v0.0.34 ([#2474](https://github.com/monetr/monetr/issues/2474)) ([d47c7e0](https://github.com/monetr/monetr/commit/d47c7e0d014ee2cd810b1a87408f8b097bb3c69c))
* **ui:** update dependency @rsbuild/core to v1.2.11 ([#2471](https://github.com/monetr/monetr/issues/2471)) ([21c1b4d](https://github.com/monetr/monetr/commit/21c1b4d120c9ca84c610798a133dd4fb4d4e9e65))
* **ui:** update dependency @rsbuild/plugin-sass to v1.2.2 ([#2466](https://github.com/monetr/monetr/issues/2466)) ([e2969b0](https://github.com/monetr/monetr/commit/e2969b08e13a808a865b6d9ec66c463f7ebd9ce6))
* **ui:** update dependency eslint-plugin-no-relative-import-paths to v1.6.1 ([#2457](https://github.com/monetr/monetr/issues/2457)) ([4581244](https://github.com/monetr/monetr/commit/4581244f6fbb4b3dd25ebe6e187e1947ac74b4d8))
* **ui:** update dependency postcss to v8.5.3 ([#2469](https://github.com/monetr/monetr/issues/2469)) ([2316b43](https://github.com/monetr/monetr/commit/2316b43fdad627993348899abc420f7524545f3b))
* **ui:** update rsbuild ([#2464](https://github.com/monetr/monetr/issues/2464)) ([883c48c](https://github.com/monetr/monetr/commit/883c48c05ba47807ec841c784b363c540047a3da))
* **ui:** update rsbuild ([#2468](https://github.com/monetr/monetr/issues/2468)) ([d3ade33](https://github.com/monetr/monetr/commit/d3ade33100438b8f68e7df6808719ee09f05e131))


### Bug Fixes

* **jobs:** Only run the deactivate links cron when billing is enabled ([e83d45d](https://github.com/monetr/monetr/commit/e83d45d1aff077236f5b2316ae03f7ff8f989835))
* **plaid:** Remove plaid links after 90 days ([cb8dae2](https://github.com/monetr/monetr/commit/cb8dae27b9c8839e8b781f44c5c9d41f3698d230))


### Miscellaneous

* **deps:** Bump github.com/go-jose/go-jose/v4 from 4.0.1 to 4.0.5 ([#2476](https://github.com/monetr/monetr/issues/2476)) ([abe601e](https://github.com/monetr/monetr/commit/abe601eeddcec366aee2de25008db2b0d59b8cae))
* **ui:** Tweak sample rate for interface ([85e1263](https://github.com/monetr/monetr/commit/85e1263b2a19b32c1fe7fc7436958e9936456d8d))

## [1.3.1](https://github.com/monetr/monetr/compare/v1.3.0...v1.3.1) (2025-02-17)


### Bug Fixes

* **api:** Removed unused balances view ([#2450](https://github.com/monetr/monetr/issues/2450)) ([e05d7ac](https://github.com/monetr/monetr/commit/e05d7acd5e37f4a68b6b16c46a8634900d632c16))
* **plaid:** Fix Plaid pagination error handling ([#2454](https://github.com/monetr/monetr/issues/2454)) ([5ddb667](https://github.com/monetr/monetr/commit/5ddb667005f34b7b3f8d49b3f5e1a156a400792d)), closes [#2453](https://github.com/monetr/monetr/issues/2453)

## [1.3.0](https://github.com/monetr/monetr/compare/v1.2.0...v1.3.0) (2025-02-17)


### Features

* **api:** Lift balances query out of SQL view. ([d6adccd](https://github.com/monetr/monetr/commit/d6adccd7626e5e725afabb69a65b86d616de1cb5))
* **build:** Annotate container builds better ([58f9a0b](https://github.com/monetr/monetr/commit/58f9a0b2be09e97dbcf8466d2487b7165457fdb0))
* **build:** Improved building of email templates ([#2436](https://github.com/monetr/monetr/issues/2436)) ([702ae0d](https://github.com/monetr/monetr/commit/702ae0df59523f1cd081b4bb77e9c561b5cd9406))
* **cmd:** Show number of installed currencies in version details ([51dd99f](https://github.com/monetr/monetr/commit/51dd99f9c4a52a675172b759e8335c2aded4b8e4))
* **renovate:** Adding renovate to test suite ([e266f7b](https://github.com/monetr/monetr/commit/e266f7b03993f4a58de591f815484213b444d199))


### Dependencies

* **api:** update module github.com/spf13/cobra to v1.9.0 ([#2434](https://github.com/monetr/monetr/issues/2434)) ([d2f0d99](https://github.com/monetr/monetr/commit/d2f0d99bb45410fdcb36af15f81e1b81d6c07f12))
* **api:** update module github.com/spf13/cobra to v1.9.1 ([#2444](https://github.com/monetr/monetr/issues/2444)) ([89b6c32](https://github.com/monetr/monetr/commit/89b6c326efcc62d868ed4ddc512fb82cb6527d21))
* **containers:** update ghcr.io/flipt-io/flipt docker tag to v1.55.0 ([#2443](https://github.com/monetr/monetr/issues/2443)) ([8e47676](https://github.com/monetr/monetr/commit/8e47676ea0f497097a626ae3111ed1b0a5568d41))
* **containers:** update hashicorp/vault docker tag to v1.18.4 ([#2441](https://github.com/monetr/monetr/issues/2441)) ([c8ce687](https://github.com/monetr/monetr/commit/c8ce687a90391c6d8aacd74d40992ff3d14a6adc))
* **containers:** update node.js to v18.20.6 ([#2440](https://github.com/monetr/monetr/issues/2440)) ([c95f875](https://github.com/monetr/monetr/commit/c95f875f70a2782694be755609e39576e1c18d81))
* **renovate:** update dependency go to v1.24.0 ([#2437](https://github.com/monetr/monetr/issues/2437)) ([b0cee7f](https://github.com/monetr/monetr/commit/b0cee7f0dc4b7c9ae4a9c36b15cfaa1445f1ebd4))
* **renovate:** update dependency simple-icons to v14.7.0 ([#2438](https://github.com/monetr/monetr/issues/2438)) ([67afce9](https://github.com/monetr/monetr/commit/67afce9f798ee7b342996be07cec3a1b0c3c7150))
* **ui:** update dependency input-otp to v1.4.2 ([#2100](https://github.com/monetr/monetr/issues/2100)) ([729e084](https://github.com/monetr/monetr/commit/729e0847739f088a96824054d0b84d2837bbf897))
* **ui:** update dependency react-email to v3 ([#2421](https://github.com/monetr/monetr/issues/2421)) ([cb4cef9](https://github.com/monetr/monetr/commit/cb4cef926f9f00a08739ee2119b1038572baf014))
* **ui:** update rsbuild ([#2431](https://github.com/monetr/monetr/issues/2431)) ([27a88a2](https://github.com/monetr/monetr/commit/27a88a2b0583b5db29ded8404d5d4a7b4e817ecb))
* **ui:** update sass to v1.85.0 ([#2442](https://github.com/monetr/monetr/issues/2442)) ([41e2543](https://github.com/monetr/monetr/commit/41e2543beb54e0845a102befd8c56474f97b10fe))


### Bug Fixes

* **container:** Improving container build process ([490035e](https://github.com/monetr/monetr/commit/490035ec6fcdc96fde12896166a7ee484e66f2e9))
* **database:** Refactoring some of the database entrypoint code ([#2307](https://github.com/monetr/monetr/issues/2307)) ([cd966a5](https://github.com/monetr/monetr/commit/cd966a565483253a83fdf2176967dc2b5cdaa13b))
* **renovate:** Fixing regex in renovate config ([1fb5b55](https://github.com/monetr/monetr/commit/1fb5b55325cb6ee1f12de9a1a49976185cddb737))
* **renovate:** Improving renovate config ([fbf5d3c](https://github.com/monetr/monetr/commit/fbf5d3c280585e24899866352f887d4332dd5500))
* **renovate:** More renovate config improvements ([0b05628](https://github.com/monetr/monetr/commit/0b05628e0080159638d7382e2170282a581cf5ea))


### Miscellaneous

* **deps:** Group golang toolchain updates ([f6adecb](https://github.com/monetr/monetr/commit/f6adecb0bc674663c1015876dcb28a097eaac25d))

## [1.2.0](https://github.com/monetr/monetr/compare/v1.1.9...v1.2.0) (2025-02-15)


### Features

* **api:** Improving transaction similarity API experience ([#2389](https://github.com/monetr/monetr/issues/2389)) ([16bb1b0](https://github.com/monetr/monetr/commit/16bb1b0e1ed688f13b40e1e5856a9d3d5abe5dd7))
* **plaid:** Better Plaid support for more currencies ([ed40b7a](https://github.com/monetr/monetr/commit/ed40b7aa68a54628ea119ee0c2c99a76aa6210cd))
* **plaid:** Support non-US institutions via Plaid ([#2428](https://github.com/monetr/monetr/issues/2428)) ([eebf446](https://github.com/monetr/monetr/commit/eebf44652bbfafc32027c4d5cdb4991fb4a2de9f))
* **similar:** More fine tuning of similar transactions ([e95dfa2](https://github.com/monetr/monetr/commit/e95dfa2e6524690fdadc795c8ced0a8901dc2bcd))
* **ui:** Allow currency of bank account to be changed ([#2358](https://github.com/monetr/monetr/issues/2358)) ([0b26537](https://github.com/monetr/monetr/commit/0b265371a55579b736afef7546eae6e6d5d5b58b))


### Dependencies

* **api:** update dependency go to v1.24.0 ([#2388](https://github.com/monetr/monetr/issues/2388)) ([bef7fb2](https://github.com/monetr/monetr/commit/bef7fb2b6488670859d819bba38f6bc5543bf0e1))
* **api:** update module github.com/hashicorp/vault/api to v1.16.0 ([#2404](https://github.com/monetr/monetr/issues/2404)) ([bb3337d](https://github.com/monetr/monetr/commit/bb3337dc475af8da18b7f6fccf21203cf0ddbc42))
* **api:** update module golang.org/x/crypto to v0.33.0 ([#2406](https://github.com/monetr/monetr/issues/2406)) ([4837b40](https://github.com/monetr/monetr/commit/4837b4088c4a30da63bb3b02216461c5735412b0))
* **api:** update module golang.org/x/net to v0.35.0 ([#2407](https://github.com/monetr/monetr/issues/2407)) ([dba89ad](https://github.com/monetr/monetr/commit/dba89ada7af54fea713779ac187b8c3f7464b277))
* **api:** update module google.golang.org/protobuf to v1.36.5 ([#2409](https://github.com/monetr/monetr/issues/2409)) ([ee761cc](https://github.com/monetr/monetr/commit/ee761cc91207c7aa24ab829b2176006345d2f0ca))
* **ui:** update dependency @react-email/components to v0.0.33 ([#2391](https://github.com/monetr/monetr/issues/2391)) ([d05cafe](https://github.com/monetr/monetr/commit/d05cafebabdf899b9280498643ddc2e0b5a14f14))
* **ui:** update dependency @swc/core to v1.10.15 ([#2393](https://github.com/monetr/monetr/issues/2393)) ([459443f](https://github.com/monetr/monetr/commit/459443ffe67909cddf0325d0f9cd7356a93edbfa))
* **ui:** update dependency @swc/core to v1.10.16 ([#2422](https://github.com/monetr/monetr/issues/2422)) ([adfedba](https://github.com/monetr/monetr/commit/adfedba642cbb4fa5230eb1a59a3c3e2d3f58d15))
* **ui:** update dependency @types/node to v20.17.17 ([#2055](https://github.com/monetr/monetr/issues/2055)) ([85c3461](https://github.com/monetr/monetr/commit/85c346190ac661f82844e55ed8bd185b3cdb0173))
* **ui:** update dependency @types/node to v20.17.18 ([#2423](https://github.com/monetr/monetr/issues/2423)) ([1462cbb](https://github.com/monetr/monetr/commit/1462cbb760a1a979af89f7038f0b3ff4b099fba5))
* **ui:** update dependency @types/react to v18.3.18 ([#2247](https://github.com/monetr/monetr/issues/2247)) ([aeb82f7](https://github.com/monetr/monetr/commit/aeb82f7008d5ca1a02f5df0d87dda6d9f757d15b))
* **ui:** update dependency @untitaker/hyperlink to v0.1.44 ([#2394](https://github.com/monetr/monetr/issues/2394)) ([b556626](https://github.com/monetr/monetr/commit/b556626f783d27c0072871b7f4739b465850eff2))
* **ui:** update dependency eslint-plugin-import to v2.31.0 ([#2047](https://github.com/monetr/monetr/issues/2047)) ([643c2e0](https://github.com/monetr/monetr/commit/643c2e03cfd3c16a6fb9d7756fe93de11e80d6d6))
* **ui:** update dependency eslint-plugin-jsx-a11y to v6.10.2 ([#1990](https://github.com/monetr/monetr/issues/1990)) ([0b338f5](https://github.com/monetr/monetr/commit/0b338f56373de47d728323bbcff625d0771967ed))
* **ui:** update dependency eslint-plugin-no-relative-import-paths to v1.6.1 ([#2410](https://github.com/monetr/monetr/issues/2410)) ([942b79d](https://github.com/monetr/monetr/commit/942b79d7e3cdaee293f98d2c476b35ef216f69e1))
* **ui:** update dependency eslint-plugin-react to v7.37.4 ([#2049](https://github.com/monetr/monetr/issues/2049)) ([4735b73](https://github.com/monetr/monetr/commit/4735b73734b698a116e93d0db58434cb2f02ded8))
* **ui:** update dependency eslint-plugin-simple-import-sort to v12 ([#2151](https://github.com/monetr/monetr/issues/2151)) ([b45d6d0](https://github.com/monetr/monetr/commit/b45d6d09fe80f374a464129896070596b80d346e))
* **ui:** update dependency eslint-plugin-storybook to v0.11.2 ([#1991](https://github.com/monetr/monetr/issues/1991)) ([ab29f07](https://github.com/monetr/monetr/commit/ab29f07407459e558581f3d9b9d479dac19e3004))
* **ui:** update dependency eslint-plugin-storybook to v0.11.3 ([#2426](https://github.com/monetr/monetr/issues/2426)) ([abcac4a](https://github.com/monetr/monetr/commit/abcac4a34bb05bc2b84a36fe3f07de7c925a7f38))
* **ui:** update dependency eslint-plugin-unused-imports to v4 ([#2419](https://github.com/monetr/monetr/issues/2419)) ([f1fe19f](https://github.com/monetr/monetr/commit/f1fe19ff3bd232dfe19a6e267746bbeb62cd13e4))
* **ui:** update dependency lucide-react to v0.475.0 ([#2411](https://github.com/monetr/monetr/issues/2411)) ([26cac85](https://github.com/monetr/monetr/commit/26cac85512086b77aa0480f48bb0ed9bc2fc59d2))
* **ui:** update dependency next to v15.1.7 ([#2395](https://github.com/monetr/monetr/issues/2395)) ([327e9ac](https://github.com/monetr/monetr/commit/327e9acc3159c942460861c38b166d8baf9bd7f6))
* **ui:** update dependency postcss to v8.5.1 ([#2372](https://github.com/monetr/monetr/issues/2372)) ([32fc6b2](https://github.com/monetr/monetr/commit/32fc6b2bff14097712435db374f9774508f6d49c))
* **ui:** update dependency postcss to v8.5.2 ([#2396](https://github.com/monetr/monetr/issues/2396)) ([6b6fea9](https://github.com/monetr/monetr/commit/6b6fea9d1f7f56c9c24544903b4e60ad7adda23d))
* **ui:** update dependency react-router-dom to v6.29.0 ([#2412](https://github.com/monetr/monetr/issues/2412)) ([ff13bcc](https://github.com/monetr/monetr/commit/ff13bcc44b7f9d1e49e3193e31ffd9702abbaf2f))
* **ui:** update dependency zod to v3.24.2 ([#2397](https://github.com/monetr/monetr/issues/2397)) ([7f1e61a](https://github.com/monetr/monetr/commit/7f1e61a33b5fa74358a5a270125c48423372b0fa))
* **ui:** update embla-carousel monorepo to v8.5.2 ([#2357](https://github.com/monetr/monetr/issues/2357)) ([59d86ce](https://github.com/monetr/monetr/commit/59d86ced997ff4f4a37b4ef1a9801bb1fbc89d18))
* **ui:** update radix-ui-primitives monorepo ([#2401](https://github.com/monetr/monetr/issues/2401)) ([a71b79e](https://github.com/monetr/monetr/commit/a71b79e9d63ce7263ade030658162c8f9ade5efa))
* **ui:** update rsbuild ([#2398](https://github.com/monetr/monetr/issues/2398)) ([d015653](https://github.com/monetr/monetr/commit/d015653301301f1fac0ed6b70a49367d98c2484c))
* **ui:** update sass ([#2399](https://github.com/monetr/monetr/issues/2399)) ([f5a71b4](https://github.com/monetr/monetr/commit/f5a71b4056aa742d7f655c3a48fbe44f5ae9cd16))
* **ui:** update sentry-javascript monorepo to v8.55.0 ([#2415](https://github.com/monetr/monetr/issues/2415)) ([b80929d](https://github.com/monetr/monetr/commit/b80929d256cc352fd1b38da7b2e919525045f16c))
* **ui:** update storybook monorepo to v8.5.4 ([#2400](https://github.com/monetr/monetr/issues/2400)) ([57c0169](https://github.com/monetr/monetr/commit/57c0169082c81d8be790658645a6cd35042d2aea))
* **ui:** update storybook monorepo to v8.5.5 ([#2403](https://github.com/monetr/monetr/issues/2403)) ([b3b23b1](https://github.com/monetr/monetr/commit/b3b23b125f2bb7279d16787ee06cd1d65c03b40b))
* **ui:** update testing-library monorepo ([#2416](https://github.com/monetr/monetr/issues/2416)) ([93fdd6a](https://github.com/monetr/monetr/commit/93fdd6a70e46cd8be93221a683d7e40a6058b5fd))
* **ui:** update typescript-eslint monorepo to v5.62.0 ([#2071](https://github.com/monetr/monetr/issues/2071)) ([c3a086b](https://github.com/monetr/monetr/commit/c3a086b4d4c5778b46229c2a4985af81db09a419))


### Bug Fixes

* **api:** More transaction similarity improvements ([b140673](https://github.com/monetr/monetr/commit/b140673ee1a1fffe7c992bcfb62e92a6834b7a8b))
* **api:** More transaction similarity improvements ([af554fc](https://github.com/monetr/monetr/commit/af554fcf834cd956134f19ce0c2ccc6a70d9de43))
* **container:** Bump container golang version to 1.24.0 ([01bba2a](https://github.com/monetr/monetr/commit/01bba2a360295da80596098980dec259b8eb8097))
* **docs:** Bumping golang version in documentation ([ca21c03](https://github.com/monetr/monetr/commit/ca21c0343aba30a2095c37ae7471a5c116bee516))
* **job:** Log more information about deactivating plaid links ([0155625](https://github.com/monetr/monetr/commit/01556251186c23911bc44568c1b3493081e230fe))
* **ofx:** Fixed bug where single line OFX files couldn't be imported ([#2430](https://github.com/monetr/monetr/issues/2430)) ([7faa1bd](https://github.com/monetr/monetr/commit/7faa1bd0428ce2b9a2ae07b284307a7bede97b0b))
* **test:** Fixing TFIDF test suite ([0433146](https://github.com/monetr/monetr/commit/04331464d46ddb6f8032f2519789573d6dc1a2de))
* **ui:** Fix monetr logo rendering issues ([7e7ef10](https://github.com/monetr/monetr/commit/7e7ef1005bd43daf44d6446fd9d23229905d0c14))
* **ui:** Fix spelling issue on bank account settings page ([26c1ee6](https://github.com/monetr/monetr/commit/26c1ee6e05689094f4d0cbca2c37f78e4772ef5c))


### Miscellaneous

* **plaid:** Add logging to track invalid sync scenario ([e5ab78c](https://github.com/monetr/monetr/commit/e5ab78cc20655f79d6111597c03bfc56cb3a95fa))
* **plaid:** Don't use unofficial currency code ([8c6c69c](https://github.com/monetr/monetr/commit/8c6c69c3580972f7fc16da3602bf287d39a6b54b))
* Updating readme ([cfa184e](https://github.com/monetr/monetr/commit/cfa184e109d04467cd1f5f2d4d55c86d04769a3f))
* Updating readme screenshot ([a7a7360](https://github.com/monetr/monetr/commit/a7a73605d64e9e7dfd9ba1e647532188a7d4722e))

## [1.1.9](https://github.com/monetr/monetr/compare/v1.1.8...v1.1.9) (2025-01-29)


### Dependencies

* **ui:** update dependency @swc/core to v1.10.11 ([#2369](https://github.com/monetr/monetr/issues/2369)) ([44815d0](https://github.com/monetr/monetr/commit/44815d0fc4bfb28cc67fe232e4566e9f5bcc7b10))
* **ui:** update dependency react-select to v5.10.0 ([#2373](https://github.com/monetr/monetr/issues/2373)) ([5db9bb9](https://github.com/monetr/monetr/commit/5db9bb9e7c05f776ab9b5d687ca5f150c7452079))
* **ui:** update sass ([#2374](https://github.com/monetr/monetr/issues/2374)) ([d072a50](https://github.com/monetr/monetr/commit/d072a506b093c8e61aa65e09b04b48facbe2ae03))
* **ui:** update sentry-javascript monorepo to v8.52.0 ([#2375](https://github.com/monetr/monetr/issues/2375)) ([cac6c52](https://github.com/monetr/monetr/commit/cac6c522eae9a9b9c6c16f28d945a3773bf557d1))
* **ui:** update storybook monorepo to v8.5.2 ([#2376](https://github.com/monetr/monetr/issues/2376)) ([b846fd0](https://github.com/monetr/monetr/commit/b846fd00a715ee5a1e73ec90da35c02d17ff4f18))


### Bug Fixes

* **ofx:** Handle even more OFX date formats ([0af3626](https://github.com/monetr/monetr/commit/0af362660c983f37c57361d89bbd7cbf0a0412fb)), closes [#2380](https://github.com/monetr/monetr/issues/2380)
* **ui:** Fix API failures not being sent to Sentry properly ([28afc1e](https://github.com/monetr/monetr/commit/28afc1e38bdfa16ea49cc52755ce0f0d7ac9d08f)), closes [#2381](https://github.com/monetr/monetr/issues/2381)
* **ui:** Fix transaction upload submit crash ([1d97670](https://github.com/monetr/monetr/commit/1d976705f90542aa2e64bb44c86233601b28a9a8)), closes [#2377](https://github.com/monetr/monetr/issues/2377)
* **ui:** Fixed page crash from expense timeline rendering ([ad857cb](https://github.com/monetr/monetr/commit/ad857cbd8f8dcc8a06a9ce70ae8431ef568ce321)), closes [#2379](https://github.com/monetr/monetr/issues/2379)

## [1.1.8](https://github.com/monetr/monetr/compare/v1.1.7...v1.1.8) (2025-01-27)


### Dependencies

* **ui:** update radix-ui-primitives monorepo ([#2359](https://github.com/monetr/monetr/issues/2359)) ([ca59a56](https://github.com/monetr/monetr/commit/ca59a569438546454db0ddb9c418ef8755967dac))
* **ui:** update rsbuild ([#2365](https://github.com/monetr/monetr/issues/2365)) ([480ba37](https://github.com/monetr/monetr/commit/480ba370e28df4dd74dfabbba0c4bb7c3217fe43))


### Bug Fixes

* **api:** Fix not handling long passwords ([#2368](https://github.com/monetr/monetr/issues/2368)) ([0bf15d4](https://github.com/monetr/monetr/commit/0bf15d46f9e2a1be94d103462af9005bb449a525)), closes [#2367](https://github.com/monetr/monetr/issues/2367)

## [1.1.7](https://github.com/monetr/monetr/compare/v1.1.6...v1.1.7) (2025-01-27)


### Dependencies

* **api:** update dependency go to v1.23.5 ([#2338](https://github.com/monetr/monetr/issues/2338)) ([e5b5471](https://github.com/monetr/monetr/commit/e5b547152016af8bd70a35ad8bc0435d993133c8))
* **api:** update module github.com/aws/aws-sdk-go to v1.55.6 ([#2339](https://github.com/monetr/monetr/issues/2339)) ([5b0272a](https://github.com/monetr/monetr/commit/5b0272a3c79be2bd7addccccb9f3e68f6ae5e3e0))
* **ui:** update dependency @react-email/components to v0.0.32 ([#2345](https://github.com/monetr/monetr/issues/2345)) ([8ce78aa](https://github.com/monetr/monetr/commit/8ce78aab3408162e9b41232c745a8c5f812a8525))
* **ui:** update dependency @swc/core to v1.10.9 ([#2346](https://github.com/monetr/monetr/issues/2346)) ([7c0f0e7](https://github.com/monetr/monetr/commit/7c0f0e7a8839b20bb8a564d2e0feec425f13185a))
* **ui:** update dependency next to v15.1.5 ([#2347](https://github.com/monetr/monetr/issues/2347)) ([899f086](https://github.com/monetr/monetr/commit/899f08692ef34b965193cb3cc9a63c48eb2d0105))
* **ui:** update dependency next to v15.1.6 ([#2355](https://github.com/monetr/monetr/issues/2355)) ([22ef0a7](https://github.com/monetr/monetr/commit/22ef0a7f2b2db57b1040d3b2b84db748b47929e4))
* **ui:** update dependency notistack to v3.0.2 ([#2348](https://github.com/monetr/monetr/issues/2348)) ([fb1a21b](https://github.com/monetr/monetr/commit/fb1a21b49495037c4c201def6f394786b2f81f03))
* **ui:** update dependency react-router-dom to v6.28.2 ([#2356](https://github.com/monetr/monetr/issues/2356)) ([2688fc8](https://github.com/monetr/monetr/commit/2688fc8a721574b8fe0765c2f638dcfc9fd4695c))
* **ui:** update dependency typescript to v5.7.3 ([#2340](https://github.com/monetr/monetr/issues/2340)) ([31e6761](https://github.com/monetr/monetr/commit/31e67612ff989cc5d870d3257b1bebf385f6beb0))
* **ui:** update dependency zustand to v5.0.3 ([#2349](https://github.com/monetr/monetr/issues/2349)) ([e94e895](https://github.com/monetr/monetr/commit/e94e8950baf6af9a6caa194967212697b9ce85a2))
* **ui:** update rsbuild ([#2350](https://github.com/monetr/monetr/issues/2350)) ([48bd9f7](https://github.com/monetr/monetr/commit/48bd9f74a094e1aaa4d942fdf20e2988eae495f2))


### Bug Fixes

* **api:** Allow currency to be changed on manual accounts ([#2331](https://github.com/monetr/monetr/issues/2331)) ([7b67063](https://github.com/monetr/monetr/commit/7b670634ec29c9480f3b00eac72b747cc963e5ea))
* **api:** Detect AVX and AVX512F instruction sets using runtime ([#2363](https://github.com/monetr/monetr/issues/2363)) ([0f5e60d](https://github.com/monetr/monetr/commit/0f5e60d8c0b0aee708c4a09afa54a5f5744e9947))
* **docs:** Change Sign-Up button to be sign in instead. ([1c469aa](https://github.com/monetr/monetr/commit/1c469aaeb880137d7cb00e18505c203c9a3b3750))
* **ofx:** Allow an alternative OFX date format to be parsed ([#2364](https://github.com/monetr/monetr/issues/2364)) ([1cb3023](https://github.com/monetr/monetr/commit/1cb302353bbb1781490d35714fb314c33f668b16)), closes [#2362](https://github.com/monetr/monetr/issues/2362)
* **test:** Fix documentation tests in CI ([#2361](https://github.com/monetr/monetr/issues/2361)) ([5d308b9](https://github.com/monetr/monetr/commit/5d308b9c91640fefd4d11c713a146b11d4c51821))
* **ui:** Fixing undefined currency ([#2342](https://github.com/monetr/monetr/issues/2342)) ([f3c8027](https://github.com/monetr/monetr/commit/f3c802746c5562f2f89d94ce377c64153ea365ed)), closes [#2336](https://github.com/monetr/monetr/issues/2336)


### Miscellaneous

* **compose:** Updating compose files valkey version ([16001ee](https://github.com/monetr/monetr/commit/16001eebed1dc5449cf3ead334e083416827794a))
* **container:** Bump go version in Dockerfile ([ffaa89d](https://github.com/monetr/monetr/commit/ffaa89d221fbf9ad4c28c2a44d3f93adfd8f4bd7))
* **emails:** Removing the launch notification template ([e676ebf](https://github.com/monetr/monetr/commit/e676ebf0e6f99f388bba35151eb15b337bc7ab0a))

## [1.1.6](https://github.com/monetr/monetr/compare/v1.1.5...v1.1.6) (2025-01-20)


### Bug Fixes

* **locale:** Don't prevent sign ups for uknown locales ([#2337](https://github.com/monetr/monetr/issues/2337)) ([4e4f58a](https://github.com/monetr/monetr/commit/4e4f58a6cdcc65c9851e34761ee05d1864a0d6ae)), closes [#2335](https://github.com/monetr/monetr/issues/2335)
* **ofx:** Proper error for no external transactions ([0ea95a1](https://github.com/monetr/monetr/commit/0ea95a13e834536032e79461d88f76b0355a3dfa))
* **ofx:** Return error from OFX upload job to track failures properly ([ce82bed](https://github.com/monetr/monetr/commit/ce82bed828029af39719c9ac7671cb0d962a9642))
* **plaid:** Fixed dates always being updated on plaid sync ([9f89f5b](https://github.com/monetr/monetr/commit/9f89f5bb19816548ceba40f3da1d2597bcdef0c2))


### Miscellaneous

* **ci:** Don't create Sentry releases for Staging ([cb9545d](https://github.com/monetr/monetr/commit/cb9545d7cf4bb7d48614dd93e3887ac18b3876c5))

## [1.1.5](https://github.com/monetr/monetr/compare/v1.1.4...v1.1.5) (2025-01-18)


### Bug Fixes

* **txn:** Fixed transaction clusters for large names ([#2327](https://github.com/monetr/monetr/issues/2327)) ([9a923f0](https://github.com/monetr/monetr/commit/9a923f07e477f1dcc4d05932250290fd5ef91bbb)), closes [#2324](https://github.com/monetr/monetr/issues/2324)

## [1.1.4](https://github.com/monetr/monetr/compare/v1.1.3...v1.1.4) (2025-01-18)


### Bug Fixes

* **plaid:** Allow for larger transactions from Plaid ([#2325](https://github.com/monetr/monetr/issues/2325)) ([35e3c4d](https://github.com/monetr/monetr/commit/35e3c4db77905158ca7d705f8c5b3ce16001b809))

## [1.1.3](https://github.com/monetr/monetr/compare/v1.1.2...v1.1.3) (2025-01-17)


### Dependencies

* **api:** Bumping the locale go dependency ([#2317](https://github.com/monetr/monetr/issues/2317)) ([2e7c070](https://github.com/monetr/monetr/commit/2e7c070e7af33d5941e42d53f9ad1854b20214e9))
* **ui:** update dependency react-number-format to v5.4.3 ([#2290](https://github.com/monetr/monetr/issues/2290)) ([de9ccbe](https://github.com/monetr/monetr/commit/de9ccbe8f45623a3c2d955f8b3b71a98378e7942))


### Bug Fixes

* **api:** Allow transactions to be deleted ([#2322](https://github.com/monetr/monetr/issues/2322)) ([8ad1aff](https://github.com/monetr/monetr/commit/8ad1aff355342c8c0043d15ea09b36debd715402))
* **locale:** Improving currency formatting on the frontend ([#2308](https://github.com/monetr/monetr/issues/2308)) ([0f395b8](https://github.com/monetr/monetr/commit/0f395b8e59339fe19825f4d3f850fd730b107388))
* **locale:** Support for non-default currency accounts ([#2318](https://github.com/monetr/monetr/issues/2318)) ([b27eaa2](https://github.com/monetr/monetr/commit/b27eaa27bce27a68d6c80e4184528fa5104824cb))
* **ofx:** Parse currency code from the OFX file itself. ([2e7c070](https://github.com/monetr/monetr/commit/2e7c070e7af33d5941e42d53f9ad1854b20214e9))
* **self-host:** Fixed compose file not working for Podman ([#2310](https://github.com/monetr/monetr/issues/2310)) ([4405f75](https://github.com/monetr/monetr/commit/4405f75f884328d3b685c0855f2a5316ab7bd6f7)), closes [#2309](https://github.com/monetr/monetr/issues/2309)
* **self-host:** Improving self hosted setup and documentation ([#2300](https://github.com/monetr/monetr/issues/2300)) ([b386bee](https://github.com/monetr/monetr/commit/b386beece263ff7dd0137f9e54dff3db3a408ce1))

## [1.1.2](https://github.com/monetr/monetr/compare/v1.1.1...v1.1.2) (2025-01-10)


### Bug Fixes

* **trial:** Fix notification for trial expiry ([d32b4e0](https://github.com/monetr/monetr/commit/d32b4e0f6ab7f8668e377217bd5a9ef5007c165b))

## [1.1.1](https://github.com/monetr/monetr/compare/v1.1.0...v1.1.1) (2025-01-10)


### Bug Fixes

* **forecast:** Adding debug information to forecasting code ([fe08796](https://github.com/monetr/monetr/commit/fe08796b6dab9c706a701acf2f8ffaf73fe39133))
* **trial:** Fixed trial expiry notify for unverified emails ([baa2e87](https://github.com/monetr/monetr/commit/baa2e870ffdeabc4fd5ec172b1d9104d18130d41))

## [1.1.0](https://github.com/monetr/monetr/compare/v1.0.3...v1.1.0) (2025-01-08)


### Features

* **billing:** Allow users to subscribe before their trial ends ([#2301](https://github.com/monetr/monetr/issues/2301)) ([41814b3](https://github.com/monetr/monetr/commit/41814b38a64dded93c6237ac1329e7cb3bd45636))
* **manual:** Adding support for additional manual accounts on one link ([#2299](https://github.com/monetr/monetr/issues/2299)) ([b8c9b56](https://github.com/monetr/monetr/commit/b8c9b569185aeb00402f8103fd26067226d477e1))


### Dependencies

* **api:** update module github.com/getsentry/sentry-go to v0.31.1 ([#2294](https://github.com/monetr/monetr/issues/2294)) ([62f7fc2](https://github.com/monetr/monetr/commit/62f7fc23ed23ec8c71a742693f12fad9ff2a500b))
* **api:** update module golang.org/x/crypto to v0.32.0 ([#2295](https://github.com/monetr/monetr/issues/2295)) ([9a3e10f](https://github.com/monetr/monetr/commit/9a3e10f701b1f8c93a1991ea7890fae13f51a22c))
* **api:** update module golang.org/x/net to v0.34.0 ([#2296](https://github.com/monetr/monetr/issues/2296)) ([dff339e](https://github.com/monetr/monetr/commit/dff339eec14d9b6963bc11e04e135cd98718394a))
* **ui:** update rsbuild ([#2292](https://github.com/monetr/monetr/issues/2292)) ([687cf3e](https://github.com/monetr/monetr/commit/687cf3eb2d133e845b98d46aefd6db29ee1da161))
* **ui:** update sass to v1.83.1 ([#2293](https://github.com/monetr/monetr/issues/2293)) ([6821aa9](https://github.com/monetr/monetr/commit/6821aa91e54d6a5a4037e334858e644792f3a236))


### Miscellaneous

* **api:** Enable GZIP compression for API responses ([649a864](https://github.com/monetr/monetr/commit/649a864e4a322dc091f30d2951f46acde59a6559))

## [1.0.3](https://github.com/monetr/monetr/compare/v1.0.2...v1.0.3) (2025-01-06)


### Bug Fixes

* **ofx:** Fixed current balance being inverted ([d00f035](https://github.com/monetr/monetr/commit/d00f0350a34cd1548357481cd91aebb91cc788f7))

## [1.0.2](https://github.com/monetr/monetr/compare/v1.0.1...v1.0.2) (2025-01-06)


### Features

* **ofx:** Add basic support for credit cards ([#2288](https://github.com/monetr/monetr/issues/2288)) ([36c680f](https://github.com/monetr/monetr/commit/36c680f017ac7afdd7c42d09f34d5e1603fced42))


### Dependencies

* **ui:** update dependency next to v15.1.3 ([#2282](https://github.com/monetr/monetr/issues/2282)) ([9c77ac0](https://github.com/monetr/monetr/commit/9c77ac0878c15e1a479a3c2b6ce1645e8fea36f6))


### Bug Fixes

* **docs:** Improve documentation around external URL ([976a1ed](https://github.com/monetr/monetr/commit/976a1edc0ad0225c5bef49a413b53d02bb27d439))
* **local:** Remove unused nginx config from local development ([36c680f](https://github.com/monetr/monetr/commit/36c680f017ac7afdd7c42d09f34d5e1603fced42))
* **sentry:** Adding more observability to similar transactions ([d42c3cb](https://github.com/monetr/monetr/commit/d42c3cb2478591013febac6c6ea5f9e76bbe3bae))
* **sentry:** Fixing round tripper observability implementation ([#2289](https://github.com/monetr/monetr/issues/2289)) ([906707e](https://github.com/monetr/monetr/commit/906707e1ffaf5320a8ca3e2614369e9d17fd5e5b))
* **similar:** More transaction similarity tuning ([2efed3a](https://github.com/monetr/monetr/commit/2efed3a1e6ee513de724eb96141ac65e49bec256))


### Miscellaneous

* release 1.0.2 ([18f6da0](https://github.com/monetr/monetr/commit/18f6da0381acc768beef7aa155313d8d1f3941fa))

## [1.0.1](https://github.com/monetr/monetr/compare/v1.0.0...v1.0.1) (2025-01-03)


### Bug Fixes

* **background:** Change background job timeout to 2 minutes ([a112d8f](https://github.com/monetr/monetr/commit/a112d8f1a48f1d434a9af354d273f424d4f619d5))
* **sentry:** Fix similar transaction sentry instrumentation missing ([a112d8f](https://github.com/monetr/monetr/commit/a112d8f1a48f1d434a9af354d273f424d4f619d5))
* **similar:** Don't consider `merchant name` text in the name ([a112d8f](https://github.com/monetr/monetr/commit/a112d8f1a48f1d434a9af354d273f424d4f619d5))
* **ui:** Fixed type error in selected bank account hook ([532fb9d](https://github.com/monetr/monetr/commit/532fb9db51217154237e60d6868e925b8c3068ed))


### Miscellaneous

* **api:** Several small background changes ([a112d8f](https://github.com/monetr/monetr/commit/a112d8f1a48f1d434a9af354d273f424d4f619d5))

## [1.0.0](https://github.com/monetr/monetr/compare/v0.18.41...v1.0.0) (2025-01-03)


### ⚠ BREAKING CHANGES

* Preparing for launch ([#2279](https://github.com/monetr/monetr/issues/2279))

### Features

* **docs:** Add product hunt badge to home page ([d531105](https://github.com/monetr/monetr/commit/d53110511433b62f760b49a935ffee03f57cd515))
* **docs:** Adding more content to the landing page ([#2277](https://github.com/monetr/monetr/issues/2277)) ([43c7707](https://github.com/monetr/monetr/commit/43c7707a332acf66b0288454fceceb68d5c27f14))
* **email:** Adding launch notification email template ([b2a4d77](https://github.com/monetr/monetr/commit/b2a4d7785dd326651022521343f4c7221e43decf))
* Lauching monetr ([#2283](https://github.com/monetr/monetr/issues/2283)) ([c45dd15](https://github.com/monetr/monetr/commit/c45dd15e016999b8b0b1f344ed70689d2f388dfc))
* Preparing for launch ([#2279](https://github.com/monetr/monetr/issues/2279)) ([d1a1d30](https://github.com/monetr/monetr/commit/d1a1d30f1b6eef4a7ae1db3783994d103599425b))


### Dependencies

* **ui:** update dependency @fontsource-variable/inter to v5.1.1 ([#2280](https://github.com/monetr/monetr/issues/2280)) ([60d1cb9](https://github.com/monetr/monetr/commit/60d1cb955024c7385732d83b913fce39cac00066))
* **ui:** update dependency @swc/core to v1.10.4 ([#2281](https://github.com/monetr/monetr/issues/2281)) ([6d43e12](https://github.com/monetr/monetr/commit/6d43e127462a0160b6938f3e513f951cdad06286))
* **ui:** update dependency react-router-dom to v6.28.1 ([#2271](https://github.com/monetr/monetr/issues/2271)) ([f6c8536](https://github.com/monetr/monetr/commit/f6c853665b181b30572ebd5f58a091bb66145af6))


### Bug Fixes

* **api:** Improved error message during DB failover ([e3a4cc8](https://github.com/monetr/monetr/commit/e3a4cc8e595b1f9275dc67743e8ec72910fcd099))
* **docs:** Enable scroll restoration on the docs site ([0d8796a](https://github.com/monetr/monetr/commit/0d8796a57a1f72452776791d42fcf8c5a21ba6e9))
* **docs:** Fixed application error loading github stars ([16c96b3](https://github.com/monetr/monetr/commit/16c96b3a4681e84e77cd5c8761ac9a6044751deb))
* **docs:** Fixed docs site rendering in light mode ([8e0813e](https://github.com/monetr/monetr/commit/8e0813e62fac81a92f5f400816d94ade3308eff1))
* **docs:** Fixed typo in introduction ([010e0e4](https://github.com/monetr/monetr/commit/010e0e447a460047b220aefdd943520868be5daa))
* **docs:** Make blog post image smaller on larger screens ([e123c46](https://github.com/monetr/monetr/commit/e123c46b1e26cbfe30e02fe114c0d8f019a8bf29))
* **sentry:** Improve sampling of specific traces ([3a34ad6](https://github.com/monetr/monetr/commit/3a34ad6b38eb1a0d2114bcce35d1d9ea1abd758f))
* **ui:** Fix top nav breadcrumb flexbox ([bf1f039](https://github.com/monetr/monetr/commit/bf1f0390e7269b6e632041aebcb020ef5ca54ee6))
* **ui:** Fixed about page width on mobile devices ([f2f50bc](https://github.com/monetr/monetr/commit/f2f50bcc93c91a4bcad3a57d529d6d40b9e1abf9))
* **ui:** Redirect from `/register` to `/` for authenticated users ([b4106bd](https://github.com/monetr/monetr/commit/b4106bd999dfffa4a0dcea673365ccc9ccdfd104))
* **ui:** Updating manifest.json file to be more complete ([9beb2ea](https://github.com/monetr/monetr/commit/9beb2ea5f215a5cff909c2cb9ded6fc7ed8773eb))


### Miscellaneous

* **email:** Cleaning up launch notification ([863b1a5](https://github.com/monetr/monetr/commit/863b1a56bb961eb7068bb1bbe4f055fb6b396a9e))
* Updating README ([0136eb5](https://github.com/monetr/monetr/commit/0136eb5b89942fc1fac13a39555c57b2add28802))

## [0.18.41](https://github.com/monetr/monetr/compare/v0.18.40...v0.18.41) (2024-12-27)


### Dependencies

* **ui:** update nextra monorepo to v3.3.1 ([#2272](https://github.com/monetr/monetr/issues/2272)) ([2863899](https://github.com/monetr/monetr/commit/28638992c3cf6e9bf992b5d300ad12d1ee200339))


### Bug Fixes

* **totp:** Improved TOTP clock drift. ([6bca612](https://github.com/monetr/monetr/commit/6bca6123f845720de12e2f64351cc55ebb8f9850)), closes [#2275](https://github.com/monetr/monetr/issues/2275)


### Miscellaneous

* Minor code cleanup ([c7320f2](https://github.com/monetr/monetr/commit/c7320f2155bcd48ae350e1b4bad00137081cd918))

## [0.18.40](https://github.com/monetr/monetr/compare/v0.18.39...v0.18.40) (2024-12-25)


### Features

* **billing:** Improve subscription lapse padding ([4554dd0](https://github.com/monetr/monetr/commit/4554dd0348174be6054e03f9d777948fc6cc3eae))
* **build:** Remove licensed from build process ([#2273](https://github.com/monetr/monetr/issues/2273)) ([1b0bff8](https://github.com/monetr/monetr/commit/1b0bff826048e330ad36ca8e77a9f4b4ac449b4a))
* **sentry:** Fixed Queue instrumentation for Sentry ([b699dc3](https://github.com/monetr/monetr/commit/b699dc31b7dd83ceb407845c11e4024b29b13ca9))


### Dependencies

* **containers:** update valkey/valkey docker tag to v8.0.1 ([#2270](https://github.com/monetr/monetr/issues/2270)) ([0031fb7](https://github.com/monetr/monetr/commit/0031fb7c210b05a1759a16233d0c6e705f9c6618))
* **renovate:** update docker/login-action action to v3 ([#2078](https://github.com/monetr/monetr/issues/2078)) ([8eccfed](https://github.com/monetr/monetr/commit/8eccfed9192d0d4f5e4e8071121fe3edb30850db))


### Bug Fixes

* **build:** Cleaning up container builds ([f28604a](https://github.com/monetr/monetr/commit/f28604aee77ab4e7f590e0dda134bd594bda0a5b))

## [0.18.39](https://github.com/monetr/monetr/compare/v0.18.38...v0.18.39) (2024-12-24)


### Dependencies

* **ui:** update radix-ui-primitives monorepo ([#2258](https://github.com/monetr/monetr/issues/2258)) ([04e9462](https://github.com/monetr/monetr/commit/04e94625ac5d5c0d47086dcd37151e61c6b0e153))


### Bug Fixes

* **icons:** Fixed icons showing in grayscale ([01dace1](https://github.com/monetr/monetr/commit/01dace1e3f1904f7aa6f5971287ae33d84b61f73)), closes [#2268](https://github.com/monetr/monetr/issues/2268)

## [0.18.38](https://github.com/monetr/monetr/compare/v0.18.37...v0.18.38) (2024-12-23)


### Features

* **build:** Adding linux/arm64 container builds ([#2266](https://github.com/monetr/monetr/issues/2266)) ([7c7d220](https://github.com/monetr/monetr/commit/7c7d22098e6590178678101bf6be0b177e7e5c46))
* **docs:** Adding documentation on free-to-use ([#2264](https://github.com/monetr/monetr/issues/2264)) ([19fde81](https://github.com/monetr/monetr/commit/19fde81f157bb6e68021f7f6df410dc010aeae4f))
* **docs:** Adding launch notification mailing list form ([170002b](https://github.com/monetr/monetr/commit/170002b77a1a8ff32b3a9c02954d8e427fcb1f88))
* **docs:** Preparing for monetr's launch ([#2265](https://github.com/monetr/monetr/issues/2265)) ([8696077](https://github.com/monetr/monetr/commit/8696077af83ad205c7ea335d15e47fa5ed719193))
* **local:** Improve self hosted docker compose file ([0a2b64f](https://github.com/monetr/monetr/commit/0a2b64fd5c9eeb337d3db338554e56912c0a8849))


### Dependencies

* **api:** update module github.com/alicebob/miniredis/v2 to v2.34.0 ([#2260](https://github.com/monetr/monetr/issues/2260)) ([7a93725](https://github.com/monetr/monetr/commit/7a93725e8c2c148bc8c13c352d282c62040e7c1d))
* **api:** update module github.com/labstack/echo/v4 to v4.13.3 ([#2254](https://github.com/monetr/monetr/issues/2254)) ([1c30aaa](https://github.com/monetr/monetr/commit/1c30aaa620ecc5b963dbe4d965154e6aed865ccb))
* **api:** update module golang.org/x/net to v0.33.0 [security] ([#2252](https://github.com/monetr/monetr/issues/2252)) ([fcfae9f](https://github.com/monetr/monetr/commit/fcfae9fa11c1d428cf8a65fc3b7b83dc1f0cdab3))
* **config:** migrate config renovate.json ([#2256](https://github.com/monetr/monetr/issues/2256)) ([5db92be](https://github.com/monetr/monetr/commit/5db92be1e9ca74979dd5cb2a7e0f274ac90e6c75))
* **renovate:** update codecov/codecov-action action to v5 ([#2244](https://github.com/monetr/monetr/issues/2244)) ([03feeef](https://github.com/monetr/monetr/commit/03feeef6e0bcd67bd2e1837ccad3a0c5a9b16947))
* **ui:** update dependency next to v15.1.1 ([#2249](https://github.com/monetr/monetr/issues/2249)) ([fa27fd5](https://github.com/monetr/monetr/commit/fa27fd55c95d34d6dc82d7b3e29ecbbb7817a894))
* **ui:** update dependency next to v15.1.2 ([#2257](https://github.com/monetr/monetr/issues/2257)) ([9d3c525](https://github.com/monetr/monetr/commit/9d3c52533a6070c9e8cea223b0a6e0207c6a2f70))
* **ui:** update dependency tailwindcss to v3.4.17 ([#2250](https://github.com/monetr/monetr/issues/2250)) ([fe35722](https://github.com/monetr/monetr/commit/fe35722c5d453776408c9c3931a5a0bae72271e0))
* **ui:** update nextra monorepo to v3.3.0 ([#2262](https://github.com/monetr/monetr/issues/2262)) ([474fcb1](https://github.com/monetr/monetr/commit/474fcb1bd7ea4c79c021b33077642944cd3fb034))
* **ui:** update rsbuild ([#2259](https://github.com/monetr/monetr/issues/2259)) ([d5f08b3](https://github.com/monetr/monetr/commit/d5f08b34aa2e32925ab379e76e5e0f3c18b84346))
* **ui:** update sentry-javascript monorepo to v8.45.1 ([#2243](https://github.com/monetr/monetr/issues/2243)) ([b377c61](https://github.com/monetr/monetr/commit/b377c61e9b1cec0f3ab4a7f7e8c78435a0487a04))
* **ui:** update sentry-javascript monorepo to v8.47.0 ([#2263](https://github.com/monetr/monetr/issues/2263)) ([81a60ea](https://github.com/monetr/monetr/commit/81a60ea14b4afc1174887899155978ab5c23384f))


### Bug Fixes

* **api:** Removing old deprecated API field from plaid callback ([bd216a1](https://github.com/monetr/monetr/commit/bd216a13e65c13e44f1dbeb5661e4fe8e11bf65b)), closes [#858](https://github.com/monetr/monetr/issues/858)
* **build:** Fixed PR container builds ([00f1e71](https://github.com/monetr/monetr/commit/00f1e71e92700fd35c7dc56dcce152d383e25d65))
* **docs:** Fix frontmatter and head tags ([fe56bc0](https://github.com/monetr/monetr/commit/fe56bc0acc5a101ff4b3c48fd07bc11e1038bda3))
* **docs:** Fix google search indexing complaing about redirects ([7be07de](https://github.com/monetr/monetr/commit/7be07de2d188b1d072e1969263a9a5e9b0f4c618))


### Miscellaneous

* **deps:** Bump next from 14.1.4 to 15.1.1 ([#2251](https://github.com/monetr/monetr/issues/2251)) ([a955cbc](https://github.com/monetr/monetr/commit/a955cbc57ca503bcc973ad64b8cbc7994605a5de))
* Renaming license to markdown ([8b14952](https://github.com/monetr/monetr/commit/8b14952bafa882dfe65d855d60823d58b9a3724c))
* Updating dockerfile ([53064a9](https://github.com/monetr/monetr/commit/53064a98ffd7c06e55c70e95f78fc7cb7b7c646a))
* Updating plaid credentials docs ([bcd2566](https://github.com/monetr/monetr/commit/bcd256611368659110b11f05b41135e6b9e4f81b))

## [0.18.37](https://github.com/monetr/monetr/compare/v0.18.36...v0.18.37) (2024-12-16)


### Features

* **docs:** Adding more documentation ahead of launch ([#2236](https://github.com/monetr/monetr/issues/2236)) ([e4c0046](https://github.com/monetr/monetr/commit/e4c004666a894d25632e6ad5c840d4c242de201f))


### Dependencies

* **api:** update module cloud.google.com/go/storage to v1.48.0 ([#2233](https://github.com/monetr/monetr/issues/2233)) ([b0334a9](https://github.com/monetr/monetr/commit/b0334a9b40d5650a3da9e461a59da8dea217699c))
* **api:** update module github.com/getsentry/sentry-go to v0.30.0 ([#2234](https://github.com/monetr/monetr/issues/2234)) ([8ef2983](https://github.com/monetr/monetr/commit/8ef29839ea5d9e7cb10ef3eaf92f65c84adc9ead))
* **api:** update module github.com/labstack/echo/v4 to v4.13.2 ([#2237](https://github.com/monetr/monetr/issues/2237)) ([5a9a39f](https://github.com/monetr/monetr/commit/5a9a39f21262379743072dd47bc24161593c9c2e))
* **api:** update module golang.org/x/net to v0.32.0 ([#2238](https://github.com/monetr/monetr/issues/2238)) ([32b437c](https://github.com/monetr/monetr/commit/32b437c21830202eff095785bbe8edec2bcd1bb9))
* **api:** update module google.golang.org/api to v0.211.0 ([#2239](https://github.com/monetr/monetr/issues/2239)) ([5172e78](https://github.com/monetr/monetr/commit/5172e785ed7dc6806ad52dc93ba5c019244fafd3))
* **ui:** update dependency @swc/core to v1.10.1 ([#2240](https://github.com/monetr/monetr/issues/2240)) ([c0c8424](https://github.com/monetr/monetr/commit/c0c842414df83fa2b830e7e1d9db6999c3dc60b2))
* **ui:** update dependency @testing-library/react to v16.1.0 ([#2241](https://github.com/monetr/monetr/issues/2241)) ([1828a81](https://github.com/monetr/monetr/commit/1828a817720fe4aebbb04fc71a7c13f69f3d4592))
* **ui:** update dependency react-select to v5.9.0 ([#2242](https://github.com/monetr/monetr/issues/2242)) ([b4cf668](https://github.com/monetr/monetr/commit/b4cf66890728df34cc17f2072f03cb216bcea458))
* **ui:** update storybook monorepo to v8.4.7 ([#2232](https://github.com/monetr/monetr/issues/2232)) ([ec14606](https://github.com/monetr/monetr/commit/ec146067bbcd4d4995a8b7dc2e87e87ecc273200))


### Bug Fixes

* **sentry:** Tweaking sentry cache instrumentation ([ff351bf](https://github.com/monetr/monetr/commit/ff351bf9a2a2167ba32d9d73b9bb519f995d12b7))


### Miscellaneous

* Renaming file import packages ([17785b8](https://github.com/monetr/monetr/commit/17785b803a57de31e63503adc55892de06b4feb9))

## [0.18.36](https://github.com/monetr/monetr/compare/v0.18.35...v0.18.36) (2024-12-15)


### Features

* **build:** Re-add source maps ([044062f](https://github.com/monetr/monetr/commit/044062f54242ff981f077a3b87ef78e1f1407a35)), closes [#2205](https://github.com/monetr/monetr/issues/2205)
* **ui:** Show plaid institution health ([ffa4a41](https://github.com/monetr/monetr/commit/ffa4a41c4b7223dd2723c7d7ee49cfd133513946)), closes [#189](https://github.com/monetr/monetr/issues/189)
* **ui:** Show success toast on moving allocated funds ([98aae4f](https://github.com/monetr/monetr/commit/98aae4f25a3901b0c964285c34702a48276e7a70))


### Dependencies

* **api:** Bumping go-pg/pg version, tweaking some deps ([9d01d60](https://github.com/monetr/monetr/commit/9d01d605ae6e313da3705fbb56c85cfd31dcb54e))
* **api:** update dependency go to v1.23.4 ([#2208](https://github.com/monetr/monetr/issues/2208)) ([bc427d2](https://github.com/monetr/monetr/commit/bc427d2524e676c93bae8ab0fcd49410e7e5348e))
* **api:** update module aidanwoods.dev/go-paseto to v1.5.3 ([#2222](https://github.com/monetr/monetr/issues/2222)) ([d4379fe](https://github.com/monetr/monetr/commit/d4379fe5fe3d2fc1ff82918494dc78fce68bb69a))
* **api:** update module cloud.google.com/go/kms to v1.20.2 ([#2210](https://github.com/monetr/monetr/issues/2210)) ([3305a44](https://github.com/monetr/monetr/commit/3305a4440551b5d0e802d4ae0f3f4cb03c7b2881))
* **api:** update module github.com/stripe/stripe-go/v81 to v81.1.1 ([#2216](https://github.com/monetr/monetr/issues/2216)) ([6b03261](https://github.com/monetr/monetr/commit/6b0326184ed3647a3189cb44787bab4049edb2a5))
* **api:** update module golang.org/x/crypto to v0.31.0 [security] ([#2221](https://github.com/monetr/monetr/issues/2221)) ([0789f1f](https://github.com/monetr/monetr/commit/0789f1f9e1326745c1b6eb22d7c0b7a3c55d2370))
* **docs:** Updating docs to the latest next.js ([466a7aa](https://github.com/monetr/monetr/commit/466a7aaf98e2e15b0722af74abb58b542ecfc89f))
* **renovate:** update jamesives/github-pages-deploy-action action to v4.7.2 ([#2217](https://github.com/monetr/monetr/issues/2217)) ([8f29a5a](https://github.com/monetr/monetr/commit/8f29a5a494b675e391a0287bf0a339ca88a2aa2a))
* **ui:** update dependency @react-email/components to v0.0.30 ([#2218](https://github.com/monetr/monetr/issues/2218)) ([9391491](https://github.com/monetr/monetr/commit/939149130c254735ba791b05c78f17bb2d70ecce))
* **ui:** update dependency @react-email/components to v0.0.31 ([#2220](https://github.com/monetr/monetr/issues/2220)) ([8ea85d3](https://github.com/monetr/monetr/commit/8ea85d38cacf0664ba2768b7c5eac842a8a55a3c))
* **ui:** update dependency axios to v1.7.9 ([#2219](https://github.com/monetr/monetr/issues/2219)) ([09512d6](https://github.com/monetr/monetr/commit/09512d6a320dfbc2e646618fc92a895908c6e42a))
* **ui:** update dependency lucide-react to v0.468.0 ([#2178](https://github.com/monetr/monetr/issues/2178)) ([8214478](https://github.com/monetr/monetr/commit/8214478e8279f6e147ca20058a6e421a9d37952a))
* **ui:** update dependency tailwindcss to v3.4.16 ([#2223](https://github.com/monetr/monetr/issues/2223)) ([21f5942](https://github.com/monetr/monetr/commit/21f59424e617f7dfffbea52819827fc59866b195))
* **ui:** update dependency vaul to v1.1.2 ([#2226](https://github.com/monetr/monetr/issues/2226)) ([b816dcd](https://github.com/monetr/monetr/commit/b816dcd2594b110fb6b728103f1147fb1029e771))
* **ui:** update dependency zustand to v5.0.2 ([#2224](https://github.com/monetr/monetr/issues/2224)) ([bf236ea](https://github.com/monetr/monetr/commit/bf236eab1e6493f1187e82b11f38a0787486050f))
* **ui:** update nextra monorepo to v3.2.5 ([#2227](https://github.com/monetr/monetr/issues/2227)) ([b17c03e](https://github.com/monetr/monetr/commit/b17c03eccfb5e716d5d02100c5ff5a50cbd1df7f))
* **ui:** update radix-ui-primitives monorepo ([#2228](https://github.com/monetr/monetr/issues/2228)) ([4a46f88](https://github.com/monetr/monetr/commit/4a46f88bda5d66ae60ac612782a1d92f5f231f7c))
* **ui:** update react monorepo ([#2229](https://github.com/monetr/monetr/issues/2229)) ([58fc6cd](https://github.com/monetr/monetr/commit/58fc6cd90f7f2f29afdd54be97f8ac318d6ee323))
* **ui:** update rsbuild ([#2230](https://github.com/monetr/monetr/issues/2230)) ([663d016](https://github.com/monetr/monetr/commit/663d0165ff2ec6084eb75825e5738eb01bcd4a7b))
* **ui:** update sass ([#2231](https://github.com/monetr/monetr/issues/2231)) ([b777709](https://github.com/monetr/monetr/commit/b77770979393568d7448db11c14e55e0a60c18ca))


### Miscellaneous

* **api:** Cleaning up ([aec41c1](https://github.com/monetr/monetr/commit/aec41c176ae7092ff3483a2cf851d96f558fdddb))
* **dev:** Fixed default development-lite domain ([367d91e](https://github.com/monetr/monetr/commit/367d91e659445e8643f1f3725b39088fcf175e42))
* **test:** Adding tests around sentry transport ([844f171](https://github.com/monetr/monetr/commit/844f171b30c789a4fe0a1a0bdda62ec675445d3d))
* **test:** Adding tests for spending transfers ([e1169e9](https://github.com/monetr/monetr/commit/e1169e937fef96bcda74e33ee6490882d0792045))
* **test:** Fixing test ([0b1a2c1](https://github.com/monetr/monetr/commit/0b1a2c1e6a4427e83002aae65a028104f81ce152))
* **test:** Improving UI tests ([043ff9d](https://github.com/monetr/monetr/commit/043ff9d3d9b50749b6c8c4e86e9317f83d258f1b))
* **ui:** Cleaning up old unused files ([e882c79](https://github.com/monetr/monetr/commit/e882c7970255a6b694c6dfc2a53e74150acb053c))
* **ui:** Fixing dependency ([6f27b6a](https://github.com/monetr/monetr/commit/6f27b6a9f42763a58bbe7e3e3c838d5f58b8ff21))

## [0.18.35](https://github.com/monetr/monetr/compare/v0.18.34...v0.18.35) (2024-12-09)


### Features

* **api:** Improving limits on API field lengths ([49eb2b1](https://github.com/monetr/monetr/commit/49eb2b13225636a979b07351adb1aa6da2b04544))
* **docs:** Make documentation content width a bit bigger ([34325b7](https://github.com/monetr/monetr/commit/34325b7b13cc01e6dfac3ace5d83bf17ade8aa69))
* **docs:** Substantial documentation improvements ([#2206](https://github.com/monetr/monetr/issues/2206)) ([6f98eaf](https://github.com/monetr/monetr/commit/6f98eaf9d1149cabf393dfac121dbc4cdaae5ef3))
* **links:** Improve automated link deactivation ([25fc5f4](https://github.com/monetr/monetr/commit/25fc5f476b65e58cdc0595caf7972063e10de888))
* **test:** Spellcheck documentation in tests ([#2212](https://github.com/monetr/monetr/issues/2212)) ([e981277](https://github.com/monetr/monetr/commit/e9812776812ebdd5dbbf6cdc9da6db294ba6d22d))
* **ui:** Improving PWA image generation ([#2211](https://github.com/monetr/monetr/issues/2211)) ([5f3068a](https://github.com/monetr/monetr/commit/5f3068a1c7a890889bde16fa98aa00b986c908f5))


### Dependencies

* **ui:** update dependency @imagemagick/magick-wasm to v0.0.32 ([#2202](https://github.com/monetr/monetr/issues/2202)) ([53ffe58](https://github.com/monetr/monetr/commit/53ffe58b174ba1e99ce51b31acf77a0dba661234))


### Bug Fixes

* **link:** Fixed issue where links would not get deactivated gracefully. ([#2214](https://github.com/monetr/monetr/issues/2214)) ([a9402c5](https://github.com/monetr/monetr/commit/a9402c580d79da8b4e43438f77e364068e56bff8))
* **manual:** Manual links are now always enabled. ([30ace95](https://github.com/monetr/monetr/commit/30ace95615e5a655a8a98d8f5451e07724f00ed5))
* **ofx:** Fixed OFX transaction import order ([3b4a629](https://github.com/monetr/monetr/commit/3b4a6292ef9b111d2071b47a4be5c04b9ad049df)), closes [#2180](https://github.com/monetr/monetr/issues/2180)


### Miscellaneous

* Make testing labels consistent ([a8c921c](https://github.com/monetr/monetr/commit/a8c921c2340fd063d6dbe55688792db98c51ee90))
* Tweaking captcha doc name to fix sorting ([a91f381](https://github.com/monetr/monetr/commit/a91f381f77fc5d3091f41f68110a977888252d7a))

## [0.18.34](https://github.com/monetr/monetr/compare/v0.18.33...v0.18.34) (2024-12-04)


### Dependencies

* **ui:** update sentry-javascript monorepo to v8.42.0 ([#2204](https://github.com/monetr/monetr/issues/2204)) ([99c756f](https://github.com/monetr/monetr/commit/99c756f137f8a5043a29472b2b596b5926014325))

## [0.18.33](https://github.com/monetr/monetr/compare/v0.18.32...v0.18.33) (2024-12-02)


### Features

* **docs:** Adding .well-known directory for main site ([9cbcedc](https://github.com/monetr/monetr/commit/9cbcedce6642eed9276cd022dafe52d870a76036))
* **docs:** Adding more screenshots for documentation ([0c3df17](https://github.com/monetr/monetr/commit/0c3df17caa0df043c40cb56eaf2a0d9506e371cb))
* **docs:** Chaning landing page as we near launch in January ([5c1575c](https://github.com/monetr/monetr/commit/5c1575ce5f604e3de2ee67e8c674838c4fa58719))
* **docs:** Eject embeded UI from the documentation site ([8c2174e](https://github.com/monetr/monetr/commit/8c2174efdb9a2a90abe7564b49d37fc313c90809))
* **docs:** Upgrading to nextra v3 ([#2196](https://github.com/monetr/monetr/issues/2196)) ([4f8a0de](https://github.com/monetr/monetr/commit/4f8a0de1eedfcc50ff60016b351e70baa47c25b9))


### Dependencies

* **api:** update module github.com/stretchr/testify to v1.10.0 ([#2195](https://github.com/monetr/monetr/issues/2195)) ([32243f0](https://github.com/monetr/monetr/commit/32243f0a1ac4d1a17be21b59b917ef471eb7d9c3))
* **api:** update module github.com/stripe/stripe-go/v81 to v81.1.0 ([#2198](https://github.com/monetr/monetr/issues/2198)) ([26a5369](https://github.com/monetr/monetr/commit/26a53694e5e580a3111b0f2d4e9a6bd41f060f55))
* **api:** update module google.golang.org/api to v0.209.0 ([#2199](https://github.com/monetr/monetr/issues/2199)) ([0011cc6](https://github.com/monetr/monetr/commit/0011cc6c251266223ca50b55de5ad5fb824fe7fd))
* **renovate:** update jamesives/github-pages-deploy-action action to v4.7.1 ([#2200](https://github.com/monetr/monetr/issues/2200)) ([777340e](https://github.com/monetr/monetr/commit/777340e92da68e49b25782f3aababa3a63e7ab70))
* **ui:** update dependency @rsbuild/core to v1.1.7 ([#2203](https://github.com/monetr/monetr/issues/2203)) ([694fafe](https://github.com/monetr/monetr/commit/694fafeb2992f889ab6e65c360de7dda1514acb8))
* **ui:** update dependency axios to v1.7.8 ([#2191](https://github.com/monetr/monetr/issues/2191)) ([ec3b18c](https://github.com/monetr/monetr/commit/ec3b18cfaadbb44da3e28b4ecaa9a7b85fea911f))
* **ui:** update dependency class-variance-authority to v0.7.1 ([#2192](https://github.com/monetr/monetr/issues/2192)) ([d68d604](https://github.com/monetr/monetr/commit/d68d604c91cd55c2ed17c6f830a422c917e769c4))
* **ui:** update dependency typescript to v5.7.2 ([#2201](https://github.com/monetr/monetr/issues/2201)) ([15c68ca](https://github.com/monetr/monetr/commit/15c68ca972bc27576d4ad93517ad106916c62eac))
* **ui:** update rsbuild ([#2193](https://github.com/monetr/monetr/issues/2193)) ([af0a84e](https://github.com/monetr/monetr/commit/af0a84e67e06a718554958a7bae615e68f97c1b7))
* **ui:** update storybook monorepo to v8.4.5 ([#2189](https://github.com/monetr/monetr/issues/2189)) ([ec62cda](https://github.com/monetr/monetr/commit/ec62cdabbba5f231cea25710c60ea7a1576f25a7))
* **ui:** update storybook monorepo to v8.4.6 ([#2197](https://github.com/monetr/monetr/issues/2197)) ([7a84283](https://github.com/monetr/monetr/commit/7a84283c2407f59c7ed4235457dde30efbcf6763))


### Bug Fixes

* **docs:** Fix page width on the about and pricing placeholder views ([6fb4b78](https://github.com/monetr/monetr/commit/6fb4b78d5fc61477c462ad0da64b2342914f350a))
* **email:** Fixed trial expiry email preview text ([69036c8](https://github.com/monetr/monetr/commit/69036c8c527702a729227a6a1b6dced8b9a3318b)), closes [#2194](https://github.com/monetr/monetr/issues/2194)

## [0.18.32](https://github.com/monetr/monetr/compare/v0.18.31...v0.18.32) (2024-11-26)


### Features

* **docs:** Adding a ton more documentation ([886b291](https://github.com/monetr/monetr/commit/886b291cbfe0c5b7521af53f80fb8e09be73dd39))
* **docs:** Adding a ton of documentation ([d4182a1](https://github.com/monetr/monetr/commit/d4182a1436337af42d1100eebd71c125c72f8af3))
* **docs:** Adding chat support to website ([704e7c4](https://github.com/monetr/monetr/commit/704e7c49dd12dd0fa79b042e92a9be2dedc05adc))
* **docs:** Adding even more documentation ([a429ba3](https://github.com/monetr/monetr/commit/a429ba3e2ded1322a2abb749eac237fa64dc120e))
* **docs:** Tweaking docs theme + adding go live banner. ([0600070](https://github.com/monetr/monetr/commit/06000700d3518bf54c45e3b2338c803d59d3c736))


### Dependencies

* **ui:** update dependency @swc/core to v1.9.3 ([#2185](https://github.com/monetr/monetr/issues/2185)) ([623f51a](https://github.com/monetr/monetr/commit/623f51aaded72efe0b2844e0d2499ad4e2f1d427))
* **ui:** update rsbuild ([#2187](https://github.com/monetr/monetr/issues/2187)) ([ebfea0b](https://github.com/monetr/monetr/commit/ebfea0be0a63efad1eb851507bd9ffe0873b7183))


### Bug Fixes

* **billing:** Fixed stripe webhooks not being received properly ([c1138c7](https://github.com/monetr/monetr/commit/c1138c77b285346178c03a10dfd3299a907e875d))
* **ui:** Fixed UI version string ([d113b4d](https://github.com/monetr/monetr/commit/d113b4d4ff936cf6263024ed099bf30b5ab51022))


### Miscellaneous

* **docs:** Removing API docs ([daac8a6](https://github.com/monetr/monetr/commit/daac8a6860db28c2ce4b7a63d587f67e703b0971))

## [0.18.31](https://github.com/monetr/monetr/compare/v0.18.30...v0.18.31) (2024-11-21)


### Bug Fixes

* **ui:** Send transaction changes when saving details ([0276787](https://github.com/monetr/monetr/commit/027678787447688b13e5099b308a46ab9263b4f1))

## [0.18.30](https://github.com/monetr/monetr/compare/v0.18.29...v0.18.30) (2024-11-21)


### Features

* **api:** Provide a source of a transaction. ([6092b1a](https://github.com/monetr/monetr/commit/6092b1ae984dda16b3afe205335c2d0ceb7a50ce))
* **ui:** Allow more transaction modifications ([67fa96f](https://github.com/monetr/monetr/commit/67fa96ff6f82f2f0900fbecb3b02393e7a0a66cd))
* **ui:** Improve feedback when saving changes ([9c38738](https://github.com/monetr/monetr/commit/9c3873876469af7e5b741846c088b8ed1f0265f8))


### Dependencies

* **ui:** update dependency @rsbuild/plugin-sass to v1.1.1 ([#2182](https://github.com/monetr/monetr/issues/2182)) ([92b3480](https://github.com/monetr/monetr/commit/92b3480ad5783900d1542bd44c0452d031e6833b))
* **ui:** update rsbuild ([#2183](https://github.com/monetr/monetr/issues/2183)) ([16a55fc](https://github.com/monetr/monetr/commit/16a55fc2eb0820f75e899b59afae82e9dd9261c0))


### Bug Fixes

* **ui:** Fixing scaling on PWA ([8f82805](https://github.com/monetr/monetr/commit/8f82805091c849544733bbb92db34150de58cd70))
* **ui:** Testing something to fix PWA scrolling ([11d3a08](https://github.com/monetr/monetr/commit/11d3a08753b1c9306329917aa057fc1b962ae78a))


### Miscellaneous

* **api:** Removing unused code ([a642ea0](https://github.com/monetr/monetr/commit/a642ea0a72e2d748a4e8bf326f10df8a793300e2))

## [0.18.29](https://github.com/monetr/monetr/compare/v0.18.28...v0.18.29) (2024-11-17)


### Features

* **ui:** More UI improvements around old components ([ad08c6f](https://github.com/monetr/monetr/commit/ad08c6f6771a8db10aeee22533cf3998e67e9793))
* **ui:** Revamping manual link setup flow ([a936492](https://github.com/monetr/monetr/commit/a936492d0465cc7d8d497ca18de0a4203cd7661a))
* Use latest container instead of building for self hosted ([1857a54](https://github.com/monetr/monetr/commit/1857a54eb12a644d90164b03c69b0343e098d67c))


### Dependencies

* **api:** update module cloud.google.com/go/storage to v1.47.0 ([#2176](https://github.com/monetr/monetr/issues/2176)) ([a8e18e7](https://github.com/monetr/monetr/commit/a8e18e76870a6b91d2b327dcc2b5acb3e472cd7a))
* **api:** update module google.golang.org/api to v0.206.0 ([#2177](https://github.com/monetr/monetr/issues/2177)) ([7c1dc14](https://github.com/monetr/monetr/commit/7c1dc141e4de03f389b68380862423d433c1cfbd))
* **ui:** update dependency react-dropzone to v14.3.5 ([#2101](https://github.com/monetr/monetr/issues/2101)) ([3cf2a16](https://github.com/monetr/monetr/commit/3cf2a16ea570fe896f8ae6b023e2800035420365))
* **ui:** update storybook monorepo to v8.4.4 ([#2174](https://github.com/monetr/monetr/issues/2174)) ([c3a9f00](https://github.com/monetr/monetr/commit/c3a9f00e2c318f1563fb1cdb89da9cdffe45a7af))


### Bug Fixes

* **ui:** Fixed tab order in some modals, fixed autofocus. ([6f8cb6a](https://github.com/monetr/monetr/commit/6f8cb6a6b1a0439d9e89e7339b91607c281084e3))
* **ui:** Trying to fix keyboard avoiding view ([a228759](https://github.com/monetr/monetr/commit/a22875971bf64d76a8a89a5cc98c4cbaf5692be9))

## [0.18.28](https://github.com/monetr/monetr/compare/v0.18.27...v0.18.28) (2024-11-16)


### Features

* Improve self hosting via compose ([04de881](https://github.com/monetr/monetr/commit/04de881d5e0cbfd2bfafc47da1166037abfe97cb))


### Dependencies

* **ui:** update dependency postcss to v8.4.49 ([#2168](https://github.com/monetr/monetr/issues/2168)) ([e660420](https://github.com/monetr/monetr/commit/e660420a304734e3950bf6811e3dd4ffb5691f62))
* **ui:** update dependency tailwindcss to v3.4.15 ([#2173](https://github.com/monetr/monetr/issues/2173)) ([708fa5f](https://github.com/monetr/monetr/commit/708fa5f3eb9df08d726ba6d393d286c66745a8a7))


### Miscellaneous

* **api:** Improving authentication error messages ([b3338c7](https://github.com/monetr/monetr/commit/b3338c7399977f7f68898c62f177b389682dc865))

## [0.18.27](https://github.com/monetr/monetr/compare/v0.18.26...v0.18.27) (2024-11-16)


### Features

* **api:** Added sensible limits to more string fields on spending ([13a4734](https://github.com/monetr/monetr/commit/13a4734c690543e4626b46c083c0d6b661bb03de))
* Improving bank account endpoints + interface tests ([6b4e7d7](https://github.com/monetr/monetr/commit/6b4e7d762ccdcd54af3c19ab6decb5a8c8376cae))
* **spending:** Allow free-to-use to be overuser for budgets ([236e6be](https://github.com/monetr/monetr/commit/236e6be52d648bb40e06d1bb1e1b53f538a6586e)), closes [#2161](https://github.com/monetr/monetr/issues/2161)


### Dependencies

* **containers:** update redis docker tag to v6.2.16 ([#1275](https://github.com/monetr/monetr/issues/1275)) ([2ab28f7](https://github.com/monetr/monetr/commit/2ab28f7f1105989209d279f6474da739c755c09a))
* **ui:** update dependency @radix-ui/react-tooltip to v1.1.4 ([#2165](https://github.com/monetr/monetr/issues/2165)) ([9711bc8](https://github.com/monetr/monetr/commit/9711bc8b3357022ecce822a0bbe04af37e01b876))
* **ui:** update dependency @testing-library/jest-dom to v6.6.3 ([#2046](https://github.com/monetr/monetr/issues/2046)) ([b7fe642](https://github.com/monetr/monetr/commit/b7fe6423bcc1893cd1c21b1f876ed5af1fe4adca))
* **ui:** update rsbuild ([#2169](https://github.com/monetr/monetr/issues/2169)) ([7457d7d](https://github.com/monetr/monetr/commit/7457d7dcc05010497a7baa29c80f9aa88c654772))
* **ui:** update sass to v1.81.0 ([#2170](https://github.com/monetr/monetr/issues/2170)) ([2dfe3de](https://github.com/monetr/monetr/commit/2dfe3dee7cc37849e927db22627159e5bf463da1))
* **ui:** update sentry-javascript monorepo to v8.38.0 ([#2166](https://github.com/monetr/monetr/issues/2166)) ([81ce86a](https://github.com/monetr/monetr/commit/81ce86a16022b4d816b520caded8ee3d1380c762))


### Bug Fixes

* **api:** Fixed transfer API not working ([b2ff432](https://github.com/monetr/monetr/commit/b2ff4322616aafb76b3241ad3445e306387600f1)), closes [#2171](https://github.com/monetr/monetr/issues/2171)
* **calc:** Fixed assembly vet warnings ([d4af444](https://github.com/monetr/monetr/commit/d4af44426f004d1ee7d6ab936e00d31450d279cc))
* **cli:** Cleaning up jobs command ([a258cf5](https://github.com/monetr/monetr/commit/a258cf57439ba38e881941709271cbe49c68ca08))
* **ui:** Move upload modal buttons to new component ([487285c](https://github.com/monetr/monetr/commit/487285c252a21dc397a9aac83b9e9adbf6cc0913))


### Miscellaneous

* **deps:** Updating renovate config ([b2cf42a](https://github.com/monetr/monetr/commit/b2cf42ac9cd2a23a2c381380b09bd7d825718bb9))
* **server:** Go formatting ([085d7f7](https://github.com/monetr/monetr/commit/085d7f707742ca5336fd1cdb1561616f471c2c43))

## [0.18.26](https://github.com/monetr/monetr/compare/v0.18.25...v0.18.26) (2024-11-15)


### Bug Fixes

* **ui:** Fixed bug with checkbox implementation ([e0692e4](https://github.com/monetr/monetr/commit/e0692e41a344bbcabc8e1174e7e44fca162ae571)), closes [#2160](https://github.com/monetr/monetr/issues/2160)

## [0.18.25](https://github.com/monetr/monetr/compare/v0.18.24...v0.18.25) (2024-11-12)


### Features

* **ui:** Improving drawer component ([#2159](https://github.com/monetr/monetr/issues/2159)) ([7e3e150](https://github.com/monetr/monetr/commit/7e3e1501ba2b97bc839f8b44b528fdb452ec624e))
* **ui:** Migrate away from old calendar component ([0b13c17](https://github.com/monetr/monetr/commit/0b13c1753b2028648efa6665084bb914e4635c9d))
* **ui:** Removing more mui component usage ([ded8f30](https://github.com/monetr/monetr/commit/ded8f300e16ec812fe37d99026f60ca996d89a3b))


### Bug Fixes

* **test:** I hate javascript development so much ([53e2317](https://github.com/monetr/monetr/commit/53e231728666fce28b5e0e0aa77045308e8c80bf))
* **ui:** Fixed enter canceling form sometimes ([75e0554](https://github.com/monetr/monetr/commit/75e0554c7bbdec2c7c134a1ae247aa9563f0ac7f))


### Miscellaneous

* Updating readme ([b1879bd](https://github.com/monetr/monetr/commit/b1879bd38103934cac4f0cca01f3263d222d06e5))

## [0.18.24](https://github.com/monetr/monetr/compare/v0.18.23...v0.18.24) (2024-11-11)


### Features

* **docs:** Don't use storybook for docs anymore ([#2157](https://github.com/monetr/monetr/issues/2157)) ([3b0578a](https://github.com/monetr/monetr/commit/3b0578adb28205df800f0a8d0ba9d92efbdf88a1))
* **docs:** Messing around with more embedding ([3561f42](https://github.com/monetr/monetr/commit/3561f429c42c13cfced28ae538fd3307e3add7a0))
* **docs:** Move next config to typescript ([c7b123f](https://github.com/monetr/monetr/commit/c7b123fd0bdb3ae4dd6939729c8804aff6754da9))
* **docs:** Updating Terms of Use ahead of v1.0 release ([38b54fe](https://github.com/monetr/monetr/commit/38b54fe86bbfd5694557b23f2b82d39a9ca3aa01))
* **ui:** Building out new datepicker component ([d8c7a94](https://github.com/monetr/monetr/commit/d8c7a943b20aac60153d89e9f8f4eedbcbc294e5))
* **ui:** Moving budget sidebar menu away from MUI ([9f93f79](https://github.com/monetr/monetr/commit/9f93f7970a7a9386d62fdb72ddcf31109bb75690))
* **ui:** Removing web-vitals, should be handled by Sentry ([6cb5a1a](https://github.com/monetr/monetr/commit/6cb5a1a0bf487b88a1a60a5c4888a322d69fcaf2))


### Dependencies

* **ui:** update dependency @swc/core to v1.9.2 ([#2155](https://github.com/monetr/monetr/issues/2155)) ([87cc06c](https://github.com/monetr/monetr/commit/87cc06ca3ded303c124befcc30f8d9f860e2b031))
* **ui:** update dependency zustand to v5 ([#2154](https://github.com/monetr/monetr/issues/2154)) ([582ef51](https://github.com/monetr/monetr/commit/582ef51a81ef1c4f718f34d0561b5d029530d017))


### Bug Fixes

* **docs:** Fixed readme image URL ([fe3f290](https://github.com/monetr/monetr/commit/fe3f290218ca7d78509f96a5e2d2a33feb5d507e))
* **ui:** Fixed storybook wrapper + removed unused code ([8729f2a](https://github.com/monetr/monetr/commit/8729f2a39568212ada303b39a7ea971066150af4))
* **ui:** Trying to fix issue with text fields ([df73fc6](https://github.com/monetr/monetr/commit/df73fc6d39678c8a046ea1b33792945503cdc147))

## [0.18.23](https://github.com/monetr/monetr/compare/v0.18.22...v0.18.23) (2024-11-11)


### Bug Fixes

* **ui:** Fixed bug in how bank accounts were sorted in the UI. ([abcdcc8](https://github.com/monetr/monetr/commit/abcdcc8cc370ce0bacc07223803573273e3f3bdd))

## [0.18.22](https://github.com/monetr/monetr/compare/v0.18.21...v0.18.22) (2024-11-11)


### Features

* Allow transactions to be created via dialog ([#2109](https://github.com/monetr/monetr/issues/2109)) ([1e5759f](https://github.com/monetr/monetr/commit/1e5759fbd35f8fad922dee19341c56b167039021)), closes [#1155](https://github.com/monetr/monetr/issues/1155)
* **ui:** Adding a tooltip component + improving sidebar ([984e2af](https://github.com/monetr/monetr/commit/984e2af0ad1d584f16cc494815fedd598f0824f3))
* **ui:** Generate PWA images at build time ([#2122](https://github.com/monetr/monetr/issues/2122)) ([516fdea](https://github.com/monetr/monetr/commit/516fdea895c1a0553893f02cfc16f83483ed4d44))
* **ui:** Icon improvements ([3c9cc78](https://github.com/monetr/monetr/commit/3c9cc785c9d2e2bebc2121f7b45b4b8a4f1da2c3))
* **ui:** Introduce new checkbox component, remove @emotion/styles ([e18bbd7](https://github.com/monetr/monetr/commit/e18bbd7ff78d5df3d64abd80543ddd0c8b69c446))


### Dependencies

* **api:** update module github.com/klauspost/cpuid/v2 to v2.2.9 ([#2116](https://github.com/monetr/monetr/issues/2116)) ([1795f79](https://github.com/monetr/monetr/commit/1795f79253febd2a581888de67c2916a6a27fd08))
* **api:** update module github.com/stripe/stripe-go/v78 to v81 ([#2139](https://github.com/monetr/monetr/issues/2139)) ([0586d73](https://github.com/monetr/monetr/commit/0586d73d63cb68bce0fc3aa37d2b4c6852d359a4))
* **api:** update module golang.org/x/crypto to v0.29.0 ([#2127](https://github.com/monetr/monetr/issues/2127)) ([b65ce80](https://github.com/monetr/monetr/commit/b65ce809dc827c96702d7cdb39e74bf79ce2c3f1))
* **api:** update module golang.org/x/net to v0.31.0 ([#2128](https://github.com/monetr/monetr/issues/2128)) ([db177e8](https://github.com/monetr/monetr/commit/db177e8aad3685023547b8b8ba66ca75eb7350f6))
* **api:** update module google.golang.org/api to v0.205.0 ([#2130](https://github.com/monetr/monetr/issues/2130)) ([20759e7](https://github.com/monetr/monetr/commit/20759e756887f88b54a634fe3228953d7bdc86d2))
* **renovate:** update jamesives/github-pages-deploy-action action to v4.6.9 ([#2123](https://github.com/monetr/monetr/issues/2123)) ([19424eb](https://github.com/monetr/monetr/commit/19424ebd8c82ea678f5966cef9e9532b7cfbdd1a))
* **ui:** update dependency @react-email/components to v0.0.27 ([#2108](https://github.com/monetr/monetr/issues/2108)) ([cd653de](https://github.com/monetr/monetr/commit/cd653de9ee96ee5fc061babe9cdb367e6909ca39))
* **ui:** update dependency @react-email/components to v0.0.28 ([#2120](https://github.com/monetr/monetr/issues/2120)) ([24db2d5](https://github.com/monetr/monetr/commit/24db2d52b4a5af1729e02dbfe03b53cef560fd67))
* **ui:** update dependency @rsbuild/core to v1.1.0 ([#2131](https://github.com/monetr/monetr/issues/2131)) ([064f6b2](https://github.com/monetr/monetr/commit/064f6b25a6845f3ea8e898b4afdac42d1ac32d72))
* **ui:** update dependency @rsbuild/plugin-react to v1.0.7 ([#2117](https://github.com/monetr/monetr/issues/2117)) ([93055fe](https://github.com/monetr/monetr/commit/93055fe2821d55b6ad0f287acb34bba3b36a0cbc))
* **ui:** update dependency @swc/core to v1.9.1 ([#2132](https://github.com/monetr/monetr/issues/2132)) ([08b4b5e](https://github.com/monetr/monetr/commit/08b4b5ea7fc3f5a72d6b7d25c445f4eb09866fde))
* **ui:** update dependency @testing-library/react to v16 ([#2142](https://github.com/monetr/monetr/issues/2142)) ([5c484af](https://github.com/monetr/monetr/commit/5c484af989fd26111a3c6c3576d2679f8ab3eb51))
* **ui:** update dependency axios-mock-adapter to v2 ([#2144](https://github.com/monetr/monetr/issues/2144)) ([cd6a140](https://github.com/monetr/monetr/commit/cd6a1409f179cbab2848adbab0ccdfe17e5cdab4))
* **ui:** update dependency cmdk to v1.0.4 ([#2118](https://github.com/monetr/monetr/issues/2118)) ([ade3333](https://github.com/monetr/monetr/commit/ade333392ab2d7da1412663a59ada6a0385a80a9))
* **ui:** update dependency date-fns to v4 ([#2145](https://github.com/monetr/monetr/issues/2145)) ([cf6cfc0](https://github.com/monetr/monetr/commit/cf6cfc0d878ea921a73ee1f93d1c8fc33b57e8b3))
* **ui:** update dependency lucide-react to v0.456.0 ([#2134](https://github.com/monetr/monetr/issues/2134)) ([5b9d1a1](https://github.com/monetr/monetr/commit/5b9d1a107339364cbc877e758f9678b61b4d8338))
* **ui:** update dependency next to v15.0.3 ([#2119](https://github.com/monetr/monetr/issues/2119)) ([679b3fd](https://github.com/monetr/monetr/commit/679b3fd4c108cfd55e214508bfd4798be64a51ac))
* **ui:** update dependency postcss to v8.4.48 ([#2140](https://github.com/monetr/monetr/issues/2140)) ([63561a5](https://github.com/monetr/monetr/commit/63561a57ad56a212cd9ea2b12088e006b40541f5))
* **ui:** update dependency react-router-dom to v6.28.0 ([#2135](https://github.com/monetr/monetr/issues/2135)) ([290ca35](https://github.com/monetr/monetr/commit/290ca353440a0f74cb15b6049abf8d7a984ec6e8))
* **ui:** update dependency react-select to v5.8.3 ([#2124](https://github.com/monetr/monetr/issues/2124)) ([59a8423](https://github.com/monetr/monetr/commit/59a8423db30a80b76104dec1c0d8ddf03236e545))
* **ui:** update dependency storybook-react-rsbuild to v0.1.3 ([#2125](https://github.com/monetr/monetr/issues/2125)) ([18fde53](https://github.com/monetr/monetr/commit/18fde530f9b89d6da02c442311d5f050a1059a5f))
* **ui:** update sentry-javascript monorepo to v8.37.1 ([#2112](https://github.com/monetr/monetr/issues/2112)) ([02aefb6](https://github.com/monetr/monetr/commit/02aefb624dbe5ee8e3d17e36ec098e9e3a0349a9))
* **ui:** update storybook monorepo to v8.4.2 ([#2138](https://github.com/monetr/monetr/issues/2138)) ([d8312b2](https://github.com/monetr/monetr/commit/d8312b2d46fe45516bc6bac1d9c54a5c45a0444d))


### Bug Fixes

* **api:** Improved validation of creating manual transactions ([16077a9](https://github.com/monetr/monetr/commit/16077a9c49916e986c16bc700de3065a3a7834d9))
* **build:** Fixed clean command with PWA images ([925b7b7](https://github.com/monetr/monetr/commit/925b7b7aa3913e53a3ddac7e2f09209a4b8aa722))
* **build:** Install locales for licensed. ([0eb0f21](https://github.com/monetr/monetr/commit/0eb0f215915578efc084e816aba62a2801db72ec))
* **deps:** Run go mod tidy in tests and for renovate ([8ddce0d](https://github.com/monetr/monetr/commit/8ddce0d8e14df8419c6668aeee5c17d4ccc1bfda))
* **dev:** Fixing local dev + improving CI/CD of local dev ([#2137](https://github.com/monetr/monetr/issues/2137)) ([31ce26f](https://github.com/monetr/monetr/commit/31ce26ff3fab968dcb5ec2ed9094d741dd6c5d41))
* **email:** Fixed email icon url. ([3978672](https://github.com/monetr/monetr/commit/3978672709ec15614b7370d5aeb9236c08ea4894))
* **plaid:** Use original description for transactions from Plaid ([da66443](https://github.com/monetr/monetr/commit/da66443922a066036bb2c7cdd56990120dc85c52)), closes [#2111](https://github.com/monetr/monetr/issues/2111)
* **test:** Fix issue with tests that include checkbox's ([615a24d](https://github.com/monetr/monetr/commit/615a24d3320837503865795208e9cc5bb4dd2a20))
* **ui:** Fixed sentry integration with frontend ([7330359](https://github.com/monetr/monetr/commit/7330359222ce02b9a9c538218cefeca4ce9a3637)), closes [#2113](https://github.com/monetr/monetr/issues/2113)
* **ui:** Pending expiration links hould prompt for reconnection ([82c2914](https://github.com/monetr/monetr/commit/82c29142dbc54d91a61e42507f93136993615eb7)), closes [#1741](https://github.com/monetr/monetr/issues/1741)


### Miscellaneous

* **api:** Go mod tidy ([b995566](https://github.com/monetr/monetr/commit/b9955661d53dfe3e67b29de8bd16b2fd77c4e71f))
* **build:** Disable licensed for now ([c724ab1](https://github.com/monetr/monetr/commit/c724ab1094d8c8e0515ceb507c89194f85fdf948))
* Cleaning up unused code ([afcb8df](https://github.com/monetr/monetr/commit/afcb8df3382bffac1300d64dd6fcac9ba1c2a5e4))
* Cleaning up unused files ([47387c7](https://github.com/monetr/monetr/commit/47387c7d298f700a60095ee14d2d35feb394b6ca))
* **docs:** Change order of main secions in documentation ([b7c0868](https://github.com/monetr/monetr/commit/b7c0868691c340d810edfc5ddc256214efbd66a4))
* **ui:** More PWA Icon tweaks ([d9e23d0](https://github.com/monetr/monetr/commit/d9e23d03a16be0bb22b68b3d24c21777bcbf4cac))
* **ui:** Removing small usage of MUI ([577bd58](https://github.com/monetr/monetr/commit/577bd58bac4979ebfaa8dbcecd6115c20be32f5d))
* **ui:** Tweak image sizing for PWA icons ([03fa334](https://github.com/monetr/monetr/commit/03fa334080c50246a47d18014abfc9e64673ae4b))
* **ui:** Tweak sort accounts function ([eb9559b](https://github.com/monetr/monetr/commit/eb9559ba200b870110e4a1847c30459bd8eded55))

## [0.18.21](https://github.com/monetr/monetr/compare/v0.18.20...v0.18.21) (2024-11-05)


### Features

* **docs:** Adding specific notes on where to store credentials ([86c6ee3](https://github.com/monetr/monetr/commit/86c6ee380e7311ba4344e8fbebf1e9a6728227cc))
* **ui:** Add next due date to expense list view ([fb59ab4](https://github.com/monetr/monetr/commit/fb59ab436e3c6990b34ada57e4fad3dc7e004c73)), closes [#1501](https://github.com/monetr/monetr/issues/1501)
* **ui:** Show allocated amount on goal details page ([d82acf3](https://github.com/monetr/monetr/commit/d82acf33e29de2dc7dd1e61c42351d4b3d85b0d0)), closes [#1503](https://github.com/monetr/monetr/issues/1503)
* **ui:** Show amount allocated on expense details page ([85906c3](https://github.com/monetr/monetr/commit/85906c3079dedb5df71f5d131b4f73292a189573)), closes [#1500](https://github.com/monetr/monetr/issues/1500)


### Dependencies

* **api:** update module github.com/golang-jwt/jwt/v4 to v4.5.1 [security] ([#2106](https://github.com/monetr/monetr/issues/2106)) ([f172c23](https://github.com/monetr/monetr/commit/f172c233bdca52f6c16d67c2ae59ef755615d772))
* **ui:** update sentry-javascript monorepo to v8.36.0 ([#2105](https://github.com/monetr/monetr/issues/2105)) ([6fe5cb7](https://github.com/monetr/monetr/commit/6fe5cb71e318939ee0b60da776a84805e0d2edcc))


### Bug Fixes

* **forecast:** Fixing assertion in forecasting test ([451cbe8](https://github.com/monetr/monetr/commit/451cbe816cbe13a7f7ec5cf7d11e8285cb149f29)), closes [#1720](https://github.com/monetr/monetr/issues/1720)
* **sentry:** Include assembly files in golang sourcemap ([6f73b5e](https://github.com/monetr/monetr/commit/6f73b5eb4976b145852b7307c0a7d0a98044c41a))
* **ui:** Fix pull to refresh on detail pages ([3c9b1a6](https://github.com/monetr/monetr/commit/3c9b1a62d6dad8bc7c117d4f7c291ed4555f8d16))
* **ui:** Fixed console error about passing `false` as class name. ([6db2b33](https://github.com/monetr/monetr/commit/6db2b338f3379084a937bb755bc1607f9bc7046c))
* **ui:** Indicate if a bank account is inactive ([4263242](https://github.com/monetr/monetr/commit/42632427f6320be152721e0867f3be4227cc8f4e)), closes [#1082](https://github.com/monetr/monetr/issues/1082)

## [0.18.20](https://github.com/monetr/monetr/compare/v0.18.19...v0.18.20) (2024-11-03)


### Features

* **server:** Detect recurring transactions ([#2075](https://github.com/monetr/monetr/issues/2075)) ([1d83464](https://github.com/monetr/monetr/commit/1d83464899297cfbd23cb3c96cab1f3da0bba0f9))
* **ui:** Moving more buttons over to the new version ([07881a5](https://github.com/monetr/monetr/commit/07881a575858bb4a57f5189bdc7f953371a2ba32))


### Dependencies

* **api:** update google.golang.org/genproto digest to 324edc3 ([#2094](https://github.com/monetr/monetr/issues/2094)) ([735d743](https://github.com/monetr/monetr/commit/735d743eaa67c1800a06a6ac22a1717da80e72bd))
* **api:** update module cloud.google.com/go/storage to v1.46.0 ([#2096](https://github.com/monetr/monetr/issues/2096)) ([f918b12](https://github.com/monetr/monetr/commit/f918b124e284ac9411c2d67a972953f61baf2e18))
* **api:** update module github.com/fsnotify/fsnotify to v1.8.0 ([#2097](https://github.com/monetr/monetr/issues/2097)) ([d24d790](https://github.com/monetr/monetr/commit/d24d790e0a196720bf88053d58d172a34bddc0c9))
* **api:** update module github.com/getsentry/sentry-go to v0.29.1 ([#1975](https://github.com/monetr/monetr/issues/1975)) ([058dff3](https://github.com/monetr/monetr/commit/058dff329029ef9d8f14c0c86ddb469da266aae2))
* **api:** update module github.com/plaid/plaid-go/v26 to v30 ([#2072](https://github.com/monetr/monetr/issues/2072)) ([4bd60e2](https://github.com/monetr/monetr/commit/4bd60e21e7b0f675669e4028514bfd385b87d240))
* **api:** update module google.golang.org/api to v0.204.0 ([#2098](https://github.com/monetr/monetr/issues/2098)) ([8fa759a](https://github.com/monetr/monetr/commit/8fa759aba6335a4b97e1c2fc3966a424a5337492))
* **docs:** Upgrading to next.js 15 ([7bfbfa3](https://github.com/monetr/monetr/commit/7bfbfa3886ec12ce1287f52f321bfd57f9973672))
* **renovate:** update actions/cache action to v4 ([#2076](https://github.com/monetr/monetr/issues/2076)) ([1d65090](https://github.com/monetr/monetr/commit/1d650908d5c99b585ac4487388f3eb7220e4a3ab))
* **renovate:** update actions/upload-artifact action to v4 ([#2077](https://github.com/monetr/monetr/issues/2077)) ([fbd8028](https://github.com/monetr/monetr/commit/fbd8028ac146c88670f543a2b795b80b83cf094a))
* **renovate:** update postgres docker tag to v17 ([#2081](https://github.com/monetr/monetr/issues/2081)) ([f9bba36](https://github.com/monetr/monetr/commit/f9bba360abb704b345ecd486cc61eddaf03ccee4))
* **ui:** update dependency @react-email/components to v0.0.26 ([#2089](https://github.com/monetr/monetr/issues/2089)) ([3e76168](https://github.com/monetr/monetr/commit/3e761687d218e4abf70d074e10644652834505dc))
* **ui:** update dependency @rsbuild/core to v1.0.19 ([#2082](https://github.com/monetr/monetr/issues/2082)) ([8be8715](https://github.com/monetr/monetr/commit/8be87156611ca986f47a45c1a212595ad41e66b5))
* **ui:** update dependency @rsbuild/plugin-react to v1.0.6 ([#2083](https://github.com/monetr/monetr/issues/2083)) ([a8cc792](https://github.com/monetr/monetr/commit/a8cc7920e28a774a83bf0fbeaa06d8c50c8680da))
* **ui:** update dependency @rsbuild/plugin-sass to v1.1.0 ([#2099](https://github.com/monetr/monetr/issues/2099)) ([23da0ed](https://github.com/monetr/monetr/commit/23da0ed739054d78c73e795727b32deb6a279b15))
* **ui:** update dependency @swc/core to v1.7.42 ([#2090](https://github.com/monetr/monetr/issues/2090)) ([568b570](https://github.com/monetr/monetr/commit/568b5706d15bc09b858af930316556069ff80d89))
* **ui:** update dependency cmdk to v1.0.1 ([#2085](https://github.com/monetr/monetr/issues/2085)) ([1ef00df](https://github.com/monetr/monetr/commit/1ef00dfc64682bee1503f4697c7a103b5c3aa072))
* **ui:** update dependency cmdk to v1.0.3 ([#2095](https://github.com/monetr/monetr/issues/2095)) ([4ec775f](https://github.com/monetr/monetr/commit/4ec775f2d02f62cca4ea1b09c5f754df4c42f872))
* **ui:** update dependency input-otp to v1.2.5 ([#2084](https://github.com/monetr/monetr/issues/2084)) ([32d4a18](https://github.com/monetr/monetr/commit/32d4a18854d64423f4cb7da45a67df135bf057e4))
* **ui:** update dependency lucide-react to v0.454.0 ([#2079](https://github.com/monetr/monetr/issues/2079)) ([bdaa66f](https://github.com/monetr/monetr/commit/bdaa66f22d8164c9e6196e2c02997daa6d763316))
* **ui:** update dependency next to v15.0.2 ([#2086](https://github.com/monetr/monetr/issues/2086)) ([5840183](https://github.com/monetr/monetr/commit/5840183809abaf8832fb4e3371f3aba739772ffb))
* **ui:** update dependency react-plaid-link to v3.6.1 ([#2087](https://github.com/monetr/monetr/issues/2087)) ([b075b1c](https://github.com/monetr/monetr/commit/b075b1cd4bbd15b5bae082d35614bb9f30578b55))
* **ui:** update dependency sass to v1.80.5 ([#2088](https://github.com/monetr/monetr/issues/2088)) ([9656776](https://github.com/monetr/monetr/commit/9656776c675404a3fb4b65a7dffd7c76d6d11158))
* **ui:** update dependency sass to v1.80.6 ([#2102](https://github.com/monetr/monetr/issues/2102)) ([8188d30](https://github.com/monetr/monetr/commit/8188d3054a29976974ba03a3a169a72aca4efa37))
* **ui:** update dependency sass-embedded-linux-arm64 to v1.80.5 ([#2091](https://github.com/monetr/monetr/issues/2091)) ([21558b8](https://github.com/monetr/monetr/commit/21558b885e3360ff8e4a901d383ab57f41d83324))
* **ui:** update dependency sass-embedded-linux-arm64 to v1.80.6 ([#2103](https://github.com/monetr/monetr/issues/2103)) ([b8a0f18](https://github.com/monetr/monetr/commit/b8a0f180b14a375295df6cb950fac51db2bb231a))
* **ui:** update dependency sass-embedded-linux-x64 to v1.80.5 ([#2092](https://github.com/monetr/monetr/issues/2092)) ([7e22af5](https://github.com/monetr/monetr/commit/7e22af5087f81b3921384c517eb05c01641ffe4b))
* **ui:** update dependency sass-embedded-linux-x64 to v1.80.6 ([#2104](https://github.com/monetr/monetr/issues/2104)) ([935a2eb](https://github.com/monetr/monetr/commit/935a2eb056015c18aed18cc57951c57981b18a18))
* **ui:** update dependency vaul to v1.1.1 ([#2093](https://github.com/monetr/monetr/issues/2093)) ([ad12abd](https://github.com/monetr/monetr/commit/ad12abd7afaf7bbf951a080dca4d9d900190836c))
* **ui:** update sentry-javascript monorepo to v8.35.0 ([#2068](https://github.com/monetr/monetr/issues/2068)) ([add3d9c](https://github.com/monetr/monetr/commit/add3d9cc30d1df6684e7ecf706fbd08196e76b53))
* **ui:** update swc monorepo ([#2064](https://github.com/monetr/monetr/issues/2064)) ([83a4987](https://github.com/monetr/monetr/commit/83a49875ee319257764acbcdf6bc2fbeec102506))


### Bug Fixes

* **build:** Fixed licensed config ([91f51dc](https://github.com/monetr/monetr/commit/91f51dc6bdcd75982d25e0bf8d77171010ef03f5))
* **calc:** Fixing offsets for return values in math ([7df41eb](https://github.com/monetr/monetr/commit/7df41eb31b850d5f3a67a4adf6698bc81c4aef84))
* **dev:** Fixed local development on macOS ([a44dc29](https://github.com/monetr/monetr/commit/a44dc292999cc673230bb5034a212e08d1e5639d))
* **similar:** Fixing similar transactions for OFX uploads. ([1ab0381](https://github.com/monetr/monetr/commit/1ab03816fb7fab0cbace58179c04c5744e487498))
* **ui:** Fixing storybook dependency in email package ([226d372](https://github.com/monetr/monetr/commit/226d372f34fb7f9c0dd47435247e3dad9178b797))
* **ui:** Only allow OFX files to be uploaded. ([05e1543](https://github.com/monetr/monetr/commit/05e15432f097a3975aa0f550d3b025a0bb2576b8))


### Miscellaneous

* **ui:** Move email deps to dev dependencies ([8ed3ea9](https://github.com/monetr/monetr/commit/8ed3ea95ba742207ce3c88222d76828782532b0a))

## [0.18.19](https://github.com/monetr/monetr/compare/v0.18.18...v0.18.19) (2024-10-26)


### Features

* **ui:** A ton of typescript improvements ([#2065](https://github.com/monetr/monetr/issues/2065)) ([3c146f4](https://github.com/monetr/monetr/commit/3c146f461c42ea89cdc6fa794c80eaaadbd95751))
* **ui:** Moving email tailwind config to typescript + fixing licensed ([fcbb91b](https://github.com/monetr/monetr/commit/fcbb91bff0a56e6b4eb7dbbf1974615051b59f8a))
* **ui:** Moving storybook over to rsbuild ([#2061](https://github.com/monetr/monetr/issues/2061)) ([dd8b57d](https://github.com/monetr/monetr/commit/dd8b57dd2e25c627338d5e491408c92f4b809b2c))


### Dependencies

* **ui:** update dependency @rsbuild/core to v1.0.18 ([#2063](https://github.com/monetr/monetr/issues/2063)) ([8537473](https://github.com/monetr/monetr/commit/853747349e3f8e735ae37381d579450d4dccb982))
* **ui:** update dependency react-select to v5.8.2 ([#2066](https://github.com/monetr/monetr/issues/2066)) ([db5bd9b](https://github.com/monetr/monetr/commit/db5bd9b3e3a1c76abb70b3a5c505847abbd42bf9))
* **ui:** update dependency sass to v1.80.4 ([#2025](https://github.com/monetr/monetr/issues/2025)) ([dc2898e](https://github.com/monetr/monetr/commit/dc2898e0a44a82a5f965a4f0f42786b8b8f83c9e))


### Bug Fixes

* **ui:** A few more typescript migrations ([4fcd19d](https://github.com/monetr/monetr/commit/4fcd19d2c25b7a6be9f86f65e7f764c0fef0746d))

## [0.18.18](https://github.com/monetr/monetr/compare/v0.18.17...v0.18.18) (2024-10-26)


### Features

* **build:** Improve docker engine detection ([0fdff54](https://github.com/monetr/monetr/commit/0fdff544a3aa4a3da8cb8558a2f7eb6fa6206b89))
* **build:** Moving storybook to webpack and interface to rsbuild ([#2051](https://github.com/monetr/monetr/issues/2051)) ([2113b3f](https://github.com/monetr/monetr/commit/2113b3f3aca2b45e461af249194e481461ec6816))
* **ci:** Upgrading CodeQL ([#2056](https://github.com/monetr/monetr/issues/2056)) ([079dbc3](https://github.com/monetr/monetr/commit/079dbc3dc2e7b0ceff96c98686aef4dd3a359cb8))
* **test:** Moving all interface tests back to Jest ([#2048](https://github.com/monetr/monetr/issues/2048)) ([d25272f](https://github.com/monetr/monetr/commit/d25272f16eefc4b7f44e3ab7397e5d99ad7f79d3))
* **ui:** Moving more buttons over to the new component ([570347c](https://github.com/monetr/monetr/commit/570347ca9432e0c216df67a018bfe9ab880f46bd))


### Dependencies

* **api:** update module cloud.google.com/go/kms to v1.20.1 ([#2038](https://github.com/monetr/monetr/issues/2038)) ([9531468](https://github.com/monetr/monetr/commit/9531468558215de01c7f1cdcdeac520c26de06ad))
* **api:** update module cloud.google.com/go/storage to v1.45.0 ([#2043](https://github.com/monetr/monetr/issues/2043)) ([ac78250](https://github.com/monetr/monetr/commit/ac782503418082ee074bcd9e1c6890b934b7b894))
* **api:** update module github.com/prometheus/client_golang to v1.20.5 ([#2039](https://github.com/monetr/monetr/issues/2039)) ([491b667](https://github.com/monetr/monetr/commit/491b6672102c2929dac1111424451e55d3dc6bf3))
* **api:** update module go.uber.org/mock to v0.5.0 ([#2045](https://github.com/monetr/monetr/issues/2045)) ([b8aa8e0](https://github.com/monetr/monetr/commit/b8aa8e021b7660ae6438b16f8c573dcb4b1ba269))
* **go:** Upgrading go to 1.23.2 ([#2058](https://github.com/monetr/monetr/issues/2058)) ([7410ae4](https://github.com/monetr/monetr/commit/7410ae4524ceeb71ea1da9b5d3760acee1d5b924))
* **renovate:** update actions/checkout action to v4 ([#2054](https://github.com/monetr/monetr/issues/2054)) ([b0b0054](https://github.com/monetr/monetr/commit/b0b0054d49f3cfee2aed9dded6d140fe2445fd89))
* **ui:** update dependency @rspack/core to v1.0.14 ([#2037](https://github.com/monetr/monetr/issues/2037)) ([d9db4d9](https://github.com/monetr/monetr/commit/d9db4d93ef9c9f9f2ee4a29bc44226a0eb59939a))
* **ui:** update dependency @types/node to v20.17.0 ([#1988](https://github.com/monetr/monetr/issues/1988)) ([84cc19f](https://github.com/monetr/monetr/commit/84cc19f9bb7d98dfbbebd46384ddf53d5ba5d0aa))
* **ui:** update dependency lucide-react to v0.453.0 ([#2050](https://github.com/monetr/monetr/issues/2050)) ([75ae1fe](https://github.com/monetr/monetr/commit/75ae1fef748fbd1a20cd8038456413b3c80b1455))
* **ui:** update dependency next to v14.2.16 ([#2040](https://github.com/monetr/monetr/issues/2040)) ([25080d9](https://github.com/monetr/monetr/commit/25080d9fc7466a5efd1334770951835c13aeec90))
* **ui:** update dependency react-dropzone to v14.2.10 ([#2041](https://github.com/monetr/monetr/issues/2041)) ([70a3ebc](https://github.com/monetr/monetr/commit/70a3ebc741aea0edccea8eb2add394c88ec377fd))
* **ui:** update dependency react-router-dom to v6.27.0 ([#2052](https://github.com/monetr/monetr/issues/2052)) ([795f1bb](https://github.com/monetr/monetr/commit/795f1bba01ac1a0320bf4ba51dda1a76ffa6d410))
* **ui:** update dependency tailwindcss to v3.4.14 ([#2042](https://github.com/monetr/monetr/issues/2042)) ([df32a72](https://github.com/monetr/monetr/commit/df32a72f672718ce6b70609716660c15136bcd17))
* **ui:** update dependency typescript to v5.6.3 ([#2026](https://github.com/monetr/monetr/issues/2026)) ([2a43f6a](https://github.com/monetr/monetr/commit/2a43f6acc55c58ba0fffe123a26ef1abadd6c46b))
* **ui:** update radix-ui-primitives monorepo ([#2029](https://github.com/monetr/monetr/issues/2029)) ([d9e6d4a](https://github.com/monetr/monetr/commit/d9e6d4a28ad439d1a5acc9deb972e1ea845727b1))
* **ui:** update react monorepo ([#1998](https://github.com/monetr/monetr/issues/1998)) ([dfb235f](https://github.com/monetr/monetr/commit/dfb235fb82beea66b25234a1ea527a84eb50880f))


### Bug Fixes

* **go:** Updating go mod file ([7226453](https://github.com/monetr/monetr/commit/722645362659539e26667423c29baf9cdf50a85f))
* **ui:** Fixing deprecated zustand create ([78cf165](https://github.com/monetr/monetr/commit/78cf1655e25e8b48a5793eb599c8fde20648d9b5))
* **ui:** Fixing SCSS warnings ([ab47bee](https://github.com/monetr/monetr/commit/ab47beeea2966a3048e3fcc7a007475fd6e2798a))


### Miscellaneous

* **dev:** Cleaning up local dev script a bit ([4d6e283](https://github.com/monetr/monetr/commit/4d6e283b5c9e52cb567a6decd89829fcc194fb68))
* **go:** Tidying up the go modules ([1afd0a8](https://github.com/monetr/monetr/commit/1afd0a8b3a547dca3d6661fca9f8c4649d9f27a7))
* **test:** Improve test strictness of /users/me ([e909402](https://github.com/monetr/monetr/commit/e909402ea83967570fbe78177fbf31d079b1aa05))

## [0.18.17](https://github.com/monetr/monetr/compare/v0.18.16...v0.18.17) (2024-10-23)


### Features

* **dev:** Adding flipt to the local development stack ([1f447ec](https://github.com/monetr/monetr/commit/1f447ecaa21b950cb80659a2a464e085ef83ba12))
* **dev:** Significantly improve local development ([#2034](https://github.com/monetr/monetr/issues/2034)) ([966078b](https://github.com/monetr/monetr/commit/966078becb1969a48efcbcfcdced1905e38b37b2))


### Bug Fixes

* **ui:** Fix double highlighting issue with bank dropdown ([f3f6292](https://github.com/monetr/monetr/commit/f3f6292ada6c8d40823ff9bd964a67be5f879e84)), closes [#2033](https://github.com/monetr/monetr/issues/2033)

## [0.18.16](https://github.com/monetr/monetr/compare/v0.18.15...v0.18.16) (2024-10-20)


### Features

* **ui:** Improving bank account dropdown. ([49c687a](https://github.com/monetr/monetr/commit/49c687acdd6f576a566e88cf9f8851162f251721))
* **ui:** More improvements on bank account picker ([7263022](https://github.com/monetr/monetr/commit/7263022c5a05d617863bda6cd39ac345dcf36d00))
* **ui:** New bank account selector ([b95c093](https://github.com/monetr/monetr/commit/b95c093669d092e00f32528b9a4b7a3a404e47f4))
* **ui:** Refactoring button component for UI. ([1c777ab](https://github.com/monetr/monetr/commit/1c777ab1b6dc0a022e3a945e784daace294a1e15))
* **ui:** Tweaking combobox ([0b2f807](https://github.com/monetr/monetr/commit/0b2f807914de478d6e5538eb53ec4ad9d7833afa))
* **ui:** Working on new account selctor ([71cb686](https://github.com/monetr/monetr/commit/71cb6866d3b856e91eb60c66b4875cdd0af27564))


### Bug Fixes

* **api:** `isSetup` on user should be false when all links are deleted ([a7169de](https://github.com/monetr/monetr/commit/a7169de9cd9c5745fdca82dcb1dd5f0502059cca))
* **build:** Including notes about requiring gcc compiler ([09eb892](https://github.com/monetr/monetr/commit/09eb892f0283e7a466d29e7bdcbd91231f7c4b69)), closes [#2031](https://github.com/monetr/monetr/issues/2031)
* **forecast:** Improve performance of forecasting ([317c91d](https://github.com/monetr/monetr/commit/317c91db4733ecc7f36e3a0c270ef1a7113af059))
* **ui:** Don't retry merchant icon requests ([8fcde34](https://github.com/monetr/monetr/commit/8fcde3492c82645a11e58e95e5ad42cd44031eb8))
* **ui:** Don't show mask badge when there is no mask ([fb9094c](https://github.com/monetr/monetr/commit/fb9094cf32feb546057a3cd6d5cc1ed643b70524))


### Miscellaneous

* **ui:** Tweak dropdown icon size ([1e1fda9](https://github.com/monetr/monetr/commit/1e1fda963a49ff16bc5aafbb342bce3c56e325e7))

## [0.18.15](https://github.com/monetr/monetr/compare/v0.18.14...v0.18.15) (2024-10-13)


### Miscellaneous

* **transactions:** Adding another stopword for transaction similarity ([26c4e50](https://github.com/monetr/monetr/commit/26c4e50fc46a3053567e1b40a8fcbe9125d54e4e))

## [0.18.14](https://github.com/monetr/monetr/compare/v0.18.13...v0.18.14) (2024-10-13)


### Features

* **api:** Correctly mark accounts as inactive via Plaid. ([#2003](https://github.com/monetr/monetr/issues/2003)) ([42b6e6a](https://github.com/monetr/monetr/commit/42b6e6aa3f37c943ab1252cba567f90590583829))
* **comms:** Notify users a few days before their trial expires ([#2028](https://github.com/monetr/monetr/issues/2028)) ([04d5b96](https://github.com/monetr/monetr/commit/04d5b9664f20118e1c25f7850cffde0b1cf9d320)), closes [#2023](https://github.com/monetr/monetr/issues/2023)
* **dev:** Adding local development "lite" environment ([#2024](https://github.com/monetr/monetr/issues/2024)) ([a904961](https://github.com/monetr/monetr/commit/a904961442d1f3d58a08eb360711c0f5e051a932))
* **email:** Improving email templates ([#2027](https://github.com/monetr/monetr/issues/2027)) ([0ccb050](https://github.com/monetr/monetr/commit/0ccb0500105c4952379da6cf71bea48dc24ab07a))


### Dependencies

* **ui:** Removing unused dependency ([80840ec](https://github.com/monetr/monetr/commit/80840ec697fcc1e777e74fdb42519ce5afca14ac))
* **ui:** update dependency @rspack/core to v1.0.10 ([#2020](https://github.com/monetr/monetr/issues/2020)) ([8919724](https://github.com/monetr/monetr/commit/89197247cc9e3f5f05da6741aeddb13daf71ff8f))
* **ui:** Updating sass to a newer version. ([12ada56](https://github.com/monetr/monetr/commit/12ada56bd52ee99b40a1aa9c5cb401190b63219b))


### Bug Fixes

* **api:** Fixed migration not being applied ([ac2230e](https://github.com/monetr/monetr/commit/ac2230e1e89801d51915d7b53df799b3b09714dc))
* **funding:** Clone ruleset when calculating funding ([a1755c1](https://github.com/monetr/monetr/commit/a1755c18af8e29b9790d4f5b246e316f3366b2a5)), closes [#2021](https://github.com/monetr/monetr/issues/2021)
* **notification:** Fixed date formatting in trial notification ([3ba6a18](https://github.com/monetr/monetr/commit/3ba6a18008c676257259c08a7c3aa18be73abe1c))
* **ui:** Fix local development not working properly ([722231d](https://github.com/monetr/monetr/commit/722231da3fd147ce3012e0a646073eae3a2427dc))

## [0.18.13](https://github.com/monetr/monetr/compare/v0.18.12...v0.18.13) (2024-10-11)


### Dependencies

* **ui:** update dependency @rspack/binding-linux-arm64-gnu to v1.0.8 ([#2011](https://github.com/monetr/monetr/issues/2011)) ([ea2ecac](https://github.com/monetr/monetr/commit/ea2ecacb9757f5849fb6c065a9a00b702a36c100))
* **ui:** update dependency @rspack/core to v1.0.8 ([#2013](https://github.com/monetr/monetr/issues/2013)) ([460bbfa](https://github.com/monetr/monetr/commit/460bbfa49b1993d51a52e436489466981284b6e1))
* **ui:** update dependency next to v14.2.15 ([#2015](https://github.com/monetr/monetr/issues/2015)) ([9b291fd](https://github.com/monetr/monetr/commit/9b291fd1a193a35829c44e5bbdeb01600b5bde81))
* **ui:** update dependency react-dropzone to v14.2.9 ([#2016](https://github.com/monetr/monetr/issues/2016)) ([f885ccd](https://github.com/monetr/monetr/commit/f885ccd1a13bbee9f3f01f3c0cc99fa9e41ae88a))
* **ui:** Updating rspack ([02483ae](https://github.com/monetr/monetr/commit/02483aef43129422a7869dc8e7eb573ab5c6d721))


### Bug Fixes

* **api:** Fixed timezone being stored on the spending ruleset. ([8c5b3ce](https://github.com/monetr/monetr/commit/8c5b3ceea3f9ddd090633f49239a2f9f797b0d3f))
* **api:** Fixing daylight savings bug in forecasting ([#2012](https://github.com/monetr/monetr/issues/2012)) ([aace7b2](https://github.com/monetr/monetr/commit/aace7b2f86aa1b4c35980c4f862b5d8d3064d225))

## [0.18.12](https://github.com/monetr/monetr/compare/v0.18.11...v0.18.12) (2024-10-08)


### Features

* **api:** Improve logging in the sync plaid background job ([fd9dd13](https://github.com/monetr/monetr/commit/fd9dd13f8605a9dd8152683661038feccd78988c))
* **api:** Transactions for a spending object ([9826f54](https://github.com/monetr/monetr/commit/9826f5457c97f9f0f158d15f66b817b5736732bd))


### Dependencies

* **renovate:** update jamesives/github-pages-deploy-action action to v4.6.8 ([#2007](https://github.com/monetr/monetr/issues/2007)) ([1aaf84b](https://github.com/monetr/monetr/commit/1aaf84b3aad44399b30e9dabce9274809228102e))
* **ui:** update dependency @sentry/browser to v8.33.0 [security] ([#2005](https://github.com/monetr/monetr/issues/2005)) ([01865b4](https://github.com/monetr/monetr/commit/01865b4f1e3b3676acdcee8e4ca7a14a39b113c9))
* **ui:** update dependency sass to v1.79.4 ([#1992](https://github.com/monetr/monetr/issues/1992)) ([dcaa99d](https://github.com/monetr/monetr/commit/dcaa99df9846b456f04ab298003830eb05f2231a))


### Bug Fixes

* **docs:** Adding notes about mkcert being odd ([2d0ea42](https://github.com/monetr/monetr/commit/2d0ea42a49e16810f04c60b2cd9d05674ec36f72))
* **ui:** Fix build warnings for user interface ([a25c58b](https://github.com/monetr/monetr/commit/a25c58b5d17c9bc841174d27310749c8b5651e2c))
* **ui:** Fixed incorrect error message when authenticating with TOTP. ([696896f](https://github.com/monetr/monetr/commit/696896f5780aecd768b0a1364428ead151467d24)), closes [#2000](https://github.com/monetr/monetr/issues/2000)

## [0.18.11](https://github.com/monetr/monetr/compare/v0.18.10...v0.18.11) (2024-10-01)


### Features

* **docs:** Still tweaking BIMI SVG file ([50ce29f](https://github.com/monetr/monetr/commit/50ce29f65db7eebac9af5df7382f942e90b496f3))
* **docs:** Testing BIMI DNS things ([9d30228](https://github.com/monetr/monetr/commit/9d30228dfd71ee024cfd5f520d2dd086ac53d776))
* **email:** Make logo in email transparent ([f59fedb](https://github.com/monetr/monetr/commit/f59fedb47b4ed465818b1a75f69e0e72c601f743))


### Bug Fixes

* **ui:** Fix transparent logos not being copied properly ([b856765](https://github.com/monetr/monetr/commit/b856765780c48bf9c0f648923adfe237629653b5))


### Miscellaneous

* Adding title to BIMI SVG ([acefb72](https://github.com/monetr/monetr/commit/acefb72c9373d6500c64a8e96f85d8a02853dedf))
* Tweaking BIMI files ([ccd6a3b](https://github.com/monetr/monetr/commit/ccd6a3b533e8993b321b6d9e823a0100b8aed121))

## [0.18.10](https://github.com/monetr/monetr/compare/v0.18.9...v0.18.10) (2024-09-28)


### Features

* **ui:** Minify CSS files ([4dc5928](https://github.com/monetr/monetr/commit/4dc59282a36b1fb3af9e914cac5d7bfd3e77cb15))
* **ui:** Upgrading to rspack v1.0 ([#1996](https://github.com/monetr/monetr/issues/1996)) ([43c3146](https://github.com/monetr/monetr/commit/43c3146e3c657913b5bc40ca5d7f30f295a1c905))


### Dependencies

* **renovate:** update jamesives/github-pages-deploy-action action to v4.6.7 ([#1997](https://github.com/monetr/monetr/issues/1997)) ([96cd564](https://github.com/monetr/monetr/commit/96cd5645d090a9f70409003671d1944cc5b42a63))


### Bug Fixes

* **api:** Use memo field from OFX upload ([194f622](https://github.com/monetr/monetr/commit/194f6228ddbc12e9369f240d4bf8ca2905f3c7c9))
* **docs:** Don't include analytics for local development ([#1993](https://github.com/monetr/monetr/issues/1993)) ([50b0393](https://github.com/monetr/monetr/commit/50b0393c04ec33400c2b6648e25bb1ef53401f98))

## [0.18.9](https://github.com/monetr/monetr/compare/v0.18.8...v0.18.9) (2024-09-28)


### Features

* **docs:** Get umami setup. ([26fc5e7](https://github.com/monetr/monetr/commit/26fc5e7e87e1f312a9f0a9f0fcf889be3f44a13d))
* **docs:** Polishing the local development guide ([c9d4ead](https://github.com/monetr/monetr/commit/c9d4eadf5ad05358bc692e9c137ee21421d0aba8)), closes [#473](https://github.com/monetr/monetr/issues/473)
* **ui:** Enabling gzip compression for UI routes ([57d8a9d](https://github.com/monetr/monetr/commit/57d8a9df171ecd639f47f513413ffb54657ce547)), closes [#1994](https://github.com/monetr/monetr/issues/1994)


### Dependencies

* **api:** update module github.com/gomodule/redigo to v1.9.2 ([#1804](https://github.com/monetr/monetr/issues/1804)) ([16e4c64](https://github.com/monetr/monetr/commit/16e4c6477cc5c4fed7709f0fb22de742fb12ccec))
* **api:** update module github.com/vmihailenco/msgpack/v5 to v5.4.1 ([#1565](https://github.com/monetr/monetr/issues/1565)) ([cbbd1cd](https://github.com/monetr/monetr/commit/cbbd1cddabfb9fe605cb9aec3349c617bda59f05))
* **api:** update module google.golang.org/api to v0.199.0 ([#1976](https://github.com/monetr/monetr/issues/1976)) ([8445e8d](https://github.com/monetr/monetr/commit/8445e8de577d11f642508e4d66eddf652b010f99))
* **ui:** update dependency @fontsource-variable/inter to v5.1.0 ([#1989](https://github.com/monetr/monetr/issues/1989)) ([48219aa](https://github.com/monetr/monetr/commit/48219aa0fcf789d8848718b6c45931b0e51734da))
* **ui:** update dependency @types/node to v20.16.6 ([#1927](https://github.com/monetr/monetr/issues/1927)) ([56be0b2](https://github.com/monetr/monetr/commit/56be0b2c77768d168077257007239b6026c3b7d4))
* **ui:** update dependency @types/node to v20.16.6 ([#1981](https://github.com/monetr/monetr/issues/1981)) ([995a5ef](https://github.com/monetr/monetr/commit/995a5ef81265162c9b95711a4bb8966651adf053))
* **ui:** update dependency @types/react to v18.3.9 ([#1980](https://github.com/monetr/monetr/issues/1980)) ([d7fface](https://github.com/monetr/monetr/commit/d7fface6558310d6f2b573b98c2274c0a1b0ab3b))
* **ui:** update dependency eslint-plugin-react to v7.36.1 ([#1921](https://github.com/monetr/monetr/issues/1921)) ([0dcb014](https://github.com/monetr/monetr/commit/0dcb01407ca72da5097771301d86be8e9241aca2))
* **ui:** update dependency lucide-react to v0.446.0 ([#1982](https://github.com/monetr/monetr/issues/1982)) ([f72be79](https://github.com/monetr/monetr/commit/f72be79ac1d7018836a3d26a822aaed0550c40c9))
* **ui:** update dependency postcss-loader to v7.3.4 ([#1924](https://github.com/monetr/monetr/issues/1924)) ([ed06204](https://github.com/monetr/monetr/commit/ed06204d6912621c40903878fd2919f879262e2b))
* **ui:** update dependency typescript to v5.6.2 ([#1983](https://github.com/monetr/monetr/issues/1983)) ([2731f1a](https://github.com/monetr/monetr/commit/2731f1a696a9d932c6ef73fef4a86a19d6bb1945))
* **ui:** update radix-ui-primitives monorepo ([#1943](https://github.com/monetr/monetr/issues/1943)) ([bb6e07b](https://github.com/monetr/monetr/commit/bb6e07b3a8131700792a3f350588ccb6fd7db0e6))


### Bug Fixes

* **docs:** Fix cmake user presets file name ([f3e2efe](https://github.com/monetr/monetr/commit/f3e2efeff5523aaaad4f88fee50faa96cd1b0a15))
* **docs:** Tweaking interface example ([03da2cb](https://github.com/monetr/monetr/commit/03da2cb02a4d8d795e76e2d5f5373bf9d6eac40c))

## [0.18.8](https://github.com/monetr/monetr/compare/v0.18.7...v0.18.8) (2024-09-26)


### Features

* **api:** Adding more tests for deactivating links ([e4821e6](https://github.com/monetr/monetr/commit/e4821e6412588f51b747b894f41e825c51b9c93e))
* **api:** Include user/account IDs on authentication API calls ([62e4f9b](https://github.com/monetr/monetr/commit/62e4f9b8b9e505549aa0cca6d7249719bae3c79b))
* **api:** Plaid link soft delete for deactivation, cleanup ([8ecb443](https://github.com/monetr/monetr/commit/8ecb443cf366247169728c09e4de9bbb56580600))
* **docs:** Adding status page to doc site footer ([55ce059](https://github.com/monetr/monetr/commit/55ce059a8a60345de83c287d2ef097dd99014909))
* **ui:** Adding an error boundary ([d4d978e](https://github.com/monetr/monetr/commit/d4d978e0ead6c40199aea14c94b8bfd5cf45942e)), closes [#1531](https://github.com/monetr/monetr/issues/1531)


### Dependencies

* **api:** update module cloud.google.com/go/kms to v1.20.0 ([#1967](https://github.com/monetr/monetr/issues/1967)) ([dd00def](https://github.com/monetr/monetr/commit/dd00def50dbb29fa69f77e2f0e19712105742a22))
* **ui:** update dependency tailwindcss to v3.4.13 ([#1973](https://github.com/monetr/monetr/issues/1973)) ([482494e](https://github.com/monetr/monetr/commit/482494e56352c103d8a72aa2ea04b20d906a5357))


### Bug Fixes

* **api:** Make sure Plaid request ID is included in logging ([94739b9](https://github.com/monetr/monetr/commit/94739b9116fec6ba5831920eaedb685faaa42084))
* **build:** Remove unused steps ([960c73a](https://github.com/monetr/monetr/commit/960c73a9e8e11c2e680e2322a2505cf22eecc719))


### Miscellaneous

* Cleaning up old deployment files ([7fb8a64](https://github.com/monetr/monetr/commit/7fb8a64d121928a917edea619e3db2e37b2164e0))
* **ui:** Tweak mock query client ([68f2993](https://github.com/monetr/monetr/commit/68f299355c9e3cdb9d249c21ea0e77f017d7f21b))

## [0.18.7](https://github.com/monetr/monetr/compare/v0.18.6...v0.18.7) (2024-09-23)


### Dependencies

* **api:** update module golang.org/x/crypto to v0.27.0 ([#1968](https://github.com/monetr/monetr/issues/1968)) ([b083344](https://github.com/monetr/monetr/commit/b083344b484ff70b11f7326c387edb77ddcb2010))

## [0.18.6](https://github.com/monetr/monetr/compare/v0.18.5...v0.18.6) (2024-09-23)


### Features

* **ci:** Fancier deployment scripts ([412290e](https://github.com/monetr/monetr/commit/412290e42435d0cf083b62713f7a231407d3ea31))
* **deploy:** Use new deployment process ([c4b2c0d](https://github.com/monetr/monetr/commit/c4b2c0d8c80f9e04a2cf024d9970abf9accf0830))
* **docs:** Adding documentation on user passwords ([08d5093](https://github.com/monetr/monetr/commit/08d50933228cde3c20f0ee81b5691cc3b7ad6ad0))


### Dependencies

* **api:** update module github.com/aws/aws-sdk-go to v1.55.5 ([#1959](https://github.com/monetr/monetr/issues/1959)) ([8699cac](https://github.com/monetr/monetr/commit/8699cacb6d5f659201a46fee1fcec5edcd8c4dea))
* **ui:** update dependency @types/react to v18.3.8 ([#1947](https://github.com/monetr/monetr/issues/1947)) ([33124fd](https://github.com/monetr/monetr/commit/33124fd08e6dc4f4cdfa75c6f96ca1c22942737d))
* **ui:** update dependency eslint to v8.57.1 ([#1955](https://github.com/monetr/monetr/issues/1955)) ([618d0b2](https://github.com/monetr/monetr/commit/618d0b25eff0dab00f5f0deacc1a018b64fb9741))
* **ui:** update dependency lucide-react to v0.445.0 ([#1961](https://github.com/monetr/monetr/issues/1961)) ([bce4f82](https://github.com/monetr/monetr/commit/bce4f82c04515a2c6441e27c1e6930b1313b2790))
* **ui:** update dependency next to v14.2.13 ([#1932](https://github.com/monetr/monetr/issues/1932)) ([08d6f1e](https://github.com/monetr/monetr/commit/08d6f1ef9e250b8c098ca468b18dedb760cb47ca))
* **ui:** update dependency postcss to v8.4.47 ([#1956](https://github.com/monetr/monetr/issues/1956)) ([92403fa](https://github.com/monetr/monetr/commit/92403fa2ec2442fbfceafefef07a655c7d93d9c5))
* **ui:** update dependency react-plaid-link to v3.6.0 ([#1962](https://github.com/monetr/monetr/issues/1962)) ([477219a](https://github.com/monetr/monetr/commit/477219a1dce4b537fedc2c480b70a4be370825c1))
* **ui:** update dependency react-router-dom to v6.26.2 ([#1963](https://github.com/monetr/monetr/issues/1963)) ([7c49d5d](https://github.com/monetr/monetr/commit/7c49d5de07279005ca03e95e6694a3bc2bda1a97))
* **ui:** update dependency react-select to v5.8.1 ([#1957](https://github.com/monetr/monetr/issues/1957)) ([f2dbb1f](https://github.com/monetr/monetr/commit/f2dbb1faa2100ac41e076b32a2a95883a076c657))
* **ui:** update dependency tailwind-merge to v1.14.0 ([#1964](https://github.com/monetr/monetr/issues/1964)) ([0673ed1](https://github.com/monetr/monetr/commit/0673ed1f5a936144d2be404b662e00d375585854))
* **ui:** update dependency tailwindcss to v3.4.12 ([#1958](https://github.com/monetr/monetr/issues/1958)) ([5fe3fd1](https://github.com/monetr/monetr/commit/5fe3fd1d7b84d3a036f6864a79ddc32a4dc6db05))
* **ui:** update dependency zustand to v4.5.5 ([#1965](https://github.com/monetr/monetr/issues/1965)) ([046f006](https://github.com/monetr/monetr/commit/046f00628240499087eee45ac00ff4b383607ccd))


### Bug Fixes

* **build:** More tweaks to deployments ([023c2b4](https://github.com/monetr/monetr/commit/023c2b495ed28bd995eec12589d38d941d247085))
* **build:** Removing unused deploy scripts ([1d1de06](https://github.com/monetr/monetr/commit/1d1de060e2d7758657cfbfb36829c2ea85e503d7))
* **deploy:** Tweak gitlab deployment settings ([7c58cbe](https://github.com/monetr/monetr/commit/7c58cbe0fc5d18f4ae8eb902e0bbf78c0cb8f3c8))
* **test:** Adding timeout to interface tests ([d8fa840](https://github.com/monetr/monetr/commit/d8fa840a59565ec4be0c2bd34fbf59e9fa7baf6c))
* **ui:** Cleaning up unused dependencies ([165d3fc](https://github.com/monetr/monetr/commit/165d3fcf2c239c31978d63e45c33530c0ff2006b))


### Miscellaneous

* **build:** Environments are not transient ([7efb6d4](https://github.com/monetr/monetr/commit/7efb6d4a1882b02795be930807562da6237a1c62))
* Removing gitlab ci ([e2fc2fe](https://github.com/monetr/monetr/commit/e2fc2fe722cda6674744af55e63da325eaf83439))
* Tweak how deployments are created ([665d457](https://github.com/monetr/monetr/commit/665d457b38a6c4510e6cc317d28c3f79bf72067d))

## [0.18.5](https://github.com/monetr/monetr/compare/v0.18.4...v0.18.5) (2024-09-22)


### Features

* **ui:** Adding basic forecasting details to funding view. ([09e8734](https://github.com/monetr/monetr/commit/09e87344bb1d1e0a3e0ce4ddc4d47c274882e4ce)), closes [#1698](https://github.com/monetr/monetr/issues/1698)
* **ui:** Adding support for TOTP in the interface ([#1949](https://github.com/monetr/monetr/issues/1949)) ([ec6eff8](https://github.com/monetr/monetr/commit/ec6eff85d8941dec82bcdba0c1fef8ba4d1f05a7))


### Bug Fixes

* **docs:** Updating local development docs ([71b0959](https://github.com/monetr/monetr/commit/71b095978b438037a7d818f23cbeef5ddd91339d))

## [0.18.4](https://github.com/monetr/monetr/compare/v0.18.3...v0.18.4) (2024-09-22)


### Features

* **ui:** Adding ViewManager ([047690b](https://github.com/monetr/monetr/commit/047690b7e54a60c21856746ba602f7d1a3c3cf93))
* **ui:** Cleaning up UI components, fixing inconsistent spacing ([c034405](https://github.com/monetr/monetr/commit/c034405a36f380319e5872588ea21e5b0900d54c))
* **ui:** Show full last updated card on mobile ([1d4c94b](https://github.com/monetr/monetr/commit/1d4c94bd1438455b0d04398d1288e86a6d10a5f7))


### Bug Fixes

* **ui:** Fix mobile scrollbar rendering oddly ([f38855d](https://github.com/monetr/monetr/commit/f38855da9b0e0f8d569ccee60df5d0d1e04771b7)), closes [#1517](https://github.com/monetr/monetr/issues/1517)
* **ui:** Fixed bad UI references ([e0bf1b0](https://github.com/monetr/monetr/commit/e0bf1b0621fbe1d0151b7d9b5acf72cbd0e79ff1))

## [0.18.3](https://github.com/monetr/monetr/compare/v0.18.2...v0.18.3) (2024-09-21)


### Features

* **api:** Improve request logging ([350117c](https://github.com/monetr/monetr/commit/350117c40d13059865f139acea5e42b62f39e0a5))


### Dependencies

* **api:** update module github.com/prometheus/client_golang to v1.20.4 ([#1946](https://github.com/monetr/monetr/issues/1946)) ([0e978ee](https://github.com/monetr/monetr/commit/0e978ee2ba05d630b67ac1325701ae5205b68a17))


### Bug Fixes

* **api:** Reduce log noise. ([4ac4d21](https://github.com/monetr/monetr/commit/4ac4d21d1d031c335cf3d4276b48b118634e0508))

## [0.18.2](https://github.com/monetr/monetr/compare/v0.18.1...v0.18.2) (2024-09-21)


### Features

* **billing:** Reconcile subscriptions periodically ([#1933](https://github.com/monetr/monetr/issues/1933)) ([1d5a9ac](https://github.com/monetr/monetr/commit/1d5a9acd1ada3f402b6e3612825474a5f1d252de))
* Don't deploy to the old production environment anymore ([49375ac](https://github.com/monetr/monetr/commit/49375ac6a066dfc70aaefa3cbdfc914dfa33f219))


### Dependencies

* **api:** update module github.com/getsentry/sentry-go to v0.29.0 ([#1940](https://github.com/monetr/monetr/issues/1940)) ([9d8316f](https://github.com/monetr/monetr/commit/9d8316f17c569b58236a583e1e632ade79a2b4e3))
* **api:** update module github.com/hashicorp/vault/api to v1.15.0 ([#1942](https://github.com/monetr/monetr/issues/1942)) ([0d093de](https://github.com/monetr/monetr/commit/0d093de4ce27f8aae1e13e3fd13ac5f74bfd9cd9))
* **api:** update module github.com/mileusna/useragent to v1.3.5 ([#1941](https://github.com/monetr/monetr/issues/1941)) ([2eefb6f](https://github.com/monetr/monetr/commit/2eefb6fab219468aafdab6795692e755614ade80))
* **ui:** update dependency eslint-plugin-unused-imports to v3.2.0 ([#1915](https://github.com/monetr/monetr/issues/1915)) ([8b33fd8](https://github.com/monetr/monetr/commit/8b33fd806c7e5adddc3a19d1af4c6da00e40e328))
* **ui:** update dependency next to v14.2.10 [security] ([#1938](https://github.com/monetr/monetr/issues/1938)) ([3351c52](https://github.com/monetr/monetr/commit/3351c5239e8f93295dbac90d265a23158852d15d))
* **ui:** update dependency path-to-regexp to v6.3.0 [security] ([#1935](https://github.com/monetr/monetr/issues/1935)) ([d078f96](https://github.com/monetr/monetr/commit/d078f964bc07ee2ffe859091826a563edbe1d029))
* **ui:** update dependency react-number-format to v5.4.2 ([#1929](https://github.com/monetr/monetr/issues/1929)) ([3b2f7f6](https://github.com/monetr/monetr/commit/3b2f7f619ac74a05af0e30db1f4bb2778d4a1ee7))
* **ui:** update sentry-javascript monorepo to v8.30.0 ([#1944](https://github.com/monetr/monetr/issues/1944)) ([f99eb46](https://github.com/monetr/monetr/commit/f99eb463f81c45ec199bb9c22ff250b79c5b977c))


### Bug Fixes

* **api:** Fixed noisy healthcheck logs. ([757b496](https://github.com/monetr/monetr/commit/757b49684973e627bcb7db5b90a28aa41cc221e4)), closes [#1939](https://github.com/monetr/monetr/issues/1939)

## [0.18.1](https://github.com/monetr/monetr/compare/v0.18.0...v0.18.1) (2024-09-05)


### Features

* **ui:** Adding legal documents to about screen ([ec76d6d](https://github.com/monetr/monetr/commit/ec76d6d9b3793b79541e3932c7d0c4d0a1284752)), closes [#1030](https://github.com/monetr/monetr/issues/1030)


### Dependencies

* **api:** update module google.golang.org/api to v0.196.0 ([#1923](https://github.com/monetr/monetr/issues/1923)) ([ea2271b](https://github.com/monetr/monetr/commit/ea2271b039fc5fcfaa4baf55bebdd47118ec3127))
* **ui:** update dependency happy-dom to v14.12.3 ([#1916](https://github.com/monetr/monetr/issues/1916)) ([548f3d2](https://github.com/monetr/monetr/commit/548f3d29c9868f8f0746050cfd88364435a912c3))
* **ui:** update dependency lucide-react to v0.438.0 ([#1919](https://github.com/monetr/monetr/issues/1919)) ([b024f2f](https://github.com/monetr/monetr/commit/b024f2f54334a919c720a38e55c4f79f642a7966))
* **ui:** update dependency ramda to v0.30.1 ([#1925](https://github.com/monetr/monetr/issues/1925)) ([6a619b0](https://github.com/monetr/monetr/commit/6a619b01c041db54742406dcc1c3143e91d3fbbc))
* **ui:** update dependency react-infinite-scroll-hook to v4.1.1 ([#1928](https://github.com/monetr/monetr/issues/1928)) ([9099410](https://github.com/monetr/monetr/commit/9099410ca7133ac6e770a157ddb3bd7f3e9336fa))


### Bug Fixes

* **build:** Fixing github action artifact handling ([1c91262](https://github.com/monetr/monetr/commit/1c912622832087019491d0b84922537bf31ee52d))
* **docs:** Updating readme local dev docs link ([08b353d](https://github.com/monetr/monetr/commit/08b353dcb4754a3f6729b99fc6a306277781f2f2))
* **sentry:** Fixed version mismatching in sentry ([a756df0](https://github.com/monetr/monetr/commit/a756df0f1b4e6cd0a372b8fc684c2f0adb692050))
* **test:** Adding additional multifactor test ([0df26b2](https://github.com/monetr/monetr/commit/0df26b23d0b125dde1d7648a239d062c12f98bd1))
* **ui:** Don't allow pull to refresh in modals ([dfbfbd4](https://github.com/monetr/monetr/commit/dfbfbd403caac3e27290ccd0a8f95a8ca91f16b6))
* **ui:** Fixed pull to refresh triggering on scrolling up ([ec256a9](https://github.com/monetr/monetr/commit/ec256a914d70e6c4d2a535e6b1ba6412c0890fac))
* **upload:** Always clean up transaction uploads ([8ced569](https://github.com/monetr/monetr/commit/8ced5699eba185b330f737b3bf01acaeb6d229b9)), closes [#1930](https://github.com/monetr/monetr/issues/1930)


### Miscellaneous

* **deps:** bump actions/download-artifact in /.github/workflows ([#1926](https://github.com/monetr/monetr/issues/1926)) ([6754b6a](https://github.com/monetr/monetr/commit/6754b6a621317dff1d4baba2b8496c29f2e9fba1))
* **docs:** Tweaking terms & conditions typo ([068c924](https://github.com/monetr/monetr/commit/068c924f390b1623755705196af68ff5031b95d7))

## [0.18.0](https://github.com/monetr/monetr/compare/v0.17.20...v0.18.0) (2024-09-03)


### ⚠ BREAKING CHANGES

* **api:** Reimplementing TOTP supporrt

### Features

* **api:** Reimplementing TOTP supporrt ([632dbea](https://github.com/monetr/monetr/commit/632dbea6a2f00a8f1eb6b987122c8de5bb2c3e4e))
* Improve webhook logging for Plaid ([ad74a87](https://github.com/monetr/monetr/commit/ad74a87488b3dd0fff9fcf8eaaf60564e21ee844))
* **plaid:** Adding handling for additional Plaid webhooks ([33823fb](https://github.com/monetr/monetr/commit/33823fbf53e724234f98c0a94faa74b1d3b1a56c))
* **ui:** Adding pull to refresh support on PWA. ([4880ca2](https://github.com/monetr/monetr/commit/4880ca2c7fec6ee4a625f57c6e82454f1f345f03)), closes [#1539](https://github.com/monetr/monetr/issues/1539)


### Dependencies

* **api:** update google.golang.org/genproto digest to 7e3bb23 ([#1908](https://github.com/monetr/monetr/issues/1908)) ([086bd04](https://github.com/monetr/monetr/commit/086bd0400c48f0d02d1f76f42037b8570e409a60))
* **api:** update module github.com/prometheus/client_golang to v1.20.2 ([#1806](https://github.com/monetr/monetr/issues/1806)) ([da575ed](https://github.com/monetr/monetr/commit/da575ed14b4155c6b1f97732e2efa9b2ba89230f))
* **api:** update module github.com/wneessen/go-mail to v0.4.4 ([#1909](https://github.com/monetr/monetr/issues/1909)) ([1ca4765](https://github.com/monetr/monetr/commit/1ca4765c3fbd22c3066b1541252a177f1493f262))
* **api:** update module google.golang.org/api to v0.195.0 ([#1812](https://github.com/monetr/monetr/issues/1812)) ([49971fa](https://github.com/monetr/monetr/commit/49971fa57bdc1d8dd595ce7fb52e85e7c325dcad))
* **renovate:** update jamesives/github-pages-deploy-action action to v4.6.4 ([#1904](https://github.com/monetr/monetr/issues/1904)) ([ccb23e2](https://github.com/monetr/monetr/commit/ccb23e267ff161d0ec8a32ee29a21b701c4f21e1))
* **ui:** update dependency @fontsource-variable/inter to v5.0.20 ([#1826](https://github.com/monetr/monetr/issues/1826)) ([fbe2003](https://github.com/monetr/monetr/commit/fbe2003567e65a060b914d4236db2ca6517d17e2))
* **ui:** update dependency @react-email/components to v0.0.25 ([#1905](https://github.com/monetr/monetr/issues/1905)) ([c177db7](https://github.com/monetr/monetr/commit/c177db7d7cc81979623bd02cbd2a3f46ea48cfe8))
* **ui:** update dependency @types/node to v20.16.3 ([#1893](https://github.com/monetr/monetr/issues/1893)) ([521ee85](https://github.com/monetr/monetr/commit/521ee85a5ac458d671732499cd594f70216edb74))
* **ui:** update dependency @types/react to v18.3.5 ([#1906](https://github.com/monetr/monetr/issues/1906)) ([825b5dd](https://github.com/monetr/monetr/commit/825b5dd7bccdb56936545f827323e6359efa6a9c))
* **ui:** update dependency axios to v1.7.7 ([#1910](https://github.com/monetr/monetr/issues/1910)) ([ebf704b](https://github.com/monetr/monetr/commit/ebf704b6821b207991c52ef0655af7953bc4cbdd))
* **ui:** update dependency eslint-plugin-import to v2.30.0 ([#1913](https://github.com/monetr/monetr/issues/1913)) ([1715778](https://github.com/monetr/monetr/commit/1715778ff1643fe8230fa1b391a181a01e5a35ea))
* **ui:** update dependency eslint-plugin-react to v7.35.1 ([#1895](https://github.com/monetr/monetr/issues/1895)) ([add2295](https://github.com/monetr/monetr/commit/add2295f768d44fcf721f21834e7bb2f362ee3ad))
* **ui:** update dependency eslint-plugin-storybook to v0.8.0 ([#1896](https://github.com/monetr/monetr/issues/1896)) ([ad2ec32](https://github.com/monetr/monetr/commit/ad2ec3237989caa485e56999c07249baf883897c))
* **ui:** update dependency eslint-plugin-testing-library to v5.11.1 ([#1914](https://github.com/monetr/monetr/issues/1914)) ([6a84758](https://github.com/monetr/monetr/commit/6a847581def521e8a1dfea51960c3d8ca9f36efc))
* **ui:** update dependency postcss to v8.4.44 ([#1911](https://github.com/monetr/monetr/issues/1911)) ([767a50c](https://github.com/monetr/monetr/commit/767a50cf0c04c6ab6aa532f4c5b15a6489d82587))
* **ui:** update dependency tailwindcss to v3.4.10 ([#1912](https://github.com/monetr/monetr/issues/1912)) ([289a0ff](https://github.com/monetr/monetr/commit/289a0ff0eac326eb8ad2ae3276511658bd2461f4))


### Bug Fixes

* **ci:** Fix code coverage not being reported ([34a19e3](https://github.com/monetr/monetr/commit/34a19e37d3488f2c6fd7685a61e5a094c160b9cc)), closes [#1898](https://github.com/monetr/monetr/issues/1898)
* **plaid:** Fix duplicate syncing with Plaid. ([dc392fc](https://github.com/monetr/monetr/commit/dc392fce9b1eda86db3cb113e86787b9040fba27)), closes [#1810](https://github.com/monetr/monetr/issues/1810)
* **plaid:** Improve transaction clustering for Plaid syncs ([19e75e9](https://github.com/monetr/monetr/commit/19e75e9ea1062d5fef92afeed4c7f72162589993)), closes [#1714](https://github.com/monetr/monetr/issues/1714)
* **sync:** Tweaking how periodic syncs are marked. ([69f280d](https://github.com/monetr/monetr/commit/69f280dc9ec97d78bf1d65c4e64a2176b7577d09))
* Tweaked min4 deployment ([5d871ce](https://github.com/monetr/monetr/commit/5d871ce13da17728e9279771b0a32e5221142f22))
* **ui:** Fix pull to refresh icon showing incorrectly on some screens ([0b67cd1](https://github.com/monetr/monetr/commit/0b67cd16c2a978dd594f997e2d85af5a38b6d6a5))
* **ui:** Fix wrong classname for pull to refresh ([82b4c97](https://github.com/monetr/monetr/commit/82b4c97c2898f3a5cef6a14a2f673d3192431087))


### Miscellaneous

* release 0.18.0 ([51c4d1e](https://github.com/monetr/monetr/commit/51c4d1e0295a7bdd7cc4c24d412445b5e5a009a8))
* **server:** General logging and command cleanup ([9f3b3c4](https://github.com/monetr/monetr/commit/9f3b3c4f151c0df398667d5c1084d44089037dd4))
* Tweaking min4 ([2121bac](https://github.com/monetr/monetr/commit/2121bac15e4e8c2e6c2d26b9dd2a6e6c0c754068))

## [0.17.20](https://github.com/monetr/monetr/compare/v0.17.19...v0.17.20) (2024-09-02)


### Features

* **cmd:** Adding KMS features, min4 deployment tweaks ([cfffec1](https://github.com/monetr/monetr/commit/cfffec1be20f1999241dc72bdf7dcb31502e121d))


### Bug Fixes

* **chart:** Tweak min4 deployment ([5eefe36](https://github.com/monetr/monetr/commit/5eefe361e76e565d1c3f72de18656dab75e8bdcd))

## [0.17.19](https://github.com/monetr/monetr/compare/v0.17.18...v0.17.19) (2024-09-01)


### Features

* **server:** Tweaking vault and adding TLS support ([87cd0a9](https://github.com/monetr/monetr/commit/87cd0a96f8ab3f45b1618361850e6792669e9e45))

## [0.17.18](https://github.com/monetr/monetr/compare/v0.17.17...v0.17.18) (2024-09-01)


### Bug Fixes

* **min4:** Tweaking for new production environment ([698e3db](https://github.com/monetr/monetr/commit/698e3dbafd7b711ca2170868c2704c35d5499adf)), closes [#1899](https://github.com/monetr/monetr/issues/1899)

## [0.17.17](https://github.com/monetr/monetr/compare/v0.17.16...v0.17.17) (2024-08-31)


### Features

* **cache:** Tweaked default cache period for UI assets ([489af6e](https://github.com/monetr/monetr/commit/489af6ef1395ee1ae76735dd07e078c4244e2add))
* **docs:** Re-add live preview of app ([4dd526f](https://github.com/monetr/monetr/commit/4dd526f14d535789da080d34c13736773ccc5a2f))
* **test:** Produce a JUnit XML file for all tests. ([d9df0b0](https://github.com/monetr/monetr/commit/d9df0b00c0d535bd0a6309048362675323d7e0b0))


### Bug Fixes

* **test:** Fix tests I broke ([7ac8c09](https://github.com/monetr/monetr/commit/7ac8c097a285fbfe0e550d2fb4ad4981feaf8cee))


### Miscellaneous

* **docs:** Updated readme ([eced51e](https://github.com/monetr/monetr/commit/eced51e798e31a9a4bae05ed8a25c153cb96a853))

## [0.17.16](https://github.com/monetr/monetr/compare/v0.17.15...v0.17.16) (2024-08-28)


### Features

* **log:** Significantly improve logging for background jobs ([0fcf81a](https://github.com/monetr/monetr/commit/0fcf81ad796575cb9af168a20e0cc211acc4d96d))


### Dependencies

* **ui:** Require node 18 as a minimum version ([6f9cf65](https://github.com/monetr/monetr/commit/6f9cf65ae967c5bbc6e31ff842541ef4f849d13d))
* **ui:** update dependency @react-email/components to v0.0.23 ([#1885](https://github.com/monetr/monetr/issues/1885)) ([2a09c50](https://github.com/monetr/monetr/commit/2a09c50ea647e9adcacc399458210188a6f17cd8))
* **ui:** update dependency @testing-library/jest-dom to v6.5.0 ([#1892](https://github.com/monetr/monetr/issues/1892)) ([33da180](https://github.com/monetr/monetr/commit/33da1803de0549d9b64413bda78c8b9dc8686d3f))
* **ui:** update dependency @types/react to v18.3.4 ([#1887](https://github.com/monetr/monetr/issues/1887)) ([6b5187d](https://github.com/monetr/monetr/commit/6b5187d46f52a7217ab2d7a0fb83881afc58ad49))
* **ui:** update dependency axios to v1.7.5 ([#1888](https://github.com/monetr/monetr/issues/1888)) ([aab542b](https://github.com/monetr/monetr/commit/aab542b5ce7e57830920ef508848d72d52e863ec))
* **ui:** update dependency bun to v1.1.26 ([#1889](https://github.com/monetr/monetr/issues/1889)) ([4de8434](https://github.com/monetr/monetr/commit/4de8434d49711122b49d70a9191018a0553747b8))
* **ui:** update dependency eslint to v8.57.0 ([#1876](https://github.com/monetr/monetr/issues/1876)) ([3c83ee1](https://github.com/monetr/monetr/commit/3c83ee1d965ab037570446138088b6df83c3d23e))
* **ui:** update dependency eslint-plugin-import to v2.29.1 ([#1877](https://github.com/monetr/monetr/issues/1877)) ([11b3795](https://github.com/monetr/monetr/commit/11b379568419ca415e6bc4b5bb616a19204c4d30))
* **ui:** update dependency next to v14.2.7 ([#1890](https://github.com/monetr/monetr/issues/1890)) ([2fd6823](https://github.com/monetr/monetr/commit/2fd6823d597c247240359d3bfb92bf46cd9f7908))
* **ui:** update dependency rrule to v2.8.1 ([#1875](https://github.com/monetr/monetr/issues/1875)) ([7a2417d](https://github.com/monetr/monetr/commit/7a2417dbf02d9063af1983f9ebe02361ea847550))
* **ui:** update dependency tailwindcss to v3.4.10 ([#1891](https://github.com/monetr/monetr/issues/1891)) ([29fb1d5](https://github.com/monetr/monetr/commit/29fb1d5909499119a3e8f9669e53c84d78a0088d))


### Bug Fixes

* **container:** Improving containerfile ([f69adc0](https://github.com/monetr/monetr/commit/f69adc0c66ebf40ff5d38e8e5d428c533ab9cb27))
* **http:** Tweaking round tripper for golang ([1ec0b2a](https://github.com/monetr/monetr/commit/1ec0b2ac7e5e2a46b2043e95eed7bc1e726dd1da))


### Miscellaneous

* **dev:** Improve clean command ([2429a24](https://github.com/monetr/monetr/commit/2429a24f05751d3cfe8b51546e2e8df383972239))

## [0.17.15](https://github.com/monetr/monetr/compare/v0.17.14...v0.17.15) (2024-08-24)


### Dependencies

* **sentry:** Upgrading the lates sentry JS SDK. ([8d11d7f](https://github.com/monetr/monetr/commit/8d11d7f8c3b1d65df01c2e994b22999da2454cbe))


### Miscellaneous

* Reduce frontend sample rate ([a8a814b](https://github.com/monetr/monetr/commit/a8a814ba9a2139e5855ca47604d30eafb91667ee))

## [0.17.14](https://github.com/monetr/monetr/compare/v0.17.13...v0.17.14) (2024-08-23)


### Features

* **build:** Icons are no longer a submodule ([2e9d2b4](https://github.com/monetr/monetr/commit/2e9d2b4edfadf356ff766b72e2ba5b9cda16f4e3))
* **build:** No more git submodules :tada: ([99498fc](https://github.com/monetr/monetr/commit/99498fc25820a4ac1c1a753e746a37bd89d3fcd2))
* **deploy:** Adding basic vault params for min4 ([10b896f](https://github.com/monetr/monetr/commit/10b896fb6c174476754fa8891c9246f9a5201a5d))
* **sync:** Improve syncing marking accounts as inactive ([08d644d](https://github.com/monetr/monetr/commit/08d644d224d016f5651f53856e2546b1d422260c))


### Dependencies

* **api:** update module golang.org/x/crypto to v0.26.0 ([#1872](https://github.com/monetr/monetr/issues/1872)) ([048e1a9](https://github.com/monetr/monetr/commit/048e1a925c1a9579217c2b6f838aef882768e087))
* **api:** update module golang.org/x/net to v0.28.0 ([#1873](https://github.com/monetr/monetr/issues/1873)) ([97e486b](https://github.com/monetr/monetr/commit/97e486bb4703200cc30d0aaa68d595e03c1c42fb))
* **ui:** update dependency @storybook/testing-library to v0.2.2 ([#1860](https://github.com/monetr/monetr/issues/1860)) ([90bef91](https://github.com/monetr/monetr/commit/90bef91f2bcf7146bb09949c91560b749515f019))
* **ui:** update dependency @types/node to v20.14.15 ([#1864](https://github.com/monetr/monetr/issues/1864)) ([70b4843](https://github.com/monetr/monetr/commit/70b48430272a1ba62cab81827f7eb37681a2d2a3))
* **ui:** update dependency axios to v1.7.3 ([#1874](https://github.com/monetr/monetr/issues/1874)) ([68adf0a](https://github.com/monetr/monetr/commit/68adf0a816bb6b9d08c1952265d88661f52b835b))
* **ui:** update dependency axios to v1.7.4 [security] ([#1878](https://github.com/monetr/monetr/issues/1878)) ([0c5908b](https://github.com/monetr/monetr/commit/0c5908b55967d4e399ea5e32e36db2754b3f0f0d))
* **ui:** update dependency cheerio to v1.0.0 ([#1869](https://github.com/monetr/monetr/issues/1869)) ([e49b535](https://github.com/monetr/monetr/commit/e49b5350ef500ad3113573ee41197ce2b398dcb7))
* **ui:** update dependency lucide-react to v0.427.0 ([#1879](https://github.com/monetr/monetr/issues/1879)) ([ce80bc4](https://github.com/monetr/monetr/commit/ce80bc4a1a44c6c4523af84f83534e91cf229890))
* **ui:** update dependency react-day-picker to v8.10.1 ([#1880](https://github.com/monetr/monetr/issues/1880)) ([57e6dd9](https://github.com/monetr/monetr/commit/57e6dd93113d013011aad6f1539f418e02fd9565))
* **ui:** update dependency react-select to v5.8.0 ([#1881](https://github.com/monetr/monetr/issues/1881)) ([d8668b0](https://github.com/monetr/monetr/commit/d8668b02a25b8dbf4f6d31af4f11c44e933de747))
* **ui:** update dependency tailwindcss to v3.4.9 ([#1871](https://github.com/monetr/monetr/issues/1871)) ([79d682b](https://github.com/monetr/monetr/commit/79d682b66832e73a0f14464149dada7233e40423))


### Bug Fixes

* **api:** Removing unused sentry api ([eba662c](https://github.com/monetr/monetr/commit/eba662ce183e236d41a45dc63a6bdf14896e4beb))
* **deploy:** Tweaking min4 deployment options ([c920bbf](https://github.com/monetr/monetr/commit/c920bbf4ed236d3270b95ad1197c18e16d3db3c7))
* **dev:** Fixing local development for documentation ([539a47a](https://github.com/monetr/monetr/commit/539a47a85b82a5bb67fe1cb872b5423ab8be25fa)), closes [#1883](https://github.com/monetr/monetr/issues/1883)
* **helm:** Fixing invalid helm chart templating ([8eac860](https://github.com/monetr/monetr/commit/8eac860b68d72b9e7ab8157afef2701ac3c2b440))
* **plaid:** Batch write plaid transactions ([308415d](https://github.com/monetr/monetr/commit/308415d2440184354391dff7c8a77a9c855a11c6)), closes [#1863](https://github.com/monetr/monetr/issues/1863)
* **ui:** Fixed issue adding plaid or manual links ([503489f](https://github.com/monetr/monetr/commit/503489fe0263c5b015cba8fb748f42a3bae1e142))


### Miscellaneous

* **deploy:** Tweaking min4 deployment ([bc30967](https://github.com/monetr/monetr/commit/bc3096727099e4dbc2f4c41d479e0141e51ed89f))
* Tweak logging settings for min4. ([978434e](https://github.com/monetr/monetr/commit/978434e6a6b06530bd1c378c6f045fed654fe58a))
* Tweaking min4 values ([7f3f46b](https://github.com/monetr/monetr/commit/7f3f46bb10dc072bae3033d3bcf31a8aa50c0828))

## [0.17.13](https://github.com/monetr/monetr/compare/v0.17.12...v0.17.13) (2024-08-13)


### Features

* **api:** Improving sentry traces. ([5893c89](https://github.com/monetr/monetr/commit/5893c897333dd72fe2d8a0976f010f4fa71668c7))
* **cmd:** Adding command to remove a link manually. ([d96ae49](https://github.com/monetr/monetr/commit/d96ae49a94c0d6483ef4446ea57106335eef6361))
* **dev:** Migrate away from mailhog, instead use mailpit ([68febcd](https://github.com/monetr/monetr/commit/68febcd68261615b96d1c50f320025ed8adea849))
* **plaid:** Improving sentry data in plaid code ([a78b68d](https://github.com/monetr/monetr/commit/a78b68d0381612e86f011b00de83ab8f673bdbf6))
* **sentry:** Improve caching sentry reporting ([691beb7](https://github.com/monetr/monetr/commit/691beb7d670269881ad3b3e411efa799a9193227))
* **sentry:** Improving sentry job queue reporting ([5935bb9](https://github.com/monetr/monetr/commit/5935bb99a3442ac270f6f00d94ffaab544e192a2))
* **sentry:** More sentry improvements ([910ba28](https://github.com/monetr/monetr/commit/910ba280a4fe8ed5e3051a2906f09d4dc6d48178))
* **ui:** Migrating UI tests to use bun instead. ([#1716](https://github.com/monetr/monetr/issues/1716)) ([0d1bd23](https://github.com/monetr/monetr/commit/0d1bd238232b4214b041ca7fdfaf270250836de9))


### Dependencies

* **api:** update module aidanwoods.dev/go-paseto to v1.5.2 ([#1867](https://github.com/monetr/monetr/issues/1867)) ([ebf3ddb](https://github.com/monetr/monetr/commit/ebf3ddbf87160863bab56b5c75695cb1c8c13267))
* **api:** update module cloud.google.com/go/storage to v1.43.0 ([#1803](https://github.com/monetr/monetr/issues/1803)) ([c884ba1](https://github.com/monetr/monetr/commit/c884ba1ba3f5dd2574338135fa044808e2697878))
* **api:** update module golang.org/x/crypto to v0.25.0 ([#1846](https://github.com/monetr/monetr/issues/1846)) ([a6ad63b](https://github.com/monetr/monetr/commit/a6ad63bc8652466f2819e112b324748f22d78dde))
* **api:** update module golang.org/x/net to v0.27.0 ([#1858](https://github.com/monetr/monetr/issues/1858)) ([c5ad1b2](https://github.com/monetr/monetr/commit/c5ad1b26bd0becd6b227a0c21bbe0e44b0a716b5))
* **renovate:** update jamesives/github-pages-deploy-action action to v4.6.3 ([#1844](https://github.com/monetr/monetr/issues/1844)) ([7a61da5](https://github.com/monetr/monetr/commit/7a61da5a11d87cb0358749fd7238f0bfd5b2f27f))
* **ui:** update dependency @happy-dom/global-registrator to v14.12.3 ([#1859](https://github.com/monetr/monetr/issues/1859)) ([1f08fc5](https://github.com/monetr/monetr/commit/1f08fc5d32f60ed78f628e826a9a43404a39f7e0))
* **ui:** update dependency @react-email/components to v0.0.22 ([#1849](https://github.com/monetr/monetr/issues/1849)) ([4d0eb18](https://github.com/monetr/monetr/commit/4d0eb181ef350ed0116d6ea51b5e0e8b84a5fe29))
* **ui:** update dependency @tanstack/react-query to v4.36.1 ([#1861](https://github.com/monetr/monetr/issues/1861)) ([b7315e4](https://github.com/monetr/monetr/commit/b7315e40bb09dd6d769bca785fa14a4671d8b437))
* **ui:** update dependency autoprefixer to v10.4.20 ([#1851](https://github.com/monetr/monetr/issues/1851)) ([9bc8eb1](https://github.com/monetr/monetr/commit/9bc8eb151e2f0a88687d34aa128dae7b17979bb2))
* **ui:** update dependency bun to v1.1.21 ([#1852](https://github.com/monetr/monetr/issues/1852)) ([e642c47](https://github.com/monetr/monetr/commit/e642c47cfccf4ce3359f8a08ec709506de38dd3b))
* **ui:** update dependency bun to v1.1.22 ([#1868](https://github.com/monetr/monetr/issues/1868)) ([be5f33f](https://github.com/monetr/monetr/commit/be5f33f998b503369c5931bd80ddd49443a6325e))
* **ui:** update dependency postcss to v8.4.40 ([#1854](https://github.com/monetr/monetr/issues/1854)) ([d8fae50](https://github.com/monetr/monetr/commit/d8fae505ee92ae5e76dc046d8bca28ea7034479a))
* **ui:** update dependency postcss to v8.4.41 ([#1862](https://github.com/monetr/monetr/issues/1862)) ([1905bc6](https://github.com/monetr/monetr/commit/1905bc61e13a52c965cbf2187bfddf4528cd6f1e))
* **ui:** update dependency react-email to v2.1.6 ([#1855](https://github.com/monetr/monetr/issues/1855)) ([97c5a76](https://github.com/monetr/monetr/commit/97c5a76e95952ae7cdb04866d0cdf724b5c62983))
* **ui:** update dependency tailwindcss to v3.4.6 ([#1845](https://github.com/monetr/monetr/issues/1845)) ([acd22c7](https://github.com/monetr/monetr/commit/acd22c7ef87f654a17a8f9f24cad9c252b846209))
* **ui:** update dependency tailwindcss to v3.4.7 ([#1856](https://github.com/monetr/monetr/issues/1856)) ([d655147](https://github.com/monetr/monetr/commit/d65514700f566621d34d117a0d3e4e7587499cf0))
* **ui:** update testing-library monorepo ([#1857](https://github.com/monetr/monetr/issues/1857)) ([fe0aec3](https://github.com/monetr/monetr/commit/fe0aec3bd17d30e3740f1947d91207b5db57f05f))


### Bug Fixes

* **cmd:** Fix refresh plaid command ([50fd21a](https://github.com/monetr/monetr/commit/50fd21ac94e0dc8c452b1249607408bf1249f73f))
* **job:** Fixed how remove link job found plaid transactions ([ce4bb8d](https://github.com/monetr/monetr/commit/ce4bb8d454c9adfbfc3ba5e159290d7a705af192))
* **plaid:** Fixed logging around plaid webhook controller ([681a63a](https://github.com/monetr/monetr/commit/681a63a145e8b3ee6a9796fe018faf9afe014aac))
* **plaid:** Fixing an issue causing duplicate plaid transactions ([#1865](https://github.com/monetr/monetr/issues/1865)) ([5043677](https://github.com/monetr/monetr/commit/5043677b1245a994b6009a86af4ee371b880df85))
* **test:** Improved speed of detecting Go tests ([6eabfde](https://github.com/monetr/monetr/commit/6eabfdee83bbd9292e41e1604c21d578663448b6))
* **test:** Use `act` from react instead of test library ([2e744da](https://github.com/monetr/monetr/commit/2e744daa0fa7d56e72542be7e941cf40debcf6b8))
* **ui:** Fix unstable QueryClient issue ([#1842](https://github.com/monetr/monetr/issues/1842)) ([b65a70a](https://github.com/monetr/monetr/commit/b65a70aa1dcc462335a06c1a6128eef42daf95d4)), closes [#1841](https://github.com/monetr/monetr/issues/1841)
* **ui:** Fixing uncontrolled path bug in UI router ([#1853](https://github.com/monetr/monetr/issues/1853)) ([3bdc910](https://github.com/monetr/monetr/commit/3bdc91093db5966e1bccaba0e3515af3b34b6b63))


### Miscellaneous

* **dev:** Adding ssh server to devcontainer ([0165fa5](https://github.com/monetr/monetr/commit/0165fa574a99116bb7251a73022d8e9294a1312b))

## [0.17.12](https://github.com/monetr/monetr/compare/v0.17.11...v0.17.12) (2024-07-15)


### Features

* **jobs:** Adding a job priority field. ([d6b0e7e](https://github.com/monetr/monetr/commit/d6b0e7ea74377af1091a6e5c8cab58a9e9223832))
* **sentry:** Get sentry span/transaction linking working ([2ac7197](https://github.com/monetr/monetr/commit/2ac7197b13ba2e590ad86d27c77369d581024a12))


### Bug Fixes

* **dev:** Fixed `tmp` directory being created for local dev ([a51e4ea](https://github.com/monetr/monetr/commit/a51e4eab457cfda7a7525980a008305f1cb6953e))
* **job:** Fixed job priority not working. ([f74216a](https://github.com/monetr/monetr/commit/f74216a4c853670b73290757dddef2cface2efe2))

## [0.17.11](https://github.com/monetr/monetr/compare/v0.17.10...v0.17.11) (2024-07-14)


### Features

* **cmd:** Adding admin command to migrate between KMS providers ([#1837](https://github.com/monetr/monetr/issues/1837)) ([9d896a3](https://github.com/monetr/monetr/commit/9d896a3b1de97df6f3437464eeffdf3168e32371))
* **devops:** Adding min4 datacenter deployment ([c27e962](https://github.com/monetr/monetr/commit/c27e962dd742950133791dcf6f0f20695943d191))
* **jobs:** Include trace ID in jobs to see parent span ([5fd85ac](https://github.com/monetr/monetr/commit/5fd85ac4e6e8263826f04a9c4935fc881d25728d))
* **sentry:** Adding more details to sentry spans ([d524a82](https://github.com/monetr/monetr/commit/d524a826c5051eec687d7c2ee5fb904dac4c017d))


### Miscellaneous

* Cleaning up cmake file for go source maps ([d5adede](https://github.com/monetr/monetr/commit/d5adede55e7f233a3b19d3cf85d3cde01c54ba7a))
* **deps:** bump google.golang.org/grpc from 1.64.0 to 1.64.1 ([#1834](https://github.com/monetr/monetr/issues/1834)) ([2826dbc](https://github.com/monetr/monetr/commit/2826dbce0c199167c17565888be9b4c98e6e60be))

## [0.17.10](https://github.com/monetr/monetr/compare/v0.17.9...v0.17.10) (2024-07-09)


### Bug Fixes

* **api:** Fix nil panic when a bad `put` is sent ([73d0976](https://github.com/monetr/monetr/commit/73d09767a42c37b0adaa2c2597b9d662d71dc424))
* **plaid:** Fixed marking account as active ([e1a8c4f](https://github.com/monetr/monetr/commit/e1a8c4f9683607a080a4bfc77cba91fc49c7d7c8))

## [0.17.9](https://github.com/monetr/monetr/compare/v0.17.8...v0.17.9) (2024-07-06)


### Features

* **csp:** Allowing reporting CSP violations to Sentry. ([#1823](https://github.com/monetr/monetr/issues/1823)) ([8c50b2f](https://github.com/monetr/monetr/commit/8c50b2f3ca15d0178f139f22f269802c7758f681))
* **sentry:** Improving sentry reporting of crons ([243ab95](https://github.com/monetr/monetr/commit/243ab95da1761ea8a1cf8ac52eacce615b1734a2))
* **ui:** Link similar transactions ([#1828](https://github.com/monetr/monetr/issues/1828)) ([21a1f24](https://github.com/monetr/monetr/commit/21a1f2466053796704428b26236e3d44514535de))


### Dependencies

* **api:** update module github.com/getsentry/sentry-go to v0.28.1 ([#1778](https://github.com/monetr/monetr/issues/1778)) ([f714a62](https://github.com/monetr/monetr/commit/f714a62fb1abb5f139b3ab5d5af6202da7dc1762))
* **renovate:** update jamesives/github-pages-deploy-action action to v4.6.1 ([#1824](https://github.com/monetr/monetr/issues/1824)) ([834aebb](https://github.com/monetr/monetr/commit/834aebbd294650715da541818de79442cde6bab8))
* **ui:** update dependency @react-email/components to v0.0.21 ([#1819](https://github.com/monetr/monetr/issues/1819)) ([402fc2a](https://github.com/monetr/monetr/commit/402fc2aee318c3c3f671942a3e63bf51f09d2f4f))
* **ui:** update react monorepo ([#1723](https://github.com/monetr/monetr/issues/1723)) ([e38dd42](https://github.com/monetr/monetr/commit/e38dd42cd36efdd5063f08ded12243461fee368e))


### Bug Fixes

* **api:** Fixed not setting cookie on subpath properly ([c8b3e1d](https://github.com/monetr/monetr/commit/c8b3e1da26a1c101a04adcdea2ecf434f58da7a9))
* **cron:** Fixed cron jobs being consumed by multiple workers ([29b9a87](https://github.com/monetr/monetr/commit/29b9a8731040dc0bb4caf9947b3904ef121e1bd4))
* **forecast:** Make the forecasting code return a proper error ([#1822](https://github.com/monetr/monetr/issues/1822)) ([cca4257](https://github.com/monetr/monetr/commit/cca425716031439be50df6d4fe25c1f98cd5a42a)), closes [#1793](https://github.com/monetr/monetr/issues/1793)
* **plaid:** Fixing plaid sync incorrectly marking accounts as inactive ([#1831](https://github.com/monetr/monetr/issues/1831)) ([16a930b](https://github.com/monetr/monetr/commit/16a930b598f3b4025015ce34af511de0f232918f))
* **sentry:** Clone hub before setting it for cron job ([207ca07](https://github.com/monetr/monetr/commit/207ca07ede34a7fb6287560885b158a12ed052e7))
* **storage:** Improved path validation in filesystem storage provider ([#1820](https://github.com/monetr/monetr/issues/1820)) ([db992c6](https://github.com/monetr/monetr/commit/db992c6f75886282c1ba4b8e678b38d47b4334c6)), closes [#1798](https://github.com/monetr/monetr/issues/1798)
* **ui:** Fixed mobile transactions items not be clickable ([#1832](https://github.com/monetr/monetr/issues/1832)) ([0ebd42b](https://github.com/monetr/monetr/commit/0ebd42bf8423cac5729a6afba01ca75ef633f70c))


### Miscellaneous

* **dev:** Tweak nginx cloud config ([b1b842c](https://github.com/monetr/monetr/commit/b1b842c39ccb593961ed09bb6dc481cdab563369))

## [0.17.8](https://github.com/monetr/monetr/compare/v0.17.7...v0.17.8) (2024-07-04)


### Features

* **api:** Adding OFX processing to import transactions ([#1773](https://github.com/monetr/monetr/issues/1773)) ([09604d9](https://github.com/monetr/monetr/commit/09604d9521f5eb30a48923ce654dc744a91502f4))
* **kms:** Adding vault transit support ([#1791](https://github.com/monetr/monetr/issues/1791)) ([098e590](https://github.com/monetr/monetr/commit/098e590b116442e1f76696cb98e4add58d680c27))


### Dependencies

* **api:** update module github.com/fsnotify/fsnotify to v1.7.0 ([#1592](https://github.com/monetr/monetr/issues/1592)) ([ed2c32d](https://github.com/monetr/monetr/commit/ed2c32d48ceb90c3ce6d83598aa9b5e2f643ea14))
* **api:** update module github.com/micahparks/keyfunc to v1.9.0 ([#807](https://github.com/monetr/monetr/issues/807)) ([b8fd048](https://github.com/monetr/monetr/commit/b8fd048be7e991228ca99813eb4a47918f20044d))
* **api:** update module github.com/spf13/viper to v1.19.0 ([#1807](https://github.com/monetr/monetr/issues/1807)) ([e931418](https://github.com/monetr/monetr/commit/e931418fcd90c3d11e2e036a233254648efc26c9))
* **api:** update module github.com/stripe/stripe-go/v78 to v78.12.0 ([#1808](https://github.com/monetr/monetr/issues/1808)) ([66676d0](https://github.com/monetr/monetr/commit/66676d03a3287236d3ee8b459dc5ecd7a7d40a91))
* **api:** update module github.com/wneessen/go-mail to v0.4.2 ([#1794](https://github.com/monetr/monetr/issues/1794)) ([3ea6670](https://github.com/monetr/monetr/commit/3ea66701fcfb8d8ac46314dece05a45f1429162d))
* **api:** update module github.com/xlzd/gotp to v0.1.0 ([#1303](https://github.com/monetr/monetr/issues/1303)) ([3d5934f](https://github.com/monetr/monetr/commit/3d5934fdeba8dd07267df2111c1d5b04a7d1df1e))
* **db:** Bumping to postgresql:16 ([fab6fd2](https://github.com/monetr/monetr/commit/fab6fd2a665908ce25c0c7bf6815054d7c62d990))
* **ui:** update dependency @react-email/components to v0.0.20 ([#1795](https://github.com/monetr/monetr/issues/1795)) ([c85db7e](https://github.com/monetr/monetr/commit/c85db7e4fc7e5fa0a3fb39e8ab2aea9bfeb5e27d))
* **ui:** update dependency @types/react-google-recaptcha to v2.1.9 ([#1589](https://github.com/monetr/monetr/issues/1589)) ([1ec0d6d](https://github.com/monetr/monetr/commit/1ec0d6de46662ff57d498a49575c27aaa635249f))
* **ui:** update dependency eslint-plugin-no-relative-import-paths to v1.5.5 ([#1796](https://github.com/monetr/monetr/issues/1796)) ([a496e39](https://github.com/monetr/monetr/commit/a496e39a537c62fb4e6a8604d4de2b09a2d08d4a))
* **ui:** update dependency input-otp to v1.2.4 ([#1756](https://github.com/monetr/monetr/issues/1756)) ([f654f09](https://github.com/monetr/monetr/commit/f654f09280c9c9298b1a0e562dce7ac38e04f91f))
* **ui:** update dependency path-to-regexp to v6.2.2 ([#1762](https://github.com/monetr/monetr/issues/1762)) ([6e972f7](https://github.com/monetr/monetr/commit/6e972f7fa53e862d9e13849d734fb76cb60a6270))
* **ui:** update dependency postcss to v8.4.39 ([#1797](https://github.com/monetr/monetr/issues/1797)) ([1bf93f7](https://github.com/monetr/monetr/commit/1bf93f7428bc834276291ca8ba5ec285a80ed69e))
* **ui:** update dependency react-email to v2.1.5 ([#1801](https://github.com/monetr/monetr/issues/1801)) ([14e3b76](https://github.com/monetr/monetr/commit/14e3b76d0abf09a03f3052f15ce65c9f25c2e66b))
* **ui:** update dependency react-plaid-link to v3.5.2 ([#1789](https://github.com/monetr/monetr/issues/1789)) ([98b7a44](https://github.com/monetr/monetr/commit/98b7a44851e40aecf3e38ed3df365eb2c1c2cc6a))


### Bug Fixes

* **config:** Fixed how the external URL and protocol was determined ([#1816](https://github.com/monetr/monetr/issues/1816)) ([bafa1e9](https://github.com/monetr/monetr/commit/bafa1e95455a025ace1c92030586e90f7836d0d0))
* **dev:** Remove support for gitpod ([8b2b517](https://github.com/monetr/monetr/commit/8b2b5171ec73d337d55b00ab853b6a64dd42b9cd)), closes [#1639](https://github.com/monetr/monetr/issues/1639)
* **gcs:** Removed support for specifying a GCS url ([2a1a103](https://github.com/monetr/monetr/commit/2a1a103b5f53a2317093355ad3d27642ef54af28)), closes [#1799](https://github.com/monetr/monetr/issues/1799)
* **plaid:** Reduce number of Plaid API calls necessary for syncing ([#1818](https://github.com/monetr/monetr/issues/1818)) ([f691158](https://github.com/monetr/monetr/commit/f69115894d20a958fd7d9b024f9f77d2b46d1843)), closes [#1809](https://github.com/monetr/monetr/issues/1809)
* **staging:** Staging can not use development credentials anymore ([a033c9f](https://github.com/monetr/monetr/commit/a033c9f759137356845546d0e84a3d2dd906d0af)), closes [#1815](https://github.com/monetr/monetr/issues/1815)
* **test:** Fixed broken tests due to TOTP update ([8a6b271](https://github.com/monetr/monetr/commit/8a6b271d996ac11d1a514e4410f1128ce27390bc))
* **test:** Fixing more tests from TOTP update ([b2cfe02](https://github.com/monetr/monetr/commit/b2cfe0238d38f9682c40dff57695616c2464e386))
* **ui:** Don't show manual on setup page if its not enabled ([394ceda](https://github.com/monetr/monetr/commit/394ceda879e8e2275854ee3148490affd20dab71))
* **ui:** Don't show transaction upload button unless storage is enabled ([4ac3561](https://github.com/monetr/monetr/commit/4ac3561861d1325d955a49201220ba5075b1cd9d))
* **ui:** Fix `coming soon` text on manual link setup ([3464539](https://github.com/monetr/monetr/commit/3464539df93fcb292408c6c9aec8aad81f225351))


### Miscellaneous

* **container:** Tweaking container build ([d7c010e](https://github.com/monetr/monetr/commit/d7c010e5dafb4245b4f91cf77e4e7c951c358a9f))
* **deps:** bump github.com/hashicorp/go-retryablehttp ([#1817](https://github.com/monetr/monetr/issues/1817)) ([91daac5](https://github.com/monetr/monetr/commit/91daac5dab90dee16ba15ddbe284cb851b415645))

## [0.17.7](https://github.com/monetr/monetr/compare/v0.17.6...v0.17.7) (2024-06-29)


### Bug Fixes

* **forecast:** Fixed bug with forecasting excluded weekends ([d9b1f39](https://github.com/monetr/monetr/commit/d9b1f3959bff7fb4ca00944b8ad69b007e026beb))
* **job:** Improving funding schedule background job ([d21e9c8](https://github.com/monetr/monetr/commit/d21e9c811a20a599ca1b34202f9ce1e771a5b528))
* **ui:** Only show manual as a link option if its enabled. ([496001b](https://github.com/monetr/monetr/commit/496001bcea9988b027588308a6d4f4bb7d8f083b))

## [0.17.6](https://github.com/monetr/monetr/compare/v0.17.5...v0.17.6) (2024-06-25)


### Features

* **api:** Laying some minor groundwork about extending tokens ([a7700b8](https://github.com/monetr/monetr/commit/a7700b80821e60be2c8306098cf81dbdc66117e7))


### Dependencies

* **api:** update module github.com/alicebob/miniredis/v2 to v2.33.0 ([#1777](https://github.com/monetr/monetr/issues/1777)) ([9b6192b](https://github.com/monetr/monetr/commit/9b6192b8701d57e34df10b8a70e94a02b3ee2c95))
* **api:** update module github.com/aws/aws-sdk-go to v1.54.6 ([#1779](https://github.com/monetr/monetr/issues/1779)) ([eff9e5f](https://github.com/monetr/monetr/commit/eff9e5f7d20e5dc28931ae77be98d1e70b290bf5))
* **api:** update module github.com/klauspost/cpuid/v2 to v2.2.8 ([#1787](https://github.com/monetr/monetr/issues/1787)) ([a2b3fe1](https://github.com/monetr/monetr/commit/a2b3fe14553117032746d5fcf980c3d30627d00c))
* **api:** update module github.com/spf13/cobra to v1.8.1 ([#1788](https://github.com/monetr/monetr/issues/1788)) ([3b801cb](https://github.com/monetr/monetr/commit/3b801cb2b68c81bdc5c4c4c92eb5adea32149fa7))
* **api:** update module github.com/stripe/stripe-go/v78 to v78.11.0 ([#1781](https://github.com/monetr/monetr/issues/1781)) ([eed2c76](https://github.com/monetr/monetr/commit/eed2c76722a48899ab4f27aaa23cc2cea2f7b731))
* **api:** update module golang.org/x/crypto to v0.24.0 ([#1782](https://github.com/monetr/monetr/issues/1782)) ([570b0f5](https://github.com/monetr/monetr/commit/570b0f5ffd0f717d2704909dff4508a341401a3f))
* **api:** update module google.golang.org/api to v0.185.0 ([#1783](https://github.com/monetr/monetr/issues/1783)) ([76eb554](https://github.com/monetr/monetr/commit/76eb554e05ad400b2b3091f7052193c2d8cd2ab7))
* **ui:** update dependency @react-email/components to v0.0.19 ([#1750](https://github.com/monetr/monetr/issues/1750)) ([0e26aba](https://github.com/monetr/monetr/commit/0e26abaf0c6ea40702cda70d0d618e9e47f446c3))
* **ui:** update dependency eslint-plugin-no-relative-import-paths to v1.5.4 ([#1739](https://github.com/monetr/monetr/issues/1739)) ([1258b1b](https://github.com/monetr/monetr/commit/1258b1bb206061486acaa3bf2cfaf139d80fa606))
* **ui:** update dependency react-email to v2.1.4 ([#1776](https://github.com/monetr/monetr/issues/1776)) ([2dbba8e](https://github.com/monetr/monetr/commit/2dbba8e83a8791c8aa957fca4adc935c3ae66f4c))
* **ui:** update dependency tailwindcss to v3.4.4 ([#1780](https://github.com/monetr/monetr/issues/1780)) ([0668cf0](https://github.com/monetr/monetr/commit/0668cf006cfd5f3742180d4d07725c47ad979015))


### Bug Fixes

* **cron:** Fixed bug that could cause duplicate cron jobs ([cd64b9b](https://github.com/monetr/monetr/commit/cd64b9b5d41f8dbe87100e4637735a6a54966541)), closes [#1774](https://github.com/monetr/monetr/issues/1774)
* **ui:** Dont show manage subscription on setup page when not needed ([9eedfc4](https://github.com/monetr/monetr/commit/9eedfc414600e2a6c158a9692d5cb36bce0fb054))
* **ui:** Fixed free to use not selecting properly, removed console.trace ([47ecc56](https://github.com/monetr/monetr/commit/47ecc5628e850fb12a038cafa1e6ac85c8347477))


### Miscellaneous

* **deps:** Fix local development ([10e0b81](https://github.com/monetr/monetr/commit/10e0b81dd9ebe21760c057380dbd5c63ef70bc4c))
* **deps:** Fix mailhog again ([b5088b3](https://github.com/monetr/monetr/commit/b5088b3a56fe92349a0fdb6ad112bdccb0bb9841))
* **encryption:** Laying groundwork for vault transit ([edfd400](https://github.com/monetr/monetr/commit/edfd400455f3e79874bc8ac237ebb19dfffd5d8d))

## [0.17.5](https://github.com/monetr/monetr/compare/v0.17.4...v0.17.5) (2024-05-27)


### Features

* **api:** Building out more transaction upload functionality ([284c582](https://github.com/monetr/monetr/commit/284c582fe87d7a089acdc1a356e3f1edf1459eb3))
* **comms:** Adding email for when a Plaid link is disconnected ([5534ad1](https://github.com/monetr/monetr/commit/5534ad1e455c26ed15c58a7e88ca9978547f4559))
* **plaid:** Migrating to personal finance categories ([#1766](https://github.com/monetr/monetr/issues/1766)) ([1b9c953](https://github.com/monetr/monetr/commit/1b9c953eff7072edb20de151c6dc2949305c162f))


### Dependencies

* **api:** update module cloud.google.com/go/kms to v1.17.1 ([#1767](https://github.com/monetr/monetr/issues/1767)) ([364b41c](https://github.com/monetr/monetr/commit/364b41cd094be48b9cb047cbc3e1b517a329b503))
* **api:** update module cloud.google.com/go/storage to v1.41.0 ([#1768](https://github.com/monetr/monetr/issues/1768)) ([f3af448](https://github.com/monetr/monetr/commit/f3af4487ef51c2f3637c54df5d3f7bbcfb576fe0))
* **api:** update module github.com/aws/aws-sdk-go to v1.53.10 ([#1769](https://github.com/monetr/monetr/issues/1769)) ([37f612c](https://github.com/monetr/monetr/commit/37f612cc406b5c984af62ba882872b3ecd4c64c5))
* **api:** update module github.com/go-pg/pg/v10 to v10.13.0 ([#1770](https://github.com/monetr/monetr/issues/1770)) ([a1873e9](https://github.com/monetr/monetr/commit/a1873e9f5aebcad183450274814dc1e39732d331))
* **api:** update module github.com/labstack/echo/v4 to v4.12.0 ([#1771](https://github.com/monetr/monetr/issues/1771)) ([e33bcae](https://github.com/monetr/monetr/commit/e33bcaea5ae41d6a8af5747611b3a0dbf4f1f74f))


### Bug Fixes

* **api:** Fixed outdated context key ([30ffc92](https://github.com/monetr/monetr/commit/30ffc92c354553bf93d702fb0556cff682132c38))
* **api:** Fixing file API routes. ([fc5eb8f](https://github.com/monetr/monetr/commit/fc5eb8f155d1b4cb3a78dd0bbaa612804a9001d3))
* **sync:** Improved ID generation for Plaid transactions ([eeb1a06](https://github.com/monetr/monetr/commit/eeb1a065ef7568b7afec1e751b9af8e54d6f1e3a))
* **test:** Fixed failing test from code that was removed. ([65d93c2](https://github.com/monetr/monetr/commit/65d93c2d3b40bb85af3e8ce723f03972fdb48a6c))


### Miscellaneous

* **api:** Tweak routes ([8bd71b4](https://github.com/monetr/monetr/commit/8bd71b40f7e4632f5c056f84b4641446d1d74632))
* **api:** Tweaked similar transactions API endpoint ([a6cbd22](https://github.com/monetr/monetr/commit/a6cbd2245f43fde52f3344772031b5dc000443e3))

## [0.17.4](https://github.com/monetr/monetr/compare/v0.17.3...v0.17.4) (2024-05-27)


### Features

* **build:** Improve helm toolchain ([6f89f96](https://github.com/monetr/monetr/commit/6f89f96f44ab56a8419977f5e5849ed9c69998cf))


### Bug Fixes

* **billing:** Added a way to manage subscription from setup screen ([3952116](https://github.com/monetr/monetr/commit/39521162b9ed6299eae7084a041f19d82a334334)), closes [#1715](https://github.com/monetr/monetr/issues/1715)
* **billing:** Upgrade from stripe v76 to v78 ([b8625b7](https://github.com/monetr/monetr/commit/b8625b7a798b4103ca3066a7be0940145eef7f51))
* **billing:** Upgraded to stripe v76 + fixed billing portal ([f4b0460](https://github.com/monetr/monetr/commit/f4b0460340f0c4934080b6100dffcb9e9eb0da93))
* **jobs:** Fixed process funding schedules not running ([eaecc96](https://github.com/monetr/monetr/commit/eaecc96056cdb71ce1ffc3bac098941d3f18d41b))

## [0.17.3](https://github.com/monetr/monetr/compare/v0.17.2...v0.17.3) (2024-05-26)


### Dependencies

* **ui:** update dependency tailwindcss to v3.4.3 ([#1721](https://github.com/monetr/monetr/issues/1721)) ([accb8a2](https://github.com/monetr/monetr/commit/accb8a2f8f18f00fe3ee9124b651e3275f2892e4))


### Bug Fixes

* **ui:** Fixed mobile side bar not rendering ([4b8fc4b](https://github.com/monetr/monetr/commit/4b8fc4b208c68f76a395b0117d1e0f21aa5e0b72)), closes [#1760](https://github.com/monetr/monetr/issues/1760)

## [0.17.2](https://github.com/monetr/monetr/compare/v0.17.1...v0.17.2) (2024-05-24)


### Bug Fixes

* **billing:** Fixed subscription timestamp not being migrated ([bc5da30](https://github.com/monetr/monetr/commit/bc5da307ac80e8c5d59965e1dcaddc7503149fd2)), closes [#1758](https://github.com/monetr/monetr/issues/1758)

## [0.17.1](https://github.com/monetr/monetr/compare/v0.17.0...v0.17.1) (2024-05-24)


### Bug Fixes

* **helm:** Fixed helm template error ([1fe620a](https://github.com/monetr/monetr/commit/1fe620a5d3e79d16af07cf50c86bb0be92eb88a2))

## [0.17.0](https://github.com/monetr/monetr/compare/v0.16.13...v0.17.0) (2024-05-19)


### ⚠ BREAKING CHANGES

* **local:** Removing teller.io from local development
* Removing teller.io

### Features

* **api:** Migrating to ULID instead of 64-bit integer IDs ([#1740](https://github.com/monetr/monetr/issues/1740)) ([8b673b6](https://github.com/monetr/monetr/commit/8b673b60e8e831e841286d6f4739a2936e588af9))


### Dependencies

* **api:** update module github.com/nyaruka/phonenumbers to v1.3.5 ([#1754](https://github.com/monetr/monetr/issues/1754)) ([edb5ac3](https://github.com/monetr/monetr/commit/edb5ac37f02cd4d293c05dbc8d7af5718ba80790))
* **ui:** update dependency @fontsource-variable/inter to v5.0.18 ([#1747](https://github.com/monetr/monetr/issues/1747)) ([ab9d2ad](https://github.com/monetr/monetr/commit/ab9d2ad146e506f8fab264937dc1d177e7064861))
* **ui:** update dependency formik to v2.4.6 ([#1755](https://github.com/monetr/monetr/issues/1755)) ([39e6fb9](https://github.com/monetr/monetr/commit/39e6fb987b10b3bdf805f5d1e42f59cfb5f546c9))
* **ui:** update dependency next to v14.1.1 [security] ([#1753](https://github.com/monetr/monetr/issues/1753)) ([1921942](https://github.com/monetr/monetr/commit/1921942c4d37616f74eec8e13388aca3052960fb))
* **ui:** update nextra monorepo to v2.13.4 ([#1722](https://github.com/monetr/monetr/issues/1722)) ([81afe54](https://github.com/monetr/monetr/commit/81afe54114a5e835368162436e5f14e71929cc77))


### Bug Fixes

* **ci:** Fix GitLab deploy action ([c0d1e48](https://github.com/monetr/monetr/commit/c0d1e48e0ea1381ddbb79c746d3acdec001f76ad))
* **docs:** Fix screenshot scaling on home page ([b7344b0](https://github.com/monetr/monetr/commit/b7344b0bcdf25bccde61c1fb3d49789c541ad625))
* **docs:** Fixed documentation homepage ([4992a7c](https://github.com/monetr/monetr/commit/4992a7cd640ebd7273491d90fc397582e29a7a16))
* **ui:** Don't update the lockfile unless a dependency is updated ([89aac45](https://github.com/monetr/monetr/commit/89aac45398f75163a8f3ec02e6808ed8711cd051))


### Miscellaneous

* **deps:** bump axios from 0.21.4 to 1.6.8 ([#1748](https://github.com/monetr/monetr/issues/1748)) ([f8137bf](https://github.com/monetr/monetr/commit/f8137bf4cc42fdf3e482f428120883aa00304564))
* **local:** Removing teller.io from local development ([ce0e94f](https://github.com/monetr/monetr/commit/ce0e94f6b729417f5d0986e950dd2c19092c98a5))
* Pin helm version, dont use a container ([2f404d2](https://github.com/monetr/monetr/commit/2f404d2eb38b88dd0cc802bddbb495e660af38bb))
* release 0.17.0 ([9470a91](https://github.com/monetr/monetr/commit/9470a91697c583f3341fe57537a76ab0c0feafa4))
* Removing teller references in helm chart ([0a23133](https://github.com/monetr/monetr/commit/0a23133df53b8c05b2aeda6dadb1248a9a5ca80f))
* Removing teller.io ([9d3f24b](https://github.com/monetr/monetr/commit/9d3f24badab449134a143073da4978029cb330fd))

## [0.16.13](https://github.com/monetr/monetr/compare/v0.16.12...v0.16.13) (2024-04-23)


### Bug Fixes

* **log:** Reduce noisy log messages from cache ([039f885](https://github.com/monetr/monetr/commit/039f885f510f049bca5244f74144fc9d1bdf988c))

## [0.16.12](https://github.com/monetr/monetr/compare/v0.16.11...v0.16.12) (2024-04-19)


### Dependencies

* **go:** Bump golang to 1.21.9 ([a3af70e](https://github.com/monetr/monetr/commit/a3af70e3a1371c245b773805a4c992ef02e726cc))


### Miscellaneous

* **deps:** bump golang.org/x/net from 0.21.0 to 0.23.0 ([#1744](https://github.com/monetr/monetr/issues/1744)) ([de94fd5](https://github.com/monetr/monetr/commit/de94fd5924f3d52f8cac766364827f560c90cc7d))

## [0.16.11](https://github.com/monetr/monetr/compare/v0.16.10...v0.16.11) (2024-04-19)


### Features

* **ui:** Don't request all spending objects for transactions. ([c72eb81](https://github.com/monetr/monetr/commit/c72eb81bc9eea708f2325d1227afac5661c1523c))
* **ui:** Show when the plaid link was last updated in the UI. ([061115e](https://github.com/monetr/monetr/commit/061115ed7bbfc7cfe6a39f66eb07501987150b21))


### Miscellaneous

* **deps:** Bump local docker compose node version ([6e19c00](https://github.com/monetr/monetr/commit/6e19c00fe36922e1fdf3d3b47aa2f6f2e80a2df0))
* **forecast:** Change default forecast to 90 days ([6dd9e3c](https://github.com/monetr/monetr/commit/6dd9e3c240fa3fb245aecf8dd71967fdef386173))

## [0.16.10](https://github.com/monetr/monetr/compare/v0.16.9...v0.16.10) (2024-04-13)


### Features

* **api:** Allow more data to be requested via forecast endpoint. ([84a7984](https://github.com/monetr/monetr/commit/84a79845eecf0c906a6e78ade2ac111a92fb38d4))
* **api:** Building out a sourcemap system for sentry ([#1736](https://github.com/monetr/monetr/issues/1736)) ([807e455](https://github.com/monetr/monetr/commit/807e4557962d1d6b9f90e1396497eaf3b203a7b5))
* **cli:** Adding CLI tool to trigger transaction refresh. ([8d6d757](https://github.com/monetr/monetr/commit/8d6d75742c178a909944c86f832cf9320f01f735))


### Bug Fixes

* **api:** fixed some api source mapping issue ([34aca84](https://github.com/monetr/monetr/commit/34aca84ac33c818eba2cd017287a6b942387063a))
* **build:** Fix generated mocks ([cb7da55](https://github.com/monetr/monetr/commit/cb7da550923f97b65ffe9a730f1dde8f4788ec59))

## [0.16.9](https://github.com/monetr/monetr/compare/v0.16.8...v0.16.9) (2024-04-09)


### Features

* **ui:** Migrate to rsbuild from rspack ([19de4f0](https://github.com/monetr/monetr/commit/19de4f067461d907e34116bb5ef31edac1c9b249))


### Bug Fixes

* **local:** Fixed ui container local dev health check ([f33d286](https://github.com/monetr/monetr/commit/f33d286f49b41f0a41a10e9476caaf73d5ca629b))
* **ui:** Allow year selection ([82eb89b](https://github.com/monetr/monetr/commit/82eb89bf9b254dbc8ac16aaa6a47dda6eace5df2)), closes [#1700](https://github.com/monetr/monetr/issues/1700)
* **ui:** Fixed pagination parsing ([01516e3](https://github.com/monetr/monetr/commit/01516e323ebbffffa9e0454489cfdda21e489e65))


### Miscellaneous

* **ui:** Fix readme being removed by rsbuild ([22562cd](https://github.com/monetr/monetr/commit/22562cd8768d3b6f181901325eaf8820f15354c8))

## [0.16.8](https://github.com/monetr/monetr/compare/v0.16.7...v0.16.8) (2024-04-07)


### Bug Fixes

* **ui:** Trying to get content length working on assets ([20290a3](https://github.com/monetr/monetr/commit/20290a31c4ef2e02a2ad6424aed2ef0ae417f965))

## [0.16.7](https://github.com/monetr/monetr/compare/v0.16.6...v0.16.7) (2024-04-06)


### Features

* **api:** Change order of email content parts. ([e819d01](https://github.com/monetr/monetr/commit/e819d01fb5fdca542f98b9b3726e961bf68a3c9c))


### Bug Fixes

* **background:** Fixed timeouts in background tests ([bd9aac1](https://github.com/monetr/monetr/commit/bd9aac1073765f573d69db8481a9bbd441eca7ee))
* **background:** Improve background processing ([2f5a4f2](https://github.com/monetr/monetr/commit/2f5a4f257ba33b7ec5a0a51d2a220763a0e33c29))
* **csp:** Fixing content security policy headers. ([8da1314](https://github.com/monetr/monetr/commit/8da131417600e88a7f7196f218c2ca7c169651af))
* **ui:** Fix crash loading transaction details page. ([8d281af](https://github.com/monetr/monetr/commit/8d281af37985aba9e60948d78cc0549976134a24))
* **ui:** Fix Sentry DSN for local dev. ([bca73a1](https://github.com/monetr/monetr/commit/bca73a1889675bbcaaad7271d91cfca890f00b4d))


### Miscellaneous

* **email:** Experimenting with email images. ([fb4d8f0](https://github.com/monetr/monetr/commit/fb4d8f043a3df610dd7ce6fa1b2cb32910d44d5e))
* **ui:** Improve UI routes. ([11e1f6e](https://github.com/monetr/monetr/commit/11e1f6e1d3e76062756496995523452dc39b756b))

## [0.16.6](https://github.com/monetr/monetr/compare/v0.16.5...v0.16.6) (2024-04-06)


### Features

* **ui:** Better support runtime UI configurations. ([d92a721](https://github.com/monetr/monetr/commit/d92a7213fe80d7136671bf2305144da7c3dbd002))


### Bug Fixes

* **build:** Also include source maps for production builds. ([fb8920a](https://github.com/monetr/monetr/commit/fb8920ad0a9090f20c7890b202c1a38b3a5ec19c))
* **test:** Fixed failing test due to tags ([aaf3cec](https://github.com/monetr/monetr/commit/aaf3cecce795a00df93a8cc96d9371b96073a320))


### Miscellaneous

* **build:** Improving sentry integration ([35ef431](https://github.com/monetr/monetr/commit/35ef431754daf33394c8b3fa029a3db689f77b87))
* **ci:** Fix dependency in release pipeline ([a6126a9](https://github.com/monetr/monetr/commit/a6126a9a9014f99cc897cc0b5f2bb42f963d7946))

## [0.16.5](https://github.com/monetr/monetr/compare/v0.16.4...v0.16.5) (2024-04-05)


### Bug Fixes

* **api:** Fix email sending bugs ([#1730](https://github.com/monetr/monetr/issues/1730)) ([2fbb721](https://github.com/monetr/monetr/commit/2fbb721957ec14ccebbc67cc0de817e2b83fc632))
* **background:** Fixing background job issue ([2514c6e](https://github.com/monetr/monetr/commit/2514c6eed24a278755dac845b480e720bdf17310))
* **build:** Fixed emails deleting the readme. ([852db5f](https://github.com/monetr/monetr/commit/852db5f447383c049d37b9f7c894b8d786f2a96c))
* **docs:** Fix fonts ([d201a9f](https://github.com/monetr/monetr/commit/d201a9fa90ba9eba23ab38e3301545a9ca7fb236))
* **ui:** Fix transaction spending selection not refocusing. ([b1ec7f3](https://github.com/monetr/monetr/commit/b1ec7f3cf7f861850900b8d69e28869d0e02f7a6))

## [0.16.4](https://github.com/monetr/monetr/compare/v0.16.3...v0.16.4) (2024-03-29)


### Dependencies

* **ui:** update dependency @fontsource-variable/inter to v5.0.17 ([#1694](https://github.com/monetr/monetr/issues/1694)) ([b97bfb8](https://github.com/monetr/monetr/commit/b97bfb83b0e66e16ce2bb81a89e5a65b468b82b5))
* **ui:** update dependency @react-email/components to v0.0.16 ([#1718](https://github.com/monetr/monetr/issues/1718)) ([fb73de7](https://github.com/monetr/monetr/commit/fb73de7f39f046d34001295db78d7c0884d46e87))
* **ui:** update dependency autoprefixer to v10.4.19 ([#1695](https://github.com/monetr/monetr/issues/1695)) ([e1497b6](https://github.com/monetr/monetr/commit/e1497b6a8817457ef7ff45097c92d3484bd9cc9b))
* **ui:** update dependency axios to v1.6.8 ([#1696](https://github.com/monetr/monetr/issues/1696)) ([44bc837](https://github.com/monetr/monetr/commit/44bc837ee222661a6bbb19a723ae8eb52e2ee4fe))
* **ui:** update dependency postcss to v8.4.38 ([#1646](https://github.com/monetr/monetr/issues/1646)) ([a43b941](https://github.com/monetr/monetr/commit/a43b94117da2fdb95fe27afec72456e70c6d1ed7))
* **ui:** update dependency react-email to v2.1.1 ([#1719](https://github.com/monetr/monetr/issues/1719)) ([645170c](https://github.com/monetr/monetr/commit/645170c58d1b26dbb11325afd26fb7851377398a))


### Bug Fixes

* **ci:** Fixed staging deploying an invalid tag during release. ([a6f3131](https://github.com/monetr/monetr/commit/a6f3131668402d10f7238b0ef60c368fbf9eee23))
* **forecast:** Fixed bug causing inconsistent contributions to goals. ([29f777c](https://github.com/monetr/monetr/commit/29f777cb14af3d986eb49e9f26490539132cb6bf))

## [0.16.3](https://github.com/monetr/monetr/compare/v0.16.2...v0.16.3) (2024-03-28)


### Features

* **ui:** Add timeline to the goal details view. ([b25c84c](https://github.com/monetr/monetr/commit/b25c84c5999270ad37e2a4a66d822974c3af6ce0)), closes [#1699](https://github.com/monetr/monetr/issues/1699)
* **ui:** Adding custom popover component ([520ede1](https://github.com/monetr/monetr/commit/520ede18e31b541f74924653281001a5bd19a75f))
* **ui:** Adding OTP input component. ([89b32aa](https://github.com/monetr/monetr/commit/89b32aab96c0cec0db5227be2f9890e53dbaa649))
* **ui:** Consolidating tailwind configuration + docs updates. ([e6d7860](https://github.com/monetr/monetr/commit/e6d7860ca953f799ed3885ebf9e45e985cbdee66))
* **ui:** Improve plaid setup UI. ([9095c53](https://github.com/monetr/monetr/commit/9095c53e16c0c4448905b398bede2d3a7ea6eed7))
* **ui:** Improving the manual setup page ([a459b2e](https://github.com/monetr/monetr/commit/a459b2e7423afb483bf3aa897a4f076a2aab35ab))
* **ui:** Laying groundwork for new popover component. ([bab4939](https://github.com/monetr/monetr/commit/bab49392b3eb309315c6efa352d629db23cf53c2))
* **ui:** More UI components. ([c076022](https://github.com/monetr/monetr/commit/c07602285032e5a9ac967c3a8dcc503d25a7be04))


### Dependencies

* **api:** update module cloud.google.com/go/kms to v1.15.8 ([#1707](https://github.com/monetr/monetr/issues/1707)) ([9b7ed31](https://github.com/monetr/monetr/commit/9b7ed31bb6f205797d9e8bfd4611296ee1e40731))
* **api:** update module github.com/nyaruka/phonenumbers to v1.3.4 ([#1712](https://github.com/monetr/monetr/issues/1712)) ([1cda365](https://github.com/monetr/monetr/commit/1cda36576f92592571732a97a4c34120df2e48a2))


### Bug Fixes

* **deps:** Fixing pnpm lockfile ([540af63](https://github.com/monetr/monetr/commit/540af633a33ba494942639d03c8ef19ab4182cc1))
* **ui:** Don't keep querying similar transactions. ([58a9cb2](https://github.com/monetr/monetr/commit/58a9cb25f6a0d5e10918ee4290031c7522fa842a)), closes [#1705](https://github.com/monetr/monetr/issues/1705)
* **ui:** Put inactive accounts at the end of the selector. ([1a8ccef](https://github.com/monetr/monetr/commit/1a8ccef73e668c70a6aa36363fab75ce86667208)), closes [#1708](https://github.com/monetr/monetr/issues/1708)


### Miscellaneous

* **api:** Tweak transactions controller result. ([e273455](https://github.com/monetr/monetr/commit/e27345548b8c88600abfb0f92dc5160be8227d57))
* **ui:** Working on UI stuff. ([f797185](https://github.com/monetr/monetr/commit/f797185173ea7f11199ff8f3dbdef3531baa4027))

## [0.16.2](https://github.com/monetr/monetr/compare/v0.16.1...v0.16.2) (2024-03-19)


### Features

* **api:** Adding support for parsing OFX files. ([#1653](https://github.com/monetr/monetr/issues/1653)) ([43c9de7](https://github.com/monetr/monetr/commit/43c9de7ac9b2eeb3c0ec090751426bbb08e62c95))
* **api:** Adding support for teller.io ([#1659](https://github.com/monetr/monetr/issues/1659)) ([eba6c52](https://github.com/monetr/monetr/commit/eba6c520461e40d0c0bb2621cbbcb4bb4ee55acc))
* **api:** Building out CSV import functionality. ([#1654](https://github.com/monetr/monetr/issues/1654)) ([68cb109](https://github.com/monetr/monetr/commit/68cb10901ee55106bd4b69ec57c8c043b4b0be7c))
* **api:** Creating the initial interface for transaction enrichment ([be16d3d](https://github.com/monetr/monetr/commit/be16d3d218dce401417ff283a61bfd0e6a971b5a))
* **api:** Getting basic teller config options in. ([a7ed4af](https://github.com/monetr/monetr/commit/a7ed4afa664a6d5117f431b00b1f43f09cd48a5d))
* **api:** Include teller transaction data in transaction by ID. ([9018106](https://github.com/monetr/monetr/commit/9018106bd57c77bd0ed8a6364e3f8e7ad3583a05))
* **api:** Laying initial groundwork for Teller. ([104c5eb](https://github.com/monetr/monetr/commit/104c5eb39d7805c9da58640e60c929f04785bb82))
* **api:** Upgrading Plaid SDK to v20. ([6317b4e](https://github.com/monetr/monetr/commit/6317b4e3d779b03c7a736dd64296da3d40bd2d8d))
* **build:** CMake improvements for local development ([#1664](https://github.com/monetr/monetr/issues/1664)) ([535cb55](https://github.com/monetr/monetr/commit/535cb55c1afd7efc3557c9459d69f3b84979b23d))
* **cmd:** Adding command to trigger teller sync manually ([0f8ff68](https://github.com/monetr/monetr/commit/0f8ff6894f96ae85a281fb40b404ea5b5f36151d))
* **cmd:** Improvements to how the command line is inited ([8fdda92](https://github.com/monetr/monetr/commit/8fdda92612f8f291584a661fde6a0068318b23e0))
* **email:** Add email notification when your password changes ([06af95c](https://github.com/monetr/monetr/commit/06af95ccce51e5368fb37f0c966cdedc1190f841))
* **email:** Upgrading react-email to the latest version. ([42e979a](https://github.com/monetr/monetr/commit/42e979a6c5b34df9d2b4acea65e79da1d9dfe8e3))
* Include number of locales on version ([f7cbb66](https://github.com/monetr/monetr/commit/f7cbb669163882dd4afb8a5f17d7f0e72ad806fe))
* **jobs:** Adding basic support for job retries ([#1682](https://github.com/monetr/monetr/issues/1682)) ([d1fde6a](https://github.com/monetr/monetr/commit/d1fde6a432c9cf081c6e2e053c800473795b77c2))
* Laying groundwork for embedding legal docs into the app. ([dc88bc5](https://github.com/monetr/monetr/commit/dc88bc5112de906b7509c51c41a981ea52eaa5ae))
* **locale:** Adding more support for localization. ([5b4399f](https://github.com/monetr/monetr/commit/5b4399f183bdfa2aeb9f89e912f736d2bf03c4c3))
* **plaid:** Separate Plaid data in the database. ([#1658](https://github.com/monetr/monetr/issues/1658)) ([1823920](https://github.com/monetr/monetr/commit/1823920f9c22b5d6e8ac4a7a473e7bc60f416518))
* **ui:** Hide teller when it is not enabled. ([e4fdde1](https://github.com/monetr/monetr/commit/e4fdde143603dd086100145c8d6637bf173f46e2))


### Dependencies

* **api:** update golang.org/x/exp digest to 814bf88 ([#1689](https://github.com/monetr/monetr/issues/1689)) ([195b6aa](https://github.com/monetr/monetr/commit/195b6aae6d264fec84746a2e2acdfbba8eb543e7))
* **api:** update module cloud.google.com/go/kms to v1.15.7 ([#1690](https://github.com/monetr/monetr/issues/1690)) ([ada1d9c](https://github.com/monetr/monetr/commit/ada1d9ca86b8b08b78eda1795604193a2a51dd73))
* **api:** update module github.com/alicebob/miniredis/v2 to v2.31.1 ([#1691](https://github.com/monetr/monetr/issues/1691)) ([29df9f2](https://github.com/monetr/monetr/commit/29df9f2a3db1df60dc9967ab1b08943aafb1f1f5))
* **api:** update module github.com/brianvoe/gofakeit/v6 to v6.28.0 ([#1648](https://github.com/monetr/monetr/issues/1648)) ([e32031e](https://github.com/monetr/monetr/commit/e32031e5bd5202cda0ed5e4e2c5f3e129818161b))
* **api:** update module github.com/klauspost/cpuid/v2 to v2.2.7 ([#1692](https://github.com/monetr/monetr/issues/1692)) ([67c8632](https://github.com/monetr/monetr/commit/67c86323617020f795df20639ccbc2de58573bc2))
* **api:** update module github.com/labstack/echo/v4 to v4.11.4 ([#1693](https://github.com/monetr/monetr/issues/1693)) ([82f7e25](https://github.com/monetr/monetr/commit/82f7e25381c9ca05af2f445b1884673e37cb1e35))
* **api:** update module github.com/nyaruka/phonenumbers to v1.3.2 ([#1615](https://github.com/monetr/monetr/issues/1615)) ([7e2d5e4](https://github.com/monetr/monetr/commit/7e2d5e4ef82934cc7c7a9143b2267fb0815b2724))
* **api:** update module github.com/plaid/plaid-go/v14 to v20 ([#1683](https://github.com/monetr/monetr/issues/1683)) ([a6d24ba](https://github.com/monetr/monetr/commit/a6d24ba0be1abe2d1fb5fa1c0e685ddce89e0b4b))
* **api:** update module google.golang.org/protobuf to v1.33.0 [security] ([#1702](https://github.com/monetr/monetr/issues/1702)) ([dc74700](https://github.com/monetr/monetr/commit/dc74700a3a8115310aa59a466f8efa1b507f3847))
* **ui:** update dependency react-number-format to v5.3.4 ([#1697](https://github.com/monetr/monetr/issues/1697)) ([52e0186](https://github.com/monetr/monetr/commit/52e0186d0c6fd3a2bd1e1a9e34c7b4b6ff8d30ff))


### Bug Fixes

* **api:** Enforce max links for teller as well. ([ce104ac](https://github.com/monetr/monetr/commit/ce104acd5eedfed899fe3dda0c5218f79488a170)), closes [#1669](https://github.com/monetr/monetr/issues/1669)
* **api:** Fix `GET /bank_accounts/:id` endpoint results. ([bb993b0](https://github.com/monetr/monetr/commit/bb993b010f4c5f4033abce464467259e07518b35)), closes [#1678](https://github.com/monetr/monetr/issues/1678)
* **api:** Fix duplicate enqueue error for postgres ([fb9bb53](https://github.com/monetr/monetr/commit/fb9bb53ef442ca60e2fc6f8f9899b3ccbbcbcecf))
* **api:** Fix migration as part of the teller reset. ([544abc8](https://github.com/monetr/monetr/commit/544abc85a41fb28d0762e78c5e11d32f120bfbc9))
* **api:** Fix plain text secret encoding. ([#1674](https://github.com/monetr/monetr/issues/1674)) ([ce814d0](https://github.com/monetr/monetr/commit/ce814d02f2bfaeaddb4cb21ddaea824f1af95b3b))
* **api:** Fix sentry traces for cron jobs ([9d24951](https://github.com/monetr/monetr/commit/9d24951efbaa9bbdac8e351597e50fa43343653a))
* **api:** Fix transaction history for new links ([28638b5](https://github.com/monetr/monetr/commit/28638b51676b0a2b184c65193c8ab39a235c1737)), closes [#1634](https://github.com/monetr/monetr/issues/1634)
* **api:** Fixed SMTP message formatting. ([3afe98e](https://github.com/monetr/monetr/commit/3afe98e68ceccf76b834f0d4caca81fd0abe4105))
* **api:** Fixed typo in schema migration ([b94ddd3](https://github.com/monetr/monetr/commit/b94ddd3cca0ec6e120a6617e975411c4bfed7dfd))
* **api:** Fixing reset teller migration again. ([427798d](https://github.com/monetr/monetr/commit/427798d82a22529c181f3a9408fddab02ccf1a12))
* **api:** Improving errors from files controller. ([9ea43db](https://github.com/monetr/monetr/commit/9ea43db63e5c69ff591425616a3b777fa7340301))
* **api:** Mark teller transactions as soft deleted as well. ([8773ae5](https://github.com/monetr/monetr/commit/8773ae5aa3cbb034376dde192cbd9cab6b6b6566))
* **build:** Don't run development.down if docker server is offline. ([de10b92](https://github.com/monetr/monetr/commit/de10b927659837186f4fbc4a51ea54bb1e6453c9))
* **build:** Fixed issue downloading go dependencies ([dcbefca](https://github.com/monetr/monetr/commit/dcbefca7df37581a3c9d6ac47a98c475d5221fb0))
* **build:** Give simple-icons a dedicated build target. ([8183970](https://github.com/monetr/monetr/commit/8183970ac4c91c282eee739c429890d45fc788fd))
* **build:** Upgrade to Go 1.21 ([5df1a25](https://github.com/monetr/monetr/commit/5df1a25dc570065c86edc7c044764824261841fb))
* **ci:** Fix ngrok in CI/CD ([0b7150e](https://github.com/monetr/monetr/commit/0b7150e63175e0365ba78f650220f198ae3dd543))
* **cmd:** Fixed sync-teller command not syncing all links. ([d499734](https://github.com/monetr/monetr/commit/d499734901281133552eb6166884c7cb4bc9599b))
* **container:** Fixed container build ([68af285](https://github.com/monetr/monetr/commit/68af285c8df43766f2d7156c51cb62eb35f2fb9a))
* **develop:** Fixing ngrok local development setup ([3bf8f3f](https://github.com/monetr/monetr/commit/3bf8f3f55c8145be72cf81f9f171e7ad4c88c71d))
* **forecast:** Forecasting will now take into account late expenses ([0d300e4](https://github.com/monetr/monetr/commit/0d300e4a49c238c01bab3b3cc9605d6f78d57729))
* **local:** Fix docker detection on older versions of docker ([bf11a33](https://github.com/monetr/monetr/commit/bf11a33a50d6818abcaaefec15068d5a975ccaf7)), closes [#1687](https://github.com/monetr/monetr/issues/1687)
* **local:** Fixed local development for arm64 machines ([dc65505](https://github.com/monetr/monetr/commit/dc6550533635eb0398e6e77b2c169430d763f34d)), closes [#1681](https://github.com/monetr/monetr/issues/1681)
* **staging:** Fixed staging KMS config. ([200c4f0](https://github.com/monetr/monetr/commit/200c4f01fc963076fc5309847765dfdb392ddb5b))
* **teller:** Fix continuing to mark txns as deleted. ([7710cf7](https://github.com/monetr/monetr/commit/7710cf7fd1055acae88ce2a207d9e2bc5dc74475))
* **teller:** Fix teller transaction amounts on credit accounts. ([#1685](https://github.com/monetr/monetr/issues/1685)) ([f092134](https://github.com/monetr/monetr/commit/f092134410b3ffa77fcae912a73f29bdae73cc8f)), closes [#1677](https://github.com/monetr/monetr/issues/1677)
* **teller:** Fixing teller sync again. ([6193bc4](https://github.com/monetr/monetr/commit/6193bc44701952b7e225abe5c787c4398272ee8a))
* **teller:** Fixing teller sync properly. ([a4aec9d](https://github.com/monetr/monetr/commit/a4aec9d03debc0903239f338a0d1e44c28e95c3c))
* **teller:** Fixing teller transaction syncing. ([bd85a6a](https://github.com/monetr/monetr/commit/bd85a6a1a8d837ec1f9dda6439c324276eca6ca8))
* **test:** Cleaning up test code that is not correct ([1b31f74](https://github.com/monetr/monetr/commit/1b31f74205a1216e381202facc37ac8e57882a94))
* **test:** Fix tests around sending emails for password change ([3f5f2c8](https://github.com/monetr/monetr/commit/3f5f2c875d00b720b001fa2bd2ad56157cf92d37))
* **test:** Fixed test that would create stray links. ([713d1c6](https://github.com/monetr/monetr/commit/713d1c63d9679dbab94a54ef862b7db435440d91))
* **ui:** Allow frame-src teller.io ([fe4d5f0](https://github.com/monetr/monetr/commit/fe4d5f0c4855c457683baaf994500a05a659e191))
* **ui:** Don't requery similar transactions if it fails. ([a857dc0](https://github.com/monetr/monetr/commit/a857dc064f975b8a113eb10b5bf70f5e55b94147))
* **ui:** Don't show upload button for non-manual links. ([c9d157c](https://github.com/monetr/monetr/commit/c9d157c8890c75057c31433974e3b8ad61bad1d5))
* **ui:** Fixed content security policy for Teller. ([c7a6a37](https://github.com/monetr/monetr/commit/c7a6a37cc20f69258ae867a946b22829fc647c25)), closes [#1672](https://github.com/monetr/monetr/issues/1672)
* **ui:** Fixed mobile transaction header too tall on non-manual links. ([16b8a2d](https://github.com/monetr/monetr/commit/16b8a2dae103961eabe1a9e8824c500b301e776e))
* **ui:** Free-To-Use should be red when negative ([c31359e](https://github.com/monetr/monetr/commit/c31359ea14df496b7064dbffba2bcbefe6d60114)), closes [#1505](https://github.com/monetr/monetr/issues/1505)
* **ui:** Goals should indicate when they are complete ([3c04ebc](https://github.com/monetr/monetr/commit/3c04ebcfe3326100b1519011cc91f06bf1653507)), closes [#1585](https://github.com/monetr/monetr/issues/1585)
* **ui:** Show an error when a file upload fails. ([9e53188](https://github.com/monetr/monetr/commit/9e531880fab29275d4b074a2c2f6510bab71ad1f))
* **ui:** Show goal paused state in list view. ([b033fbf](https://github.com/monetr/monetr/commit/b033fbfb25326d9275606f7e24e8b4e35d7d200e)), closes [#1502](https://github.com/monetr/monetr/issues/1502)


### Miscellaneous

* **api:** Going to start working on teller integration. ([282da71](https://github.com/monetr/monetr/commit/282da71afd98c47d5ac0e9875e63758acd156a14))
* **api:** Remove first and last name columns. ([7e5dc6e](https://github.com/monetr/monetr/commit/7e5dc6e0c5fee56c4675c3d638adaddf776889db))
* **api:** Tweak predefined TFIDF weights ([15aba58](https://github.com/monetr/monetr/commit/15aba58f45e170bf18eddcfa79a55fdcc671c6e5))
* Fix build ([cc2cb04](https://github.com/monetr/monetr/commit/cc2cb047aeab90475d8384c4e28d15fbcc382f9d))
* Fix migration ([63c775a](https://github.com/monetr/monetr/commit/63c775ac47a34f6f7abfe0339451580b31d0b325))
* General Teller groundwork ([00b851d](https://github.com/monetr/monetr/commit/00b851d577dc28414083ad3b4c00b3b397fdaced))
* Go mod tidy ([7f9168d](https://github.com/monetr/monetr/commit/7f9168d5c511f9d2cb7e5cbd02799641deeb1a59))
* **helm:** Cleaning up old helm values that aren't used. ([f4182de](https://github.com/monetr/monetr/commit/f4182de136c6ed329eebc50266fb6b42599e28fa))
* **icons:** Tweak icon search ([2a236b6](https://github.com/monetr/monetr/commit/2a236b6d0c995d5253a0a6ddf8d455ee3ee6588f))
* Improve sentry metadata for background jobs ([b278b3d](https://github.com/monetr/monetr/commit/b278b3d5c239399c20e15bc3b6cc733818d4bbf1))
* Remove stray transactions ([1b1d4fd](https://github.com/monetr/monetr/commit/1b1d4fd8271144348a67ee7b031d1099b6d4aeab))
* Rename ([1082bc0](https://github.com/monetr/monetr/commit/1082bc0eaa4290cdfecd6654e3bff43abd70bcb7))
* **teller:** Debugging teller sync issues. ([de0c9e9](https://github.com/monetr/monetr/commit/de0c9e97a47e74128dc476acab0d71c31c187bdb))
* **teller:** More debugging ([33a6691](https://github.com/monetr/monetr/commit/33a6691b245213a9ff33dd58118156b3c081f934))
* **teller:** Testing something to debug syncing ([304c419](https://github.com/monetr/monetr/commit/304c419966d98411f89f570c9ae4147d74791ea0))
* **test:** Improve forecasting test ([58f6aa3](https://github.com/monetr/monetr/commit/58f6aa37aa3f639bb78dff3f9e3402e93a3f724b))
* **test:** Improving tests ahead of Teller work. ([6774947](https://github.com/monetr/monetr/commit/677494784d80a61274fb98205dd0f80d1ab34fcd))
* **tfidf:** Tweak weights ([a4a74bb](https://github.com/monetr/monetr/commit/a4a74bbf0fa3f8f38bf7a3072f6a354a1f6bbf33))
* Trying to fix build type variable. ([950586b](https://github.com/monetr/monetr/commit/950586bd325e212a5cfbd945f05a833ab89729e4))
* Tweak immutable timestamp for teller sync ([53397a7](https://github.com/monetr/monetr/commit/53397a7d7ac8b69ae09fca676470dda7e90dee39))
* **ui:** Adding teller-connect to the frontend. ([63800a9](https://github.com/monetr/monetr/commit/63800a94164f1d6b7e05ecb67649312b539fb6a9))

## [0.16.1](https://github.com/monetr/monetr/compare/v0.16.0...v0.16.1) (2024-01-03)


### Bug Fixes

* **deploy:** Fixed production deployment configuration. ([6e3bb14](https://github.com/monetr/monetr/commit/6e3bb14503f081c470aed4448a90e01120341140))

## [0.16.0](https://github.com/monetr/monetr/compare/v0.15.12...v0.16.0) (2024-01-03)


### ⚠ BREAKING CHANGES

* Updating readme.

### Features

* Adding support for manual budgeting. ([#1547](https://github.com/monetr/monetr/issues/1547)) ([403802a](https://github.com/monetr/monetr/commit/403802a9822cf0fcaa6be14ced9e62d31b68cb68))
* **api:** Actually detect recurring transactions. ([ada5d8d](https://github.com/monetr/monetr/commit/ada5d8df413ca916a265fff17ba05d2631f1760e))
* **api:** Add basic rejection of invalid content types for uploads. ([e34ec2f](https://github.com/monetr/monetr/commit/e34ec2fea65be46c78ae1eecdfa2ed36667e7335))
* **api:** Add dedicated recurring transaction detection code. ([bbcd080](https://github.com/monetr/monetr/commit/bbcd080d93828bb6225c0377688196a759f8d1a1))
* **api:** Added currency code to transactions. ([407c2a7](https://github.com/monetr/monetr/commit/407c2a716237c582b09e23cfe644a27b79f487b1))
* **api:** Adding `GET /bank_account/:bankAccountId/recurring`. ([7434528](https://github.com/monetr/monetr/commit/7434528e79c801bad3d078a5b3bf6ed81b25d089))
* **api:** Adding 32 bit calculation support for DBSCAN. ([#1633](https://github.com/monetr/monetr/issues/1633)) ([eae164f](https://github.com/monetr/monetr/commit/eae164f3387a574a62916c6e0116ec93d1ef0380))
* **api:** Adding a way to store similar transactions. ([691b61a](https://github.com/monetr/monetr/commit/691b61a7b1c78e17032b112d9d8b0af5b52b2bfb))
* **api:** Adding clock and moving to PASETO instead of JWT. ([#1618](https://github.com/monetr/monetr/issues/1618)) ([66e21f5](https://github.com/monetr/monetr/commit/66e21f5f927af651602fd73f9800ea5ea834fdce))
* **api:** Adding filesystem support to storage interface. ([df5f957](https://github.com/monetr/monetr/commit/df5f957c9183e2790add32fdf79a1f459a539cf1))
* **api:** Adding groundwork for just detecting similar transactions. ([e3e64bf](https://github.com/monetr/monetr/commit/e3e64bfaa4d8e7d97b8347e58f277cc8150a40d4))
* **api:** Adding more AVX code for normalizing TF-IDF vectors. ([c49ede7](https://github.com/monetr/monetr/commit/c49ede7c79cc3bc36e824c12698e04164d8a6c1b))
* **api:** Adding some basic name detection to similar transactions. ([79d7ff8](https://github.com/monetr/monetr/commit/79d7ff8cc696dedf0c17bf1636bc511f724e67d7))
* **api:** Cleaning up and improving DBSCAN code. ([d51c496](https://github.com/monetr/monetr/commit/d51c496bec0d6b5da87c89d7a5fb8b4a5c410f96))
* **api:** Implement PostgreSQL backed job queue. ([#1642](https://github.com/monetr/monetr/issues/1642)) ([9cda92d](https://github.com/monetr/monetr/commit/9cda92d22e816678db6d42baa106217fefcfb731))
* **api:** Laying groundwork for detecting recurring transactions. ([#1628](https://github.com/monetr/monetr/issues/1628)) ([f44bd9b](https://github.com/monetr/monetr/commit/f44bd9b0fd2a8150a7333994901e02691406c0f3))
* **api:** Laying groundwork for file upload API. ([ec434b8](https://github.com/monetr/monetr/commit/ec434b802347c51500796d1676dccd6bf4b444bb))
* **api:** Laying groundwork for S3 storage backend. ([701c825](https://github.com/monetr/monetr/commit/701c82512d5f08081bad63f73c9a481c0410cc55))
* **api:** Laying groundwork for storing recurring transaction data. ([d6b71c7](https://github.com/monetr/monetr/commit/d6b71c7ded8fb17fdbed2b92e108a806af342cc8))
* **api:** Make the TFIDF store the final IDF for later use. ([bc44262](https://github.com/monetr/monetr/commit/bc44262bb310f5a0da8d05753f5852687ce38e47))
* **api:** More implementation of the GCS and S3 storage backends. ([07a67d8](https://github.com/monetr/monetr/commit/07a67d895ee64bfd8fa0c9e868924d33e4b61cc9))
* **api:** Move the TF-IDF code over to using AVX. ([300ff82](https://github.com/monetr/monetr/commit/300ff825cea7df69524d4a14e9a1e9f8e9380442))
* **api:** Properly cleanup similar transactions ([0a872fb](https://github.com/monetr/monetr/commit/0a872fbbd7b8f98a4578b9af73cc078a84a5ebc1))
* **api:** Take into account amount of transaction for recurring. ([b8f759f](https://github.com/monetr/monetr/commit/b8f759f63b0f9ad496b78887d348ceb37cddbd04))
* **api:** Trigger similar transaction detection after Plaid sync. ([22d47e0](https://github.com/monetr/monetr/commit/22d47e0244fb8e087ab45922bbdf39648d8cb11d))
* **build:** Breaking up cmake into the sub projects ([5dd6855](https://github.com/monetr/monetr/commit/5dd685532cf1fa014baa3077bd84db102761011c))
* **build:** Migrate build system to CMake. ([#1495](https://github.com/monetr/monetr/issues/1495)) ([f90c6f5](https://github.com/monetr/monetr/commit/f90c6f57131320c3a5f954538e55d38c33b7861e))
* **build:** Revised dockerfile. ([#1537](https://github.com/monetr/monetr/issues/1537)) ([9527b08](https://github.com/monetr/monetr/commit/9527b085e20104e61a7b793a0553128b80fe7563)), closes [#1535](https://github.com/monetr/monetr/issues/1535)
* **ci:** Adding code coverage back ([#1622](https://github.com/monetr/monetr/issues/1622)) ([caa7971](https://github.com/monetr/monetr/commit/caa797146cb93149b6349228551ab7ea7d417dac))
* **ci:** Run tests outside of a container. ([#1623](https://github.com/monetr/monetr/issues/1623)) ([a0944b8](https://github.com/monetr/monetr/commit/a0944b89eab6f68447851ca1cecee34a8b4fc44e))
* **develop:** Adding back the restart command ([35f1a55](https://github.com/monetr/monetr/commit/35f1a554bc3ba233970a3972226c83f8c707dc29))
* **development:** Adding minio to local development environment. ([e605c5e](https://github.com/monetr/monetr/commit/e605c5ecf988f8bc34bd6e3e93161153aa9cb91d))
* **docs:** Adding interface example to docs home page. ([470b387](https://github.com/monetr/monetr/commit/470b387c3bc5947b5b21cdf411ad71ce266217fc))
* **docs:** Adding sitemap.xml support for docs site. ([13cd634](https://github.com/monetr/monetr/commit/13cd6341e288780c4a411b403192c00ee7f6d251))
* **docs:** Improving documentation development workflow. ([#1489](https://github.com/monetr/monetr/issues/1489)) ([1b8fa73](https://github.com/monetr/monetr/commit/1b8fa73844b8d9ac6e322d9afa4e172c19e3e99c))
* **docs:** Migrating docs to next.js ([#1593](https://github.com/monetr/monetr/issues/1593)) ([f53daec](https://github.com/monetr/monetr/commit/f53daec7632f3b5cedea7e3920307ca1420a3ab0))
* Improving Plaid syncing + manual sync fix. ([1639f2c](https://github.com/monetr/monetr/commit/1639f2ceb355e29bf2c0e48376b0bdea488144c1))
* **local:** Updated docker compose for self-hosting. ([#1545](https://github.com/monetr/monetr/issues/1545)) ([ac95cbe](https://github.com/monetr/monetr/commit/ac95cbe28aecedb1132d72902c9713a1b2a13cdd))
* **storage:** Laying groundwork for GCS storage backend. ([8353066](https://github.com/monetr/monetr/commit/8353066e8a5bdfd7233418c8a3f1530b4672df59))
* **test:** Greatly improved CTest. ([5edb86f](https://github.com/monetr/monetr/commit/5edb86fc2445b45653315702a7c2f2361f9318a8))
* **ui:** Added initial similar transactions display. ([d0c6d07](https://github.com/monetr/monetr/commit/d0c6d070f90f2caf7ab033846e155b8935efe8a5))
* **ui:** Added pending checkbox to transaction details page. ([38087f1](https://github.com/monetr/monetr/commit/38087f122f15b621bb3566d11ccc56728136d65f))
* **ui:** Added skeleton loading state to similar transactions. ([ac57ff0](https://github.com/monetr/monetr/commit/ac57ff0f0458ee5c0018739c694952ad4187d337))
* **ui:** Adding a way for the UI to retrieve similar transactions. ([2337b2b](https://github.com/monetr/monetr/commit/2337b2bf1bc98de85ec35c8a1380735cfb615b49))
* **ui:** Adding scroll restoration to goals and expenses. ([f5b2384](https://github.com/monetr/monetr/commit/f5b2384e7a66a7b07856da658f998eaaeef3bc51))
* **ui:** Adding storybook back ([#1603](https://github.com/monetr/monetr/issues/1603)) ([f15fc56](https://github.com/monetr/monetr/commit/f15fc5618060c6876039b29a3c72bc81bd5499dc))
* **ui:** Adding transaction scroll restoration on back. ([24b2161](https://github.com/monetr/monetr/commit/24b2161ff11fab742922944f09900ba5298d7a4a))
* **ui:** Getting emails working in storybook. ([0a46c63](https://github.com/monetr/monetr/commit/0a46c63c0af731df8135ef4520150391bb8bc8d6))
* **ui:** Interface Redesign ([#1465](https://github.com/monetr/monetr/issues/1465)) ([95ded72](https://github.com/monetr/monetr/commit/95ded725b352b1e898debef8b701fcbffafe966e))
* **ui:** Migrating email templates to react-email ([#1576](https://github.com/monetr/monetr/issues/1576)) ([9494183](https://github.com/monetr/monetr/commit/949418367bcddca9a2ea6be8c300c9228bd494e2)), closes [#1568](https://github.com/monetr/monetr/issues/1568)
* **ui:** Moving user interface to workspace. ([#1586](https://github.com/monetr/monetr/issues/1586)) ([d631dff](https://github.com/monetr/monetr/commit/d631dffd2b42f57c3204b072a45211fcc8fd1c12))
* **ui:** Sort links by name. ([62679a8](https://github.com/monetr/monetr/commit/62679a8b21d9d2c72c721b46d607d3a6991bd327))


### Dependencies

* **api:** update golang.org/x/exp digest to aacd6d4 ([#1645](https://github.com/monetr/monetr/issues/1645)) ([bfa97bd](https://github.com/monetr/monetr/commit/bfa97bd6dac1b140ab0f4515576d2ac65d465128))
* **api:** update golang.org/x/exp digest to f3f8817 ([#1632](https://github.com/monetr/monetr/issues/1632)) ([359d975](https://github.com/monetr/monetr/commit/359d975478803a12df6bae8d16fc3c99177edd99))
* **api:** update module aidanwoods.dev/go-paseto to v1.5.1 ([#1637](https://github.com/monetr/monetr/issues/1637)) ([b1935c8](https://github.com/monetr/monetr/commit/b1935c8312e6f6f512c2ff5fb36abda059d83cff))
* **api:** update module cloud.google.com/go/kms to v1.15.3 ([#1546](https://github.com/monetr/monetr/issues/1546)) ([f6d3d67](https://github.com/monetr/monetr/commit/f6d3d67e4a1f36f500c5df91c35de36dfc0ce4cf))
* **api:** update module cloud.google.com/go/kms to v1.15.4 ([#1594](https://github.com/monetr/monetr/issues/1594)) ([809c19f](https://github.com/monetr/monetr/commit/809c19f01c7b6d80f1a09a8a798f66d3657e6469))
* **api:** update module cloud.google.com/go/kms to v1.15.5 ([#1600](https://github.com/monetr/monetr/issues/1600)) ([ced7d9f](https://github.com/monetr/monetr/commit/ced7d9fd6624ca21cdac034d2bab62cb95652e23))
* **api:** update module github.com/alicebob/miniredis/v2 to v2.31.0 ([#1479](https://github.com/monetr/monetr/issues/1479)) ([c352cb3](https://github.com/monetr/monetr/commit/c352cb3105ed723f4afaa71208c8b560864c6fdf))
* **api:** update module github.com/brianvoe/gofakeit/v6 to v6.23.2 ([#1430](https://github.com/monetr/monetr/issues/1430)) ([6fa62e5](https://github.com/monetr/monetr/commit/6fa62e58d869a5c51edb9699f237ad8640fcfda9))
* **api:** update module github.com/brianvoe/gofakeit/v6 to v6.24.0 ([#1591](https://github.com/monetr/monetr/issues/1591)) ([f3662a7](https://github.com/monetr/monetr/commit/f3662a7ac4738617b1d7e86f5155c9eca2c44659))
* **api:** update module github.com/gavv/httpexpect/v2 to v2.16.0 ([#1432](https://github.com/monetr/monetr/issues/1432)) ([3b0195c](https://github.com/monetr/monetr/commit/3b0195ce8ed6d87928dbbd34ff5035669568955b))
* **api:** update module github.com/go-pg/pg/v10 to v10.11.2 ([#1611](https://github.com/monetr/monetr/issues/1611)) ([b5cdb07](https://github.com/monetr/monetr/commit/b5cdb071b365fa54debaf21b673b272574870ec3))
* **api:** update module github.com/go-pg/pg/v10 to v10.12.0 ([#1649](https://github.com/monetr/monetr/issues/1649)) ([52f5e91](https://github.com/monetr/monetr/commit/52f5e91d2c58fb0b1265ac830f375e2948becf5b))
* **api:** update module github.com/google/uuid to v1.3.1 ([#1508](https://github.com/monetr/monetr/issues/1508)) ([438f3f8](https://github.com/monetr/monetr/commit/438f3f84ecc299821c67daa83efdbbb86f194818))
* **api:** update module github.com/jarcoal/httpmock to v1.3.1 ([#1518](https://github.com/monetr/monetr/issues/1518)) ([d3c9eda](https://github.com/monetr/monetr/commit/d3c9eda7cce5c5bb988090bc86f12fbe5be44e6d))
* **api:** update module github.com/labstack/echo/v4 to v4.11.2 ([#1559](https://github.com/monetr/monetr/issues/1559)) ([42d9d1a](https://github.com/monetr/monetr/commit/42d9d1a7c468b5577c374be0b45ee1b5c5c274c8))
* **api:** update module github.com/labstack/echo/v4 to v4.11.3 ([#1609](https://github.com/monetr/monetr/issues/1609)) ([22e054f](https://github.com/monetr/monetr/commit/22e054fb636129d43c99c5860f4e4ec3cb16214f))
* **api:** update module github.com/mileusna/useragent to v1.3.4 ([#1519](https://github.com/monetr/monetr/issues/1519)) ([f6a67e5](https://github.com/monetr/monetr/commit/f6a67e53ed1915fcabac4beaa3dfa992b22156a8))
* **api:** update module github.com/nyaruka/phonenumbers to v1.1.8 ([#1521](https://github.com/monetr/monetr/issues/1521)) ([489ad59](https://github.com/monetr/monetr/commit/489ad5912d98736454b8e475d6351ae791600bf9))
* **api:** update module github.com/plaid/plaid-go/v14 to v16 ([#1580](https://github.com/monetr/monetr/issues/1580)) ([d391174](https://github.com/monetr/monetr/commit/d3911745d0ea8ac0c95fa81d44afba66ac4961b1))
* **api:** update module github.com/prometheus/client_golang to v1.17.0 ([#1560](https://github.com/monetr/monetr/issues/1560)) ([0ac7035](https://github.com/monetr/monetr/commit/0ac7035d826086e8d24f83919870c6a1f8a83f16))
* **api:** update module github.com/spf13/cobra to v1.7.0 ([#1563](https://github.com/monetr/monetr/issues/1563)) ([1a729f2](https://github.com/monetr/monetr/commit/1a729f2496646300f7cf68441f1dbfedaf746083))
* **api:** update module github.com/spf13/cobra to v1.8.0 ([#1620](https://github.com/monetr/monetr/issues/1620)) ([62ea927](https://github.com/monetr/monetr/commit/62ea9271d24bd3c5cad541cd8a4c64830f8cfc97))
* **api:** update module github.com/spf13/viper to v1.17.0 ([#1564](https://github.com/monetr/monetr/issues/1564)) ([0891081](https://github.com/monetr/monetr/commit/089108197ad034de18e41864d77b958e6844d6a6))
* **api:** update module golang.org/x/crypto to v0.16.0 ([#1621](https://github.com/monetr/monetr/issues/1621)) ([98f36ac](https://github.com/monetr/monetr/commit/98f36ac28bb92107976035541b652d8ddd7b8159))
* **api:** update module google.golang.org/api to v0.147.0 ([#1566](https://github.com/monetr/monetr/issues/1566)) ([a9a1089](https://github.com/monetr/monetr/commit/a9a108926bdb08cd22d48868787b708b8235bfa9))
* **api:** update module google.golang.org/api to v0.154.0 ([#1624](https://github.com/monetr/monetr/issues/1624)) ([8b97023](https://github.com/monetr/monetr/commit/8b970238e10bc1b2e63e7044c05857232b9c0b78))
* **container:** Updating tzdata to fix container build. ([e0754b8](https://github.com/monetr/monetr/commit/e0754b8449180cedbfed42cc284c0f9b24a43a61))
* **dev:** Updating local development PostgreSQL to 15. ([bece20f](https://github.com/monetr/monetr/commit/bece20fda5e3555c40afd98814682f5381b81634))
* **renovate:** update github/codeql-action action to v2 ([#1277](https://github.com/monetr/monetr/issues/1277)) ([0096641](https://github.com/monetr/monetr/commit/0096641a976221da05c1971e7bbc8c39512a808f))
* **renovate:** update jamesives/github-pages-deploy-action action to v4.4.3 ([#1522](https://github.com/monetr/monetr/issues/1522)) ([7cf0148](https://github.com/monetr/monetr/commit/7cf0148ccc1a15d011d904fce792af8851c7e6b9))
* **ui:** update [@rspack](https://github.com/rspack) to v0.3.6 ([bcf4ec0](https://github.com/monetr/monetr/commit/bcf4ec050b8d90ef3d5278487c7ba0e04dedd51a))
* **ui:** update dependency @ebay/nice-modal-react to v1.2.13 ([92e13e3](https://github.com/monetr/monetr/commit/92e13e3b22312a8dff676b5453d94bd48f90ba64))
* **ui:** update dependency @fontsource-variable/inter to v5.0.12 ([#1538](https://github.com/monetr/monetr/issues/1538)) ([4cfa9e8](https://github.com/monetr/monetr/commit/4cfa9e8705c4258d1fe0e75a3cc581d7a63e067e))
* **ui:** update dependency @fontsource-variable/inter to v5.0.13 ([#1552](https://github.com/monetr/monetr/issues/1552)) ([93afa71](https://github.com/monetr/monetr/commit/93afa7123afa3f610b622347bb1117bf13b7a933))
* **ui:** update dependency @fontsource-variable/inter to v5.0.15 ([#1588](https://github.com/monetr/monetr/issues/1588)) ([72d8e09](https://github.com/monetr/monetr/commit/72d8e09eed7dc301b12693d876cff4075af7e035))
* **ui:** update dependency @fontsource-variable/inter to v5.0.16 ([#1638](https://github.com/monetr/monetr/issues/1638)) ([f9ddffc](https://github.com/monetr/monetr/commit/f9ddffc5e3e8d1a167f1ea02cdd1088a99799e60))
* **ui:** update dependency @fontsource-variable/inter to v5.0.8 ([#1526](https://github.com/monetr/monetr/issues/1526)) ([045cbc1](https://github.com/monetr/monetr/commit/045cbc171e0102215d695a28f2fb0c4a131782a6))
* **ui:** update dependency @react-email/components to v0.0.11 ([#1595](https://github.com/monetr/monetr/issues/1595)) ([4a3cda9](https://github.com/monetr/monetr/commit/4a3cda924183a35382ef41f869e066f6f053b179))
* **ui:** update dependency @storybook/addon-coverage to v0.0.9 ([#1540](https://github.com/monetr/monetr/issues/1540)) ([3b739bc](https://github.com/monetr/monetr/commit/3b739bc848033020bfbffd78d5e57c9f596642ef))
* **ui:** update dependency @types/react-google-recaptcha to v2.1.6 ([#1541](https://github.com/monetr/monetr/issues/1541)) ([cdf2b3c](https://github.com/monetr/monetr/commit/cdf2b3cc2970ad174d2e40ec6e6ef2ee94dece17))
* **ui:** update dependency axios to v1.6.0 [security] ([#1614](https://github.com/monetr/monetr/issues/1614)) ([3fd692e](https://github.com/monetr/monetr/commit/3fd692e1a590cf4b4521c7679117ce30ec7ac81a))
* **ui:** update dependency axios to v1.6.1 ([#1617](https://github.com/monetr/monetr/issues/1617)) ([1e2c08d](https://github.com/monetr/monetr/commit/1e2c08df322dc5edb274e869557035398c346209))
* **ui:** update dependency eslint-plugin-storybook to v0.6.15 ([#1543](https://github.com/monetr/monetr/issues/1543)) ([b7d2ffe](https://github.com/monetr/monetr/commit/b7d2ffe8c971b706f839ca88feb7e3f4eb681963))
* **ui:** update dependency formik to v2.4.5 ([#1577](https://github.com/monetr/monetr/issues/1577)) ([6b6d2e0](https://github.com/monetr/monetr/commit/6b6d2e0b31e399f9ccd5ea4856eab5b1412f60ff))
* **ui:** update dependency next to v14.0.1 ([#1596](https://github.com/monetr/monetr/issues/1596)) ([7bd4ac6](https://github.com/monetr/monetr/commit/7bd4ac6e7bd8e9cb010a7ecf8fbf1b6419c52705))
* **ui:** update dependency next to v14.0.2 ([#1619](https://github.com/monetr/monetr/issues/1619)) ([1d81ae7](https://github.com/monetr/monetr/commit/1d81ae7d40710fc6c56f56b691cf8adbe6856385))
* **ui:** update dependency next to v14.0.3 ([#1630](https://github.com/monetr/monetr/issues/1630)) ([61ee267](https://github.com/monetr/monetr/commit/61ee267433ce4f736475491f59b1bf77f0f082aa))
* **ui:** update dependency postcss to v8.4.31 ([#1527](https://github.com/monetr/monetr/issues/1527)) ([1855fad](https://github.com/monetr/monetr/commit/1855fad740a3dd001ab1c22119001fc7624835d5))
* **ui:** update dependency react-day-picker to v8.8.2 ([#1528](https://github.com/monetr/monetr/issues/1528)) ([e69b5ba](https://github.com/monetr/monetr/commit/e69b5ba841b860b15498cbf5a6e53b33b22b509e))
* **ui:** update dependency react-number-format to v5.3.1 ([#1529](https://github.com/monetr/monetr/issues/1529)) ([f849604](https://github.com/monetr/monetr/commit/f8496049f8233ac9b540d1f25dfb1c351335b937))
* **ui:** update dependency react-plaid-link to v3.5.1 ([#1578](https://github.com/monetr/monetr/issues/1578)) ([bc6efd8](https://github.com/monetr/monetr/commit/bc6efd8dfb838c07834a12acccf688c176cf3ecb))
* **ui:** update dependency semver to v7.5.4 ([#1455](https://github.com/monetr/monetr/issues/1455)) ([667d081](https://github.com/monetr/monetr/commit/667d0812a77cc70df023db1e825950c8eb2ee062))
* **ui:** update dependency tailwindcss to v3.3.5 ([#1590](https://github.com/monetr/monetr/issues/1590)) ([e08d0ed](https://github.com/monetr/monetr/commit/e08d0edb408d27c1059e28517e4846fbb0f0c83d))
* **ui:** update dependency tailwindcss to v3.3.7 ([#1647](https://github.com/monetr/monetr/issues/1647)) ([71c54f9](https://github.com/monetr/monetr/commit/71c54f9de433a114b4fd9cc44b8476fffaa821a9))
* **ui:** update dependency ts-loader to v9.5.0 ([#1530](https://github.com/monetr/monetr/issues/1530)) ([914bfa2](https://github.com/monetr/monetr/commit/914bfa2073c72a42f99f713ce89be3a7e064e703))
* **ui:** update react monorepo ([#1544](https://github.com/monetr/monetr/issues/1544)) ([4e22ea2](https://github.com/monetr/monetr/commit/4e22ea2d966ea2f6403df67abbc6b9135f4bc6b7))
* **ui:** update react monorepo ([#1602](https://github.com/monetr/monetr/issues/1602)) ([048c791](https://github.com/monetr/monetr/commit/048c791806ebe878e8a60a09873d4309368231ca))


### Bug Fixes

* **api:** Fix transaction insert order for Plaid sync. ([6d057a7](https://github.com/monetr/monetr/commit/6d057a7d344901b410adc40ec36c2094e2a2be1c))
* **api:** Fixed "ended" detection in recurring transactions. ([4cbe3bd](https://github.com/monetr/monetr/commit/4cbe3bd2840dd5dd0d500065647e8dffd32057dc))
* **api:** Fixed loading transactions for recurring API. ([7f3b560](https://github.com/monetr/monetr/commit/7f3b560c1c97724d2584f1cca05312980ba3e456))
* **api:** Fixed test failing from new TFIDF regex. ([a2fa3bc](https://github.com/monetr/monetr/commit/a2fa3bc550715b75846779af5c50ab7bbf77bdad))
* **api:** Fixed tests that I broke from RRule. ([9e16616](https://github.com/monetr/monetr/commit/9e16616e9d74e430050ce958d9848f866f0e2e01))
* **api:** Fixed transaction similarity calculations. ([7cfa41b](https://github.com/monetr/monetr/commit/7cfa41bfcd8a2a61210896326ecc14ae209235fb))
* **api:** Migrating to rruleset format for recurrence rules. ([#1532](https://github.com/monetr/monetr/issues/1532)) ([a8212c5](https://github.com/monetr/monetr/commit/a8212c5d7e07edaff7f338d445c3c450d4db2835))
* **api:** Removed old RRule code. ([d8cc1d2](https://github.com/monetr/monetr/commit/d8cc1d2f85c75c223ddf4c7a1bb535b077226298)), closes [#1650](https://github.com/monetr/monetr/issues/1650)
* **build:** Added missing CMakeLists to security. ([4cbf982](https://github.com/monetr/monetr/commit/4cbf982dc46cfd29a0eae9a3f7546bd1aae11ea6))
* **build:** Fixed build type for container builds. ([996c4f4](https://github.com/monetr/monetr/commit/996c4f4b00f26ba35843adc8ed6b166236e510d7))
* **build:** Fixed cmake issue with node modules ([016d0b9](https://github.com/monetr/monetr/commit/016d0b92b541c798b3c5df28b662a5ccf62d5beb))
* **build:** Fixed container build CI/CD. ([c0774fd](https://github.com/monetr/monetr/commit/c0774fde382c17df5836072829974478a454c230))
* **build:** Fixed documentation build ([01e321c](https://github.com/monetr/monetr/commit/01e321c5333956886ef7f81968fefe264bc46bdf))
* **build:** Fixed env variable capture in cmake ([983eda6](https://github.com/monetr/monetr/commit/983eda637ba6010bb52f64c78a864864b23aedaa))
* **build:** Fixed hostname not being set properly on container builds. ([8ae027f](https://github.com/monetr/monetr/commit/8ae027ff210bc3161d165770d5c63c3a7058754e))
* **build:** Fixed UI build and licensed updates. ([cd758f5](https://github.com/monetr/monetr/commit/cd758f5205f8b0cbea501daa104177e3f1106a70))
* **build:** Fixed windows not resolving some JS tooling. ([311af6b](https://github.com/monetr/monetr/commit/311af6b7eda41420c07dd6978fd55a3278428cbd))
* **build:** Staging deploy should require UI tests to pass. ([90d15fc](https://github.com/monetr/monetr/commit/90d15fcdf5c6ebebd8f535cc656959a397c46be0))
* **ci:** Combine dry and deploy jobs into a single stage. ([9f1d0fb](https://github.com/monetr/monetr/commit/9f1d0fb32d75ea7fc6b418a6014b141adc22b0c5))
* **ci:** Fixed typo. ([772e138](https://github.com/monetr/monetr/commit/772e138a3ff59e1cdc6758fc422367c2185ec4a2))
* **ci:** Run docker in rootless mode for documentation ([025ac55](https://github.com/monetr/monetr/commit/025ac550b88f461f7925f76f431acae3c21a0057))
* **ci:** Tweak deploy script to resolve dependencies properly ([ee64821](https://github.com/monetr/monetr/commit/ee64821859da6ced5514ae32e10eb1b89892592e))
* Cleaning up unused files ([6d0a8c0](https://github.com/monetr/monetr/commit/6d0a8c0c8047bc40becb02f06d6fa5e80a2ebb81))
* **config:** Improvements to how configs are loaded. ([243139c](https://github.com/monetr/monetr/commit/243139cd8a1c348ff5d391270c16887554ee97fe))
* **container:** Fixed container build ([aca1da3](https://github.com/monetr/monetr/commit/aca1da374fcfc8fefbf34715a217dd5003436b72))
* **deps:** Fixed pnpm lock file ([53556f1](https://github.com/monetr/monetr/commit/53556f1d675e775788cb2d070613fb6b9b52db13))
* **dev:** Fixed shutdown/clean not working. ([d9134da](https://github.com/monetr/monetr/commit/d9134da65e8f544099d685c52e4a9ac53ffa8374))
* **docs:** Adding `lang` attribute to html in super hacky way. ([1abe7bb](https://github.com/monetr/monetr/commit/1abe7bbf8e3fa2818ef5f3ca421536150edd2716))
* **docs:** Don't generate a next.js build ID every time. ([c428d7f](https://github.com/monetr/monetr/commit/c428d7fcfc84f6417be8885c7c7542974a4a9024))
* **docs:** Fixed documentation not deploying properly on github pages ([89be120](https://github.com/monetr/monetr/commit/89be1207bebbee59c6d71881ab63402f29326714))
* **docs:** Fixed eslint in documentation. ([12b3bb4](https://github.com/monetr/monetr/commit/12b3bb40d5157e02dc0a3280cdfc200b2b35f874))
* **docs:** Improved monetr embeded view. ([b977cb4](https://github.com/monetr/monetr/commit/b977cb445d4b429e24a24ee99f6d87ba0568cc2c))
* **docs:** Use correct documentation image in CI/CD. ([c148c00](https://github.com/monetr/monetr/commit/c148c009abd0bd8215059e160df117191147242e))
* **email:** Fixed email button styles. ([0e26a1a](https://github.com/monetr/monetr/commit/0e26a1aeddca7278e083bf333e866951770dd0b0))
* **email:** Fixed email templates not generating properly ([a73459c](https://github.com/monetr/monetr/commit/a73459c728e0b18784af893af8ad8dc5d6ac73a9))
* **email:** Tweaking email template styles again. ([2a5a635](https://github.com/monetr/monetr/commit/2a5a6354b5b433844fea48c5c5414066b491429f))
* **forecast:** Fixed bug with forecasting completed goals ([#1572](https://github.com/monetr/monetr/issues/1572)) ([5e5de2a](https://github.com/monetr/monetr/commit/5e5de2a9967df85b261410cf89e8c60f189d06ba))
* **plaid:** Fixed deactivate Plaid link from lapsed subscription. ([#1498](https://github.com/monetr/monetr/issues/1498)) ([6e79311](https://github.com/monetr/monetr/commit/6e793116ad77e0dd0c340f3383559e445d6f6cf4)), closes [#1497](https://github.com/monetr/monetr/issues/1497)
* **test:** Fix flakey funding schedule job test ([2b6afa3](https://github.com/monetr/monetr/commit/2b6afa3cd4882c18c67a66deb6c392defc23f736))
* **test:** Trying to improve stability of TOTP tests. ([f863d8e](https://github.com/monetr/monetr/commit/f863d8e159d791d4351e299ab1adeedb59f084f0))
* **ui:** Actuall sort links on the sidebar. ([72e7275](https://github.com/monetr/monetr/commit/72e72752e61237ff997eea1ff3745ef350a7c62c))
* **ui:** Actually fix link ordering. ([4646ba7](https://github.com/monetr/monetr/commit/4646ba7633f985cb1b9732902725872ee68a7742))
* **ui:** Disabling zoom on mobile. ([3a7f694](https://github.com/monetr/monetr/commit/3a7f6946617e11087c7c7c1c8093e65ad6b37de5))
* **ui:** Don't show spending selection on deposits. ([#1515](https://github.com/monetr/monetr/issues/1515)) ([fa5c5fa](https://github.com/monetr/monetr/commit/fa5c5fab837a74dad2589630863d112715edddf5)), closes [#1512](https://github.com/monetr/monetr/issues/1512)
* **ui:** Fix funding schedule recurrence select. ([#1524](https://github.com/monetr/monetr/issues/1524)) ([9964358](https://github.com/monetr/monetr/commit/996435800621819f49857af491a44410ddee3f51)), closes [#1510](https://github.com/monetr/monetr/issues/1510)
* **ui:** Fixed account prioritization. ([94807c4](https://github.com/monetr/monetr/commit/94807c4f6179c5d58731b68950845e5ba4bdc25a))
* **ui:** Fixed account sorting. ([#1516](https://github.com/monetr/monetr/issues/1516)) ([2115322](https://github.com/monetr/monetr/commit/2115322a646d21984a356a98de6a543c99adb63f)), closes [#1511](https://github.com/monetr/monetr/issues/1511)
* **ui:** Fixed amount formatting in the UI. ([#1520](https://github.com/monetr/monetr/issues/1520)) ([a3df366](https://github.com/monetr/monetr/commit/a3df3666d9e2bf5be6e4b4edf0806ae68fefe29e))
* **ui:** Fixed date picker causing window close + mobile padding. ([5a3a7bf](https://github.com/monetr/monetr/commit/5a3a7bfadf4d32fd71592da4b01018829ed2f4be))
* **ui:** Fixed mobile menu not displaying properly on iOS. ([#1514](https://github.com/monetr/monetr/issues/1514)) ([e4af0f2](https://github.com/monetr/monetr/commit/e4af0f2e938eb1ad1f919add957f122730418d04)), closes [#1513](https://github.com/monetr/monetr/issues/1513)
* **ui:** Fixed next occurrence on funding schedules. ([4980f1d](https://github.com/monetr/monetr/commit/4980f1dae578c0f6ff0a790a2bcd33329313fd03)), closes [#1542](https://github.com/monetr/monetr/issues/1542)
* **ui:** Fixed paged crash when sorting accounts. ([3fc8646](https://github.com/monetr/monetr/commit/3fc86469d51e41b762ab11d7272b0bee8bc6c20a))
* **ui:** Fixed ReCAPTCHA not showing on forgot password page. ([bcc8c14](https://github.com/monetr/monetr/commit/bcc8c14096f82c203610ce3c016637083b6816c6))
* **ui:** Fixed rspack config warning. ([8ae62e0](https://github.com/monetr/monetr/commit/8ae62e0e2eb521ddbbb0fe651f99b304d82c8100))
* **ui:** Fixed scroll restoration not working on first time. ([7071ff1](https://github.com/monetr/monetr/commit/7071ff151a9c7b910db8eb379e256522adf9e96e))
* **ui:** Fixed some odd hover states on mobile. ([bba8696](https://github.com/monetr/monetr/commit/bba86967f8820d73723c03ba01ccab17037e6a68))
* **ui:** Fixed transaction icons shrinking for long names. ([d415b5a](https://github.com/monetr/monetr/commit/d415b5ab733edbbea2ba37a323374939ffb85c05))
* **ui:** Fixed transfer dialog not showing errors. ([c953352](https://github.com/monetr/monetr/commit/c9533523d9548af0e24b999b9f762d87c2294ea1)), closes [#1584](https://github.com/monetr/monetr/issues/1584)
* **ui:** Fixed white background flash on initial load. ([2286556](https://github.com/monetr/monetr/commit/22865561dc6075933d412f8f14a4e4d148ccaf14))
* **ui:** Fixing icons and behavior on iOS homescreen. ([47b91b5](https://github.com/monetr/monetr/commit/47b91b5153e6cab0cf102c838062a314dc18402d))
* **ui:** Hash files to defeat bad caching. ([7a79cf6](https://github.com/monetr/monetr/commit/7a79cf6b4bb1c82d1c7799db7925be2ae3e9236f))
* **ui:** Linting everything fixing paths. ([#1604](https://github.com/monetr/monetr/issues/1604)) ([faf8332](https://github.com/monetr/monetr/commit/faf83322d266a894b8c25659fd0376a684f8b675))
* **ui:** Make create modals more consistent on mobile. ([63b5d13](https://github.com/monetr/monetr/commit/63b5d13d396d37f50527a309f3835e2d30cdb047))
* **ui:** Removed unused component. ([09f493a](https://github.com/monetr/monetr/commit/09f493a2c12c9f833222ff9f02f859e9d7c3d840)), closes [#1582](https://github.com/monetr/monetr/issues/1582)
* **ui:** Removing all usages of moment.js ([534d846](https://github.com/monetr/monetr/commit/534d846dc640c06991cf7bd5db00b870c0d873c5))
* **ui:** Reverse link sorting order. ([64adb2e](https://github.com/monetr/monetr/commit/64adb2e776cbaa52e6c6075dff2ca3a27c9182d0))
* **ui:** Reverse sidebar ordering. ([6809a3c](https://github.com/monetr/monetr/commit/6809a3c79e9eae45087dfef4e1585b26b7cd33fa))
* **ui:** Show loading state properly on transaction spending. ([e3fe63f](https://github.com/monetr/monetr/commit/e3fe63f7d63206657c4f83fd801e1334a8130828))


### Miscellaneous

* **api:** Add constructor for pre-processor ([33a1d3f](https://github.com/monetr/monetr/commit/33a1d3f0ae9c6526b020f6494201852b05ecd693))
* **api:** Migrate to 32 bit floating point for DBSCAN and TFIDF ([1c92885](https://github.com/monetr/monetr/commit/1c92885edaa231f7556a91b3203c8f4fa5fac774))
* **api:** Tweaked TFIDF weights and santization regex. ([d46bfc1](https://github.com/monetr/monetr/commit/d46bfc1b3dc819823eaf5033d6b4c8c8c2828f37))
* **build:** Add some slight build caching. ([af61ad7](https://github.com/monetr/monetr/commit/af61ad7753df70ff96fcefc3159517e9b8b79d28))
* **build:** Move go test script into cmake dir ([b9f08d9](https://github.com/monetr/monetr/commit/b9f08d9ecd2b987bbf7aa4ee186e4167569e007a))
* **build:** Reduce timeout for local development CI/CD job. ([9adea13](https://github.com/monetr/monetr/commit/9adea13ce022e23626e94b1e071b4ba45cd29e1c))
* **build:** Removed slow unused code + make tweak ([c25e727](https://github.com/monetr/monetr/commit/c25e727640307f6382fedf5bd560738f6f7745ea))
* **build:** Use RESOURCE_LOCK to limit test binary contention. ([4d2ea89](https://github.com/monetr/monetr/commit/4d2ea8904936160ae501a623b530088292a5b53b))
* **ci:** Add in a tiny tiny bit more caching ([1742a71](https://github.com/monetr/monetr/commit/1742a717e1c3a339bad7ec91688f4e5ce0c5738e))
* **ci:** Improve caching of test data. ([9cb464c](https://github.com/monetr/monetr/commit/9cb464cea67ff139d379ae497665e0edc71e2e48))
* **config:** Move staging to the PostgreSQL job queue. ([aa17629](https://github.com/monetr/monetr/commit/aa17629eef75c1e1cd108d22b9b1a1f8942fb81d))
* Debugging account ordering. ([38b1489](https://github.com/monetr/monetr/commit/38b1489b88ee27a15be56df6271d60f27f7cfdbb))
* **deploy:** Increase deployment timeout ([e19b3ed](https://github.com/monetr/monetr/commit/e19b3ed53e343e13f3c0906b1621149350074d4e))
* **deploy:** Wait for deploy rollout to finish ([1964e35](https://github.com/monetr/monetr/commit/1964e35ac54d32121ab632d37607288afd2f1442))
* **deps:** Bump golang.org/x/crypto from 0.16.0 to 0.17.0 ([#1643](https://github.com/monetr/monetr/issues/1643)) ([45da80d](https://github.com/monetr/monetr/commit/45da80dec7c6935cd1394736dcdd235e106ea157))
* **deps:** bump golang.org/x/net from 0.10.0 to 0.17.0 ([#1550](https://github.com/monetr/monetr/issues/1550)) ([511c67c](https://github.com/monetr/monetr/commit/511c67cc46d30f6d6156ddf2892cd7d03d1f5ea4))
* **develop:** Improving local development email things. ([f59e3de](https://github.com/monetr/monetr/commit/f59e3de49923f53226966bc817a8c35f9a61e58e))
* **dev:** Tweak docker compose timeout settings. ([f00c641](https://github.com/monetr/monetr/commit/f00c641b907a7f2d1b4ed76fd5cb059eb5a007f2))
* **docs:** Adding breakdown of the AVX512 horizontal sum. ([ea550d1](https://github.com/monetr/monetr/commit/ea550d19894892e923a4568ae8443026a8b10a88))
* **docs:** Disable light mode. ([6c8344a](https://github.com/monetr/monetr/commit/6c8344a64c4ebaa76b7749d753866561ea6abc9b))
* **docs:** More home page improvements ([77adff5](https://github.com/monetr/monetr/commit/77adff544701f0f6b6cbdd1942d1c5ab3ecf7690))
* **docs:** Tweak docs header ([323a959](https://github.com/monetr/monetr/commit/323a959ee92d163fad3d93eb30c5630269feeb17))
* **docs:** Updating local development linux requirements ([d9bf347](https://github.com/monetr/monetr/commit/d9bf347309e6abad44faa6a187e94faa4677e1ae))
* Don't cache build testing state. ([aead50c](https://github.com/monetr/monetr/commit/aead50cdb5bbbec2e2450204e239803e62256e6c))
* Ignore local user cmake presets ([1be1bc4](https://github.com/monetr/monetr/commit/1be1bc417b07e266e449c5d4b64cfb900e548aea))
* Improve CMakeLists ([4656eb3](https://github.com/monetr/monetr/commit/4656eb38609ca6658b85c09064df8364db5f0c1f))
* **jobs:** Reduce frequency of non-triggered Plaid sync. ([61ac4d2](https://github.com/monetr/monetr/commit/61ac4d2443bac5707b7a1a451f9f753ede52d4aa))
* Minor formatting cleanup ([d0d8f53](https://github.com/monetr/monetr/commit/d0d8f53794a79b46aa52f799731abaa57a17ee3c))
* More improvements to similar transactions ([2917282](https://github.com/monetr/monetr/commit/2917282c9547aaea685d18feca70f9cb9af8bb9d))
* More test fixes ([ef22b1d](https://github.com/monetr/monetr/commit/ef22b1dac7e38ce3b4e0af555f3c748abd08d6cf))
* Refactor the recurring package. ([e72e31e](https://github.com/monetr/monetr/commit/e72e31e74748e2fdd33f1a224153e078c49644bf))
* release 0.16.0 ([061daa6](https://github.com/monetr/monetr/commit/061daa6f698213e12c9bdaf8b9d20129a182cd7e))
* Remove outdated todo ([f6558bd](https://github.com/monetr/monetr/commit/f6558bd69f44555586d7d528a4b769e5792f9a87))
* Removed lingering makefile backup ([1193ec9](https://github.com/monetr/monetr/commit/1193ec9935d18bff9ff48f3d1267e99ca3e2835f))
* Removing unused file from old documentation ([72a0df0](https://github.com/monetr/monetr/commit/72a0df0314398f69204743ced9ea2a27a991da00))
* Rename pre processor to TFIDF ([45f2eb6](https://github.com/monetr/monetr/commit/45f2eb6af68cc90858a11a8a40fa8b13bda05b47))
* **staging:** Migrate staging monetr to new database cluster. ([7c9cf97](https://github.com/monetr/monetr/commit/7c9cf976e73be8347bcc5ada16aaa3afc452eeb5))
* **staging:** Staging instance should connect through pgbouncer. ([1cb9d44](https://github.com/monetr/monetr/commit/1cb9d448d61a5bb944ddf08a83716a95cd3c0c32))
* **staging:** Tweak logging format for staging environment ([d1fc8c5](https://github.com/monetr/monetr/commit/d1fc8c54aee715f17d29969d12214ae194d7cbd4))
* **test:** Shorten the gocraft timeout tests ([d7c87e0](https://github.com/monetr/monetr/commit/d7c87e0f6270820ebc2c1c721e0c48c8f02c26eb))
* Tweaked DBSCAN test to aid in debugging. ([7c050c1](https://github.com/monetr/monetr/commit/7c050c10c14841e1d08f6375a757e0f09e12ba8f))
* **ui:** Adding some more tests around amounts ([6cdc33b](https://github.com/monetr/monetr/commit/6cdc33b1ca9df3af840db56c5d6046f46f8a892e))
* **ui:** ESLint formatting, single quotes ([153f43c](https://github.com/monetr/monetr/commit/153f43ce473c527243ec3b8bb2fbe81b6d3c3ed9))
* **ui:** Show more similar transactions at a time. ([f2a7d5b](https://github.com/monetr/monetr/commit/f2a7d5b49e768fb8c1ada06a0878e6a5e0dd1507))
* Update README ([f9d011f](https://github.com/monetr/monetr/commit/f9d011fd91c05406a12fff7425c42595dfac8fd8))
* Updating readme. ([29a9b4f](https://github.com/monetr/monetr/commit/29a9b4f266da1cfbc7d45b7588e19358b622cc7e))

## [0.15.12](https://github.com/monetr/monetr/compare/v0.15.11...v0.15.12) (2023-09-09)


### Features

* **api:** Improving spending, adding tests ([ce5721f](https://github.com/monetr/monetr/commit/ce5721f1e37111dbc7cabad7634ed5fcbb5cd783))
* **ui:** Switching to pnpm over yarn. ([#1484](https://github.com/monetr/monetr/issues/1484)) ([f3480f9](https://github.com/monetr/monetr/commit/f3480f9d12e0c6dc771261373626f343960f200f))


### Dependencies

* **api:** update module github.com/go-pg/pg/v10 to v10.11.1 ([#1481](https://github.com/monetr/monetr/issues/1481)) ([198ce2c](https://github.com/monetr/monetr/commit/198ce2cdfc5178c13439f64b1ed27a2ddf65a2dc))
* **ui:** update dependency prettier to v2.8.8 ([#1421](https://github.com/monetr/monetr/issues/1421)) ([059c673](https://github.com/monetr/monetr/commit/059c6735e6caf7ec30ade85f1de204c5e783991b))


### Bug Fixes

* **api:** Fix institution status caching. ([5b958e3](https://github.com/monetr/monetr/commit/5b958e38f8ff67b0bbb2643df71e90276f78b142)), closes [#1485](https://github.com/monetr/monetr/issues/1485)
* **build:** Don't need to install hostess, just to remove it on clean. ([e792ad0](https://github.com/monetr/monetr/commit/e792ad02ebae029d3ee7bad8e7bfe6f4a56b7421))
* **build:** Fixed build command on non-linux hosts. ([ceee6e4](https://github.com/monetr/monetr/commit/ceee6e48a36b7b80df66f452a50789b729f7ea61))
* **build:** Fixed licensed permissions ([d665a42](https://github.com/monetr/monetr/commit/d665a42ce823141b40fae3715ab167784fcbd9b5))
* **build:** Fixed permission issue with build on linux. ([5f3854a](https://github.com/monetr/monetr/commit/5f3854a0eaff7f0a4c62c8d8d5e47151a47fc3d4))
* **cache:** Fixed caching for institutions. ([e9ecb6b](https://github.com/monetr/monetr/commit/e9ecb6b5cdfc348b0cb69fa5750408acc2d20f49))
* **ci:** Fixed container versioning. ([81ed465](https://github.com/monetr/monetr/commit/81ed46545b8830bcc7bfc83123aea02d477bd706))
* **ci:** Fixed release pipeline running unneeded step. ([5948746](https://github.com/monetr/monetr/commit/5948746ab983fdf528d7deba277819960855cf54))
* **ci:** Fixing UI build in CI. ([#1482](https://github.com/monetr/monetr/issues/1482)) ([3877588](https://github.com/monetr/monetr/commit/387758887b0c596306790ede0bfaa38949a7c614))
* **dev:** Fixed permission issues on linux for local dev. ([d199d24](https://github.com/monetr/monetr/commit/d199d24954ccc9dc58c911384c489d796788a86a))
* **docs:** Updated to reference pnpm ([#1494](https://github.com/monetr/monetr/issues/1494)) ([61755be](https://github.com/monetr/monetr/commit/61755be4bca298e3669b5f55cfd4ccda0d3475c8)), closes [#1493](https://github.com/monetr/monetr/issues/1493)
* **forecast:** Fixed forecast timing bug. ([057cab9](https://github.com/monetr/monetr/commit/057cab972c85f27c62a68517c79bcdc5040a7429)), closes [#1486](https://github.com/monetr/monetr/issues/1486)
* **makefile:** Add check for pnpm ([#1492](https://github.com/monetr/monetr/issues/1492)) ([434b143](https://github.com/monetr/monetr/commit/434b1431bee629155a8e49fe7fedfa5c6e4c0f08))
* **ui:** Fixed 404 errors from disabled Sentry UI. ([0afef5e](https://github.com/monetr/monetr/commit/0afef5ec0d00f9ad9b86c8502a179a662697818c))
* **ui:** Fixed hot module replacement woes for css and rspack. ([a70e50f](https://github.com/monetr/monetr/commit/a70e50ff7bc9318bb51b039ca8d0a5fba39335b4))
* **ui:** Fixed RSPack config blunder. ([7907a80](https://github.com/monetr/monetr/commit/7907a8088b60d874f20f47e991e3f334c53ac08c))


### Miscellaneous

* **deps:** bump word-wrap from 1.2.3 to 1.2.4 ([#1483](https://github.com/monetr/monetr/issues/1483)) ([63d60de](https://github.com/monetr/monetr/commit/63d60de295425e342b39f7cfc0005ef56beb78bc))
* **docs:** Fixed terminology on landing page. ([dd8c587](https://github.com/monetr/monetr/commit/dd8c587d2111572c436ed55dae8ec97dccfb4a43))
* **docs:** Updated readme with information on development status. ([387a4f5](https://github.com/monetr/monetr/commit/387a4f5a4ba1aec52ced242620ef6968f549ec92))
* **forecast:** Adding test to prove forecasting bug. ([faa9777](https://github.com/monetr/monetr/commit/faa9777f94f989ebf4a30266a7a612f105b989b2))
* Increase resource requests for deployment. ([61c4ee5](https://github.com/monetr/monetr/commit/61c4ee5ea11b09c2a3c978500fc1ba513a8e1279))
* **staging:** Increase max plaid links in staging. ([8771869](https://github.com/monetr/monetr/commit/87718690bd7b05774acd80651499e254c6b9c963))
* **test:** Writing some more tests. ([#1488](https://github.com/monetr/monetr/issues/1488)) ([a2a574d](https://github.com/monetr/monetr/commit/a2a574de41964fa9ccd506b40193bd4cd68ca9d4))
* Tweak ([6e1e1f9](https://github.com/monetr/monetr/commit/6e1e1f9beb2280e26997d7db4184f63c12e77410))
* **ui:** Removing yarn.lock ([43b9c47](https://github.com/monetr/monetr/commit/43b9c4719b1c864f6afa397b477ede86693cecba))
* Updating LICENSE. ([531f829](https://github.com/monetr/monetr/commit/531f8293228f6efd61f63b663bdf5119eec29a54))
* Working on better code for spending ([4bc9c2c](https://github.com/monetr/monetr/commit/4bc9c2ccab0ce2e5678a86b3c3f4c3e7ee573d34))

## [0.15.11](https://github.com/monetr/monetr/compare/v0.15.10...v0.15.11) (2023-07-09)


### Bug Fixes

* **build:** Tweaking new gitlab deployment ([080fd50](https://github.com/monetr/monetr/commit/080fd5054b92ff9fa74afaa3fb77384911c82a3e))

## [0.15.10](https://github.com/monetr/monetr/compare/v0.15.9...v0.15.10) (2023-07-09)


### Features

* **api:** Adding an endpoint to request a single spending object. ([4e18a82](https://github.com/monetr/monetr/commit/4e18a825d2adce4aafb340c4ed04857568a75944))
* **deploy:** Switching to GitLab for deployments ([#1474](https://github.com/monetr/monetr/issues/1474)) ([66aef0b](https://github.com/monetr/monetr/commit/66aef0b94c780f76d4a0f190bf8cd0f315410aa7))


### Bug Fixes

* **api:** Fixed institution API bug, bumped plaid to v14 ([67d26b3](https://github.com/monetr/monetr/commit/67d26b357d04e1af0e3b1c6c1f993c233f01d748)), closes [#1472](https://github.com/monetr/monetr/issues/1472)
* **test:** Fixed test failures from plaid upgrade. ([bce914e](https://github.com/monetr/monetr/commit/bce914ecd24a03a62cadb0f6b41e7127e6b0d0c0))


### Miscellaneous

* **deps:** bump tough-cookie from 4.1.2 to 4.1.3 ([#1473](https://github.com/monetr/monetr/issues/1473)) ([fcb8944](https://github.com/monetr/monetr/commit/fcb8944a5e647260c1f223bb91e5a53c5abb06df))

## [0.15.9](https://github.com/monetr/monetr/compare/v0.15.8...v0.15.9) (2023-07-06)


### Features

* **api:** Added proper forecast endpoint. ([584245b](https://github.com/monetr/monetr/commit/584245b3e00f5fcaaa84c3ade89538bc9af3759a))


### Bug Fixes

* **bug:** Fixed DTStart bug in rrule processing. ([#1468](https://github.com/monetr/monetr/issues/1468)) ([c9cf496](https://github.com/monetr/monetr/commit/c9cf496fa94a7f37a9b568f4e2f59067bfd4daa1))
* **bug:** Fixed weird pointer issue with spending backdates. ([5d1976f](https://github.com/monetr/monetr/commit/5d1976f3ebea9099b432cbf16a8251ad3ad82b7d))

## [0.15.8](https://github.com/monetr/monetr/compare/v0.15.7...v0.15.8) (2023-07-05)


### Bug Fixes

* **forecast:** Fixed paused goals affecting funding forecast. ([f4acc3a](https://github.com/monetr/monetr/commit/f4acc3aedce84fb15a4d22ad27cc8378a6d68daa))

## [0.15.7](https://github.com/monetr/monetr/compare/v0.15.6...v0.15.7) (2023-07-02)


### Features

* **sentry:** Added plaid.institution_id tag to Plaid webhooks. ([37b4141](https://github.com/monetr/monetr/commit/37b4141a9d648a73167f00eadd56f8e6fbdc90f8))


### Bug Fixes

* Changing terminology to Free-To-Use. ([#1458](https://github.com/monetr/monetr/issues/1458)) ([0e3922d](https://github.com/monetr/monetr/commit/0e3922d88fd264389af35834e8e087e047f3c2e7))


### Miscellaneous

* Tweaking makefile defailt task ([029a093](https://github.com/monetr/monetr/commit/029a093531477e17d74ab2f3b841e84e73aa5b3b))
* Updated README ([71d1944](https://github.com/monetr/monetr/commit/71d19448ca8ba439a73ecd002b9075cd5eb132e7))

## [0.15.6](https://github.com/monetr/monetr/compare/v0.15.5...v0.15.6) (2023-06-26)


### Bug Fixes

* **stripe:** Rolling back stripe to v72. ([54de022](https://github.com/monetr/monetr/commit/54de022089359a7e2bad3e4582b64b50ee2d2ae8))

## [0.15.5](https://github.com/monetr/monetr/compare/v0.15.4...v0.15.5) (2023-06-26)


### Bug Fixes

* **stripe:** Fixing issue with echo handler and stripe ([d7ba189](https://github.com/monetr/monetr/commit/d7ba1893b4e3a9f19c31d28861d6aaae2fc73b3e))

## [0.15.4](https://github.com/monetr/monetr/compare/v0.15.3...v0.15.4) (2023-06-26)


### Bug Fixes

* **build:** Fixed third party notice dependency in release pipeline. ([4ef494b](https://github.com/monetr/monetr/commit/4ef494bcd8042a626158c97ce11c2498076df368)), closes [#1456](https://github.com/monetr/monetr/issues/1456)
* **build:** Fixed typo in release pipeline. ([6e31689](https://github.com/monetr/monetr/commit/6e3168958d9a65b8fcad19751db74aad22e64cf3))
* **stripe:** Fixed billing issue. ([da0276e](https://github.com/monetr/monetr/commit/da0276e4326de8177646c0c3486972af321db908)), closes [#1459](https://github.com/monetr/monetr/issues/1459)


### Miscellaneous

* **deps:** Bumping simple-icons to the latest version ([a8cecfa](https://github.com/monetr/monetr/commit/a8cecfa9beed6539b1ed1b401a45d03db83e644d))
* Whitespace. ([75ab8fc](https://github.com/monetr/monetr/commit/75ab8fcf63f9ddbb4d97794a8c39a58749435485))

## [0.15.3](https://github.com/monetr/monetr/compare/v0.15.2...v0.15.3) (2023-06-23)


### Features

* **build:** Improved license build step ([#1438](https://github.com/monetr/monetr/issues/1438)) ([83f4e3b](https://github.com/monetr/monetr/commit/83f4e3b1eb0424e75b226bea213d785ccb5bad5c))
* **ui:** Added support for MSW in storybook. ([c1c132e](https://github.com/monetr/monetr/commit/c1c132e150a5e944630bb5c6b8e714d6136546ab))
* **ui:** Improve text field required support. ([e73e0f3](https://github.com/monetr/monetr/commit/e73e0f3e01b1e2f3c8c6dcd3941e7061bb1b88ad))
* **ui:** Improved appearance of new text fields in error state. ([5f81bbd](https://github.com/monetr/monetr/commit/5f81bbd359b9b1f8369b1cdd49d1cd9ec07297e3))
* **ui:** Significant improvements to new register + components. ([b8a5498](https://github.com/monetr/monetr/commit/b8a54981456d33433e9a5a32bbf1033843c49d62))
* **ui:** Starting to work on the new expenses view. ([340eb91](https://github.com/monetr/monetr/commit/340eb917e83c640f608e153ee3a75c24130b8e63))


### Bug Fixes

* **build:** Fixed issue with container missing third party notices. ([2ceb7bb](https://github.com/monetr/monetr/commit/2ceb7bb2f417e527a6b53cd67f2d98cac6fae8e7))
* **build:** Fixing build not including third party notices. ([#1447](https://github.com/monetr/monetr/issues/1447)) ([14d5627](https://github.com/monetr/monetr/commit/14d5627cd01dd29b9368aa46e22d219fa5c46a21)), closes [#1442](https://github.com/monetr/monetr/issues/1442)
* **deps:** Fixed plaid version update to v3. ([#1453](https://github.com/monetr/monetr/issues/1453)) ([efd47d1](https://github.com/monetr/monetr/commit/efd47d1af59e2b56541745758f60200948e833b6))
* **deps:** Fixed stripe dependency update to v74. ([#1449](https://github.com/monetr/monetr/issues/1449)) ([1c72fc5](https://github.com/monetr/monetr/commit/1c72fc5b865d5a71af062d0b4036d2efe52a734a))
* **plaid:** Fixed an issue with Plaid update callback syncing. ([#1446](https://github.com/monetr/monetr/issues/1446)) ([6e03f0b](https://github.com/monetr/monetr/commit/6e03f0b835192e5b55ff37dcd66eeef41f5c0488)), closes [#1445](https://github.com/monetr/monetr/issues/1445)
* **ui:** Broke formik hook for MButton out. ([5a46253](https://github.com/monetr/monetr/commit/5a4625344a672ab36ec53df234bfc42234366a2b))
* **ui:** Fixed storybook spacing for text field. ([42c89c6](https://github.com/monetr/monetr/commit/42c89c67d4f755e78c0208fc584e126a28bf84cb))


### Dependencies

* **api:** update module github.com/mileusna/useragent to v1.3.3 ([#1433](https://github.com/monetr/monetr/issues/1433)) ([e1410c7](https://github.com/monetr/monetr/commit/e1410c703fb45d787b96e33c9d700c090758fb29))
* **api:** update module github.com/stripe/stripe-go/v72 to v74 ([#1435](https://github.com/monetr/monetr/issues/1435)) ([3ac0f3d](https://github.com/monetr/monetr/commit/3ac0f3d1ff32f1ad9d1e8258e88581cc63b1a671))


### Miscellaneous

* **deps-dev:** bump semver from 7.3.8 to 7.5.2 ([#1448](https://github.com/monetr/monetr/issues/1448)) ([b497f47](https://github.com/monetr/monetr/commit/b497f4700f4efc900d9b48c873363fee41817566))
* **deps:** Cleaning up old deps ([9b7d7e8](https://github.com/monetr/monetr/commit/9b7d7e808dbc86ca088c5a662c73aeb4c5021ffa))
* **ui:** Eslint new register screen. ([f307128](https://github.com/monetr/monetr/commit/f3071285d424328d47ffde6d560575796c14d664))
* **ui:** Improve appearance of new sidebar button. ([3d7448f](https://github.com/monetr/monetr/commit/3d7448f7992c78cba7360ff099bc1b3e8a949e22))
* **ui:** Removed Roboto font. ([ad3fda1](https://github.com/monetr/monetr/commit/ad3fda176beaeb21714b1db7a1be421f6c8b9360))

## [0.15.2](https://github.com/monetr/monetr/compare/v0.15.1...v0.15.2) (2023-06-18)


### Bug Fixes

* **api:** Fixed health endpoint sending traces to sentry. ([4031f0d](https://github.com/monetr/monetr/commit/4031f0dc1510bb2d202489b54b8a0b20c2234fd5))
* **deps:** Fixed rspack builds faling. ([cae4992](https://github.com/monetr/monetr/commit/cae4992d2566f284a43275c8cc481ec07efbc887))


### Miscellaneous

* **ci:** Create gitlab-ci ([deca887](https://github.com/monetr/monetr/commit/deca887c9080cbc04d4486c8b05d0303d46f76ca))
* Removed gitlab-ci for now ([c551fb1](https://github.com/monetr/monetr/commit/c551fb182e8f46feaf9dea1ad89d359c98986fcf))
* Updated third party notice ([6228ade](https://github.com/monetr/monetr/commit/6228ade508d2475d852ec684d1570d907476618f))


### Dependencies

* **api:** update module cloud.google.com/go/kms to v1.11.0 ([#1429](https://github.com/monetr/monetr/issues/1429)) ([5d4246b](https://github.com/monetr/monetr/commit/5d4246b4cb07ea26929b5d70a09ffdf6c7d5a122))
* **api:** update module github.com/plaid/plaid-go to v3 ([#1434](https://github.com/monetr/monetr/issues/1434)) ([ce0e142](https://github.com/monetr/monetr/commit/ce0e14273c84a57fb306b7f77207d8bc8ed015ae))
* **ui:** update dependency @rspack/binding-linux-x64-gnu to v0.2.1 ([#1427](https://github.com/monetr/monetr/issues/1427)) ([9694421](https://github.com/monetr/monetr/commit/96944211cd5b7ed4b150ff25123374df25f2b9f8))
* **ui:** update dependency @rspack/cli to v0.2.1 ([#1428](https://github.com/monetr/monetr/issues/1428)) ([ab5ba9e](https://github.com/monetr/monetr/commit/ab5ba9e371c919e074f4c0dbe2d768846267ff89))
* **ui:** update dependency @types/react to v18.2.8 ([#1419](https://github.com/monetr/monetr/issues/1419)) ([ee03a3e](https://github.com/monetr/monetr/commit/ee03a3e06a2aa40638a32c1a978182daf77650a6))
* **ui:** update dependency postcss to v8.4.24 ([#1420](https://github.com/monetr/monetr/issues/1420)) ([3bf978c](https://github.com/monetr/monetr/commit/3bf978cc77ab3286802c5aa91d751cac74420451))
* **ui:** update dependency react-refresh-typescript to v2.0.9 ([#1422](https://github.com/monetr/monetr/issues/1422)) ([24a64b3](https://github.com/monetr/monetr/commit/24a64b3142d193ac6ab916d8bd65597ef60c0898))
* **ui:** update dependency ts-loader to v9.4.3 ([#1425](https://github.com/monetr/monetr/issues/1425)) ([31366ba](https://github.com/monetr/monetr/commit/31366ba44979441a584d68b0785b192b53c73930))
* **ui:** update react monorepo ([#1431](https://github.com/monetr/monetr/issues/1431)) ([388a157](https://github.com/monetr/monetr/commit/388a1579fcb754f56514e17fd37341a73b200989))

## [0.15.1](https://github.com/monetr/monetr/compare/v0.15.0...v0.15.1) (2023-06-06)


### Bug Fixes

* **ci:** Fixed renovatebot config ([a5466d2](https://github.com/monetr/monetr/commit/a5466d2ed96ac0aa11e6f46a059ad266e498e9b1))
* **ui:** Fixed permission policy header. ([f725c7a](https://github.com/monetr/monetr/commit/f725c7aa0410ac17a9d54e57c428f6900403f5a1)), closes [#1407](https://github.com/monetr/monetr/issues/1407)


### Dependencies

* **api:** update module github.com/alicebob/miniredis/v2 to v2.30.3 ([#1408](https://github.com/monetr/monetr/issues/1408)) ([4321ece](https://github.com/monetr/monetr/commit/4321ece915a8d0eaaf415e580337118ee46b95ee))
* **api:** update module github.com/nyaruka/phonenumbers to v1.1.7 ([#1409](https://github.com/monetr/monetr/issues/1409)) ([2e8b6a6](https://github.com/monetr/monetr/commit/2e8b6a61849370cddf8f38ff0ae73b29e5f8e845))
* **api:** update module github.com/sirupsen/logrus to v1.9.3 ([#1416](https://github.com/monetr/monetr/issues/1416)) ([2cb1adf](https://github.com/monetr/monetr/commit/2cb1adfb109eab8e7bc22a8a42154a28242fe844))
* **api:** update module github.com/stretchr/testify to v1.8.4 ([#1417](https://github.com/monetr/monetr/issues/1417)) ([d5ca544](https://github.com/monetr/monetr/commit/d5ca5447f09744117a5e3687cd4a66c2d9bc3a66))
* **api:** update module google.golang.org/api to v0.125.0 ([#1376](https://github.com/monetr/monetr/issues/1376)) ([05cd04b](https://github.com/monetr/monetr/commit/05cd04bc90f08e9b95692b2a745afdbf3cced7f1))
* **renovate:** update jamesives/github-pages-deploy-action action to v4.4.2 ([#1418](https://github.com/monetr/monetr/issues/1418)) ([1b84fe2](https://github.com/monetr/monetr/commit/1b84fe2acd16d8b4ce96f8154735b3ec9817a348))
* **ui:** update dependency @rspack/binding-linux-x64-gnu to v0.2.0 ([#1411](https://github.com/monetr/monetr/issues/1411)) ([707a75a](https://github.com/monetr/monetr/commit/707a75aae7adfaa95426f55f239114ab07a68b91))
* **ui:** update dependency @rspack/cli to v0.2.0 ([#1412](https://github.com/monetr/monetr/issues/1412)) ([fed3c62](https://github.com/monetr/monetr/commit/fed3c62f96002e024eee27e5d5197e903507bf05))
* **ui:** update dependency notistack to v3 ([#1414](https://github.com/monetr/monetr/issues/1414)) ([5f525a8](https://github.com/monetr/monetr/commit/5f525a8ac409588a5e1d181da52382c94872deca))
* **ui:** update dependency tailwindcss to v3.3.2 ([#1413](https://github.com/monetr/monetr/issues/1413)) ([b0a1f59](https://github.com/monetr/monetr/commit/b0a1f599387e0cd1f1f2dec898ade24d2b25d58c))
* **ui:** update dependency typescript to v5 ([#1415](https://github.com/monetr/monetr/issues/1415)) ([6245a63](https://github.com/monetr/monetr/commit/6245a6305a2c580ef85c8736be8776d2dea3a82f))
* **ui:** update storybook monorepo ([#1410](https://github.com/monetr/monetr/issues/1410)) ([60727e6](https://github.com/monetr/monetr/commit/60727e65678cf32fe1ef72b17abf729e4c8ca2da))


### Miscellaneous

* **ui:** Added logo to the new reigster screen ([2847e8a](https://github.com/monetr/monetr/commit/2847e8ae807df99545ea4b58449ade974f5ceb47))
* **ui:** Improving monetr UI components. ([6515b5f](https://github.com/monetr/monetr/commit/6515b5f7bdbf8b88cfe68ea5caee46b925157107))
* **ui:** Tweaked colors for new sidebar ([e244aa6](https://github.com/monetr/monetr/commit/e244aa6f37f38ff16e3c877e8e9fce9511a2f719))
* Updated NOTICE ([3b76913](https://github.com/monetr/monetr/commit/3b7691358aef096002bb9a1a7b9ddd32bfbd7245))

## [0.15.0](https://github.com/monetr/monetr/compare/v0.14.10...v0.15.0) (2023-06-06)


### ⚠ BREAKING CHANGES

* **helm:** Fixed ingress resource ([#1405](https://github.com/monetr/monetr/issues/1405))
* **api:** Deprecating kataras/iris, moving to echo. ([#1396](https://github.com/monetr/monetr/issues/1396))

### Features

* **api:** Deprecating kataras/iris, moving to echo. ([#1396](https://github.com/monetr/monetr/issues/1396)) ([52db2b9](https://github.com/monetr/monetr/commit/52db2b9c16e43b7ed6969ef08782cb2ee7b9555b))
* **server:** Improved permission policy header. ([6b4a47a](https://github.com/monetr/monetr/commit/6b4a47aa38567ffdd034aa7a97ce4d45e7d98339))
* **ui:** Adding new captcha component for new views. ([400d5fd](https://github.com/monetr/monetr/commit/400d5fdefeeb5a31a1a43734265d184da55a7fb2))


### Bug Fixes

* **api:** Fixed interface conversion panic in forecasting endpoint. ([4b05fbe](https://github.com/monetr/monetr/commit/4b05fbecb077663f246409d900a5db76e8877f28)), closes [#1401](https://github.com/monetr/monetr/issues/1401)
* **build:** Fix github action variable script ([#1404](https://github.com/monetr/monetr/issues/1404)) ([45af10c](https://github.com/monetr/monetr/commit/45af10c8db37a1e567724151317e2b6675e65915))
* **helm:** Fixed ingress resource ([#1405](https://github.com/monetr/monetr/issues/1405)) ([b3c27e1](https://github.com/monetr/monetr/commit/b3c27e15de75123934673839f5cf306672a3b6d2)), closes [#1403](https://github.com/monetr/monetr/issues/1403)
* **ui:** Fixed bug where UI was not being built right in CI. ([ff1b51e](https://github.com/monetr/monetr/commit/ff1b51ecb0ec7150a33d209f7157bf23cf45ec13))


### Miscellaneous

* **make:** Fixed typo in makefile ([3ba1980](https://github.com/monetr/monetr/commit/3ba1980adafe786ca8f025b6ac9b2a22dbed3a55))
* release 0.15.0 ([45b4a77](https://github.com/monetr/monetr/commit/45b4a776ace3e36bb9bdd850249235c41b67c639))
* Removing old swag files ([8fda6a3](https://github.com/monetr/monetr/commit/8fda6a307fcb2136893ef9a5be9f34e34634dca9))
* **ui:** Added completed view for new forgot password UI. ([64f460b](https://github.com/monetr/monetr/commit/64f460b3fbb318ce3e2ebae6429f8c81f348eea6))

## [0.14.10](https://github.com/monetr/monetr/compare/v0.14.9...v0.14.10) (2023-05-22)


### Bug Fixes

* **api:** Fixed bug preventing transfers from working. ([c8259d8](https://github.com/monetr/monetr/commit/c8259d82b94cfa59af4b2b29f2610950d6700c7e)), closes [#1397](https://github.com/monetr/monetr/issues/1397)
* **story:** Added more viewports to storybook. ([a4efc07](https://github.com/monetr/monetr/commit/a4efc07c23a934477253f25431481987a055c4f8)), closes [#1399](https://github.com/monetr/monetr/issues/1399)
* **story:** Improved storybook rspack config. ([ec87531](https://github.com/monetr/monetr/commit/ec8753135004dc8001e442995f46810353cb83d5))
* **ui:** Removing old ReCAPTCHA library. ([31cbac1](https://github.com/monetr/monetr/commit/31cbac1a2dafdf149ddb799bfed1af3871587a3a))


### Dependencies

* **api:** update module github.com/alicebob/miniredis/v2 to v2.30.2 ([#1387](https://github.com/monetr/monetr/issues/1387)) ([2bc05b1](https://github.com/monetr/monetr/commit/2bc05b113e5dda67b959fe06fe77c98a57ded111))


### Miscellaneous

* **deps:** Cleaned unused deps out of UI, updated notice. ([5d48197](https://github.com/monetr/monetr/commit/5d48197a7c672d7cf9f06c71d38a0c952687c361))

## [0.14.9](https://github.com/monetr/monetr/compare/v0.14.8...v0.14.9) (2023-05-20)


### Features

* **config:** Allow Plaid to be disabled via the config. ([4d3ab57](https://github.com/monetr/monetr/commit/4d3ab57a3d1a36eeb85c4687e34edf40b196808b))
* **ui:** Adding storybook support, improved webpack. ([#1391](https://github.com/monetr/monetr/issues/1391)) ([a56effa](https://github.com/monetr/monetr/commit/a56effa60c44982cfa79c224b8f35c5cc0cc9033))
* **ui:** Building out new forgot password screen. ([#1392](https://github.com/monetr/monetr/issues/1392)) ([3c13507](https://github.com/monetr/monetr/commit/3c13507b260d414e50d94ae112816c290044ffc1))
* **ui:** Use rspack instead of webpack going forward. ([#1393](https://github.com/monetr/monetr/issues/1393)) ([5231979](https://github.com/monetr/monetr/commit/52319798f29ea03ad598639aef58f36102c21741))


### Bug Fixes

* **test:** Fixed tests failing following Plaid config change. ([d83bb50](https://github.com/monetr/monetr/commit/d83bb505e2c3a499a4220007f90d89fad02adebf))


### Dependencies

* **ui:** update dependency @ebay/nice-modal-react to v1.2.10 ([#1383](https://github.com/monetr/monetr/issues/1383)) ([9a25890](https://github.com/monetr/monetr/commit/9a25890191340d42bfb02e29e8d981a8b4091c5c))
* **ui:** update react monorepo ([#1377](https://github.com/monetr/monetr/issues/1377)) ([dc241ab](https://github.com/monetr/monetr/commit/dc241abbb3a3dab7dc2a7a4fe906caf617f6fa07))


### Documentation

* **spending:** Adding more documentation for the Spending API. ([78b9987](https://github.com/monetr/monetr/commit/78b9987e5204c16530cf5a39dd73119e97c9873e))


### Miscellaneous

* **build:** Added `make lite` command to skip notice gen. ([bbdc0df](https://github.com/monetr/monetr/commit/bbdc0df00deadcfa02b3ef4c52d3a90b22ea9af8))
* **dev:** Removed lingering vault reference for local development. ([192f8a9](https://github.com/monetr/monetr/commit/192f8a9e6344f932aa5d16d7da6e6fe4389a001e))

## [0.14.8](https://github.com/monetr/monetr/compare/v0.14.7...v0.14.8) (2023-04-26)


### Bug Fixes

* **job:** Improved background job diagnostics. ([ca2b3d3](https://github.com/monetr/monetr/commit/ca2b3d3f8210104578126e7e348578a9d629f509))
* **ui:** Added Discord to the about view "Getting Help" section. ([972044b](https://github.com/monetr/monetr/commit/972044b46dde3a1bf53ed98ccbdfdb3f0cddbe4d)), closes [#1126](https://github.com/monetr/monetr/issues/1126)
* **ui:** Fixed color of TOS and privacy policy links. ([a0e1bb6](https://github.com/monetr/monetr/commit/a0e1bb639e7aa557b717bd04e2e76dac94663549))


### Dependencies

* **api:** update module cloud.google.com/go/kms to v1.10.1 ([#1382](https://github.com/monetr/monetr/issues/1382)) ([aeb032f](https://github.com/monetr/monetr/commit/aeb032f87c4c17eafceac833e98bb0f2091dbb0e))


### Miscellaneous

* **sync:** Adjust sync frequency for Plaid. ([61e2d1b](https://github.com/monetr/monetr/commit/61e2d1bc304de0414dc988f45e8659565547a652))
* Updating NOTICE ([a75e93b](https://github.com/monetr/monetr/commit/a75e93b950d9dd596ee290c8d65a7b7dd13aaa2d))

## [0.14.7](https://github.com/monetr/monetr/compare/v0.14.6...v0.14.7) (2023-04-01)


### Features

* **plaid:** Transitioning to Plaid sync for all links. ([a17e698](https://github.com/monetr/monetr/commit/a17e698fa2804f1c8826c7575cd40490cbf7a55c))


### Dependencies

* **api:** update module github.com/getsentry/sentry-go to v0.20.0 ([#1379](https://github.com/monetr/monetr/issues/1379)) ([7957e61](https://github.com/monetr/monetr/commit/7957e6156c5ff78b60b03816ec977a3054fe036a))

## [0.14.6](https://github.com/monetr/monetr/compare/v0.14.5...v0.14.6) (2023-03-30)


### Bug Fixes

* **sync:** Fixed plaid sync only doing 500 updates at a time. ([3e7261c](https://github.com/monetr/monetr/commit/3e7261cde9d2155b9c58ef773e22db25fa33b088))


### Miscellaneous

* Bump license copyright year. ([6ec9ef8](https://github.com/monetr/monetr/commit/6ec9ef8f84a0bb458489633b588e5fb5b87e4761))
* Correcting changelog ([939a4e6](https://github.com/monetr/monetr/commit/939a4e6669966ecc0ac673c5f62545063808feb5))
* **docs:** Bump documentation copyright year. ([14b0233](https://github.com/monetr/monetr/commit/14b0233944e3a73da487f2a0b95d63139db1878b))
* Update NOTICE file ([c9be0d0](https://github.com/monetr/monetr/commit/c9be0d0cda16f91fe5f83c57c34fb498b3df0364))

## [0.14.5](https://github.com/monetr/monetr/compare/v0.14.4...v0.14.5) (2023-03-30)



### Bug Fixes

* **ui:** Fixed requesting more transactions. ([#1367](https://github.com/monetr/monetr/issues/1367)) ([2e4b869](https://github.com/monetr/monetr/commit/2e4b8695e5a19be370fe6eb98ed6b5e3ab4ad00d)), closes [#1331](https://github.com/monetr/monetr/issues/1331)


### Miscellaneous

* **config:** Removing unused config references. ([d7d2d18](https://github.com/monetr/monetr/commit/d7d2d184ded77b574a960ca35d2257fa28cda3e3))
* **renovate:** Tweaked renovate config for commits. ([00023fc](https://github.com/monetr/monetr/commit/00023fce24294f24f06b9b9b05d21b2ecb9af106))
* Tweak Makefile to fix CI ([7795bc8](https://github.com/monetr/monetr/commit/7795bc81fbea073aee967ebc21764cffdd78e370))


### Dependencies

* **api:** update module cloud.google.com/go/kms to v1.10.0 ([#1362](https://github.com/monetr/monetr/issues/1362)) ([e788ae1](https://github.com/monetr/monetr/commit/e788ae1266a716c76f25df1c3dd8a6e3b35080d6))
* **api:** update module github.com/gavv/httpexpect/v2 to v2.14.0 ([#1363](https://github.com/monetr/monetr/issues/1363)) ([ce964be](https://github.com/monetr/monetr/commit/ce964bebe8445fbecab48ac8c463460d74d32ceb))
* **api:** update module github.com/getsentry/sentry-go to v0.19.0 ([#1364](https://github.com/monetr/monetr/issues/1364)) ([3b45740](https://github.com/monetr/monetr/commit/3b45740c1c8c9737fe3672b8d53c829fe8634cc5))
* **api:** update module github.com/golang-jwt/jwt/v4 to v4.5.0 ([#1365](https://github.com/monetr/monetr/issues/1365)) ([51a6f32](https://github.com/monetr/monetr/commit/51a6f322f972ab544ca70e3f6c27b945995061d1))
* **api:** update module github.com/jarcoal/httpmock to v1.3.0 ([#1372](https://github.com/monetr/monetr/issues/1372)) ([31ce6fd](https://github.com/monetr/monetr/commit/31ce6fd59839216e439894d701d0187a2341514b))
* **api:** update module github.com/spf13/viper to v1.15.0 ([#1373](https://github.com/monetr/monetr/issues/1373)) ([af3dc35](https://github.com/monetr/monetr/commit/af3dc3527c64656fc1c4859d1a6d91814bd3924f))
* **go:** Upgrading Golang to 1.20.2 ([7218ba2](https://github.com/monetr/monetr/commit/7218ba2ebea50cfe68a95ae8cde4f2dbdbfa5afb))
* **ui:** update dependency tailwindcss to v3.2.7 ([#1358](https://github.com/monetr/monetr/issues/1358)) ([58c8f84](https://github.com/monetr/monetr/commit/58c8f8402728e86075f5bc9400e225266278fbde))
* **ui:** update dependency webpack to v5.76.2 ([#1360](https://github.com/monetr/monetr/issues/1360)) ([5a29f9b](https://github.com/monetr/monetr/commit/5a29f9b316982a0018613a6e3b83c7c9e265ab14))
* **ui:** update react monorepo ([#1361](https://github.com/monetr/monetr/issues/1361)) ([edc1ab1](https://github.com/monetr/monetr/commit/edc1ab11eadaf5638bae7e050e98f8b366a1aa17))

## [0.14.4](https://github.com/monetr/monetr/compare/v0.14.3...v0.14.4) (2023-03-15)


### Features

* **api:** Adding support for Plaid sync endpoint. ([#1333](https://github.com/monetr/monetr/issues/1333)) ([39780a1](https://github.com/monetr/monetr/commit/39780a13d36d96e301b0b2031c32514ece4efafd))
* **container:** Container now runs as user monetr/1000 instead of root. ([9e269bc](https://github.com/monetr/monetr/commit/9e269bc77f0fbc75129bdad10707d4abdb1cc59c))


### Bug Fixes

* package.json & yarn.lock to reduce vulnerabilities ([#1334](https://github.com/monetr/monetr/issues/1334)) ([ee67ec9](https://github.com/monetr/monetr/commit/ee67ec9e4777d0f7203668c0221c58816751d7aa))
* **ui:** Fixed bank logo showing on manual links. ([0c80eb1](https://github.com/monetr/monetr/commit/0c80eb14618e49d957a476de902b1a24b94fce1e)), closes [#1337](https://github.com/monetr/monetr/issues/1337)
* **ui:** Fixed bug showing duplicate link error. ([ef23cf5](https://github.com/monetr/monetr/commit/ef23cf51af242035dcb1e0cb847fead6d8f57d2e))


### Dependencies

* **api:** update github.com/iris-contrib/middleware/cors digest to 425b08b ([#1267](https://github.com/monetr/monetr/issues/1267)) ([bb20a80](https://github.com/monetr/monetr/commit/bb20a8097edd458dea9b5e07d2fdafa224b12dad))
* **api:** update github.com/iris-contrib/middleware/cors digest to b568fe9 ([#1345](https://github.com/monetr/monetr/issues/1345)) ([e17a856](https://github.com/monetr/monetr/commit/e17a85626301849b7375264a7d8ceeeb8f5c3395))
* **api:** update module github.com/alicebob/miniredis/v2 to v2.30.0 ([#1293](https://github.com/monetr/monetr/issues/1293)) ([059b1fc](https://github.com/monetr/monetr/commit/059b1fc2593c10fe1e732e001eb15884b58ffd40))
* **api:** update module github.com/alicebob/miniredis/v2 to v2.30.1 ([#1348](https://github.com/monetr/monetr/issues/1348)) ([19bbd16](https://github.com/monetr/monetr/commit/19bbd16c68df551886b5642edfaafc03ae989526))
* **api:** update module github.com/brianvoe/gofakeit/v6 to v6.20.2 ([#1338](https://github.com/monetr/monetr/issues/1338)) ([62d1d20](https://github.com/monetr/monetr/commit/62d1d207edc7dd43b64226abb8cb1b833e6912d5))
* **api:** update module github.com/nyaruka/phonenumbers to v1.1.6 ([#1300](https://github.com/monetr/monetr/issues/1300)) ([f2cc640](https://github.com/monetr/monetr/commit/f2cc6406bccdde1c2a8f289d4d8a024a1c79d85d))
* **api:** update module github.com/prometheus/client_golang to v1.14.0 ([#1301](https://github.com/monetr/monetr/issues/1301)) ([b5238c5](https://github.com/monetr/monetr/commit/b5238c56d806caa3feeed44d76693825d367dec4))
* **api:** update module github.com/stretchr/testify to v1.8.2 ([#1339](https://github.com/monetr/monetr/issues/1339)) ([2c7b86e](https://github.com/monetr/monetr/commit/2c7b86e43bb704b524cfb21907ea6ed94890236c))
* **ui:** update dependency @ebay/nice-modal-react to v1.2.9 ([#1341](https://github.com/monetr/monetr/issues/1341)) ([2631a6b](https://github.com/monetr/monetr/commit/2631a6b3a03fbc17162b600a7d7ce93345de45f4))
* **ui:** update dependency @swc/core to v1.3.38 ([#1320](https://github.com/monetr/monetr/issues/1320)) ([1d2327a](https://github.com/monetr/monetr/commit/1d2327a819ca5e51c64fb7dcd87560469f585e31))
* **ui:** update dependency @swc/core to v1.3.40 ([#1350](https://github.com/monetr/monetr/issues/1350)) ([ea62576](https://github.com/monetr/monetr/commit/ea625763603dd9c4ae5aa9672020b7da7e93d7c6))
* **ui:** update dependency @types/ramda to v0.28.23 ([#1332](https://github.com/monetr/monetr/issues/1332)) ([1b5cd87](https://github.com/monetr/monetr/commit/1b5cd87832e6d15dbeb6c4ff9261ba904c376caa))
* **ui:** update dependency autoprefixer to v10.4.14 ([#1352](https://github.com/monetr/monetr/issues/1352)) ([494e829](https://github.com/monetr/monetr/commit/494e829c875b97d3f75baf565bfd16c2b44cb0ba))
* **ui:** update dependency immer to v9.0.19 ([#1342](https://github.com/monetr/monetr/issues/1342)) ([aae5c6a](https://github.com/monetr/monetr/commit/aae5c6ac6cb21d2f5da40f87db79a779f45721c4))
* **ui:** update dependency ini to v3.0.1 ([#1234](https://github.com/monetr/monetr/issues/1234)) ([a72e440](https://github.com/monetr/monetr/commit/a72e440f16ea84c68815ab404cf92b64303933a3))
* **ui:** update dependency mini-css-extract-plugin to v2.7.3 ([#1343](https://github.com/monetr/monetr/issues/1343)) ([d19431c](https://github.com/monetr/monetr/commit/d19431c6668ffb15f5255fa466d2d5d7b3fd0b76))
* **ui:** update dependency prettier to v2.8.4 ([#1344](https://github.com/monetr/monetr/issues/1344)) ([c14b748](https://github.com/monetr/monetr/commit/c14b748bb90d4d6b0c847d91735d33ebb4d51241))
* **ui:** update dependency react-query to v3.39.3 ([#1353](https://github.com/monetr/monetr/issues/1353)) ([f737d51](https://github.com/monetr/monetr/commit/f737d510f2ba01a485eb7e9131718dc9c67a2156))
* **ui:** update dependency react-refresh-typescript to v2.0.8 ([#1354](https://github.com/monetr/monetr/issues/1354)) ([747bb33](https://github.com/monetr/monetr/commit/747bb3398201af5b98bb5b14c8db1ad27e829687))
* **ui:** update dependency rrule to v2.7.2 ([#1355](https://github.com/monetr/monetr/issues/1355)) ([5620ebf](https://github.com/monetr/monetr/commit/5620ebf48a356e6a3c46f8c4facd5838da2e01ee))
* **ui:** update dependency style-loader to v3.3.2 ([#1356](https://github.com/monetr/monetr/issues/1356)) ([196afa9](https://github.com/monetr/monetr/commit/196afa9a1c21bea892e58aaccd2b26901288be99))
* **ui:** update emotion monorepo to v11.10.6 ([#1290](https://github.com/monetr/monetr/issues/1290)) ([fbd987f](https://github.com/monetr/monetr/commit/fbd987f3d64048a163cd98210168f4eef9959d4b))


### Miscellaneous

* **deps-dev:** bump webpack from 5.74.0 to 5.76.0 ([#1346](https://github.com/monetr/monetr/issues/1346)) ([85c01a2](https://github.com/monetr/monetr/commit/85c01a297b6ca5042ee63978ac54765755c7a4a3))
* **deps:** bump dns-packet from 5.3.1 to 5.4.0 ([#1336](https://github.com/monetr/monetr/issues/1336)) ([9b41ab4](https://github.com/monetr/monetr/commit/9b41ab4a25344f91104336d4ec411e446e17e369))
* **deps:** bump google.golang.org/protobuf from 1.29.0 to 1.29.1 ([#1351](https://github.com/monetr/monetr/issues/1351)) ([0f8ef41](https://github.com/monetr/monetr/commit/0f8ef4116b5626cc7aeec7b615c66b355b8b96ca))
* Updating NOTICE ([044bfe2](https://github.com/monetr/monetr/commit/044bfe29837961dfaf13706ac81bc5595f76aa9b))
* Updating NOTICE ([94635bb](https://github.com/monetr/monetr/commit/94635bb206d08d192413346b1616fdc741944992))

## [0.14.3](https://github.com/monetr/monetr/compare/v0.14.2...v0.14.3) (2023-02-27)


### Features

* **api:** Add DTSTART equivalent support to spending/funding. ([#1329](https://github.com/monetr/monetr/issues/1329)) ([4db243e](https://github.com/monetr/monetr/commit/4db243e1472deadb3bd60ef59c3d88daaf4577d3))


### Dependencies

* **api:** update module github.com/kataras/iris/v12 to v12.2.0-beta7 ([#1268](https://github.com/monetr/monetr/issues/1268)) ([8f59835](https://github.com/monetr/monetr/commit/8f59835fc0f6ea4278b745715d142b43af524971))
* **api:** update module github.com/teambition/rrule-go to v1.8.2 ([#1311](https://github.com/monetr/monetr/issues/1311)) ([dbedac8](https://github.com/monetr/monetr/commit/dbedac8ba12bc6b44533eb8e9d36ef03227052b9))
* **ui:** update dependency @mui/x-date-pickers to v5.0.20 ([#1319](https://github.com/monetr/monetr/issues/1319)) ([3cdb27a](https://github.com/monetr/monetr/commit/3cdb27a9af60782c8771fd62bf9a2b547fb4677b))
* **ui:** update dependency eslint to v8.34.0 ([#1321](https://github.com/monetr/monetr/issues/1321)) ([9773c67](https://github.com/monetr/monetr/commit/9773c6704cfb21f44173f90a31bb4005b835cabd))
* **ui:** update dependency eslint-plugin-import to v2.27.5 ([#1322](https://github.com/monetr/monetr/issues/1322)) ([b874e35](https://github.com/monetr/monetr/commit/b874e353c5ee37a2c138883472b7bd5b686a4365))
* **ui:** update dependency eslint-plugin-jest to v27.2.1 ([#1323](https://github.com/monetr/monetr/issues/1323)) ([7f614c5](https://github.com/monetr/monetr/commit/7f614c5cad8c1538b219fe16dd9f22b1c644f62e))
* **ui:** update dependency eslint-plugin-jsx-a11y to v6.7.1 ([#1324](https://github.com/monetr/monetr/issues/1324)) ([14cd9d1](https://github.com/monetr/monetr/commit/14cd9d10f13a5b5acf94930c046367fa496aee60))
* **ui:** update dependency eslint-plugin-react to v7.32.2 ([#1325](https://github.com/monetr/monetr/issues/1325)) ([48b6eb2](https://github.com/monetr/monetr/commit/48b6eb2abafbd93a021ef8f933dc57f82af28136))
* **ui:** update dependency eslint-plugin-simple-import-sort to v10 ([#1327](https://github.com/monetr/monetr/issues/1327)) ([927e27e](https://github.com/monetr/monetr/commit/927e27edbd77ff5415ccb334e9c7719abfe3b327))
* **ui:** update dependency eslint-plugin-testing-library to v5.10.2 ([#1326](https://github.com/monetr/monetr/issues/1326)) ([697d796](https://github.com/monetr/monetr/commit/697d796a2cb579fa277d1c88943ceae32ab1082b))
* **ui:** update dependency eslint-webpack-plugin to v4 ([#1328](https://github.com/monetr/monetr/issues/1328)) ([a453160](https://github.com/monetr/monetr/commit/a453160550fb779e768c8df5d8f15b6d2d2ee0cd))
* **ui:** update dependency typescript to v4.9.5 ([#1330](https://github.com/monetr/monetr/issues/1330)) ([d27edfa](https://github.com/monetr/monetr/commit/d27edfaf53bcece5dd530456d7671292d2995b15))


### Miscellaneous

* **api:** Cleaning up logging for platypus cache. ([09307bf](https://github.com/monetr/monetr/commit/09307bf18c0f698395435a7cd9adb7e7ed4cf21f))
* **cmd:** Refactoring the serve command. ([9b4348f](https://github.com/monetr/monetr/commit/9b4348fd33467a1c2f7f60704f9401b3e65a8b20))
* **docs:** Updating documentation, local dev + spending. ([4a6bbb8](https://github.com/monetr/monetr/commit/4a6bbb8e3619fc4113ae7b66e8d063cf9a5072fb))
* **local:** Adding example for local env file. ([bf305eb](https://github.com/monetr/monetr/commit/bf305ebc8d3198dfc7dcb61ab1c4b606dab95d25))
* **local:** Removing reference to vault in local dev. ([71c5c62](https://github.com/monetr/monetr/commit/71c5c62d4a0610d58665c08b34631e6def5d940c))
* Updating NOTICE ([bcb4523](https://github.com/monetr/monetr/commit/bcb4523e884a6e37db7b141d6470933d60d6023f))

## [0.14.2](https://github.com/monetr/monetr/compare/v0.14.1...v0.14.2) (2023-02-20)


### Bug Fixes

* **api:** Add proper timeout handling in forecasting. ([#1314](https://github.com/monetr/monetr/issues/1314)) ([e24e4cd](https://github.com/monetr/monetr/commit/e24e4cd066c3f32b184f4f21dcb57afa9c6056e4))
* **api:** Adding timeout to forecast requests. ([ef87c03](https://github.com/monetr/monetr/commit/ef87c0353bbd04711ed9f9a5614c0a843a2fb554))
* **forecasting:** Fix forecasting timeouts ([#1317](https://github.com/monetr/monetr/issues/1317)) ([e56bb62](https://github.com/monetr/monetr/commit/e56bb62b8286eae8fee76eaf20a0ae72205a1074))
* **ui:** Fix OAuth links not working if they were not the first. ([799589a](https://github.com/monetr/monetr/commit/799589a24a522d1548f074bf07e38dd19753ad17)), closes [#488](https://github.com/monetr/monetr/issues/488)
* **ui:** Fixed mobile transaction edit. ([d4a8298](https://github.com/monetr/monetr/commit/d4a8298868557f45246c0eeca157670e5471e8ec)), closes [#1312](https://github.com/monetr/monetr/issues/1312)
* **ui:** Fixed Plaid dialog closing when updating/reauthenticating. ([5a8bd13](https://github.com/monetr/monetr/commit/5a8bd13ecd4baa31d7e3ef0f0022d432d0018124)), closes [#1205](https://github.com/monetr/monetr/issues/1205)


### Miscellaneous

* **deps:** bump golang.org/x/net from 0.5.0 to 0.7.0 ([#1316](https://github.com/monetr/monetr/issues/1316)) ([057819c](https://github.com/monetr/monetr/commit/057819c77a1e1e8de50f90adb4d8a9cecf7024e1))
* Improving timeout error responses. ([c9c6391](https://github.com/monetr/monetr/commit/c9c63916e143636825d85fe5ee27482a03828da7))
* Tweaked refetching of authentication state. ([0a18a05](https://github.com/monetr/monetr/commit/0a18a054f35f28671c9f3ddb3f6e13425dbbe057))
* Updating NOTICE ([d39c100](https://github.com/monetr/monetr/commit/d39c100c5e525363670e3ecd7249ef782342d940))

## [0.14.1](https://github.com/monetr/monetr/compare/v0.14.0...v0.14.1) (2023-02-14)


### Features

* **api:** Add status indicator to bank account. ([479ad7f](https://github.com/monetr/monetr/commit/479ad7f6f2449a4bdda374abff62284b7d5c5ca8))
* **api:** Added `Description` field to links. ([cd26da8](https://github.com/monetr/monetr/commit/cd26da80ad28f9e10c7ffe8d951a5ec49d84d039))
* **api:** Added support for updating bank accounts. ([236c804](https://github.com/monetr/monetr/commit/236c80486442bb35682418ef497b82d6d8fee2d5))


### Bug Fixes

* **api:** Fixed bug creating expense. ([bcc33aa](https://github.com/monetr/monetr/commit/bcc33aa3cc0c77c9c1210df8ead4f2d87b47d956)), closes [#1310](https://github.com/monetr/monetr/issues/1310)
* **api:** Fixed expense being created with wrong first due date. ([29f3c21](https://github.com/monetr/monetr/commit/29f3c21cdda5290c757ebb126f0f2bed2628bb18)), closes [#1170](https://github.com/monetr/monetr/issues/1170)
* **docs:** Fixed mistake on help index docs. ([e2650a6](https://github.com/monetr/monetr/commit/e2650a6524b87f97bcc8b9194f5ee259bde52f4a)), closes [#1199](https://github.com/monetr/monetr/issues/1199)


### Dependencies

* **api:** update github.com/pkg/errors digest to 614d223 ([#1281](https://github.com/monetr/monetr/issues/1281)) ([61baac2](https://github.com/monetr/monetr/commit/61baac2d6a0f70c9e5a3a08791ff9dab243a8313))
* **api:** update module cloud.google.com/go/kms to v1.8.0 ([#1292](https://github.com/monetr/monetr/issues/1292)) ([6f386cf](https://github.com/monetr/monetr/commit/6f386cf7323d5dac90786fae22e504a510c3dfc8))
* **api:** update module github.com/aws/aws-sdk-go to v1.44.174 ([#1250](https://github.com/monetr/monetr/issues/1250)) ([477d729](https://github.com/monetr/monetr/commit/477d7295c791c1af329e0e8aa50b516200c37cdc))
* **api:** update module github.com/gavv/httpexpect/v2 to v2.12.0 ([#1297](https://github.com/monetr/monetr/issues/1297)) ([305a07c](https://github.com/monetr/monetr/commit/305a07c4be5efa5720f1da3cac405d536ade2404))
* **api:** update module github.com/getsentry/sentry-go to v0.16.0 ([#1299](https://github.com/monetr/monetr/issues/1299)) ([e4dffb0](https://github.com/monetr/monetr/commit/e4dffb0c2bf995d73b0839ddea447a812d5ccddc))
* **api:** update module github.com/golang-jwt/jwt/v4 to v4.4.3 ([#1251](https://github.com/monetr/monetr/issues/1251)) ([85240cf](https://github.com/monetr/monetr/commit/85240cfdc9332cdd78968bbe738f61c4c8a93d14))
* **api:** update module github.com/spf13/viper to v1.14.0 ([#1302](https://github.com/monetr/monetr/issues/1302)) ([cc25163](https://github.com/monetr/monetr/commit/cc25163d01fb2bb6ca7f4e96eac560ca94d0c87e))
* **api:** update module golang.org/x/crypto to v0.5.0 ([#1304](https://github.com/monetr/monetr/issues/1304)) ([cc1afb6](https://github.com/monetr/monetr/commit/cc1afb6fb26fb2b09778270004e010ec4f20b2b6))
* **ui:** material-ui upgrade + fixes. ([#1284](https://github.com/monetr/monetr/issues/1284)) ([c8b9d81](https://github.com/monetr/monetr/commit/c8b9d819bffab1c69a168030d0ac17b72642b1ae))
* **ui:** update dependency @swc/core to v1.3.25 ([#1283](https://github.com/monetr/monetr/issues/1283)) ([0d1bed9](https://github.com/monetr/monetr/commit/0d1bed98ee66ad751174b3e7da97f5c2f34962bc))
* **ui:** update dependency @testing-library/react-hooks to v8 ([#859](https://github.com/monetr/monetr/issues/859)) ([371b2e7](https://github.com/monetr/monetr/commit/371b2e7aeb5c8a5ca6e61507b8f78841e0c3eb12))
* **ui:** update dependency @types/react-dom to v18.0.10 ([#1285](https://github.com/monetr/monetr/issues/1285)) ([e620b29](https://github.com/monetr/monetr/commit/e620b298f5c5315b2e9935eb6970e83a61f154b0))
* **ui:** update dependency css-loader to v6.7.3 ([#1231](https://github.com/monetr/monetr/issues/1231)) ([a606a2b](https://github.com/monetr/monetr/commit/a606a2b681bf11bbb78384e52b9833cb8e2ca7aa))
* **ui:** update dependency eslint to v8.31.0 ([#1294](https://github.com/monetr/monetr/issues/1294)) ([f0b0d25](https://github.com/monetr/monetr/commit/f0b0d252a905c15446ec086a16875136f0710f57))
* **ui:** update dependency eslint-plugin-simple-import-sort to v8 ([#1295](https://github.com/monetr/monetr/issues/1295)) ([ee926dc](https://github.com/monetr/monetr/commit/ee926dc666cb7ab4f4d354949a4a68b79a6ccedb))
* **ui:** update dependency immer to v9.0.17 ([#1286](https://github.com/monetr/monetr/issues/1286)) ([02c69a3](https://github.com/monetr/monetr/commit/02c69a312e5bb0e2dade7cbb40c8964bd423133d))
* **ui:** update dependency mini-css-extract-plugin to v2.7.2 ([#1253](https://github.com/monetr/monetr/issues/1253)) ([0741809](https://github.com/monetr/monetr/commit/07418091015caedf26034e289c085d145df9ad3b))
* **ui:** update dependency postcss to v8.4.20 ([#1287](https://github.com/monetr/monetr/issues/1287)) ([a9fb6b1](https://github.com/monetr/monetr/commit/a9fb6b1fe23cbbf169a137a26f5ac8108d536899))
* **ui:** update dependency postcss to v8.4.21 ([#1298](https://github.com/monetr/monetr/issues/1298)) ([3020fff](https://github.com/monetr/monetr/commit/3020fffdaad2b0e748cc350a61ad6221e5399626))
* **ui:** update dependency prettier to v2.8.1 ([#1288](https://github.com/monetr/monetr/issues/1288)) ([61aec2c](https://github.com/monetr/monetr/commit/61aec2c0b33c69a70158d5076f6027dbf6411cf0))
* **ui:** update dependency react-router-dom to v6.6.1 ([#1256](https://github.com/monetr/monetr/issues/1256)) ([055b985](https://github.com/monetr/monetr/commit/055b985efbcdffddf2d3dc3623dd37b7e7577b92))
* **ui:** update dependency terser-webpack-plugin to v5.3.6 ([#987](https://github.com/monetr/monetr/issues/987)) ([6ad473e](https://github.com/monetr/monetr/commit/6ad473eea865f377de48e83591b140bd7d957a24))
* **ui:** update dependency ts-loader to v9.4.2 ([#1289](https://github.com/monetr/monetr/issues/1289)) ([498dde1](https://github.com/monetr/monetr/commit/498dde19c48d3082b8036e2fa41e67c548662444))
* **ui:** update jest monorepo ([#1291](https://github.com/monetr/monetr/issues/1291)) ([551056e](https://github.com/monetr/monetr/commit/551056ef3a4d9649ee0ba0f1945357c8f1604bdd))


### Miscellaneous

* Adding note about possible bug. ([1c3cef8](https://github.com/monetr/monetr/commit/1c3cef82b03a53b1f083bc3fc1ad36ab49e501ab))
* **deps:** Pinning UI dependencies. ([d41c95d](https://github.com/monetr/monetr/commit/d41c95d19fecac813fcd5bb44d442f0de7d2566a))
* Fixing licensed on linux. ([30d7e46](https://github.com/monetr/monetr/commit/30d7e46ba226ea2c1aa90757be713c99b0e9bcb8))
* Pin dependencies ([33b4888](https://github.com/monetr/monetr/commit/33b48886ac5f3d0f300e82d43e69ec0d71aa809e))
* **plaid:** Adding Sync functionality to client implementation. ([d121b42](https://github.com/monetr/monetr/commit/d121b42b21631c47ad6d03067a241e68667777f9))
* Removing additional vault references. ([f7cfdd9](https://github.com/monetr/monetr/commit/f7cfdd98b325d64e7d4b00b71901d8fc4b1ecc63))
* **spelling:** Fixed spelling error. ([07693f3](https://github.com/monetr/monetr/commit/07693f309e37ac5bf51e8d8ea83ffefc258d3371))
* Tweaking makefile ([1d9094b](https://github.com/monetr/monetr/commit/1d9094bd3573123c8e92991e028e2192133bea41))
* Updating NOTICE ([386444f](https://github.com/monetr/monetr/commit/386444f53878e55ed08925358b7ad747ceca22df))
* Updating NOTICE file ([7189a3b](https://github.com/monetr/monetr/commit/7189a3be3f527dda8096bacd41055c89651f5029))
* Using modules for UI going forward. ([7f301fb](https://github.com/monetr/monetr/commit/7f301fbea3e885a795cc1e771cfc3f5d2efd5f95))

## [0.14.0](https://github.com/monetr/monetr/compare/v0.13.0...v0.14.0) (2023-01-06)


### ⚠ BREAKING CHANGES

* Values in helm `values.yaml` or in the monetr config that reference Vault will be ignored going forward and will have no affect on the behavior of monetr.
* Hashicorp vault will no longer be supported starting with the next release.

### Features

* **api:** Allow Plaid links to be manually synced via API. ([#1271](https://github.com/monetr/monetr/issues/1271)) ([b122425](https://github.com/monetr/monetr/commit/b12242547170e4597b44858f54711a995faf6aaf))
* **api:** Improved manual sync endpoint + docs. ([fd4bc66](https://github.com/monetr/monetr/commit/fd4bc660eb9fb6ac8176cb684f5edc351250ba6a))
* **api:** Small improvements to manually creating transactions. ([57f23bc](https://github.com/monetr/monetr/commit/57f23bc5a31261bb56b97c4fb2d9135cb19f2d82))
* **config:** Allow configurable login expiration. ([81f4ab6](https://github.com/monetr/monetr/commit/81f4ab674e275ad78990e1a519fe6b2abb49f424)), closes [#1263](https://github.com/monetr/monetr/issues/1263)
* **ui:** Adding support for manual resyncing Plaid links. ([d89fc2e](https://github.com/monetr/monetr/commit/d89fc2ea69812739cfdfb408bead66cada7c438f)), closes [#1265](https://github.com/monetr/monetr/issues/1265)


### Bug Fixes

* **ui:** Fixed spacing of balance text on accounts view. ([6dc39a3](https://github.com/monetr/monetr/commit/6dc39a3538241b23cf69649281a0a3c5a44fe6d0))


### Dependencies

* **api:** update module github.com/brianvoe/gofakeit/v6 to v6.20.1 ([#1278](https://github.com/monetr/monetr/issues/1278)) ([f0cac6a](https://github.com/monetr/monetr/commit/f0cac6a9f93514bc491f47ddab5b0c84bcf262a5))
* **api:** update module github.com/go-pg/pg/v10 to v10.11.0 ([#1280](https://github.com/monetr/monetr/issues/1280)) ([3ed764c](https://github.com/monetr/monetr/commit/3ed764c4460ac08e7acf699e9a8fc0d2f8ec4484))
* **api:** update module github.com/plaid/plaid-go to v3 ([#1276](https://github.com/monetr/monetr/issues/1276)) ([17b6056](https://github.com/monetr/monetr/commit/17b60567a578127e2c37198238ee9734eac630b0))
* **api:** update module github.com/stripe/stripe-go/v72 to v74 ([#1279](https://github.com/monetr/monetr/issues/1279)) ([9397d68](https://github.com/monetr/monetr/commit/9397d68cb51212f2bab4fccd631597e97756d523))
* Bumped to Golang 1.19.4 and changed to Debian 11.6. ([5ab6400](https://github.com/monetr/monetr/commit/5ab64008f011485c321fe0341130afb256b2f879))
* **containers:** update golang docker tag to v1.19.4 ([#1273](https://github.com/monetr/monetr/issues/1273)) ([84b9a34](https://github.com/monetr/monetr/commit/84b9a3435ec7601a1f8255bed22e4d6669caee20))
* **ui:** update dependency @babel/core to v7.20.12 ([#1252](https://github.com/monetr/monetr/issues/1252)) ([666c663](https://github.com/monetr/monetr/commit/666c663d65cb0b2deb49eac1e22f5bfca774e90c))
* **ui:** update dependency @types/react to v18.0.26 ([#1226](https://github.com/monetr/monetr/issues/1226)) ([7c281fb](https://github.com/monetr/monetr/commit/7c281fb9a0ea90d495448bc873bb6101692d9515))
* **ui:** update dependency postcss-loader to v7.0.2 ([#1254](https://github.com/monetr/monetr/issues/1254)) ([a4309c5](https://github.com/monetr/monetr/commit/a4309c5953e94411e8467cf1c1eff74f9a128a2e))
* **ui:** update dependency postcss-preset-env to v7.8.3 ([#1255](https://github.com/monetr/monetr/issues/1255)) ([39d6c12](https://github.com/monetr/monetr/commit/39d6c122cb8b749c137860d81cda9e2c573202e8))
* **ui:** update dependency semver to v7.3.8 ([#1257](https://github.com/monetr/monetr/issues/1257)) ([29ab4f6](https://github.com/monetr/monetr/commit/29ab4f696fd4825c5886cfce1b507ed79f723a3a))
* **ui:** update dependency tailwindcss to v3.2.4 ([#1258](https://github.com/monetr/monetr/issues/1258)) ([2cf37cc](https://github.com/monetr/monetr/commit/2cf37ccdb1d1d9d6306a4a6aeab87e2c28b78801))


### Miscellaneous

* Bumped License date for the next year. ([b2acb38](https://github.com/monetr/monetr/commit/b2acb3832d54937639bff303bf6f1fdc7e999f7c))
* **deploy:** Completely deprecate vault in test env. ([a0e86d8](https://github.com/monetr/monetr/commit/a0e86d8ac046cf97a0062ae5e8742d7ded4a92d3))
* **deploy:** Disabling Hashicorp Vault in test environment. ([5a30ed1](https://github.com/monetr/monetr/commit/5a30ed155dbebe44ec4e7b9bf7567407e320b008))
* **deploy:** Enabling KMS in the testing environment. ([20e962c](https://github.com/monetr/monetr/commit/20e962c9c5c48c18845b0ca652e40b6235978c22))
* Deprecate Hashicorp Vault. ([5d80114](https://github.com/monetr/monetr/commit/5d80114d57188c5bedadc0ec88a9142025f4648e))
* **deps:** bump json5 from 1.0.1 to 1.0.2 ([#1272](https://github.com/monetr/monetr/issues/1272)) ([6a2d4e8](https://github.com/monetr/monetr/commit/6a2d4e8f7674c854b39ee9cb90263e19103864b1))
* **lint:** Fixing some lint warnings. ([0a6369d](https://github.com/monetr/monetr/commit/0a6369dabd5e67141cb06c74f8c8cae48cac632b))
* release 0.14.0 ([4a289a6](https://github.com/monetr/monetr/commit/4a289a6c86f864d23dcb48e1ee2314cf9ce69c4c))
* Remove references to Vault in helm and config files. ([8c6def9](https://github.com/monetr/monetr/commit/8c6def9caa44938b58b854e10a6b2e758cf5dec9))
* Tidy go dependencies, and regenerate third party notice. ([f9186bf](https://github.com/monetr/monetr/commit/f9186bf23ee827c0f9fee1f0c01f9a07ed503fdb))
* **ui:** Removing unused imports in LinkedAccountItem. ([2644b25](https://github.com/monetr/monetr/commit/2644b25e1f505c14ef5bfc0368e51426d2e30d95))
* Updating NOTICE ([f9f7b70](https://github.com/monetr/monetr/commit/f9f7b70cfcae6acf0e05ae4c90f7de964a4f7320))
* Updating NOTICE file. ([d3e22ad](https://github.com/monetr/monetr/commit/d3e22ad38184854ed25884402bcaeefadcde35d9))

## [0.13.0](https://github.com/monetr/monetr/compare/v0.12.5...v0.13.0) (2022-12-23)


### Features

* **github:** Improving support for github codespaces ([5b82749](https://github.com/monetr/monetr/commit/5b82749849abf7afa13294648b9c62d85d0b1b41))
* **ui:** Improve offline state of the UI. ([de68d25](https://github.com/monetr/monetr/commit/de68d2507c4ca082b6dfa4627697d07f3337f730))


### Bug Fixes

* **api:** Deprecate old icon search endpoint. ([#1261](https://github.com/monetr/monetr/issues/1261)) ([164a65f](https://github.com/monetr/monetr/commit/164a65f51cf4b2890add9c4450647a499d847af6)), closes [#1217](https://github.com/monetr/monetr/issues/1217)
* **api:** Fixed crash when trying to add a Plaid link. ([9fa0067](https://github.com/monetr/monetr/commit/9fa0067316583ad43f6efda42999adb9edcd3c19)), closes [#1172](https://github.com/monetr/monetr/issues/1172)
* **ui:** Better indicate an offline institution in the UI. ([ca92917](https://github.com/monetr/monetr/commit/ca9291752750693c207a2209409b64a776bc597e)), closes [#1264](https://github.com/monetr/monetr/issues/1264)
* **ui:** Fixed amount formatting for transactions view. ([5702a3b](https://github.com/monetr/monetr/commit/5702a3b4f4f7877b4380843e867d4757f97384ed))
* **ui:** Fixed crash on the funding schedule page. ([#1247](https://github.com/monetr/monetr/issues/1247)) ([22b07d3](https://github.com/monetr/monetr/commit/22b07d37411c550df08f51442f8b6ba7f3dd9bc6)), closes [#1244](https://github.com/monetr/monetr/issues/1244)
* **ui:** Fixed Plaid dialog closing randomly. ([a95f030](https://github.com/monetr/monetr/commit/a95f0300058379bd48c7ce8d525d0c3bac6479e7)), closes [#1205](https://github.com/monetr/monetr/issues/1205)
* **ui:** Fixed transfer dialog not working. ([575f2a9](https://github.com/monetr/monetr/commit/575f2a93928240e0aa09191bfc1b2c8fc579fb70)), closes [#1237](https://github.com/monetr/monetr/issues/1237)


### Dependencies

* **api:** update google.golang.org/genproto digest to a2ec334 ([#1249](https://github.com/monetr/monetr/issues/1249)) ([db72199](https://github.com/monetr/monetr/commit/db7219988ac04ccd034f88adef4cf9e8448f1dcd))
* **ui:** update dependency @swc/core to v1.3.21 ([#1224](https://github.com/monetr/monetr/issues/1224)) ([87bad0a](https://github.com/monetr/monetr/commit/87bad0a21374fb67a6e73a3f463dc48baa1dd709))
* **ui:** update dependency @types/ramda to v0.28.20 ([#1225](https://github.com/monetr/monetr/issues/1225)) ([899be02](https://github.com/monetr/monetr/commit/899be02b55696e1208fac252b79c50d419baf592))
* **ui:** update dependency @types/react-dom to v18.0.9 ([#1227](https://github.com/monetr/monetr/issues/1227)) ([f5d8ace](https://github.com/monetr/monetr/commit/f5d8acea51f7408caad33ee365d9ac2334de18f4))
* **ui:** update dependency autoprefixer to v10.4.13 ([#1229](https://github.com/monetr/monetr/issues/1229)) ([9dc99bb](https://github.com/monetr/monetr/commit/9dc99bb7c0f38b353854f5a4b14d418836f214ed))
* **ui:** update dependency classnames to v2.3.2 ([#1230](https://github.com/monetr/monetr/issues/1230)) ([afbe8d0](https://github.com/monetr/monetr/commit/afbe8d0e439279742dc40deb87db22362df67844))
* **ui:** update dependency dotenv to v16.0.3 ([#1232](https://github.com/monetr/monetr/issues/1232)) ([df2e16e](https://github.com/monetr/monetr/commit/df2e16e01dfd1560336b84eea9cb0e480032db8e))
* **ui:** update dependency immer to v9.0.16 ([#1233](https://github.com/monetr/monetr/issues/1233)) ([f8b42b7](https://github.com/monetr/monetr/commit/f8b42b7e5b7e0270f5cef61061313e65b6b47ba7))
* **ui:** update dependency jest-mock-axios to v4.6.2 ([#1235](https://github.com/monetr/monetr/issues/1235)) ([74bf77f](https://github.com/monetr/monetr/commit/74bf77fc6f0b4f87798391c3485dab69a7bec555))
* **ui:** update dependency postcss to v8.4.19 ([#1236](https://github.com/monetr/monetr/issues/1236)) ([53fb7a5](https://github.com/monetr/monetr/commit/53fb7a541488143f65b918c18ba6077deb0945a7))


### Miscellaneous

* **api:** Deprecate old password encryption. ([#1260](https://github.com/monetr/monetr/issues/1260)) ([2c31827](https://github.com/monetr/monetr/commit/2c3182747acbd3314ff210d54faf1aaae5ad9b13)), closes [#1242](https://github.com/monetr/monetr/issues/1242)
* **api:** Minor sentry usage cleanup. ([aa78afa](https://github.com/monetr/monetr/commit/aa78afa8057b6f58cacd82affc68eaae8b37858f))
* **github:** Adding codespaces badge. ([e7bd60e](https://github.com/monetr/monetr/commit/e7bd60ea730a4464c9480151edba6ad216e28575))
* release 0.13.0 ([cff9245](https://github.com/monetr/monetr/commit/cff92459aa2369eb4dcae2059af6efae4bd7c416))
* Tweak devcontainer. ([45f32bb](https://github.com/monetr/monetr/commit/45f32bb08ac3a0c10a15fdc5500f48ac3a4ab1ee))
* Updated NOTICE ([79d15f2](https://github.com/monetr/monetr/commit/79d15f2107a1310653709b5451af79f12f5ac982))

## [0.12.5](https://github.com/monetr/monetr/compare/v0.12.4...v0.12.5) (2022-11-30)


### Bug Fixes

* **api:** Fix transaction error for icon search endpoint. ([0b5f13b](https://github.com/monetr/monetr/commit/0b5f13b2de3c36becf4a22dee6dd2476709ca9e2)), closes [#1245](https://github.com/monetr/monetr/issues/1245)

## [0.12.4](https://github.com/monetr/monetr/compare/v0.12.3...v0.12.4) (2022-11-28)


### Features

* **api:** Adding basic soft-delete for transactions. ([4db5734](https://github.com/monetr/monetr/commit/4db57349ced77111d7c4dbdb1896ce8948b4a350))
* **plaid:** Laying groundwork for Plaid transaction sync. ([82bf294](https://github.com/monetr/monetr/commit/82bf294dae45fb3ee70fa85a7b58c180833d279b))
* **ui:** Adding an estimated Free-To-Use amount. ([c5e6434](https://github.com/monetr/monetr/commit/c5e6434aad4049cc6911dec0f28d7cee0f3d0d44))
* **ui:** Allow icons to be searched via POST request. ([#1216](https://github.com/monetr/monetr/issues/1216)) ([775f8c8](https://github.com/monetr/monetr/commit/775f8c81b6972f7a5024cd9aef4a78653cabdc7b)), closes [#1175](https://github.com/monetr/monetr/issues/1175)
* **ui:** Improving form appearance for modals. ([bae905d](https://github.com/monetr/monetr/commit/bae905da8f150ab3f8f1f80ac9bdc31a8113a221))
* **ui:** Next funding contribution is based on forecasting. ([5c918c7](https://github.com/monetr/monetr/commit/5c918c70ce712e197501d1fd1baef051c4f3d886))


### Bug Fixes

* **api:** Fixed forecasting including paused spending. ([a1abc08](https://github.com/monetr/monetr/commit/a1abc08ce0111a1a071943da114551fbe0d7f6ef)), closes [#1238](https://github.com/monetr/monetr/issues/1238)
* **api:** Fixed issue where link `errorCode` would not be dismissed. ([527b26e](https://github.com/monetr/monetr/commit/527b26ee58362a633d097afd0bf600ec5f816cdf))
* **api:** Fixed issue with link caused by update change. ([0308f5e](https://github.com/monetr/monetr/commit/0308f5e17d4390b187107fec0479edd7dcaab380))
* **ui:** Fixed accessibility of terms of use and privacy on login page ([#1212](https://github.com/monetr/monetr/issues/1212)) ([4523237](https://github.com/monetr/monetr/commit/4523237638abc5e532b5348602414f1c7d0f853f)), closes [#1196](https://github.com/monetr/monetr/issues/1196)
* **ui:** Fixed dialog spacing on mobile. ([94377d9](https://github.com/monetr/monetr/commit/94377d944c629de9075df185dc0ccb18355be11f))
* **ui:** Fixed FAB buttin on all screens. ([e991e8d](https://github.com/monetr/monetr/commit/e991e8daf17ad599505b375e825369aff86846d7)), closes [#1218](https://github.com/monetr/monetr/issues/1218)
* **ui:** Format dollar amounts properly. ([4b7ec8d](https://github.com/monetr/monetr/commit/4b7ec8d3e523f881a0b1943fb3566caba6ae3e32)), closes [#1169](https://github.com/monetr/monetr/issues/1169)


### Dependencies

* **api:** update github.com/iris-contrib/middleware/cors digest to f806663 ([#1215](https://github.com/monetr/monetr/issues/1215)) ([da1de7c](https://github.com/monetr/monetr/commit/da1de7c0797d666017628f654e2adbacdb3bde6c))
* **api:** update module github.com/alicebob/miniredis/v2 to v2.23.1 ([#1101](https://github.com/monetr/monetr/issues/1101)) ([b15a9c2](https://github.com/monetr/monetr/commit/b15a9c221f8c275287ae84492d76b79c3b4ce69c))
* **api:** update module github.com/teambition/rrule-go to v1.8.1 ([#1219](https://github.com/monetr/monetr/issues/1219)) ([76061b7](https://github.com/monetr/monetr/commit/76061b7fe1d5aee90893f88d5b2352f202199332))
* **Brew:** Updating brewfile. ([b985e9c](https://github.com/monetr/monetr/commit/b985e9c6c2b755260b159579ce6f1bdd760c6373))
* **containers:** update docker.io/library/golang docker tag to v1.19.3 ([#1146](https://github.com/monetr/monetr/issues/1146)) ([a470c9c](https://github.com/monetr/monetr/commit/a470c9c362f9edc03820d21116ccdc4432c574de))
* **containers:** update golang docker tag to v1.19.3 ([#1147](https://github.com/monetr/monetr/issues/1147)) ([14dc27c](https://github.com/monetr/monetr/commit/14dc27c6a1fb77d4cc3bd50ef8cb60c808e60379))
* **renovate:** update ghcr.io/monetr/build-containers/golang docker tag to v1.19.3 ([#1221](https://github.com/monetr/monetr/issues/1221)) ([6d30d5c](https://github.com/monetr/monetr/commit/6d30d5c34db0702a01f9fe292f6ef1fbf384d79a))
* **renovate:** update guyarb/golang-test-annotations action to v0.6.0 ([#1103](https://github.com/monetr/monetr/issues/1103)) ([587797f](https://github.com/monetr/monetr/commit/587797f29846d8fcdc018ba6e438fd18d7b89d98))
* **renovate:** update jamesives/github-pages-deploy-action action to v4.4.1 ([#1193](https://github.com/monetr/monetr/issues/1193)) ([09f83e2](https://github.com/monetr/monetr/commit/09f83e2c26e64837bc6a929ab26137ce814a08b9))
* **ui:** update babel monorepo ([#1194](https://github.com/monetr/monetr/issues/1194)) ([1845089](https://github.com/monetr/monetr/commit/18450892cbb41fcae06d62a9e80b620620d73baa))
* **ui:** update dependency @date-io/moment to v2.16.1 ([#1046](https://github.com/monetr/monetr/issues/1046)) ([9b1c3a7](https://github.com/monetr/monetr/commit/9b1c3a7a6baae8ebc07d1086d8d8894ba9e36411))
* **ui:** update dependency @pmmmwh/react-refresh-webpack-plugin to v0.5.10 ([#1222](https://github.com/monetr/monetr/issues/1222)) ([99aa30f](https://github.com/monetr/monetr/commit/99aa30ff9d1f2904532320daeeac513cceddf5c6))
* **ui:** update dependency eslint-plugin-jest to v27 ([#1013](https://github.com/monetr/monetr/issues/1013)) ([39f08aa](https://github.com/monetr/monetr/commit/39f08aacb479d6c73b0061e9399543ca1a34ac79))
* **ui:** update dependency eslint-plugin-react to v7.31.11 ([#999](https://github.com/monetr/monetr/issues/999)) ([a2254a2](https://github.com/monetr/monetr/commit/a2254a233c099d85843eb83aa47b0fea0bd68980))
* **ui:** update dependency eslint-plugin-testing-library to v5.9.1 ([#1000](https://github.com/monetr/monetr/issues/1000)) ([1d8732a](https://github.com/monetr/monetr/commit/1d8732aea10b012d04bb4555d90d7335da83ee44))
* **ui:** update dependency mini-css-extract-plugin to v2.7.0 ([#954](https://github.com/monetr/monetr/issues/954)) ([80004fe](https://github.com/monetr/monetr/commit/80004fef926135d3114415c8482f77a5e3fc09d5))
* **ui:** update dependency prettier to v2.8.0 ([#1109](https://github.com/monetr/monetr/issues/1109)) ([79bcf56](https://github.com/monetr/monetr/commit/79bcf562dd6697a3117c7d5895334dca6046ff34))


### Miscellaneous

* Adding test to prevent regression with RRule. ([81581f9](https://github.com/monetr/monetr/commit/81581f9f57e4976f2b5f8723dd7edeff76e07a5f))
* **debug:** Improving sentry usage. ([a993291](https://github.com/monetr/monetr/commit/a99329111d399eb98a8e68e8b47be89865cfa8fd))
* **deps:** bump loader-utils from 2.0.3 to 2.0.4 ([#1214](https://github.com/monetr/monetr/issues/1214)) ([8fe32e1](https://github.com/monetr/monetr/commit/8fe32e17ee1bf61fbd41e21b13abc6f111529ed0))
* **ui:** Improving the funding schedule empty view. ([f300d94](https://github.com/monetr/monetr/commit/f300d94cc8a2c623860dfb5d486898aeb891dfd0))
* **ui:** Tweaking loader placeholders. ([191c6d0](https://github.com/monetr/monetr/commit/191c6d07d6e4e1260849a8d7357524a18664fe4f))
* Update NOTICE ([3e1b813](https://github.com/monetr/monetr/commit/3e1b8139d3530b7f4f036e4082f76faf85722d43))
* Update NOTICE + Deploy concurrency ([b2cc1fd](https://github.com/monetr/monetr/commit/b2cc1fd95058c82aaa2ee30fbafa0e9fa62fe876))

## [0.12.3](https://github.com/monetr/monetr/compare/v0.12.2...v0.12.3) (2022-11-11)


### Features

* **docs:** Added basic documentation on link status. ([7ed88d8](https://github.com/monetr/monetr/commit/7ed88d89c2701b08a5e85ac33e9d4003163d98e6)), closes [#1203](https://github.com/monetr/monetr/issues/1203)
* **ui:** Allow funding schedules to be deleted. ([dcc16d4](https://github.com/monetr/monetr/commit/dcc16d4de92c5edd54048dfe1ed8022d0af2f00a)), closes [#1210](https://github.com/monetr/monetr/issues/1210)


### Bug Fixes

* **docs:** Fixed formatting on link status page. ([0438e8a](https://github.com/monetr/monetr/commit/0438e8a48089bd393f6d7492df72a7548a658834))
* **ui:** Fixed Plaid link status indicator error state. ([8bd7172](https://github.com/monetr/monetr/commit/8bd71720e71d1305ceea195adf4e492be614d45b)), closes [#1208](https://github.com/monetr/monetr/issues/1208)
* **ui:** Slightly improved mobile ui for funding schedules. ([652e82e](https://github.com/monetr/monetr/commit/652e82e584a6374c4d9bb37edd8b74de0b46e938))


### Dependencies

* **icons:** Bumping simple icons to the latest version. ([ec1ad53](https://github.com/monetr/monetr/commit/ec1ad53b86999618884825e4bf9e20f9a09b51fb))


### Miscellaneous

* **ui:** Minor funding schedule list refactor. ([ccd8218](https://github.com/monetr/monetr/commit/ccd82184bb8467087802961798543d851b59e197))
* Updating notices. ([4c2407b](https://github.com/monetr/monetr/commit/4c2407bd1ab7fab007bb34e261803243840ac6bf))
* Updating README screenshot. ([e1dbb0d](https://github.com/monetr/monetr/commit/e1dbb0dade3a07a00fa83c5e6ca496f52aa5a85c))

## [0.12.2](https://github.com/monetr/monetr/compare/v0.12.1...v0.12.2) (2022-11-11)


### Features

* **ui:** Edit transaction is now swipeable. ([7c68af1](https://github.com/monetr/monetr/commit/7c68af1e254a8f7847487b382e5cc0b6e531d964))


### Bug Fixes

* **docs:** Fixed Get Started button on the home page. ([a0422a8](https://github.com/monetr/monetr/commit/a0422a852b04d2361bd52f10be39c7317eaa1b6d)), closes [#1178](https://github.com/monetr/monetr/issues/1178)
* **ui:** Fix page crash trying to create an expense. ([f1a21fd](https://github.com/monetr/monetr/commit/f1a21fd14798cdee4bc3157caa67e91f6fea8dc5)), closes [#1209](https://github.com/monetr/monetr/issues/1209)
* **ui:** Fixed colors in the UI. ([3fea099](https://github.com/monetr/monetr/commit/3fea0995a508d1379b58ffffdfcc92b10f5a307d))
* **ui:** Fixing some color issues. ([8698d43](https://github.com/monetr/monetr/commit/8698d435b6c0b91fbe79f700716294c9302f5b5b))
* **ui:** Visual improvements to the transactions view. ([9497d17](https://github.com/monetr/monetr/commit/9497d17c9fa590d720e58020a9b56aef72967c37))


### Miscellaneous

* **deps:** bump loader-utils from 2.0.0 to 2.0.3 ([#1206](https://github.com/monetr/monetr/issues/1206)) ([bc66e9a](https://github.com/monetr/monetr/commit/bc66e9aeef30a00f59ee53b4be6ad67a2919fbb1))
* **readme:** Adding deepsource badge to readme. ([c9a007c](https://github.com/monetr/monetr/commit/c9a007c73925cd3ebec12bd0680f29b4f8531656))

## [0.12.1](https://github.com/monetr/monetr/compare/v0.12.0...v0.12.1) (2022-11-07)


### Features

* **api:** Adding basic support for mobile authentication. ([89da686](https://github.com/monetr/monetr/commit/89da686da04200a0e7da29dd85485a4f94228b86))
* **dev:** Added support for HTTPS local development. ([#1200](https://github.com/monetr/monetr/issues/1200)) ([95114cb](https://github.com/monetr/monetr/commit/95114cbf5bac0fd4f9c21926e7e133b686e5c96f))
* **mobile:** Significantly improving mobile UI. ([ea6557e](https://github.com/monetr/monetr/commit/ea6557e1386bb8c1a0cfcaa9c3282fcfc659220f))
* **ui:** Adding transaction edit screen for mobile. ([#1201](https://github.com/monetr/monetr/issues/1201)) ([6b2596b](https://github.com/monetr/monetr/commit/6b2596bc4f64e2d0a6d5ab868a6d568e2a274276))
* **ui:** Significantly improved edit transaction UI for mobile. ([a1329df](https://github.com/monetr/monetr/commit/a1329df2286e518c4da6536d25ca8f9f461c1d82))


### Bug Fixes

* **api:** Fixed funding schedules updating + deleting. ([1e46066](https://github.com/monetr/monetr/commit/1e46066a5e6ba5e7921d9de62543925f64d7baf9))
* **api:** Tweaking routes for API vs UI handling. ([bbb9b1d](https://github.com/monetr/monetr/commit/bbb9b1d97cbe4b9bfebc2fe012242af06fe095f2))
* **api:** Update spending when a funding schedule is updated. ([9470a34](https://github.com/monetr/monetr/commit/9470a34de4277b9126f7b637214d679acb9f534a))
* **auth:** Fix bug causing authentication to fail. ([304eec1](https://github.com/monetr/monetr/commit/304eec1e149f318ace61ef2c77b1d789a5f9aac0))
* **build:** Fixing failing build from mobile UI changes. ([a285622](https://github.com/monetr/monetr/commit/a285622ba36cd32eb2b624c52fe82ef773aee40f))
* **docs:** Fixed title of home page. ([5a7988d](https://github.com/monetr/monetr/commit/5a7988dddf71cc85a730c69217faa11e6b58ebe4))
* **ui:** Create goal dialog should be fullscreen on mobile. ([e6efdd6](https://github.com/monetr/monetr/commit/e6efdd69456db5b1cff89d7bd8a34d40a6bff99c))
* **ui:** Fixed page height for unauthenticated routes. ([e205e2c](https://github.com/monetr/monetr/commit/e205e2c3a14086fa3f44726b89aad81124f8b1aa))
* **ui:** Gracefully truncate long transaction names in mobile. ([b2ab185](https://github.com/monetr/monetr/commit/b2ab185d5dcc9e70501157aa5860e9edf463b113))
* **ui:** Tweak padding on mobile transactions. ([beb903e](https://github.com/monetr/monetr/commit/beb903e9f765d9801d477372a83eff8335543828))


### Miscellaneous

* **ci:** Removing old workflow that isn't used anymore. ([54bf0ad](https://github.com/monetr/monetr/commit/54bf0ad1586a9d3d32cb38ae0556fd7143100e7f))
* **links:** Adding `stripe` link type for the future. ([14e9ac0](https://github.com/monetr/monetr/commit/14e9ac0256754c1acf2204826511cedfdb50b6b3))
* **ui:** Adding small info header to spend select. ([3c68821](https://github.com/monetr/monetr/commit/3c68821d01a550e538e72559dff10df6b0be8722))

## [0.12.0](https://github.com/monetr/monetr/compare/v0.11.27...v0.12.0) (2022-11-04)


### Features

* **forecast:** Change forecasted amount to be popularity based. ([5710c91](https://github.com/monetr/monetr/commit/5710c91148e835b86f72f6b012dae05fd175928c))
* **forecasting:** Building out spending forecasting groundwork. ([#1168](https://github.com/monetr/monetr/issues/1168)) ([b852748](https://github.com/monetr/monetr/commit/b852748b3d6d367120d6ae09af76add1ba8bcd56))


### Bug Fixes

* **forecast:** Reduce number of forecast requests, reduce sentry trace. ([f374fcb](https://github.com/monetr/monetr/commit/f374fcbcd98fe9fc1b9b806ed6a0dfad3f2408c3))
* **test:** Fixed failing funding schedule test. ([38d027d](https://github.com/monetr/monetr/commit/38d027df265e16aee9a0dd5db6e801a82684d1a9))


### Miscellaneous

* release 0.12.0 ([2754368](https://github.com/monetr/monetr/commit/27543684f8110d2b5d5c8fcc6f36d191a8cc5771))

## [0.11.27](https://github.com/monetr/monetr/compare/v0.11.26...v0.11.27) (2022-11-03)


### Features

* **forecasting:** Made funding forecasting more verbose. ([eb22cb5](https://github.com/monetr/monetr/commit/eb22cb53113affd2539dd7fbc0a5a9ff86e4ae24))
* **forecast:** Laying groundwork for forecasting funding. ([9a3620e](https://github.com/monetr/monetr/commit/9a3620e8002e5ac86e420d5559f117c91061eacd))


### Bug Fixes

* **csp:** Tweaking Content-Security-Policy ([e1ba913](https://github.com/monetr/monetr/commit/e1ba913ef2edc727b873678d6108c1083cf44afa))
* **ui:** Added condition for disabling create button ([#1173](https://github.com/monetr/monetr/issues/1173)) ([e9e5c93](https://github.com/monetr/monetr/commit/e9e5c93b7b47871921520e2dc48c58ac7199b18e)), closes [#1171](https://github.com/monetr/monetr/issues/1171)


### Dependencies

* **api:** update module github.com/mileusna/useragent to v1.2.1 ([#1190](https://github.com/monetr/monetr/issues/1190)) ([c3f9376](https://github.com/monetr/monetr/commit/c3f937651f1e7dfb1ae28f5fa20e57aeb01f709b))
* **api:** update module github.com/spf13/cobra to v1.6.1 ([#1165](https://github.com/monetr/monetr/issues/1165)) ([cfeb0a4](https://github.com/monetr/monetr/commit/cfeb0a464efc93531cd59479d792db0d301aa339))
* **api:** update module github.com/stretchr/testify to v1.8.1 ([#1179](https://github.com/monetr/monetr/issues/1179)) ([fd99c97](https://github.com/monetr/monetr/commit/fd99c9724c851fdaa605c59a1bed515079438ab2))
* **containers:** update squidfunk/mkdocs-material docker tag to v8.5.7 ([#1180](https://github.com/monetr/monetr/issues/1180)) ([45b08e6](https://github.com/monetr/monetr/commit/45b08e641e487715f5490a9313bc35ae64711fe2))
* **ui:** update dependency @ebay/nice-modal-react to v1.2.8 ([#1181](https://github.com/monetr/monetr/issues/1181)) ([3e755d4](https://github.com/monetr/monetr/commit/3e755d45ca000ea3190acbde17180ac382fdbd4d))
* **ui:** update dependency @svgr/webpack to v6.5.1 ([#1182](https://github.com/monetr/monetr/issues/1182)) ([cf423c9](https://github.com/monetr/monetr/commit/cf423c9b3fb9c632e408d464eef8fd05577860f0))
* **ui:** update dependency @swc/core to v1.3.11 ([#1183](https://github.com/monetr/monetr/issues/1183)) ([b4e2ffb](https://github.com/monetr/monetr/commit/b4e2ffb50d20745d251f3671d13115c795cfd1b9))
* **ui:** update dependency @types/react to v18.0.24 ([#1184](https://github.com/monetr/monetr/issues/1184)) ([6ed440a](https://github.com/monetr/monetr/commit/6ed440a3ceeb3483f6a6ea7b8650b373400eae0e))
* **ui:** update dependency @types/react-dom to v18.0.8 ([#1185](https://github.com/monetr/monetr/issues/1185)) ([fd56a7b](https://github.com/monetr/monetr/commit/fd56a7b750b916307e352f61fcf2eadfac1dc733))
* **ui:** update dependency eslint to v8.26.0 ([#1191](https://github.com/monetr/monetr/issues/1191)) ([5a0454f](https://github.com/monetr/monetr/commit/5a0454f97dfa01785cdfefaec36bf30d7f9b2e01))
* **ui:** update dependency notistack to v2.0.8 ([#1186](https://github.com/monetr/monetr/issues/1186)) ([c20f9ea](https://github.com/monetr/monetr/commit/c20f9eabccff67e67886de95cfe91c4b13a4ee7d))
* **ui:** update dependency react-router-dom to v6.4.3 ([#1187](https://github.com/monetr/monetr/issues/1187)) ([62fa273](https://github.com/monetr/monetr/commit/62fa273864cb338e38bf4f7c66078999ae5f8cd6))
* **ui:** update dependency react-select to v5.5.9 ([#1188](https://github.com/monetr/monetr/issues/1188)) ([a68d213](https://github.com/monetr/monetr/commit/a68d213025efa3d7e773bea69c2d36c84db88351))
* **ui:** update dependency zustand to v4.1.4 ([#1189](https://github.com/monetr/monetr/issues/1189)) ([bde0712](https://github.com/monetr/monetr/commit/bde0712ce5a89ccb3265ba728d0b99d42cdb9322))
* **ui:** update jest monorepo ([#1106](https://github.com/monetr/monetr/issues/1106)) ([4b080da](https://github.com/monetr/monetr/commit/4b080da8b751bc438d8d02b9739619b0250ed9aa))
* **ui:** update typescript-eslint monorepo to v5.42.0 ([#1192](https://github.com/monetr/monetr/issues/1192)) ([c991dfc](https://github.com/monetr/monetr/commit/c991dfc2784077bfb460ea80c077c19d4032c058))


### Miscellaneous

* **csp:** Tweak Content-Security-Policy for ReCAPTCHA. ([7235635](https://github.com/monetr/monetr/commit/7235635e98ba5bb0c1b6bde136d5b8a78894a7c8))
* **docs:** Add more documentation for local development. ([3be5361](https://github.com/monetr/monetr/commit/3be536198922ff8ede0718a356bd8aac0ddac6ed))
* **NOTICE:** Updated third party notice. ([427cc55](https://github.com/monetr/monetr/commit/427cc55c730a6774b1a3aa4ee1d68d124ff80d97))
* **prod:** Disabling ReCAPTCHA in prod. ([34d54f3](https://github.com/monetr/monetr/commit/34d54f368bd9300a9ea0486e4985105d0b117efc))

## [0.11.26](https://github.com/monetr/monetr/compare/v0.11.25...v0.11.26) (2022-10-29)


### Bug Fixes

* **billing:** Fixed trial period not being applied to checkout. ([7831cb9](https://github.com/monetr/monetr/commit/7831cb9eb94b914b756e325b60db79216861bfbc)), closes [#1164](https://github.com/monetr/monetr/issues/1164)


### Miscellaneous

* **docs:** Adding docs on creating a manual link. ([28ccd05](https://github.com/monetr/monetr/commit/28ccd056e6365e80e932a922f53cf8b24ff1c4b2))
* **staging:** Disabling billing in staging. ([7e3559b](https://github.com/monetr/monetr/commit/7e3559b7c6cf120781811b141bb618af40236b02))


### Dependencies

* **api:** update github.com/iris-contrib/middleware/cors digest to 014b910 ([#1162](https://github.com/monetr/monetr/issues/1162)) ([78a2363](https://github.com/monetr/monetr/commit/78a2363e3805ad5c6ef9a1db11ff9763b3da43df))

## [0.11.25](https://github.com/monetr/monetr/compare/v0.11.24...v0.11.25) (2022-10-28)


### Features

* **docs:** Big documentation improvements, links + expenses. ([3c7e67d](https://github.com/monetr/monetr/commit/3c7e67de0dee5a83fc86dd358a838590354ab2ea))


### Bug Fixes

* **dev:** Fix local development bug caused by submodules ([ae93bc5](https://github.com/monetr/monetr/commit/ae93bc5961922f767f85ddb8c0dc1164760aa86a))
* **ui:** Improved onboarding from Plaid. Other minor tweaks. ([19c63cc](https://github.com/monetr/monetr/commit/19c63cc87c4540d59f21b048932c7ceececcd368))
* **ui:** Improvements to goals UI. ([abfd4e8](https://github.com/monetr/monetr/commit/abfd4e8e3f198fcae9a4865046dd2efe39109074))
* **ui:** Remove usage of deprecated dialog. ([27a07ae](https://github.com/monetr/monetr/commit/27a07ae93d540e052873abec2bf52d537602e724))


### Miscellaneous

* **app:** Enable 30 day free trial period, reduce max links. ([d6a0ce1](https://github.com/monetr/monetr/commit/d6a0ce1c24f33384835a0245ad1431ee0e943157))
* Improve `make clean` ([d2f4fce](https://github.com/monetr/monetr/commit/d2f4fce2131807ce18bbcfbf8ca8dced54d8af53))
* Remove unused settings tab. ([3aa23ab](https://github.com/monetr/monetr/commit/3aa23abdb3cf1e8e8040616c0509d8eaf3796c3a))
* **ui:** Tweak copyright footer. ([fec5c07](https://github.com/monetr/monetr/commit/fec5c0749c8de8c1f053e017108b68f66a6aca7f))
* **ui:** Tweaked Funding Schedule UI. ([fa6de17](https://github.com/monetr/monetr/commit/fa6de1709131a33f706bb7a39a201121123f82d2))

## [0.11.24](https://github.com/monetr/monetr/compare/v0.11.23...v0.11.24) (2022-10-23)


### Features

* **build:** Use submodules for simple-icons ([#1150](https://github.com/monetr/monetr/issues/1150)) ([45ba40e](https://github.com/monetr/monetr/commit/45ba40ed0b6ff5658df42149e945610cb50c6a4b))
* **plaid:** Automatically update account names via Plaid. ([6e624ca](https://github.com/monetr/monetr/commit/6e624ca2fa2fa91b07baa36c070a969afb6e002c))
* **ui:** Improve institution status indicator. ([#1148](https://github.com/monetr/monetr/issues/1148)) ([e88216d](https://github.com/monetr/monetr/commit/e88216d81ac248ebf781becc6eb6d284d602e4d5)), closes [#93](https://github.com/monetr/monetr/issues/93)


### Miscellaneous

* **docs:** Adding snippet about changes to help index. ([c87e5da](https://github.com/monetr/monetr/commit/c87e5da72ae9cb469b6f8105d5d290c0f498c3f7))
* **plaid:** Getting ready to mark removed bank accounts. ([393d533](https://github.com/monetr/monetr/commit/393d5338926e7f4c9f62166e7223174477dc35e6))

## [0.11.23](https://github.com/monetr/monetr/compare/v0.11.22...v0.11.23) (2022-10-23)


### Bug Fixes

* **pubsub:** Fixed another race condition in pubsub test. ([#1139](https://github.com/monetr/monetr/issues/1139)) ([b017596](https://github.com/monetr/monetr/commit/b01759655f4695ae274aaa545affa884ad84b765)), closes [#1132](https://github.com/monetr/monetr/issues/1132)


### Dependencies

* **api:** update github.com/iris-contrib/middleware/cors digest to 7386a93 ([#1098](https://github.com/monetr/monetr/issues/1098)) ([c1775d4](https://github.com/monetr/monetr/commit/c1775d420fd0d2ffa210b87b850bac192183eb79))
* **api:** update module github.com/brianvoe/gofakeit/v6 to v6.19.0 ([#1102](https://github.com/monetr/monetr/issues/1102)) ([1495b63](https://github.com/monetr/monetr/commit/1495b63ec5ff263343635ce5ce84a657aa021d9a))
* **ui:** update dependency @pmmmwh/react-refresh-webpack-plugin to v0.5.8 ([#1140](https://github.com/monetr/monetr/issues/1140)) ([7e90fbe](https://github.com/monetr/monetr/commit/7e90fbea2c32bb6cb25f80a6064ffa7e2cbd73a1))
* **ui:** update dependency @svgr/webpack to v6.5.0 ([#1104](https://github.com/monetr/monetr/issues/1104)) ([2143cdc](https://github.com/monetr/monetr/commit/2143cdc704afcb76cf1fd768592e91e3211ab617))
* **ui:** update dependency @types/ramda to v0.28.18 ([#1141](https://github.com/monetr/monetr/issues/1141)) ([1c42385](https://github.com/monetr/monetr/commit/1c423852d65ba3665ac6a323fceb4c8a64d3742a))
* **ui:** update dependency immer to v9.0.15 ([#953](https://github.com/monetr/monetr/issues/953)) ([85cdc95](https://github.com/monetr/monetr/commit/85cdc95fd81babf8fc0663023fc6f823aa45a370))
* **ui:** update dependency postcss to v8.4.18 ([#1099](https://github.com/monetr/monetr/issues/1099)) ([eb97de2](https://github.com/monetr/monetr/commit/eb97de24d41d221e4ba85c6917bde756d8ff2364))
* **ui:** update dependency postcss-preset-env to v7.8.2 ([#1108](https://github.com/monetr/monetr/issues/1108)) ([cb11587](https://github.com/monetr/monetr/commit/cb11587341d872f6e506978cde3eaa6388213617))
* **ui:** update dependency react-infinite-scroll-hook to v4.0.4 ([#1142](https://github.com/monetr/monetr/issues/1142)) ([a6bfbd6](https://github.com/monetr/monetr/commit/a6bfbd6deaaa71259bd887e3821ffdac8314df01))
* **ui:** update dependency react-select to v5.5.4 ([#1144](https://github.com/monetr/monetr/issues/1144)) ([9640061](https://github.com/monetr/monetr/commit/9640061a1179dba533c31ac7e1dd688b47d9a8a8))
* **ui:** update dependency resolve to v1.22.1 ([#955](https://github.com/monetr/monetr/issues/955)) ([2cc2af6](https://github.com/monetr/monetr/commit/2cc2af6a9fc55a0ef6aae70ea6d12c88299415c7))
* **ui:** update dependency tailwindcss to v3.2.1 ([#1145](https://github.com/monetr/monetr/issues/1145)) ([58820f6](https://github.com/monetr/monetr/commit/58820f6eaf6c6d0c7a4acfa5a995965ade56d31c))
* **ui:** update dependency zustand to v4.1.2 ([#1143](https://github.com/monetr/monetr/issues/1143)) ([bf5e296](https://github.com/monetr/monetr/commit/bf5e296db7c194edb356a9055fc63a7099bce910))


### Miscellaneous

* Adding TODO for updating funding schedules. ([b602804](https://github.com/monetr/monetr/commit/b602804821e6c9fb709110cf37225c263527bc06))
* Updating NOTICE ([b0bb7a7](https://github.com/monetr/monetr/commit/b0bb7a75191401215dfa412af716fad2b5930f9e))
* Updating third party NOTICE ([8c175e2](https://github.com/monetr/monetr/commit/8c175e2d305a12083322e36802c3a0a069b8c097))

## [0.11.22](https://github.com/monetr/monetr/compare/v0.11.21...v0.11.22) (2022-10-16)


### Bug Fixes

* **ui:** Fix rounding issue when updating spending objects. ([#1136](https://github.com/monetr/monetr/issues/1136)) ([bcfa44e](https://github.com/monetr/monetr/commit/bcfa44ebafe6cae2960ef96997b2a6bdad301c1f)), closes [#1135](https://github.com/monetr/monetr/issues/1135)

## [0.11.21](https://github.com/monetr/monetr/compare/v0.11.20...v0.11.21) (2022-10-15)


### Features

* **funding:** Exposing Exclude Weekends for funding schedules. ([2b120c7](https://github.com/monetr/monetr/commit/2b120c7cb0d076dc342001ae43e657e6b56c9719))
* **ui:** Add help link to the sidebar. ([25acb22](https://github.com/monetr/monetr/commit/25acb224c274f7ff8c5d474e7a5e2db8eab06516))


### Bug Fixes

* **ui:** Fixed sizing on the updated expenses view. ([c7ccaec](https://github.com/monetr/monetr/commit/c7ccaec109a0678e075d7d62c1ad6e4cb0856265))
* **ui:** Fixed transfer dialog crash. ([#1134](https://github.com/monetr/monetr/issues/1134)) ([480af70](https://github.com/monetr/monetr/commit/480af700cc5a32b5503790396738b7e0dc09db7e)), closes [#1133](https://github.com/monetr/monetr/issues/1133)


### Dependencies

* **api:** update module github.com/getsentry/sentry-go to v0.14.0 ([#1128](https://github.com/monetr/monetr/issues/1128)) ([14b5ff9](https://github.com/monetr/monetr/commit/14b5ff9c64e5aa9d3ea04d8a1ad34d7b2280b712))
* **api:** update module github.com/spf13/cobra to v1.6.0 ([#1129](https://github.com/monetr/monetr/issues/1129)) ([9d4e54a](https://github.com/monetr/monetr/commit/9d4e54a19774cbe461476ebfadc77982e5536456))
* **api:** update module github.com/spf13/viper to v1.13.0 ([#1130](https://github.com/monetr/monetr/issues/1130)) ([48a3738](https://github.com/monetr/monetr/commit/48a37384fb5587dda2dd5e489c78225e6928bdbf))


### Miscellaneous

* **docs:** Added beta note :tada: ([052504b](https://github.com/monetr/monetr/commit/052504b9130f29aa4779f6da63aca389868c4e72))
* **docs:** Adding discord link to doc site. ([6562756](https://github.com/monetr/monetr/commit/65627560171af89296b8b3fca34911365b1233bd))
* **docs:** Adding documentation for adding funding schedules. ([e60306e](https://github.com/monetr/monetr/commit/e60306e828ce6c15dbf456982939ac89d3325511))
* More sentry improvements to tracing. ([dac0b87](https://github.com/monetr/monetr/commit/dac0b874e4bb9292b49fd2a47a1b9cc418ba6792))
* Update third party NOTICE ([96d344e](https://github.com/monetr/monetr/commit/96d344e6482fc65a5c5e18a2de2e8222672edd93))
* Updated third party NOTICE ([40bb2bc](https://github.com/monetr/monetr/commit/40bb2bc3bbda4dd38cb6252da5369f537d3d6c67))

## [0.11.20](https://github.com/monetr/monetr/compare/v0.11.19...v0.11.20) (2022-10-14)


### Features

* **ui:** New funding schedule UI. ([#1122](https://github.com/monetr/monetr/issues/1122)) ([4aea72f](https://github.com/monetr/monetr/commit/4aea72f0d356aa453191a8841e5aedc410bcedca))


### Bug Fixes

* **ui:** Fixed Sentry crash dialog during registration. ([#1125](https://github.com/monetr/monetr/issues/1125)) ([58bb97b](https://github.com/monetr/monetr/commit/58bb97b516647c3edf5bc02a9ff92201b4686ceb))


### Miscellaneous

* **sentry:** Improvements to sentry tracing. ([57a11e3](https://github.com/monetr/monetr/commit/57a11e3e4e373feef0acff0efaca1216ba86ad72))
* Updating license notice. ([c98f046](https://github.com/monetr/monetr/commit/c98f046d2cd82ec4d4afc204dce155f30489ca14))

## [0.11.19](https://github.com/monetr/monetr/compare/v0.11.18...v0.11.19) (2022-10-08)


### Features

* **sentry:** Significantly improved sentry trace spans. ([b1d6a2f](https://github.com/monetr/monetr/commit/b1d6a2fb8da52ea353bcfba05de04a9711d06291))


### Bug Fixes

* **sentry:** Improved how errors from API requests are reported. ([75c1a2c](https://github.com/monetr/monetr/commit/75c1a2c088bca5b0013ad2aef65dff74b7e4e0dc))


### Dependencies

* **api:** Bumped go-pg to `v10.10.7` ([6cee643](https://github.com/monetr/monetr/commit/6cee64304224451b02507609ba8d45f5a7900211))


### Miscellaneous

* Add discord to README. ([8e04d3a](https://github.com/monetr/monetr/commit/8e04d3a3d0a2821f054aa6357421f99eade8eb98))

## [0.11.18](https://github.com/monetr/monetr/compare/v0.11.17...v0.11.18) (2022-10-02)


### Features

* **notices:** Include third party notices in application. ([#1118](https://github.com/monetr/monetr/issues/1118)) ([c282028](https://github.com/monetr/monetr/commit/c282028480880ec47a07735dd6ca72fd2345caeb))


### Bug Fixes

* **build:** Fixed license task ([2078a24](https://github.com/monetr/monetr/commit/2078a24d77439f1cc77568f8c1dc117cb9bb1a72))


### Miscellaneous

* Makefile improvements. ([63e9470](https://github.com/monetr/monetr/commit/63e9470a1e4f92cc86777a4307cf5e355263e743))
* **ui:** Minor improvements around TOTP MFA code. ([e386c57](https://github.com/monetr/monetr/commit/e386c57da24ed0e1ae9daf0f4838769926067467))

## [0.11.17](https://github.com/monetr/monetr/compare/v0.11.16...v0.11.17) (2022-10-02)


### Features

* Added taks to validate licenses. ([#1096](https://github.com/monetr/monetr/issues/1096)) ([9391004](https://github.com/monetr/monetr/commit/93910045e76b23233651da9748adf32884f0fef1))
* **ui:** Create Dialogs rewrite. ([#1080](https://github.com/monetr/monetr/issues/1080)) ([978178d](https://github.com/monetr/monetr/commit/978178dafe5fa6acf143e0e13103c8b439da1d17))


### Bug Fixes

* **deps:** Fixed RRule import. ([c73a288](https://github.com/monetr/monetr/commit/c73a28880510a0ae9fae455a0be5bb5eba3f9042))


### Documentation

* **funding:** Minor documentation improvements. ([1c1c920](https://github.com/monetr/monetr/commit/1c1c920f63b3a3eeaf70a29b31e665044a3f239e))


### Dependencies

* **api:** update golang.org/x/crypto digest to eccd636 ([#1085](https://github.com/monetr/monetr/issues/1085)) ([d78f833](https://github.com/monetr/monetr/commit/d78f8332e163669dce1cd099c0db1bf10052cc21))
* **api:** update google.golang.org/genproto digest to c98284e ([#1094](https://github.com/monetr/monetr/issues/1094)) ([65eddb5](https://github.com/monetr/monetr/commit/65eddb5c47d35d4395ea34a90fda68e46aa33c3b))
* **ci:** Upgrading + using monetr's own build containers. ([d33d24e](https://github.com/monetr/monetr/commit/d33d24e5533d9de7e0d2550054776799bfa1058c))
* **containers:** update squidfunk/mkdocs-material docker tag to v8.5.5 ([#1097](https://github.com/monetr/monetr/issues/1097)) ([53b91e8](https://github.com/monetr/monetr/commit/53b91e84db72f2bc050bc9f7594d0d636c2e46aa))
* **ui:** update dependency @swc/core to v1.3.4 ([#1105](https://github.com/monetr/monetr/issues/1105)) ([ee0afb1](https://github.com/monetr/monetr/commit/ee0afb1bcef26f2121087588e06a17528ff04b5b))
* **ui:** update dependency @testing-library/jest-dom to v5.16.5 ([#1091](https://github.com/monetr/monetr/issues/1091)) ([52dd8b3](https://github.com/monetr/monetr/commit/52dd8b3b9a2b152e9c1df9e98b413fda5f09c4e8))
* **ui:** update dependency eslint to v8.24.0 ([#1107](https://github.com/monetr/monetr/issues/1107)) ([9016877](https://github.com/monetr/monetr/commit/9016877a9a9b51886a9d94242a1b9da88268b636))
* **ui:** update dependency react-router-dom to v6.4.1 ([#1110](https://github.com/monetr/monetr/issues/1110)) ([3c285f5](https://github.com/monetr/monetr/commit/3c285f5b86798d1c74f957d8b1393e1833d974d8))
* **ui:** update dependency rrule to v2.7.1 ([#1004](https://github.com/monetr/monetr/issues/1004)) ([1edddb3](https://github.com/monetr/monetr/commit/1edddb307854ddc61eac7fa114cae009dc10eeef))
* **ui:** update dependency sass to v1.55.0 ([#1111](https://github.com/monetr/monetr/issues/1111)) ([73d1686](https://github.com/monetr/monetr/commit/73d1686cb1c70be8c68521466f86cb0dc527960c))
* **ui:** update dependency ts-loader to v9.4.1 ([#1112](https://github.com/monetr/monetr/issues/1112)) ([a5b5e35](https://github.com/monetr/monetr/commit/a5b5e35dfed0b24c4183f6034dfbe87dad744a16))
* **ui:** update dependency typescript to v4.8.4 ([#1100](https://github.com/monetr/monetr/issues/1100)) ([0ade516](https://github.com/monetr/monetr/commit/0ade5161ed3e92f7e48094a89ad4818c706bd2bf))
* **ui:** update dependency webpack-dev-server to v4.11.1 ([#1113](https://github.com/monetr/monetr/issues/1113)) ([1a19d30](https://github.com/monetr/monetr/commit/1a19d30e8e4a3937f4ed70418d43110356bdf813))
* **ui:** update jest monorepo to v29 ([#1116](https://github.com/monetr/monetr/issues/1116)) ([269e165](https://github.com/monetr/monetr/commit/269e16537f786abc5fbb244a997401e18b7c6ca8))


### Miscellaneous

* Adding NOTICE ([f55a226](https://github.com/monetr/monetr/commit/f55a226d805781d6b731b72a187dd71784d12bf6))
* **deps:** Fixing yarn.lock ([665f5b4](https://github.com/monetr/monetr/commit/665f5b47d0fa6b36df60489ed7afc2524b99fc17))
* Fixing gofakeit race condition. ([83d86c5](https://github.com/monetr/monetr/commit/83d86c591acf2b00018ed713983f8fb636a44768))
* **pubsub:** Tweaking test to be more correct. ([cee8384](https://github.com/monetr/monetr/commit/cee83844f20ab3850ebc091f70dc375772839df5))
* Updated NOTICE ([398bec3](https://github.com/monetr/monetr/commit/398bec3aed76fc3e8c0de362e1234ad33da5160a))
* Updating NOTICE ([7401ed3](https://github.com/monetr/monetr/commit/7401ed3a4bbaa36e54b2eac635c84012d7c97348))
* Upgraded local development node to the latest version. ([6c323a5](https://github.com/monetr/monetr/commit/6c323a53e230c03e49c863c2a140bf1bf56d12d0))

## [0.11.16](https://github.com/monetr/monetr/compare/v0.11.15...v0.11.16) (2022-10-01)


### Bug Fixes

* **spending:** Fixed actual spending calculation issue. ([599abc1](https://github.com/monetr/monetr/commit/599abc1bb4b3f87895f4465c277be004ca8f58c2))


### Dependencies

* **api:** update module github.com/kataras/iris/v12 to v12.2.0-beta5 ([#1090](https://github.com/monetr/monetr/issues/1090)) ([5f64bf8](https://github.com/monetr/monetr/commit/5f64bf8fc8f73d7c6b8107c52c55e3118b186d56))

## [0.11.15](https://github.com/monetr/monetr/compare/v0.11.14...v0.11.15) (2022-09-30)


### Miscellaneous

* **api:** Moving request logger into API scope. ([e0d33ae](https://github.com/monetr/monetr/commit/e0d33aeec43575b14a09a1826bfb37f9d6ed5e0b))

## [0.11.14](https://github.com/monetr/monetr/compare/v0.11.13...v0.11.14) (2022-09-30)


### Bug Fixes

* **test:** Fixed failing test build due to bad embed. ([3513134](https://github.com/monetr/monetr/commit/3513134fcd985b1a252825d9b43ecd6aa5dd4191))
* **ui:** Fixed warning about `ReactDOM.render`. ([ef21ddc](https://github.com/monetr/monetr/commit/ef21ddc7e903b909ed815778eb9dea03f3ee2b9c))


### Dependencies

* **ui:** update babel monorepo to v7.19.3 ([#1086](https://github.com/monetr/monetr/issues/1086)) ([d24396c](https://github.com/monetr/monetr/commit/d24396c3d51892eb0f1bf6838112cd2c62d693e6))

## [0.11.13](https://github.com/monetr/monetr/compare/v0.11.12...v0.11.13) (2022-09-29)


### Features

* **ui:** Implemented swc-loader to improve build times. ([#1087](https://github.com/monetr/monetr/issues/1087)) ([c40b6ee](https://github.com/monetr/monetr/commit/c40b6ee507bf1c3b605d35138e1e549b233d3287))


### Bug Fixes

* **api:** Improve some logging around availability. ([ef4907a](https://github.com/monetr/monetr/commit/ef4907a247ffc8f3a9d9dd944df7c03eeb017d88))

## [0.11.12](https://github.com/monetr/monetr/compare/v0.11.11...v0.11.12) (2022-09-29)


### Bug Fixes

* **plaid:** Fixing syncing after closing bank account. ([#1083](https://github.com/monetr/monetr/issues/1083)) ([7019c41](https://github.com/monetr/monetr/commit/7019c413150806d772d4beca6f1f083537d0359b))


### Dependencies

* **api:** update github.com/iris-contrib/middleware/cors digest to d3e7dfb ([#1057](https://github.com/monetr/monetr/issues/1057)) ([aa34927](https://github.com/monetr/monetr/commit/aa349275020d2240622592e028f683dfffe75dd3))
* **api:** update module github.com/spf13/cobra to v1.5.0 ([#991](https://github.com/monetr/monetr/issues/991)) ([31bf7d9](https://github.com/monetr/monetr/commit/31bf7d9fddcf9c082ca95d16ecf66640ea05ceff))
* **containers:** update squidfunk/mkdocs-material docker tag to v8.5.3 ([#1051](https://github.com/monetr/monetr/issues/1051)) ([d9512fe](https://github.com/monetr/monetr/commit/d9512fe8038bea2361b12b8eaa4e7026cc38a663))

## [0.11.11](https://github.com/monetr/monetr/compare/v0.11.10...v0.11.11) (2022-09-27)


### Bug Fixes

* **dev:** Fixed local dev build failing. ([#1079](https://github.com/monetr/monetr/issues/1079)) ([e44c630](https://github.com/monetr/monetr/commit/e44c630d8d82382a571819ce5e20e6919d9b24b1)), closes [#1047](https://github.com/monetr/monetr/issues/1047)
* **spending:** Fix spending contribution calculation. ([#1078](https://github.com/monetr/monetr/issues/1078)) ([fe53024](https://github.com/monetr/monetr/commit/fe53024966b05d7b20ff21c41e75592a569db64a)), closes [#1077](https://github.com/monetr/monetr/issues/1077)


### Miscellaneous

* Fix Sentry version ([370dd6c](https://github.com/monetr/monetr/commit/370dd6c91eac6c58474cbe6c2d805b87fa41d1ca))
* General code cleanup for UI backend. ([f0706a6](https://github.com/monetr/monetr/commit/f0706a6d9359928b82cee6b4958a9df8b6831f1c))
* **ui:** Increased refetch time for react-query. ([e020c57](https://github.com/monetr/monetr/commit/e020c57678ef7cd3de03510988eea9d9e29f819e))

## [0.11.10](https://github.com/monetr/monetr/compare/v0.11.9...v0.11.10) (2022-09-25)


### Bug Fixes

* **csp:** Fixing how CSP headers are set for UI serving. ([812139b](https://github.com/monetr/monetr/commit/812139b7c793aca8d01b4ad552e8f297d0d87fc1)), closes [#1028](https://github.com/monetr/monetr/issues/1028)
* **sentry:** Allow Sentry feedback dialog in CSP. ([4d64571](https://github.com/monetr/monetr/commit/4d64571a26e6c3f97e2279294ca6bf4e39b1526b))
* **sentry:** Allow Sentry URLs in the CSP. ([7b5cc1d](https://github.com/monetr/monetr/commit/7b5cc1d5332b585edafcce6c3ae2a4a964ee6315))
* **ui:** Make sure sentry.io is on the CSP list. ([dd9875a](https://github.com/monetr/monetr/commit/dd9875a726097ce2c1378c142e7acd2175dcb5b3))


### Miscellaneous

* Updated README. ([8128db8](https://github.com/monetr/monetr/commit/8128db89cea51ec6dfdc706366f2f805aafc3cd7))

## [0.11.9](https://github.com/monetr/monetr/compare/v0.11.8...v0.11.9) (2022-09-24)


### Bug Fixes

* **cloud:** Fixed cloud based request IDs. ([#1068](https://github.com/monetr/monetr/issues/1068)) ([c68ee1a](https://github.com/monetr/monetr/commit/c68ee1a9ee438ef2e5dbfff401204e74ee361b75)), closes [#1067](https://github.com/monetr/monetr/issues/1067)
* **docs:** Fixed sign in URL on the documentation site. ([#1071](https://github.com/monetr/monetr/issues/1071)) ([7d5ab20](https://github.com/monetr/monetr/commit/7d5ab20a21bf4b787f6dc4a72cc1cfa0349e9e47)), closes [#1070](https://github.com/monetr/monetr/issues/1070)

## [0.11.8](https://github.com/monetr/monetr/compare/v0.11.7...v0.11.8) (2022-09-24)


### Features

* **cli:** Adding `test-kms` command. ([ca8ab76](https://github.com/monetr/monetr/commit/ca8ab769dbc41b0c2d2fc66b0ca424a1a811d629))
* **monetr:** General production preperation. ([#1054](https://github.com/monetr/monetr/issues/1054)) ([572ac15](https://github.com/monetr/monetr/commit/572ac15af3e72d322e116f7a1716e1cb7baef029))
* **ui:** Added edit expense funding schedule dialog. ([#1063](https://github.com/monetr/monetr/issues/1063)) ([2d3de55](https://github.com/monetr/monetr/commit/2d3de55f37f9ab976a35064fd46e58a50d71e2a8)), closes [#276](https://github.com/monetr/monetr/issues/276)


### Bug Fixes

* **api:** Don't return internal errors to the client. ([#1062](https://github.com/monetr/monetr/issues/1062)) ([35098a2](https://github.com/monetr/monetr/commit/35098a2b75657d40a790be99d70009dd1ddd8bfa)), closes [#95](https://github.com/monetr/monetr/issues/95)
* **api:** Fixed parsing of `X-Forwarded-For` ([#1060](https://github.com/monetr/monetr/issues/1060)) ([732ee19](https://github.com/monetr/monetr/commit/732ee19fbd0f0414dc6e9bcabccb2ddee05350ac)), closes [#1052](https://github.com/monetr/monetr/issues/1052)
* **ci:** Fixed uploading sourcemaps to sentry. ([58b7f69](https://github.com/monetr/monetr/commit/58b7f694cca758c28c10d6682aed2190cb0c02ab))
* **ci:** Fixing image tag for Google Cloud Registry. ([8c9faec](https://github.com/monetr/monetr/commit/8c9faecfbdfafcfe5e846fddd6265476acff4419))
* **funding:** Fixed funding schedule calculation. ([#1065](https://github.com/monetr/monetr/issues/1065)) ([ffe0065](https://github.com/monetr/monetr/commit/ffe006506b69df2e3157c5dec1cf006444b6a6e0)), closes [#1064](https://github.com/monetr/monetr/issues/1064)
* **plaid:** Fixed bug with link token caching. ([#1061](https://github.com/monetr/monetr/issues/1061)) ([62bcfff](https://github.com/monetr/monetr/commit/62bcfff2b7972f4cba794f794a67814fe7b538a7)), closes [#1025](https://github.com/monetr/monetr/issues/1025)
* **plaid:** Fixed failure trying to reauthenticate account. ([#1059](https://github.com/monetr/monetr/issues/1059)) ([23b8d86](https://github.com/monetr/monetr/commit/23b8d86ed6ef57ed5e1f767ee259b783b2a5209a)), closes [#1058](https://github.com/monetr/monetr/issues/1058)
* **ui:** Fixed bug in bank account sink. ([#1066](https://github.com/monetr/monetr/issues/1066)) ([ec308e8](https://github.com/monetr/monetr/commit/ec308e8ea0e2cb1dc9415422b6707b881a6c5cd5)), closes [#1053](https://github.com/monetr/monetr/issues/1053)


### Miscellaneous

* **ci:** Deploy my.monetr.dog on main. ([5e011d6](https://github.com/monetr/monetr/commit/5e011d636e08f3b44d652b7656b9a379405844cb))
* **ci:** Making tweaks to CI to build image for each push. ([51cfa28](https://github.com/monetr/monetr/commit/51cfa283d1b4232b06191e042c90834c77423de9))
* **ci:** Push unstable images to Google Container Registry. ([5aad674](https://github.com/monetr/monetr/commit/5aad67437b85f4a25c276669787d8f5ab1ea2a3c))
* **ci:** Switch release CI over to deploy to production. ([fc9aaa5](https://github.com/monetr/monetr/commit/fc9aaa58f75ee5a54c59384ceeeebcea722da172))
* **deps:** Bump mkdocs-material (insiders) to the latest version. ([ff937a2](https://github.com/monetr/monetr/commit/ff937a2a2e31848acdab78be83b9233a1836a397))
* **docs:** Fix indention on authentication docs. ([966dc39](https://github.com/monetr/monetr/commit/966dc39a33dea56f0e6e774cfc8d2449954227af))
* **dog:** Changed repository base for containers in my.monetr.dog ([25ad20a](https://github.com/monetr/monetr/commit/25ad20a023d35de4c5a8f420967591c62540439d))

## [0.11.7](https://github.com/monetr/monetr/compare/v0.11.6...v0.11.7) (2022-09-16)


### Bug Fixes

* **plaid:** Updated account selections are now reflected. ([#1049](https://github.com/monetr/monetr/issues/1049)) ([aeada29](https://github.com/monetr/monetr/commit/aeada29c899b0ca700ca4177da4305a3dff214ad))


### Dependencies

* **containers:** update golang docker tag ([#1040](https://github.com/monetr/monetr/issues/1040)) ([3bf97e1](https://github.com/monetr/monetr/commit/3bf97e1f6ab996bab5946a9e083b36344ec5e6c5))

## [0.11.6](https://github.com/monetr/monetr/compare/v0.11.5...v0.11.6) (2022-09-14)


### Features

* **plaid:** Allow account selection updates at any time. ([23f070e](https://github.com/monetr/monetr/commit/23f070e67dcdf2597e477ef6bd71ec1ca44a667f))


### Miscellaneous

* **ci:** Add timeout to local development build task. ([a3282f5](https://github.com/monetr/monetr/commit/a3282f547975d131d829cdb8e7368a9431735e8a))


### Dependencies

* **api:** update github.com/iris-contrib/middleware/cors digest to 754509e ([#967](https://github.com/monetr/monetr/issues/967)) ([9fb90be](https://github.com/monetr/monetr/commit/9fb90befa1398c0cff52589ff9cb21193d81896e))
* **api:** update golang.org/x/crypto digest to c86fa9a ([#1041](https://github.com/monetr/monetr/issues/1041)) ([d18454f](https://github.com/monetr/monetr/commit/d18454f872fa6aa8ddac93c4ec94b92450f66a5b))
* **api:** update module github.com/brianvoe/gofakeit/v6 to v6.18.0 ([#989](https://github.com/monetr/monetr/issues/989)) ([190a4e6](https://github.com/monetr/monetr/commit/190a4e654d326c384838aa7a1fae094275617945))
* **api:** update module github.com/golang-jwt/jwt/v4 to v4.4.2 ([#694](https://github.com/monetr/monetr/issues/694)) ([0e7c856](https://github.com/monetr/monetr/commit/0e7c856f947b82e1eeb7900f0bf87d0adc0d7bde))
* **api:** update module github.com/sirupsen/logrus to v1.9.0 ([#990](https://github.com/monetr/monetr/issues/990)) ([8c5efac](https://github.com/monetr/monetr/commit/8c5efac35faa4bcb36876cf88f2c61f69d4a91e9))
* **api:** update module github.com/stretchr/testify to v1.8.0 ([#992](https://github.com/monetr/monetr/issues/992)) ([7b86b2e](https://github.com/monetr/monetr/commit/7b86b2ea6b3573ed4fb7279b68cfdd4508a18e01))
* **api:** update module github.com/stripe/stripe-go/v72 to v72.122.0 ([#993](https://github.com/monetr/monetr/issues/993)) ([b9e2669](https://github.com/monetr/monetr/commit/b9e266991e6be594b53b3473c902262576a33e41))
* **containers:** update squidfunk/mkdocs-material docker tag to v8.5.0 ([#1045](https://github.com/monetr/monetr/issues/1045)) ([5071e5a](https://github.com/monetr/monetr/commit/5071e5a100325284f695a4b7d808ac12aa2cd66e))
* **go:** Bumped bluemonday to v1.0.20 ([fdf967c](https://github.com/monetr/monetr/commit/fdf967c2fa68e6704375977addf5ce0748c08454))
* **go:** Upgrade to Golang 1.19.1 ([#1039](https://github.com/monetr/monetr/issues/1039)) ([d6c8545](https://github.com/monetr/monetr/commit/d6c8545854bd12cab12bfed6242a534a1193666b))
* **ui:** update babel monorepo to v7.19.0 ([#964](https://github.com/monetr/monetr/issues/964)) ([d324332](https://github.com/monetr/monetr/commit/d3243328efe6daa0b7cc8fc4d999c4459620e425))
* **ui:** update dependency @testing-library/react to v13 ([#836](https://github.com/monetr/monetr/issues/836)) ([07d5f43](https://github.com/monetr/monetr/commit/07d5f4387d47f382f84a87b93f8e8198ae054dd3))
* **ui:** update dependency @testing-library/user-event to v14 ([#837](https://github.com/monetr/monetr/issues/837)) ([2d73431](https://github.com/monetr/monetr/commit/2d73431481c085976e701f5cc6c77744cef11dc3))
* **ui:** update dependency @types/react to v18 ([#838](https://github.com/monetr/monetr/issues/838)) ([412c5cd](https://github.com/monetr/monetr/commit/412c5cd53292eaacc90847e7f5c2e058f56e7564))
* **ui:** update dependency axios to v0.27.2 ([3c9928c](https://github.com/monetr/monetr/commit/3c9928c4892f996eaa33ff2fdf7cd17a2f9f693f))
* **ui:** update dependency eslint to v8.23.1 ([#1042](https://github.com/monetr/monetr/issues/1042)) ([959de11](https://github.com/monetr/monetr/commit/959de119956caf412e556085474ba35e00912e8b))
* **ui:** update dependency eslint-plugin-jest to v26.9.0 ([#997](https://github.com/monetr/monetr/issues/997)) ([3172e66](https://github.com/monetr/monetr/commit/3172e66961dc73a64f8b7464fe1b4de60b0237d9))
* **ui:** update dependency eslint-plugin-jsx-a11y to v6.6.1 ([#998](https://github.com/monetr/monetr/issues/998)) ([3c36dd5](https://github.com/monetr/monetr/commit/3c36dd5777d98188570ab1d35ecdd250f79db666))
* **ui:** update dependency eslint-webpack-plugin to v3.2.0 ([#1001](https://github.com/monetr/monetr/issues/1001)) ([f1b2a32](https://github.com/monetr/monetr/commit/f1b2a32e121bc3e31f6952882bf89a1c24c9a6c2))
* **ui:** update dependency postcss to v8.4.16 ([#986](https://github.com/monetr/monetr/issues/986)) ([b413631](https://github.com/monetr/monetr/commit/b413631342a0fe411a2a2cdd2838cf785e24f53f))
* **ui:** update dependency sass to v1.54.9 ([#1043](https://github.com/monetr/monetr/issues/1043)) ([160bc56](https://github.com/monetr/monetr/commit/160bc5687759c979fd9a840672305a4e7e1b73e9))
* **ui:** update dependency typescript to v4.8.3 ([#1044](https://github.com/monetr/monetr/issues/1044)) ([94f6fd1](https://github.com/monetr/monetr/commit/94f6fd1f049a445b6d512124ab8d126bf82f02c1))
* **ui:** update dependency webpack-bundle-analyzer to v4.6.1 ([#1008](https://github.com/monetr/monetr/issues/1008)) ([4cb77ec](https://github.com/monetr/monetr/commit/4cb77ec5290f85c16c8e372d70bf56998bcdad21))
* **ui:** update dependency webpack-manifest-plugin to v5 ([#842](https://github.com/monetr/monetr/issues/842)) ([c553c5a](https://github.com/monetr/monetr/commit/c553c5a63a2cad0d746c09d4b63e526d0e3c46fc))
* **ui:** update react monorepo to v18 ([#843](https://github.com/monetr/monetr/issues/843)) ([7704445](https://github.com/monetr/monetr/commit/7704445eac61ceae63ec96e0044e98579c3dafcb))

## [0.11.5](https://github.com/monetr/monetr/compare/v0.11.4...v0.11.5) (2022-09-13)


### Features

* **spending:** Significantly improve spending calculations. ([#1031](https://github.com/monetr/monetr/issues/1031)) ([0b8b597](https://github.com/monetr/monetr/commit/0b8b5972d2b78a8e0e4a77a65ebd440b2895f80e))


### Bug Fixes

* **ui:** Fix transactions page crash. ([#1033](https://github.com/monetr/monetr/issues/1033)) ([7942082](https://github.com/monetr/monetr/commit/7942082cf361931cac5cde6aa99c75b9479517c0)), closes [#1032](https://github.com/monetr/monetr/issues/1032)

## [0.11.4](https://github.com/monetr/monetr/compare/v0.11.3...v0.11.4) (2022-09-12)


### Features

* **dev:** Allow Google Cloud KMS for local development. ([#1023](https://github.com/monetr/monetr/issues/1023)) ([636e71b](https://github.com/monetr/monetr/commit/636e71b724b3267e7b1cd15d977f933b405ba9ae))
* **legal:** Adding references to Terms of Use and Privacy Policy. ([#1029](https://github.com/monetr/monetr/issues/1029)) ([124279e](https://github.com/monetr/monetr/commit/124279e9b990e2a025c230b1a22e0055f9da484c))
* **plaid:** Implemented Plaid Account Select V2. ([#1022](https://github.com/monetr/monetr/issues/1022)) ([b9ab47c](https://github.com/monetr/monetr/commit/b9ab47cc199e690db15d4042966fe4126140e51e)), closes [#780](https://github.com/monetr/monetr/issues/780)


### Dependencies

* **ui:** update dependency eslint to v8.23.0 ([#996](https://github.com/monetr/monetr/issues/996)) ([d9c2a46](https://github.com/monetr/monetr/commit/d9c2a463ad8fb50d96b98dff2b439cde7b6cbf40))
* **ui:** update dependency react-select to v5.4.0 ([#1003](https://github.com/monetr/monetr/issues/1003)) ([a6d879a](https://github.com/monetr/monetr/commit/a6d879a5424bc2d329c730bdf736b69066a53712))


### Miscellaneous

* **api:** Deprecate old login function. ([#1021](https://github.com/monetr/monetr/issues/1021)) ([88111bd](https://github.com/monetr/monetr/commit/88111bd4109aa2986c3361992e4cbf56d80f3867))
* **icons:** Include simple icons `LICENSE.md` file in embed. ([a0f045f](https://github.com/monetr/monetr/commit/a0f045fe4756dcbc6d69b70e53dd434fca5752de))
* **kms:** Add Google KMS to admin commands. ([e879584](https://github.com/monetr/monetr/commit/e879584933b1a1d7ef20ea242d3d72665f8f5268))
* **ui:** General code cleanup. ([0ad45de](https://github.com/monetr/monetr/commit/0ad45de96020ae4bddce05a699de739a251cdf76))

## [0.11.3](https://github.com/monetr/monetr/compare/v0.11.2...v0.11.3) (2022-09-09)


### Features

* **bcrypt:** Use bcrypt for passwords going forward. ([#1017](https://github.com/monetr/monetr/issues/1017)) ([3db5e40](https://github.com/monetr/monetr/commit/3db5e4015d1368d8cfc56132d9091e0771b84e5c))


### Bug Fixes

* **docs:** Fixed table rendering in documentation. ([#1018](https://github.com/monetr/monetr/issues/1018)) ([cac54e5](https://github.com/monetr/monetr/commit/cac54e50b215bf02a4f4683795731097bc20a36b)), closes [#974](https://github.com/monetr/monetr/issues/974)
* **ui:** Improved `Cache-Control` of UI content files. ([81e86e4](https://github.com/monetr/monetr/commit/81e86e47ad6f85db3ebaf3e2b77cd36fa303d546))


### Dependencies

* **ui:** update dependency react-refresh to v0.14.0 ([#1002](https://github.com/monetr/monetr/issues/1002)) ([a11f8cf](https://github.com/monetr/monetr/commit/a11f8cf10dcb224d9ec8f7468fc6038e64fb88b9))
* **ui:** update dependency ts-loader to v9.3.1 ([#1006](https://github.com/monetr/monetr/issues/1006)) ([43f938d](https://github.com/monetr/monetr/commit/43f938d098c623e166b19ff94359bb7eda34f1ab))

## [0.11.2](https://github.com/monetr/monetr/compare/v0.11.1...v0.11.2) (2022-08-28)


### Bug Fixes

* **icons:** Further improve icon searching. ([e8d2fe0](https://github.com/monetr/monetr/commit/e8d2fe0e71597816b770a72787aa2bc72809b22e))
* **icons:** Slightly improve icon search. ([4c35527](https://github.com/monetr/monetr/commit/4c35527586a427a34a4daf277b61dbd587efd2cc))
* **ui:** Fixed goals and expenses not being sorted alphabetically. ([2f8b2e2](https://github.com/monetr/monetr/commit/2f8b2e24ba782983032137f659715eeab21bf856)), closes [#978](https://github.com/monetr/monetr/issues/978)


### Miscellaneous

* Updated bluemonday because of retraction. ([9d66f35](https://github.com/monetr/monetr/commit/9d66f3570b4216b1c32e308a4f3a9d400f81f413))


### Dependencies

* **api:** update google.golang.org/genproto digest to 9e6da59 ([#980](https://github.com/monetr/monetr/issues/980)) ([65ce471](https://github.com/monetr/monetr/commit/65ce4718736922b411770d530c63b85c8d1cc54f))
* **api:** update module github.com/aws/aws-sdk-go to v1.44.86 ([#981](https://github.com/monetr/monetr/issues/981)) ([9f980fc](https://github.com/monetr/monetr/commit/9f980fc8fd569350b5899680141f0213758c8a1b))
* **renovate:** update jamesives/github-pages-deploy-action action to v4.4.0 ([#994](https://github.com/monetr/monetr/issues/994)) ([eb8b1b7](https://github.com/monetr/monetr/commit/eb8b1b73fcfb2619bab7046fddaf506dbedbf741))
* **ui:** update dependency @fontsource/roboto to v4.5.8 ([#984](https://github.com/monetr/monetr/issues/984)) ([43cd670](https://github.com/monetr/monetr/commit/43cd670305f8dc208b8df7dfe9d998b91f2abd25))
* **ui:** update dependency @types/react to v17.0.48 ([#985](https://github.com/monetr/monetr/issues/985)) ([49f19f0](https://github.com/monetr/monetr/commit/49f19f095d4f156ffda8b45566e528906c84a7ed))
* **ui:** update dependency postcss-loader to v7 ([#1014](https://github.com/monetr/monetr/issues/1014)) ([9144fd5](https://github.com/monetr/monetr/commit/9144fd5d8d314e085fef15a6814070952b9eae16))
* **ui:** update dependency sass to v1.54.5 ([#1005](https://github.com/monetr/monetr/issues/1005)) ([9f880d6](https://github.com/monetr/monetr/commit/9f880d6861f299ba541d07f77bb9bb2942775f47))
* **ui:** update dependency sass-loader to v13 ([#1015](https://github.com/monetr/monetr/issues/1015)) ([7d79b7c](https://github.com/monetr/monetr/commit/7d79b7ca62f33d2243721fb233d5ce8b40b2b831))
* **ui:** update dependency typescript to v4.8.2 ([#1007](https://github.com/monetr/monetr/issues/1007)) ([60c81c8](https://github.com/monetr/monetr/commit/60c81c87a3ff54f4389b0e6bd17af7cb9a824319))
* **ui:** update dependency webpack-dev-server to v4.10.0 ([#1009](https://github.com/monetr/monetr/issues/1009)) ([136d731](https://github.com/monetr/monetr/commit/136d731ea3fbe7b9fb7486d755e6a4f6723f7d53))
* **ui:** update dependency zustand to v4.1.1 ([#1010](https://github.com/monetr/monetr/issues/1010)) ([f390a19](https://github.com/monetr/monetr/commit/f390a1902a4cd9078246c0a5165ec57605f30137))
* **ui:** update emotion monorepo to v11.10.0 ([#1011](https://github.com/monetr/monetr/issues/1011)) ([6650b50](https://github.com/monetr/monetr/commit/6650b50f764b421f88cebb274d65d70fe7cda096))

## [0.11.1](https://github.com/monetr/monetr/compare/v0.11.0...v0.11.1) (2022-08-28)


### Bug Fixes

* **icons:** Fixed page crash for icon without color. ([f7f3ab7](https://github.com/monetr/monetr/commit/f7f3ab7d4c5bbea5270cf2bf823645c80938c11d)), closes [#976](https://github.com/monetr/monetr/issues/976)

## [0.11.0](https://github.com/monetr/monetr/compare/v0.10.21...v0.11.0) (2022-08-28)


### ⚠ BREAKING CHANGES

* **ui:** Migration to react-query from redux.

### Features

* **dev:** Adding some stuff for gitpod development. ([8fbe3c6](https://github.com/monetr/monetr/commit/8fbe3c687b10c3f97cf2c3dc9df3f2b0404b8788))
* **github:** Adding support for GitHub Codespaces ([35266f3](https://github.com/monetr/monetr/commit/35266f30ae45ed95c3e605bf67a64cda2695eed9))
* **gitpod:** Adding named ports for gitpod. ([f157554](https://github.com/monetr/monetr/commit/f157554d87d5f07d4193b69cb08613e7f796b123))
* **gitpod:** Further improving support for GitPod. ([a1249d8](https://github.com/monetr/monetr/commit/a1249d8c191e0b48399e3fd33fe5b3cc25937d09))
* **icons:** Improve icon matching, case insensitivity + whitespace. ([eb51ce8](https://github.com/monetr/monetr/commit/eb51ce803f5265e104369a68f4d82ea83cd95136))
* **ui:** Migration to react-query from redux. ([9552ff5](https://github.com/monetr/monetr/commit/9552ff5ec1792486f5907e93767f087d0bff71f8))
* **ui:** Moving more things to react-query, general cleanup. ([1c72463](https://github.com/monetr/monetr/commit/1c72463a5085d9d1720045f1cc6230920410784d))


### Bug Fixes

* **billing:** Resolved Stripe subscription delay issue. ([796d13c](https://github.com/monetr/monetr/commit/796d13ce382d601ca416d805c3aa6579bed80d0d)), closes [#966](https://github.com/monetr/monetr/issues/966)
* **dev:** Fixed GitPod/CodeSpaces development URLs ([ebc6b59](https://github.com/monetr/monetr/commit/ebc6b59851e357addf00378e5c87634c12e79b67))
* **icons:** Fixing icon search query. ([ea49963](https://github.com/monetr/monetr/commit/ea499635f9b529f7f88f8076cbe2d3ac61f76a73)), closes [#961](https://github.com/monetr/monetr/issues/961)
* **job:** Improving debugging around removing transactions. ([31efb5c](https://github.com/monetr/monetr/commit/31efb5c6b8f3ffbcb7a0384720ab4007e82b2f69))
* **login:** Fixing cookie not being cleared after server error. ([d4455c0](https://github.com/monetr/monetr/commit/d4455c0b2d9ff7f4c1c2fad5179ce10ae40c91de))
* **logs:** Fixed stackdriver logs not being formatted correctly. ([9f31299](https://github.com/monetr/monetr/commit/9f3129958e49e2ef94497e1daa7a3595b6d3f89d))


### Dependencies

* **icons:** Bump simple-icons to 7.7.0 ([b9c0304](https://github.com/monetr/monetr/commit/b9c030497374816674c094da389641f5fe3e4d0d))
* **ui:** update dependency tailwindcss to v3.1.8 ([a155cf1](https://github.com/monetr/monetr/commit/a155cf17224dd05355606ca167a839eae6523fb7))
* **ui:** update dependency terser-webpack-plugin to v5.3.3 ([a07505e](https://github.com/monetr/monetr/commit/a07505e8e4c61cc0cd2a08f745e4b22de14304f3))
* **ui:** update dependency webpack to v5.74.0 ([14cae1a](https://github.com/monetr/monetr/commit/14cae1a7080f035eb17510dba1eb9f21e966def3))
* **ui:** update dependency webpack-cli to v4.10.0 ([8210afa](https://github.com/monetr/monetr/commit/8210afaf95daf01fa2c30698c4c0dd60f879ec6d))
* **ui:** update dependency webpack-dev-server to v4.9.3 ([efb5254](https://github.com/monetr/monetr/commit/efb5254681070219d0b971d3670c99670cd093b9))
* **ui:** update emotion monorepo to v11.9.3 ([d060463](https://github.com/monetr/monetr/commit/d060463b16f1aa2f14c8977e725f1ad6ac2392b5))


### Miscellaneous

* Add Open in GitPod button. ([b0733cd](https://github.com/monetr/monetr/commit/b0733cded49d4d283eb36c3a577b6c4bd6058225))
* **deps:** Bump terser from 5.9.0 to 5.14.2 ([776891c](https://github.com/monetr/monetr/commit/776891c4c4410781640057c09e0b49f79b9d06b1))
* **deps:** Removed unused dependencies. ([7110064](https://github.com/monetr/monetr/commit/711006421feb78fc7d3bad91e8d451ab0ecd8be9))
* **deps:** Removing `reselect` dependency. ([566b484](https://github.com/monetr/monetr/commit/566b48466489774862ec5770d51196ce8f73ea81))
* **docs:** Updated screenshot in README ([b8bb345](https://github.com/monetr/monetr/commit/b8bb3456c8f19a74ac6d877113ed7d03a3f5d35f))
* Include version information for icons, hook improvement. ([b8698d6](https://github.com/monetr/monetr/commit/b8698d6276f69edf32eddbfca3794e33cbd99214))
* **lint:** Linting fixes + react-query buy-in ([bd389bd](https://github.com/monetr/monetr/commit/bd389bddf28e12b1d820693aff9f4acdd91934c4))
* release 0.11.0 ([8948829](https://github.com/monetr/monetr/commit/8948829b302cd79b7391ec08e1a73f0b9123f610))
* Start in GitPod immediately ([9a18cc1](https://github.com/monetr/monetr/commit/9a18cc1b894c903a9bad984a96a6989b36d3553f))
* Update readme with new dev instructions ([d164a30](https://github.com/monetr/monetr/commit/d164a301bda17af494ac5e6bb86879d9e8bb0c39))

## [0.10.21](https://github.com/monetr/monetr/compare/v0.10.20...v0.10.21) (2022-07-16)


### Bug Fixes

* **container:** Make sure icons make their way into the container. ([7ae7166](https://github.com/monetr/monetr/commit/7ae7166bdd2174e86f11dbb98090451cf369a7b7))
* **icons:** Don't request icons if they are not embedded. ([16cd6bd](https://github.com/monetr/monetr/commit/16cd6bd94e3d674275ad15f0b46a2ae24625922e))

## [0.10.20](https://github.com/monetr/monetr/compare/v0.10.19...v0.10.20) (2022-07-16)


### Features

* **helm:** Getting ready to rollout KMS. ([6070c48](https://github.com/monetr/monetr/commit/6070c4844e18c4984037eddc78bd9c20afeda074))
* **icons:** Adding basic icon support. ([bb4b105](https://github.com/monetr/monetr/commit/bb4b105c6de258f8e1f355a117eb700b0556a10c))
* **icons:** Show icons on transaction rows. ([3b4d961](https://github.com/monetr/monetr/commit/3b4d9611b533af5f93e8ab4f821f43a8a2786f9d))
* **settings:** Added settings read endpoint, tests, docs. ([6ca91c1](https://github.com/monetr/monetr/commit/6ca91c1a3b5294b94d2b2df30441c39a1db2ba03))


### Bug Fixes

* **test:** Fixed flaky funding schedule test. ([9d004fa](https://github.com/monetr/monetr/commit/9d004fa3ea8a5084e8944819fc906c5a9967f1d0))
* **test:** Fixed tests around funding schedules. ([65bdf76](https://github.com/monetr/monetr/commit/65bdf761182c256c211f3ab1754b231daf7954f2))
* **ui:** Fixed types for retrieving icons. ([093e3c4](https://github.com/monetr/monetr/commit/093e3c45ad6067e2c92756cd0c3127398f41123e))


### Miscellaneous

* Fix failing test, updating container image to latest debian. ([d06d0dc](https://github.com/monetr/monetr/commit/d06d0dcf84fc647cf2601fbe34ce12073f6bee42))
* Fixing renovate ([31ce92c](https://github.com/monetr/monetr/commit/31ce92cb0a6fc1cb368b0ffd48a6c1cdd9b4eb11))
* **icons:** Pin simple icons version. ([7d8b6c8](https://github.com/monetr/monetr/commit/7d8b6c813ea66fb06ae423672e51414060239d36)), closes [#947](https://github.com/monetr/monetr/issues/947)
* **lint:** Fixing the ESLint config and fixing many files. ([78f0d1a](https://github.com/monetr/monetr/commit/78f0d1a5ea30919c3fc3f7b985cadf3104c87dbd))


### Dependencies

* **api:** update module github.com/aws/aws-sdk-go to v1.44.56 ([940308f](https://github.com/monetr/monetr/commit/940308f4249c8eafb8e04228e63a5a51c5265bd9))
* **api:** update module github.com/gomodule/redigo to v1.8.9 ([aa527e0](https://github.com/monetr/monetr/commit/aa527e035579b628a565b8451066082991fa8772))
* **renovate:** update jamesives/github-pages-deploy-action action to v4.3.4 ([64c5fdc](https://github.com/monetr/monetr/commit/64c5fdc2b056e101d9b7c980a9f8f6984dfb3501))
* **ui:** pin dependency react-query to 3.39.2 ([1020d03](https://github.com/monetr/monetr/commit/1020d030423d282e4f7525054e4d77b97e5c1c33))
* **ui:** update babel monorepo to v7.18.6 ([6946af0](https://github.com/monetr/monetr/commit/6946af0a75d2310a466e76ccf81efb4ec407b13b))
* **ui:** update dependency @types/react to v17.0.47 ([42d3f07](https://github.com/monetr/monetr/commit/42d3f0758c6063df1900e634d192438be4521368))
* **ui:** update dependency jest-mock-axios to v4.6.1 ([e7c927a](https://github.com/monetr/monetr/commit/e7c927a841f2a9229e0945bd6db12816639cace0))
* **ui:** update dependency moment to v2.29.4 [security] ([383b61c](https://github.com/monetr/monetr/commit/383b61c1e4f85ce839c8d360e0fff2a1c64ec7e7))
* **ui:** update dependency react-refresh-typescript to v2.0.7 ([662b3d5](https://github.com/monetr/monetr/commit/662b3d55842bf2ffa1e24183d742f2ac5cf98fb6))

## [0.10.19](https://github.com/monetr/monetr/compare/v0.10.18...v0.10.19) (2022-06-15)


### Bug Fixes

* **spending:** Fixed divide by zero bug in calculation. ([c39fe7a](https://github.com/monetr/monetr/commit/c39fe7a10710e0dbb2377ec7c525be10e43e15d2)), closes [#940](https://github.com/monetr/monetr/issues/940)

## [0.10.18](https://github.com/monetr/monetr/compare/v0.10.17...v0.10.18) (2022-06-15)


### Bug Fixes

* **spending:** Fixed contribution count being off. ([082f29b](https://github.com/monetr/monetr/commit/082f29ba93a47d753ff9a54befd2a3ee4dbada89)), closes [#937](https://github.com/monetr/monetr/issues/937)

## [0.10.17](https://github.com/monetr/monetr/compare/v0.10.16...v0.10.17) (2022-06-15)


### Features

* Added global `--config` flag. ([d5aa091](https://github.com/monetr/monetr/commit/d5aa091829b19b0d2a3190a9a38dc1cf2f35be4f)), closes [#933](https://github.com/monetr/monetr/issues/933)
* **cli:** Adding command to help debug secrets. ([cd2e584](https://github.com/monetr/monetr/commit/cd2e58418ed34db794d8febb14c208270d556626))
* **kms:** Adding command to migrate secrets from vault. ([156bce2](https://github.com/monetr/monetr/commit/156bce2a17530144a4b3122e4e321a2101d13b72))
* **kms:** Adding support for decrypting using Google KMS. ([b2dc807](https://github.com/monetr/monetr/commit/b2dc8078a2fd42bf0ec27af55a2cd3e0fc0c5afd))
* **kms:** Check permissions when initializing Google KMS. ([b1133e6](https://github.com/monetr/monetr/commit/b1133e60f6cc7c0b6fcdf8749ff73894862555b4))
* **kms:** Laying groundwork for key-management-system. ([b94d5c9](https://github.com/monetr/monetr/commit/b94d5c9ca4e731411bc4bbdada9a1dbc71e2cdcb))
* **kms:** Laying groundwork for managing secrets via CLI. ([70ab0f3](https://github.com/monetr/monetr/commit/70ab0f316a95aa21fef080bf35ae73dbfd05bbda))
* **kms:** Use KMS provider from configuration. ([e88d2c6](https://github.com/monetr/monetr/commit/e88d2c64f075f60d0ff32c29094a916487103ab2))
* **local:** Allow Golang hot reload to be disabled. ([567fceb](https://github.com/monetr/monetr/commit/567fcebe231649bfc77ebc55938fdf7d9ddde23c))


### Bug Fixes

* **bug:** Spending objects will no longer have negative contributions. ([4d487ad](https://github.com/monetr/monetr/commit/4d487ad7fd80ebd0e6b40a988221828884e5e7e8)), closes [#930](https://github.com/monetr/monetr/issues/930)
* **docs:** Fixed build failing because of missing plugin. ([6aae759](https://github.com/monetr/monetr/commit/6aae759d907c5071a72a015b022830ecfe00b73a))
* **spending:** Fixed spending contribution miscalculation. ([4433ac3](https://github.com/monetr/monetr/commit/4433ac392eaf00a0b90f4b9504f6da45936d56b8)), closes [#937](https://github.com/monetr/monetr/issues/937)


### Dependencies

* **api:** update github.com/iris-contrib/middleware/cors digest to e50b808 ([10e3c5c](https://github.com/monetr/monetr/commit/10e3c5cfaeb6f595c27955366534c33261c60ec6))
* **docs:** Bumped mkdocs material to its latest version. ([b7d6bbb](https://github.com/monetr/monetr/commit/b7d6bbb13c8ee08f09472135d4ea6fc4083f7db7))


### Miscellaneous

* **docs:** Laying groundwork for versioning. ([5d4679f](https://github.com/monetr/monetr/commit/5d4679f3e185120fd8509718dc3a4a1eb1d5bd86))
* General cleanup of unused tools. ([eb2fb5d](https://github.com/monetr/monetr/commit/eb2fb5de764be18b0d0004010dd1ecda80bd3c32))
* **kms:** Progress on AWS and Google KMS implementations. ([ccb0418](https://github.com/monetr/monetr/commit/ccb0418bce10543ffce006b0bb45f63d0845c990))
* Starting to integrate the KMS into the PG secrets provider. ([f58f044](https://github.com/monetr/monetr/commit/f58f044e39da674881ad492aafb9203b78605716))
* Tweaking local dev + kms init. ([a4e80c3](https://github.com/monetr/monetr/commit/a4e80c3c994b610f2aeccd5df9d0aeb2b02749eb))

## [0.10.16](https://github.com/monetr/monetr/compare/v0.10.15...v0.10.16) (2022-06-04)


### Features

* Adding new settings table, adding metrics to improve safe to spend ([c89be4d](https://github.com/monetr/monetr/commit/c89be4d318b5abe94cbf246c1f4b6a26d24dbc75))
* **api:** Added support for updating funding schedules ([63ce246](https://github.com/monetr/monetr/commit/63ce246b6ee2718c5e429346314581bce8ac2686))
* **funding:** Adding basic support for waiting for deposits. ([0ea5d1a](https://github.com/monetr/monetr/commit/0ea5d1a0517263aca60528cd10c9036c68f6ae81))


### Dependencies

* **api:** update module github.com/alicebob/miniredis/v2 to v2.21.0 ([5ea2e5d](https://github.com/monetr/monetr/commit/5ea2e5dd9c4802f8704e3e9415e8a0ea5d58916b))
* **api:** update module github.com/jarcoal/httpmock to v1.2.0 ([bb12fbf](https://github.com/monetr/monetr/commit/bb12fbf8eb7e3c03f7dfcc59ed6e72a2db414556))
* **api:** update module github.com/spf13/viper to v1.12.0 ([d064ea0](https://github.com/monetr/monetr/commit/d064ea0bdec7b8f1edd331550f47805670303888))
* **api:** update module github.com/stripe/stripe-go/v72 to v72.111.0 ([f6ec576](https://github.com/monetr/monetr/commit/f6ec57659fe4f9496c70db78fd4fc6dc1c2ab569))
* **containers:** update dependency squidfunk/mkdocs-material to v8.2.16 ([4df6fb3](https://github.com/monetr/monetr/commit/4df6fb34716da08e3e3ef2aa4769295bf59904ec))
* **ui:** update dependency @date-io/moment to v2.14.0 ([ab7c6c4](https://github.com/monetr/monetr/commit/ab7c6c4f136abaec0a4411756ad8b70d0b3ce443))
* **ui:** update dependency webpack to v5.72.1 ([dfe5e92](https://github.com/monetr/monetr/commit/dfe5e9234eb6cfc3ba660eb698f9acf76f90727c))
* **ui:** update sentry-javascript monorepo to v6.19.7 ([466df41](https://github.com/monetr/monetr/commit/466df41aed50f37b75aa0df9b9a3d83ec2f6415e))


### Miscellaneous

* **api:** Improving Links API + docs. ([ae972ba](https://github.com/monetr/monetr/commit/ae972ba0ce8bc5320c9c51eeba0e5504ae382329))
* **dev:** Removing minikube local development. ([2771138](https://github.com/monetr/monetr/commit/2771138d85c7713dfdba95bd7d2005ed62001c92))
* **docs:** Updated local development hostname. ([e1a8724](https://github.com/monetr/monetr/commit/e1a87243fd05574b276c7b26482b519190243be5))

### [0.10.15](https://github.com/monetr/monetr/compare/v0.10.14...v0.10.15) (2022-05-24)


### Features

* **api:** Adding support for removing funding schedules. ([8f194f4](https://github.com/monetr/monetr/commit/8f194f431611c05642c654781f8bdef67f1e4e9a))
* **ci:** Test the local development environment inside CI. ([697ac46](https://github.com/monetr/monetr/commit/697ac4622e368d6b2c9e5f465c070e7837525d66))
* **cli:** Adding tool to export your data to JSON. ([aac02d6](https://github.com/monetr/monetr/commit/aac02d658e46c9cd776f1dc7f4f9ff13b66e42c1))


### Bug Fixes

* **docs:** Fixed "Getting Started" link for development docs. ([7a3347a](https://github.com/monetr/monetr/commit/7a3347aa69b9fe87ab51a6910050718af3994821))
* **test:** Fixing failing test from auth error changes. ([2f24ace](https://github.com/monetr/monetr/commit/2f24ace78835979fb70801ee5b2c234611013ed6))
* **ui:** Fixed crash when trying to edit a goal. ([a067dc3](https://github.com/monetr/monetr/commit/a067dc33ffa404632dc7a8cac57926c9407ece5d))


### Dependencies

* **containers:** update dependency redis to v6.2.7 ([151f0d0](https://github.com/monetr/monetr/commit/151f0d07f49b6b74b9b85cb7bf0831612a55f2ac))
* **containers:** update dependency squidfunk/mkdocs-material to v8.2.15 ([8153709](https://github.com/monetr/monetr/commit/815370944cca5ed4df5886f4e4af63202fd3c8da))
* **renovate:** update jamesives/github-pages-deploy-action action to v4.3.3 ([7afdc4d](https://github.com/monetr/monetr/commit/7afdc4d3c993a68b67c198d5c921fe49a11722dd))
* **ui:** update babel monorepo ([b3b9e07](https://github.com/monetr/monetr/commit/b3b9e07d4949debc14a4d917c6ec36bc6a0f279b))
* **ui:** update babel monorepo to v7.17.12 ([8dee34a](https://github.com/monetr/monetr/commit/8dee34a9174a25194be30d518880cdedb4b5a6fa))
* **ui:** update dependency @fontsource/roboto to v4.5.7 ([b33ec2e](https://github.com/monetr/monetr/commit/b33ec2e3907810b7129e861be84d9fd42a2c2e0e))
* **ui:** update dependency @pmmmwh/react-refresh-webpack-plugin to v0.5.6 ([cd05ad3](https://github.com/monetr/monetr/commit/cd05ad3a45e5b34fa448375b7a90566a96ad01f8))
* **ui:** update dependency @types/react to v17.0.45 ([2fab942](https://github.com/monetr/monetr/commit/2fab94227e6dd9d60c2984bae5588466329df723))
* **ui:** update dependency @types/react-dom to v17.0.17 ([639fbd8](https://github.com/monetr/monetr/commit/639fbd81e5d70fb88fea1fbb63db397f36a2b006))
* **ui:** update dependency autoprefixer to v10.4.7 ([2e4d27e](https://github.com/monetr/monetr/commit/2e4d27e37aadee5e82d8f12965f3ecbc2431661e))
* **ui:** update dependency dotenv to v16.0.1 ([3ef493a](https://github.com/monetr/monetr/commit/3ef493a227faa09dadc7e1cfe3733f783013d8e6))
* **ui:** update dependency immer to v9.0.14 ([1c6310f](https://github.com/monetr/monetr/commit/1c6310f4e1c22043c2942f202e85a9df18e91221))
* **ui:** update dependency notistack to v2.0.5 ([e64bbfd](https://github.com/monetr/monetr/commit/e64bbfd7568ad689d566b727a5a1217aaabb1d6c))
* **ui:** update dependency path-to-regexp to v6.2.1 ([616d2d4](https://github.com/monetr/monetr/commit/616d2d4d964a3ba20a82141f339b97df686d6cd4))
* **ui:** update dependency postcss to v8.4.14 ([ded5383](https://github.com/monetr/monetr/commit/ded5383303624e4f650792c1e60360f9c4a6169f))
* **ui:** update dependency react-plaid-link to v3.3.2 ([543513b](https://github.com/monetr/monetr/commit/543513b2a9e3427a0b15b31ed9cefceb930854cc))
* **ui:** update dependency react-select to v5.3.2 ([6279feb](https://github.com/monetr/monetr/commit/6279febc232143b3d8217cbae78c9716065a3882))


### Miscellaneous

* Adding tests for edit goals view. ([63f37d5](https://github.com/monetr/monetr/commit/63f37d5ce676c200d276a3746b78692809386e05))
* **deps:** Bump async from 2.6.3 to 2.6.4 ([093cde9](https://github.com/monetr/monetr/commit/093cde99c0d02f5c094dc3120779484eade7fb75))
* **deps:** Bump ejs from 3.1.6 to 3.1.8 ([b6ee2f0](https://github.com/monetr/monetr/commit/b6ee2f01c37752d0dede0f247e6f623a9bfa1f51))
* **docs:** Adding a not found error to docs for funding schedules. ([7b6e454](https://github.com/monetr/monetr/commit/7b6e454b635b38de7ad28b232e4301fdb04a744b))
* **docs:** Adding documentation on reading funding schedules. ([83c3ff7](https://github.com/monetr/monetr/commit/83c3ff7dc0a8e71283a78a03e1ddf90f8bfc9c35))
* **docs:** Adding github actions docs page. ([96e0983](https://github.com/monetr/monetr/commit/96e0983fdabcb725a6bb170d0ff0973a2beb1d4c))
* **tests:** Adding tests for deleting funding schedules. ([98a9818](https://github.com/monetr/monetr/commit/98a98183089e55052652073eb443deaa47017337))

### [0.10.14](https://github.com/monetr/monetr/compare/v0.10.13...v0.10.14) (2022-05-16)


### Features

* **funding:** Allow funding schedules to exclude weekends. ([ede6ecb](https://github.com/monetr/monetr/commit/ede6ecb8dd8ce710cbd1f04adf8f5ee88d3dade6))


### Bug Fixes

* **ui/transactions:** Fixed padding issue for pending transactions. ([a033ea9](https://github.com/monetr/monetr/commit/a033ea960d34535e0b60ed3d541c28c8ec199251))
* **ui:** Fixed loading state on initial Plaid setup. ([ad74acf](https://github.com/monetr/monetr/commit/ad74acfdadea5e55ca55328effca9249b9a8b981))
* **ui:** Removed some buggy ui code for subscriptions. ([0637009](https://github.com/monetr/monetr/commit/06370098d3b50de45dda42b7e70277457ddc9168))


### Dependencies

* **api:** update module github.com/fsnotify/fsnotify to v1.5.4 ([5a2228c](https://github.com/monetr/monetr/commit/5a2228ce59c9f34feb51f577b40c1685bbf46453))
* **api:** update module github.com/kataras/iris/v12 to v12.2.0-beta2 ([1b12002](https://github.com/monetr/monetr/commit/1b12002510808ec4aa0db44b24fd89706fdfb8c2))
* **api:** update module github.com/nyaruka/phonenumbers to v1.0.75 ([612db24](https://github.com/monetr/monetr/commit/612db24cdb3a667d335dac99056cf68dc2934c32))


### Miscellaneous

* **docs:** Adding basic docs for funding schedules. ([0d5a549](https://github.com/monetr/monetr/commit/0d5a549f2b1fbe719f2680513b357dc93d08059e))
* Updated screenshot. ([01cedb6](https://github.com/monetr/monetr/commit/01cedb6e73cd202760aaa93017d365e2249a7fcf))

### [0.10.13](https://github.com/monetr/monetr/compare/v0.10.12...v0.10.13) (2022-04-18)


### Bug Fixes

* **rrule:** Fixed failing tests due to DTSTART. ([033550a](https://github.com/monetr/monetr/commit/033550afc874103faa9b2a6225c224b98cc27b9a))


### Dependencies

* **api:** update module github.com/brianvoe/gofakeit/v6 to v6.16.0 ([00ed758](https://github.com/monetr/monetr/commit/00ed75846bc9d42d878bd3b7074885e6620f6ee5))
* **api:** update module github.com/kataras/iris/v12 to v12.2.0-beta1 ([3625d66](https://github.com/monetr/monetr/commit/3625d6667aa8650ab177b3b0afcb3749c37a7120))
* **api:** update module github.com/spf13/viper to v1.11.0 ([1bf6059](https://github.com/monetr/monetr/commit/1bf60599b7236b0029c9c342b00534475bc4689d))
* **renovate:** update guyarb/golang-test-annotations action to v0.5.1 ([42527d5](https://github.com/monetr/monetr/commit/42527d56d3425855a943d187255f80ffe2a67161))
* **ui:** update dependency @testing-library/react to v12.1.5 ([86273c2](https://github.com/monetr/monetr/commit/86273c2395664683415c9f5a4c94a598194a59a3))
* **ui:** update dependency @types/react-redux to v7.1.24 ([d83b7c5](https://github.com/monetr/monetr/commit/d83b7c5dfc7046c021b2646ec703a5408a546111))
* **ui:** update dependency eslint-config-react-app to v7.0.1 ([7502cbf](https://github.com/monetr/monetr/commit/7502cbf93413951d8f3fa87addc796ccf6faf7b7))
* **ui:** update dependency eslint-plugin-testing-library to v5.3.1 ([ef6f73b](https://github.com/monetr/monetr/commit/ef6f73b60c5d98ff732076e1f2594c77adf8f656))
* **ui:** update dependency fs-extra to v10.1.0 ([71c7f5b](https://github.com/monetr/monetr/commit/71c7f5b500a1e43d969fe91f73466d0085a43d43))
* **ui:** update dependency moment to v2.29.3 ([5ba62d3](https://github.com/monetr/monetr/commit/5ba62d3fa369c19982995f6ddce9a3b37f329cd0))
* **ui:** update dependency notistack to v2.0.4 ([afb1561](https://github.com/monetr/monetr/commit/afb15610d6e15f7a51b3ddc03d45c4c1603a1fc8))
* **ui:** update dependency react-select to v5.3.0 ([28cf3a1](https://github.com/monetr/monetr/commit/28cf3a177879350df0722b619a105bf3ac4f08f9))
* **ui:** update dependency semver to v7.3.7 ([481b9bd](https://github.com/monetr/monetr/commit/481b9bd39ffc6ee76eff88d85b2f5b75c852bbc2))
* **ui:** update dependency tailwindcss to v3.0.24 ([ee5f3ca](https://github.com/monetr/monetr/commit/ee5f3ca98d3091d282cb0eb4ff9396973e33861e))
* **ui:** update dependency workbox-webpack-plugin to v6.5.3 ([5ae784e](https://github.com/monetr/monetr/commit/5ae784e2894a4a92e7e72a8238bbb586111c94ef))
* **ui:** update material-ui monorepo ([123c042](https://github.com/monetr/monetr/commit/123c042b517b5d3c4f84106a7f2ef3147149f0df))
* **ui:** update typescript-eslint monorepo to v5.19.0 ([10f794b](https://github.com/monetr/monetr/commit/10f794b37279aae808818c3901746f3e4481ced8))

### [0.10.12](https://github.com/monetr/monetr/compare/v0.10.11...v0.10.12) (2022-04-10)


### Features

* **spending:** Completely rewrote spending calculation code. ([50af9fa](https://github.com/monetr/monetr/commit/50af9fa1ba6db290055f9e4a3b591133a8976cbe))
* **spending:** Support more frequent spending than funding. ([f230702](https://github.com/monetr/monetr/commit/f2307027353ab7d7d6ee3a6cd547ae95d465da59)), closes [#141](https://github.com/monetr/monetr/issues/141)


### Bug Fixes

* **docs:** Removed references to the swagger file from documentation. ([9cb2e4b](https://github.com/monetr/monetr/commit/9cb2e4beaa52105b1ab577603dc66986701c2140))
* **sentry:** Fixed sentry transport for new version of SDK. ([6caa36d](https://github.com/monetr/monetr/commit/6caa36dcd6a86d289751dab9cc0e72f70f7efe4a))


### Dependencies

* **ui:** update sentry-javascript monorepo to v6.19.6 ([cb24ace](https://github.com/monetr/monetr/commit/cb24acefcd2cc146416a9444be41ccb68b0583f7))


### Miscellaneous

* **ci:** Remove swagger docs generation in pipeline. ([71697e8](https://github.com/monetr/monetr/commit/71697e8ab5b59e8e65d19c89b574b134531f5190))
* **development:** Adding support for ReCAPTCHA for local development. ([89f6831](https://github.com/monetr/monetr/commit/89f683112565ce6f5bd085ffc08d5eaf10114a48))
* **docs:** Added plaid links to resource index. ([2bf31d3](https://github.com/monetr/monetr/commit/2bf31d337f91372b4f890ffb3207068ea44e574a))
* **docs:** Adding documentation around Plaid Links. ([e80295c](https://github.com/monetr/monetr/commit/e80295c957ec18edba8acb2c7b925bf8b8cd54f3))
* Updated go.mod ([66c52b7](https://github.com/monetr/monetr/commit/66c52b7d1b0b39429f2b1329931a5cbe9b228161))

### [0.10.11](https://github.com/monetr/monetr/compare/v0.10.10...v0.10.11) (2022-04-09)


### Features

* **ui:** Added bank logos to all accounts view. ([47c298b](https://github.com/monetr/monetr/commit/47c298b9f056bffcbfcc163219e3d53b3441bdc0))


### Bug Fixes

* **institutions:** Fixed issue introduced by institution change. ([f90872f](https://github.com/monetr/monetr/commit/f90872fc45782bf50f1f49cf9599fdf1aa45da70))
* **security:** Trying to get CSP headers working properly. ([af2f5bc](https://github.com/monetr/monetr/commit/af2f5bc772fa0ac09e94bda27cce0e8f8c659f75))

### [0.10.10](https://github.com/monetr/monetr/compare/v0.10.9...v0.10.10) (2022-04-08)


### Bug Fixes

* **security:** Fixed CSP middleware. ([f60d163](https://github.com/monetr/monetr/commit/f60d16346550c5ebc304576f2ff147d303e00ed2))
* **ui/transactions:** Fixed request spam on transactions page. ([20fc4f1](https://github.com/monetr/monetr/commit/20fc4f1fe5086c6ec44bf78733f2a92636e54755)), closes [#852](https://github.com/monetr/monetr/issues/852)

### [0.10.9](https://github.com/monetr/monetr/compare/v0.10.8...v0.10.9) (2022-04-08)


### Features

* **security:** Improving how CSP works with deployment. ([6403fdc](https://github.com/monetr/monetr/commit/6403fdc52d569253beefc00ec59f7e8eac27a0a5))


### Dependencies

* **ui:** pin dependency @fontsource/roboto to 4.5.5 ([6f3a215](https://github.com/monetr/monetr/commit/6f3a215d1a67ed42001bf1c0125452c4ce5c0564))

### [0.10.8](https://github.com/monetr/monetr/compare/v0.10.7...v0.10.8) (2022-04-08)


### Features

* **ui:** Significant improvements for mobile. ([684ec36](https://github.com/monetr/monetr/commit/684ec369da3b00a14b60917c41411c791176fece))


### Dependencies

* **api:** update module github.com/stripe/stripe-go/v72 to v72.101.0 ([0643a48](https://github.com/monetr/monetr/commit/0643a484969956e97ce51b5b934ae2652e6a511d))

### [0.10.7](https://github.com/monetr/monetr/compare/v0.10.6...v0.10.7) (2022-04-08)


### Features

* **jobs:** Added job to deactivate plaid links for expired accounts. ([baba144](https://github.com/monetr/monetr/commit/baba144c268d20840ade1a21281d32438cfc144c))
* **ui:** Added infinite scrolling to transactions. ([cf1e72f](https://github.com/monetr/monetr/commit/cf1e72f116411a6cbd561c57dcfa0efd9d7c93ad)), closes [#89](https://github.com/monetr/monetr/issues/89)


### Bug Fixes

* **jobs:** Fixed cron job schedule for link deactivation. ([85d1cc0](https://github.com/monetr/monetr/commit/85d1cc0475f4fe2c32d4821e82aa6c981f7be237))
* **ui:** Fixed Sentry crash report showing when not logged in. ([3e2fcd8](https://github.com/monetr/monetr/commit/3e2fcd8fc5bd55849d857b9d4c18907d1d64778b))


### Miscellaneous

* Tweaking makefile and renovate. ([3c34d2b](https://github.com/monetr/monetr/commit/3c34d2bf512ead9073362eb368e80d71130f0947))


### Dependencies

* **api:** update module github.com/stripe/stripe-go/v72 to v72.100.0 ([bd70c37](https://github.com/monetr/monetr/commit/bd70c3737710c3b99d4c49cdb015fc1b6f22573e))
* **renovate:** update actions/cache action to v3 ([fe890dc](https://github.com/monetr/monetr/commit/fe890dcbf94ebb8e724a21927e80b18faa234c3d))
* **renovate:** update actions/checkout action to v3 ([741ec72](https://github.com/monetr/monetr/commit/741ec72e3a18827c89ec40c8e1231269b093e05a))
* **renovate:** update actions/download-artifact action to v3 ([5070dfa](https://github.com/monetr/monetr/commit/5070dfa412cf4191cb30798f136eef3733863e81))
* **renovate:** update actions/upload-artifact action to v3 ([ab0ab63](https://github.com/monetr/monetr/commit/ab0ab631807b7692edd71aa82682c64bb76df3cd))
* **renovate:** update codecov/codecov-action action to v3 ([ca38bcc](https://github.com/monetr/monetr/commit/ca38bccf4f2439f7e060273cbc5121dc7f716195))
* **renovate:** update jamesives/github-pages-deploy-action action to v4.3.0 ([2d28738](https://github.com/monetr/monetr/commit/2d28738231ca44061f01463b87b3f46b33586426))
* **ui:** update dependency @emotion/react to v11.9.0 ([64c3aed](https://github.com/monetr/monetr/commit/64c3aed7f21943441956f39ecfa6e3b36d703f4c))
* **ui:** update dependency @types/react to v17.0.44 ([8c0f983](https://github.com/monetr/monetr/commit/8c0f983e387313b4d4a5abb499e471c61c3e6067))
* **ui:** update dependency @types/react-dom to v17.0.15 ([05257a6](https://github.com/monetr/monetr/commit/05257a6c8523068b810707fa989ed0129189e4bc))
* **ui:** update dependency css-what to v6.1.0 ([73c2733](https://github.com/monetr/monetr/commit/73c273319231a85d5e7302f17c7cb668923f8552))
* **ui:** update dependency eslint-plugin-import to v2.26.0 ([85835b0](https://github.com/monetr/monetr/commit/85835b0657e7077741505de98d2998d11cbbef3e))
* **ui:** update dependency eslint-plugin-testing-library to v5.2.1 ([e3aeeaf](https://github.com/monetr/monetr/commit/e3aeeaf8144ebead3558bc5fd56b6fbfb62271be))
* **ui:** update dependency react-router-dom to v6.3.0 ([7656aa9](https://github.com/monetr/monetr/commit/7656aa98977ea13958f76094fef10beda4017ab7))
* **ui:** update dependency sass to v1.49.11 ([da412d5](https://github.com/monetr/monetr/commit/da412d5f32b8845ad10c36844857aaeb9deb1de7))
* **ui:** update dependency sass to v1.50.0 ([6783e12](https://github.com/monetr/monetr/commit/6783e12dc465afbae2cf494ad50ec6c8a8d34dec))
* **ui:** update dependency semver to v7.3.6 ([69973c4](https://github.com/monetr/monetr/commit/69973c4c402705a27039ea52f3acb472db5ca84a))
* **ui:** update dependency webpack to v5.71.0 ([80c8522](https://github.com/monetr/monetr/commit/80c8522efc884cdb4742fe9c382fd26eb8d911cc))
* **ui:** update dependency webpack to v5.72.0 ([f7e3067](https://github.com/monetr/monetr/commit/f7e3067bd1db870a62067a7ddb53d8f95126e74e))
* **ui:** update dependency webpack-dev-server to v4.8.1 ([b43c6c9](https://github.com/monetr/monetr/commit/b43c6c93840b70b0b2c6f5ad8f37b3a67474a432))
* **ui:** update material-ui monorepo ([84b193a](https://github.com/monetr/monetr/commit/84b193acffccbce7ba7b80c10cd548ef5858137e))
* **ui:** update react monorepo ([2c84936](https://github.com/monetr/monetr/commit/2c84936d91ea8526da30bb1875edbadd45996409))
* **ui:** update typescript-eslint monorepo to v5.18.0 ([03d9b26](https://github.com/monetr/monetr/commit/03d9b2625fb8e11065666648d446a7321a0a335c))

### [0.10.6](https://github.com/monetr/monetr/compare/v0.10.5...v0.10.6) (2022-04-06)


### Features

* **docs:** Added backdrop to documentation site. ([a80a1b5](https://github.com/monetr/monetr/commit/a80a1b5ea8c97c1226c4b0ba7ae7ddcb1d7f097d))
* **docs:** Adding basic onboarding documentation. ([416fc9d](https://github.com/monetr/monetr/commit/416fc9d674d6834a67e97f8a1d5967ce5d37773a))
* **docs:** Adding documentation on development credentials. ([5d69a58](https://github.com/monetr/monetr/commit/5d69a581a79bb97e9a394f2d2b81ecab3e4cf516))
* **docs:** Adding information on removing a bank account. ([31468e1](https://github.com/monetr/monetr/commit/31468e1bb62688affdd88e4c05b91827fb566c3f))
* **docs:** Adding mkdocs-material-insider. ([0654329](https://github.com/monetr/monetr/commit/065432904b9bb1e967e94ef38269c2e3cf688dff))
* **docs:** Building out more documentation structure. ([1be8c5f](https://github.com/monetr/monetr/commit/1be8c5f13c1e404a1c923ba8818edc8b52f656e0))


### Bug Fixes

* **api:** Fixing status codes for authorization. ([62dcf78](https://github.com/monetr/monetr/commit/62dcf78cfccb5284cc22edf1f72f0e99dee90f64))
* **docs:** Fixed `Developer > Local` link, reordered sidebar. ([a21e2ce](https://github.com/monetr/monetr/commit/a21e2ce8bbbd5108655bce085d2cec3e30fccb1b))
* **docs:** Fixed debugger screenshot for local dev. ([ae7e97e](https://github.com/monetr/monetr/commit/ae7e97e41615ce6470b07fa9424a372581018342))
* **test:** Fixed flaky JWT test. ([fe40835](https://github.com/monetr/monetr/commit/fe408354c311a120bc7c4a9b4b4927cfc61a2e54))


### Miscellaneous

* **build:** Increase PR limit for renovate. ([70f3ce6](https://github.com/monetr/monetr/commit/70f3ce6d4c1e5ba09abc7ac3445e02b992fa3116))
* **ci:** Adding stuff for new static site. ([8aedbea](https://github.com/monetr/monetr/commit/8aedbeaaafa115e5f01c9aaf9fab5e17bc52aa7b))
* **docs:** Add confirm screenshot to remove account doc. ([ed31510](https://github.com/monetr/monetr/commit/ed31510e7408d968594eafd5c2af8e2ec2e8247c))
* **docs:** Adding endpoint to list in index. ([ecbfd4d](https://github.com/monetr/monetr/commit/ecbfd4df8e905eb4d4c95e42e5f09817534c280d))
* **docs:** Adding more documentation around authentication. ([326fe9d](https://github.com/monetr/monetr/commit/326fe9d9d925dcfca4ceec43aaa879f2ec3d7a4a))
* **docs:** Fix sign up link. ([bc072e5](https://github.com/monetr/monetr/commit/bc072e5b589a68635aaf595f38a506b1f30ff3fb))
* **docs:** Reference github issues for missing documentation. ([2bc7753](https://github.com/monetr/monetr/commit/2bc7753a2facf22b1ffd74239bc78ba609e7d73d))
* Experimenting with background. ([a212ac6](https://github.com/monetr/monetr/commit/a212ac655373e938cb955b24f32836f41f1c89b4))
* Fixed readme referencing outdated url. ([a878d39](https://github.com/monetr/monetr/commit/a878d39cb0746bed2f755c5e7faabc2581bae5cd))
* Reduce background intensity. ([7c16dfd](https://github.com/monetr/monetr/commit/7c16dfdbe69c875cd51528f0907bb5c62dbfcb59))
* **tests:** Adding test for retrieving transactions. ([2178392](https://github.com/monetr/monetr/commit/217839223bd3a8fed5ea4503efefb468317ece1e))


### Dependencies

* **ui:** update dependency @babel/core to v7.17.9 ([60bbe49](https://github.com/monetr/monetr/commit/60bbe49772c571501fec20eda91de5c655929eab))
* **ui:** update dependency @testing-library/jest-dom to v5.16.4 ([39ae2b4](https://github.com/monetr/monetr/commit/39ae2b407e35b529cab183e7b74e083f116fdd90))
* **ui:** update dependency react-refresh-typescript to v2.0.4 ([160693f](https://github.com/monetr/monetr/commit/160693f30d450701cf5a9b8127ef58c96c9fdd8f))
* **ui:** update dependency redoc-cli to v0.13.10 ([411fcc7](https://github.com/monetr/monetr/commit/411fcc74f64646a47d7b09cf8778a220d0e7e892))

### [0.10.5](https://github.com/monetr/monetr/compare/v0.10.4...v0.10.5) (2022-04-05)


### Features

* Adding new documentation site groundwork. ([5b33df8](https://github.com/monetr/monetr/commit/5b33df864d1726884a458f790e87f7f6240e5033))
* **docs:** Adding more documentation for API. ([02fb643](https://github.com/monetr/monetr/commit/02fb643b8280cc03c1c430e433f17acda415ec92))
* **docs:** Building out completely new docs site. ([862fd30](https://github.com/monetr/monetr/commit/862fd30e763c301d962a997114303de1007164c8))


### Bug Fixes

* Fixing axios in tests, I hate you jest. ([fcd8087](https://github.com/monetr/monetr/commit/fcd808771bbe8d87492f16d9a0f1a8beb3172d7f))
* **ui:** Fixed background colors on other routes. ([61330f3](https://github.com/monetr/monetr/commit/61330f30193efe00f05fe4c7f1d528a7d6f9ab55))
* **ui:** Fixed not using the global axios instance. ([916e059](https://github.com/monetr/monetr/commit/916e059e04c55c671e9c82eda1cc537421e6d9ff))


### Dependencies

* **api:** update module github.com/teambition/rrule-go to v1.8.0 ([486a47c](https://github.com/monetr/monetr/commit/486a47c17c0b6c28e14924a90aa5ef3d4e587d7f))
* **ui:** update dependency prettier to v2.6.2 ([755e88c](https://github.com/monetr/monetr/commit/755e88cd54231b8f55c6e74d9ff2e2be51846be6))
* **ui:** update dependency rrule to v2.6.9 ([80217c2](https://github.com/monetr/monetr/commit/80217c28a6e1262db81c3ac9d9c468ef09d16600))


### Miscellaneous

* Adding more tests because I can. ([63d5941](https://github.com/monetr/monetr/commit/63d5941d5e4f29ba4c518370ed5dccdcea3a1bbb))
* **development:** Improved Go hot-reload watchlist. ([ff553fb](https://github.com/monetr/monetr/commit/ff553fbe1f1427aac66bf9d341b3a636806a8dcd))
* Improving tests. ([af74440](https://github.com/monetr/monetr/commit/af74440da4681007368efa1db72563f03cceb0c6))
* **ui:** Move transactions view to component tree. ([57b1fa7](https://github.com/monetr/monetr/commit/57b1fa72113540b4d4ac1da1ac38c53eb0993a3e))

### [0.10.4](https://github.com/monetr/monetr/compare/v0.10.3...v0.10.4) (2022-04-04)


### Features

* **ui/layout:** Show which area is currently active in sidebar. ([de8ae13](https://github.com/monetr/monetr/commit/de8ae137c3532115724b50c85fbb24d2ccc7df06))
* **ui:** Greatly improving UI structure in code. ([d99ed48](https://github.com/monetr/monetr/commit/d99ed48173efffad2501a79ccf5bd2a897497a17))


### Bug Fixes

* **ui:** Added logo back to subscribe page. ([4f0dca8](https://github.com/monetr/monetr/commit/4f0dca837245e052bed026f6ba78e691a6b706ee))


### Dependencies

* **ui:** Removing unused dependencies. ([bd8c993](https://github.com/monetr/monetr/commit/bd8c9934bdd63187029ecf9482d39edc819287a5))
* **ui:** update dependency moment to v2.29.2 ([f44681f](https://github.com/monetr/monetr/commit/f44681f3d577004a8733a80ca9ca1089834618c4))


### Miscellaneous

* Adding screenshots to docs folder. ([261e555](https://github.com/monetr/monetr/commit/261e555368ea812ca5a22eac96fe24d3e63f9599))
* Don't remove docs dir on clean. ([13c48ec](https://github.com/monetr/monetr/commit/13c48ec8e1707e7c6b21851dfa28b5ccc6464c60))
* Improved local dev, improved documentation folder structure. ([0714b38](https://github.com/monetr/monetr/commit/0714b38ef059e6e8368d8e6757760e86c3b3525f))
* Minor improvements. ([17ced87](https://github.com/monetr/monetr/commit/17ced87490b946e6b1460d4b8bdfb4f6909a01af))
* Remove docs folder from git ignore. ([6f9278f](https://github.com/monetr/monetr/commit/6f9278f1067c854cfc07be7e76ba51dd907d68a1))
* Remove unused import in LinkedAccountItem. ([c5fe7d8](https://github.com/monetr/monetr/commit/c5fe7d8cf9cee8d5a933ddbb8338fbc6fb73d3b3))
* **ui:** Minor sidebar improvement. ([1878415](https://github.com/monetr/monetr/commit/1878415bbf668f465011089ab386181ffd86cb1e))

### [0.10.3](https://github.com/monetr/monetr/compare/v0.10.2...v0.10.3) (2022-03-31)


### Features

* **development:** Custom MailHog container to support arm64. ([47e9143](https://github.com/monetr/monetr/commit/47e914347129342237b49c91de58136d17b1545f))
* **development:** Significantly improved local development. ([7033ecf](https://github.com/monetr/monetr/commit/7033ecf20bb5723961b62633a5c134db85970402))
* **ui/about:** Include Node version in about screen. ([36cdb99](https://github.com/monetr/monetr/commit/36cdb99d9dfb2ba5823a3bc114e5a540f7c513db))
* **ui:** All accounts view improvements. ([708000b](https://github.com/monetr/monetr/commit/708000bab6966d12ea9fcadd76ec902145f1a724))
* **ui:** Building out basic About screen. ([aa3b94d](https://github.com/monetr/monetr/commit/aa3b94d5d53dad9d2dbed655af92b4164a45b3aa))


### Bug Fixes

* **development:** Allow for development on arm64. ([85b1a58](https://github.com/monetr/monetr/commit/85b1a5812d8f625e40d1afb68fc5d71b5b4997ff))
* **ui:** Fixed bad practive with UI settings component. ([8713793](https://github.com/monetr/monetr/commit/87137934eb0b34b787ef71729392581f98eb89f6))
* **ui:** Resolve Chrome warning about password forms. ([98335ff](https://github.com/monetr/monetr/commit/98335ff85d2d2bef6f262ad345ae2000a170b62b))


### Dependencies

* **api:** update module github.com/stripe/stripe-go/v72 to v72.96.0 ([303ccf9](https://github.com/monetr/monetr/commit/303ccf9e73a62122d66152df66d0730203eb43c2))
* **containers:** update dependency redis to v6.2.6 ([c151895](https://github.com/monetr/monetr/commit/c151895aa633f467d299a8ad9f832f10b137486c))
* **containers:** update node.js to v17.8.0 ([ebade0e](https://github.com/monetr/monetr/commit/ebade0e13813642a2e2c38b706438e765e059425))
* **ui:** update dependency @testing-library/jest-dom to v5.16.3 ([ff876d6](https://github.com/monetr/monetr/commit/ff876d631296cbd39297bd4cf6266abb5788aee0))
* **ui:** update dependency @types/react to v17.0.43 ([3bf8c86](https://github.com/monetr/monetr/commit/3bf8c863cdbd33a64c521e54c5297f70f084740e))
* **ui:** update dependency eslint-plugin-jest to v26.1.3 ([69a6c57](https://github.com/monetr/monetr/commit/69a6c57f23a15a8821e87650e5e1e5aca3104be3))
* **ui:** update dependency prettier to v2.6.1 ([a7d42d9](https://github.com/monetr/monetr/commit/a7d42d9447c12aeaa17881f80918c61f015e6c2d))
* **ui:** update dependency typescript to v4.6.3 ([37fc321](https://github.com/monetr/monetr/commit/37fc3218f0174f4cb4fe98f499fb6169cd252c0e))
* **ui:** update dependency webpack to v5.70.0 ([f91ea5c](https://github.com/monetr/monetr/commit/f91ea5c0d7c551d8f9486b1ca32349d0b49fe1a0))
* **ui:** update dependency workbox-webpack-plugin to v6.5.2 ([aad7968](https://github.com/monetr/monetr/commit/aad7968a2a1387b30a6eb9a7b92e2aaf506db202))
* **ui:** update material-ui monorepo ([07de381](https://github.com/monetr/monetr/commit/07de3818d45d8d3b8551fe43251a6438f7804b34))
* **ui:** update material-ui monorepo ([409fed5](https://github.com/monetr/monetr/commit/409fed56427afd1d67619b256d54055d6c70826f))


### Miscellaneous

* Added monetr screenshot. ([5f99330](https://github.com/monetr/monetr/commit/5f99330d8fc6d6e931b65513a0373b31cbe03f5d))
* **development:** Shutdown compose if its running on clean. ([8fa5f11](https://github.com/monetr/monetr/commit/8fa5f11cb720bc3ef07adedf2e4b6d5620cbc616))
* **ui:** General codebase improvements. ([3426e89](https://github.com/monetr/monetr/commit/3426e89e076023e47ff738030a1656dd076b9626))

### [0.10.2](https://github.com/monetr/monetr/compare/v0.10.1...v0.10.2) (2022-03-27)


### Bug Fixes

* **billing:** Fixed return URL for billing portal. ([dde7232](https://github.com/monetr/monetr/commit/dde72324b2dbc80d7a1901cb6d7826fe093be1db))

### [0.10.1](https://github.com/monetr/monetr/compare/v0.10.0...v0.10.1) (2022-03-27)


### Features

* **billing:** Added new billing navigation. ([39c18dd](https://github.com/monetr/monetr/commit/39c18dddc7702cdea8a12ca3deffa8a3b8566eef))


### Bug Fixes

* **ui:** Fixed change password fields type. ([9963344](https://github.com/monetr/monetr/commit/996334441e22c1e709ebbbd2013cfc780c9a560f))

## [0.10.0](https://github.com/monetr/monetr/compare/v0.9.10...v0.10.0) (2022-03-27)


### Features

* Adding docker compose for local development. ([b20620b](https://github.com/monetr/monetr/commit/b20620b2e0218c2b66311f43d9ca6fa17432c8e3))
* **authentication:** Adding support for changing passwords. ([83417c3](https://github.com/monetr/monetr/commit/83417c35d6545ffe70426d5502fc8f5dbcff6403)), closes [#565](https://github.com/monetr/monetr/issues/565)
* **go:** Upgrading to Go 1.18. ([6648000](https://github.com/monetr/monetr/commit/664800017dfe409442e399c01392265c676db7c9))


### Bug Fixes

* Fixed failing test, imroved dev documentation. ([05f8c9a](https://github.com/monetr/monetr/commit/05f8c9af9acf8580b8577dcdf8d2c217876761f0))


### Dependencies

* **api:** update module github.com/alicebob/miniredis/v2 to v2.19.0 ([c6c8455](https://github.com/monetr/monetr/commit/c6c8455d47954525553fe28b3a6721cb443c8df5))
* **api:** update module github.com/alicebob/miniredis/v2 to v2.20.0 ([d4e505e](https://github.com/monetr/monetr/commit/d4e505e25f694e07a92972f9e9b151f5ffa07b46))
* **api:** update module github.com/brianvoe/gofakeit/v6 to v6.15.0 ([ac0bf07](https://github.com/monetr/monetr/commit/ac0bf07115281f80571824fb3025037109876005))
* **api:** update module github.com/getsentry/sentry-go to v0.13.0 ([4c8716c](https://github.com/monetr/monetr/commit/4c8716ce37a327f6c67a3ca9e14b5960f3781760))
* **api:** update module github.com/spf13/cobra to v1.4.0 ([53b9c80](https://github.com/monetr/monetr/commit/53b9c80a05104add4febf10591628784998aa859))
* **containers:** update dependency golang to v1.18 ([792fbb1](https://github.com/monetr/monetr/commit/792fbb177604c87a2c7ef68b7a528c988fb0de85))
* **ui:** update dependency @types/react to v17.0.42 ([b183059](https://github.com/monetr/monetr/commit/b18305971281ed56a24f52f8388c6260f4f7b55e))
* **ui:** update dependency autoprefixer to v10.4.4 ([c2041b5](https://github.com/monetr/monetr/commit/c2041b583d1a65cfeb5ec9d43a863b7045432e8d))
* **ui:** update dependency axios to v0.26.1 ([58a7d76](https://github.com/monetr/monetr/commit/58a7d764ef4db2abc14e91c1d77834f1c5aa816f))
* **ui:** update dependency babel-loader to v8.2.4 ([fe6a319](https://github.com/monetr/monetr/commit/fe6a319bf58f94e46f0651f7d1a0baf7de07481f))
* **ui:** update dependency css-loader to v6.7.1 ([0462c09](https://github.com/monetr/monetr/commit/0462c09d52fc8432e1e4e66185cd0d101ab70b90))
* **ui:** update dependency dotenv-expand to v8.0.3 ([1f80e23](https://github.com/monetr/monetr/commit/1f80e23024b4c854a9c75c77277d08dc47577909))
* **ui:** update dependency eslint to v8.11.0 ([a2a1101](https://github.com/monetr/monetr/commit/a2a1101842d121c4546b8efe2c6ab0db4d6b6447))
* **ui:** update dependency eslint-plugin-jest to v26.1.2 ([b78bf8d](https://github.com/monetr/monetr/commit/b78bf8dd5d75011ba5bc805d7fe573d37cf037bf))
* **ui:** update dependency eslint-plugin-testing-library to v5.1.0 ([52793c7](https://github.com/monetr/monetr/commit/52793c76aa40e23abad637c91c2c229f24e10cdb))
* **ui:** update dependency mini-css-extract-plugin to v2.6.0 ([6fbf18b](https://github.com/monetr/monetr/commit/6fbf18b942bd4042276d58c516f5794ec87d9827))
* **ui:** update dependency postcss to v8.4.12 ([97b747f](https://github.com/monetr/monetr/commit/97b747f7052ddbc1406b925e87842d3267189840))
* **ui:** update dependency postcss-preset-env to v7.4.3 ([b96a8d9](https://github.com/monetr/monetr/commit/b96a8d904c35511214a6c052bf0bcbeb7b48b04a))
* **ui:** update dependency ts-loader to v9.2.8 ([a22128a](https://github.com/monetr/monetr/commit/a22128a58b1682709d0a218e9228e6920f03959a))
* **ui:** update dependency workbox-webpack-plugin to v6.5.1 ([b2e81bf](https://github.com/monetr/monetr/commit/b2e81bf97c328df4c0bb892576b335390c38002a))


### Miscellaneous

* **ci:** Upgrading CI pipelines to Go 1.18 ([284c887](https://github.com/monetr/monetr/commit/284c887ad00a7121ffbf02d17b27104aeea64df8))
* **development:** Adding comments to the docker compose file. ([fafb808](https://github.com/monetr/monetr/commit/fafb80884d77f495f9ac107a053e3fbc53bd61f1))
* **development:** Huge improvements to local development. ([211c412](https://github.com/monetr/monetr/commit/211c41201965bddf739b15041901cbe819e642ed))
* **docs:** Add information on how to develop. ([8827855](https://github.com/monetr/monetr/commit/8827855eab09cd59a610c729ff12195bb8f6f66a))
* **make:** Fix golang version in dependencies scripts. ([9a46a4c](https://github.com/monetr/monetr/commit/9a46a4c0f73713f0ecada43ca98b656942b28ccd))
* Minor cleanup and logging fix. ([68d2785](https://github.com/monetr/monetr/commit/68d2785d300fb63bcb4736de2750cb46f9335371))
* release 0.10.0 ([1fabf31](https://github.com/monetr/monetr/commit/1fabf312117bf5641ba2352abe226d1fceb73c36))

### [0.9.10](https://github.com/monetr/monetr/compare/v0.9.9...v0.9.10) (2022-03-21)


### Features

* Laying the groundwork for TOTP. ([46f712e](https://github.com/monetr/monetr/commit/46f712e287e7a6a0f151f28c33a4a85ff4a87ed1))


### Bug Fixes

* Adding theme color to manifest.json. ([e30de2d](https://github.com/monetr/monetr/commit/e30de2d81c885d305bbdf772276632ba651b825c))
* Close background job processor on shutdown. ([89e1084](https://github.com/monetr/monetr/commit/89e10845a2120ea3914c4b87275aa11457405e4e)), closes [#744](https://github.com/monetr/monetr/issues/744)
* Fixing timezone for "last sync" date. ([a1682da](https://github.com/monetr/monetr/commit/a1682dabc1cf6059d433e44555facecf6b3ce720))


### Miscellaneous

* Add ISC license to allow list. ([13dc6f1](https://github.com/monetr/monetr/commit/13dc6f15fa26683d84b0104c74f135eaadaf02cc))
* Add vscode to git ignore. ([a0dca61](https://github.com/monetr/monetr/commit/a0dca612cf7fc6e6f628e954720eac41fc040658))
* Minor code cleanup ([38ae436](https://github.com/monetr/monetr/commit/38ae436b2d32d667a425b69a784c8b4f5c03733e))
* Minor makefile improvements. ([8bdb59d](https://github.com/monetr/monetr/commit/8bdb59da0ee6101336c29b4b2f34db2ede64aab1))
* Remove unused unix socket code. ([5ff0304](https://github.com/monetr/monetr/commit/5ff030466bdb84ac8aa8072edb0524ee73de8823))
* Start using the proper Captcha interface. ([2143afc](https://github.com/monetr/monetr/commit/2143afc0135af4e5d65c4efcfe29f495467462a3))


### Dependencies

* **api:** update module github.com/stretchr/testify to v1.7.1 ([6e53b6f](https://github.com/monetr/monetr/commit/6e53b6f90f76e02219bed1ece335e12e16234169))
* **api:** update module github.com/stripe/stripe-go/v72 to v72.94.0 ([f48da3d](https://github.com/monetr/monetr/commit/f48da3d0f47742e81038b73212044c53d895af9f))
* **ui:** update dependency @babel/core to v7.17.8 ([3b5571c](https://github.com/monetr/monetr/commit/3b5571c9947719a458e91667160dbad8eb3e26bf))
* **ui:** update dependency @emotion/react to v11.8.2 ([f7dd0eb](https://github.com/monetr/monetr/commit/f7dd0ebe904d8940ba293afd2d01cd1cf44f4774))
* **ui:** update dependency @testing-library/react to v12.1.4 ([f0ee3e6](https://github.com/monetr/monetr/commit/f0ee3e66350a964a0f607679d1cb5f6837173972))
* **ui:** update dependency @types/react to v17.0.41 ([40d514a](https://github.com/monetr/monetr/commit/40d514a9ad8448b857f368dd06252e89ddace033))
* **ui:** update dependency @types/react-dom to v17.0.14 ([66fccc3](https://github.com/monetr/monetr/commit/66fccc351ef6e962d9262f4251fa09dde52dcd89))
* **ui:** update dependency @types/react-google-recaptcha to v2.1.5 ([00366ea](https://github.com/monetr/monetr/commit/00366ea92c3627ee7148c3c906b22fb8185d98cd))
* **ui:** update dependency @types/react-redux to v7.1.23 ([494195d](https://github.com/monetr/monetr/commit/494195d1d0950a63dc4b8e683ae032d6abc16f5b))
* **ui:** update dependency eslint-plugin-react to v7.29.4 ([208410a](https://github.com/monetr/monetr/commit/208410aeea79d48e3010a501010ac0f12bdfd973))
* **ui:** update dependency redoc-cli to v0.13.9 ([43d369e](https://github.com/monetr/monetr/commit/43d369ea286346de2fe048b2a1f6e09ecf159421))

### [0.9.9](https://github.com/monetr/monetr/compare/v0.9.8...v0.9.9) (2022-03-09)


### Bug Fixes

* Fixed N/A string for empty expenses/goals. ([f5a4a3b](https://github.com/monetr/monetr/commit/f5a4a3bdf6ba5325f95c4c1446ffc336b347fc92))


### Dependencies

* **api:** update github.com/iris-contrib/middleware/cors commit hash to 27fa0f6 ([bf06340](https://github.com/monetr/monetr/commit/bf063407f453c6f4fe9ee2a9210fe8b6f26dda83))
* **ui:** update dependency @types/react-dom to v17.0.13 ([d4cd55e](https://github.com/monetr/monetr/commit/d4cd55ee7bbf11cddcf3effd0a48a7f346775350))
* **ui:** update dependency eslint to v8.10.0 ([4a890c9](https://github.com/monetr/monetr/commit/4a890c9f296d372b6eb1a39f12fb467bc1667257))
* **ui:** update dependency react-router-dom to v6.2.2 ([325b5f3](https://github.com/monetr/monetr/commit/325b5f37e637bc3a1ce33e2177ef4e03dbfe6ff1))
* **ui:** update dependency sass to v1.49.9 ([fb6c872](https://github.com/monetr/monetr/commit/fb6c8721d51ce0e27826024b34f60320efd5f817))
* **ui:** update dependency typescript to v4.6.2 ([589c67a](https://github.com/monetr/monetr/commit/589c67a6162fe63c7deee2a7ad64137b1b79ab4f))
* **ui:** update material-ui monorepo ([927c5b9](https://github.com/monetr/monetr/commit/927c5b9f4c3fb1e5b06ebc8cc38f10a5c4f4e476))

### [0.9.8](https://github.com/monetr/monetr/compare/v0.9.7...v0.9.8) (2022-02-26)


### Bug Fixes

* Prevent multiple subscriptions from being made. ([802e888](https://github.com/monetr/monetr/commit/802e88848d674ebbd96b45060b4d38bf372479aa)), closes [#717](https://github.com/monetr/monetr/issues/717)


### Miscellaneous

* Improving documentation and link errors. ([c7a28e5](https://github.com/monetr/monetr/commit/c7a28e560dcbdb18d23b0810790611ccb9847737))


### Dependencies

* **api:** update github.com/iris-contrib/middleware/cors commit hash to 8e282f2 ([80185c0](https://github.com/monetr/monetr/commit/80185c031a30eb3ba51c11f9a7fec7f9b332d8dd))
* **api:** update module github.com/kataras/iris/v12 to v12.2.0-alpha6 ([b2c6733](https://github.com/monetr/monetr/commit/b2c673316985871b75b43bc27764722a3011c5c5))
* **api:** update module github.com/stripe/stripe-go/v72 to v72.88.0 ([3a7174f](https://github.com/monetr/monetr/commit/3a7174ff6ceab1512bb37ea89e1eb8a42eacd658))
* **ui:** update material-ui monorepo ([0eb073b](https://github.com/monetr/monetr/commit/0eb073b090a227041d425b2b9af26f22b9b0445e))

### [0.9.7](https://github.com/monetr/monetr/compare/v0.9.6...v0.9.7) (2022-02-18)


### Bug Fixes

* Fix page crash on changing bank account. ([b349db2](https://github.com/monetr/monetr/commit/b349db252c68ed9271ea5fbaab8fd1db22eff71e)), closes [#700](https://github.com/monetr/monetr/issues/700)


### Miscellaneous

* Improve testing of captcha interface. ([12d1143](https://github.com/monetr/monetr/commit/12d11439c3aca2bd6b204aeb3338d5c008028be3))


### Dependencies

* **api:** update module github.com/stripe/stripe-go/v72 to v72.87.0 ([7522d2f](https://github.com/monetr/monetr/commit/7522d2f80931d137879d9c33c56a9c61a464729f))
* **ui:** update dependency @babel/core to v7.17.5 ([3c444cd](https://github.com/monetr/monetr/commit/3c444cd8df6473868921c671ea9933a39c776692))
* **ui:** update dependency @testing-library/react to v12.1.3 ([5ed74fc](https://github.com/monetr/monetr/commit/5ed74fc57fb386e44b83a509ad651853918ac895))
* **ui:** update dependency axios to v0.26.0 ([380a8b4](https://github.com/monetr/monetr/commit/380a8b4d43272b419827180acaa4abb74d642ec5))
* **ui:** update dependency eslint-plugin-jest to v26 ([2d2e36a](https://github.com/monetr/monetr/commit/2d2e36a35cd896149c4f84ea5b3dc754d71661c2))
* **ui:** update dependency postcss-preset-env to v7.4.1 ([e36e3d7](https://github.com/monetr/monetr/commit/e36e3d7cd0683425ea8ca1ffb8d591e5d6d79a59))
* **ui:** update dependency sass to v1.49.8 ([653546b](https://github.com/monetr/monetr/commit/653546b223310e004f825f153082c481a5302c9b))
* **ui:** update dependency sass-loader to v12.6.0 ([e4458a0](https://github.com/monetr/monetr/commit/e4458a0993c180385960222b24940bef876092f8))
* **ui:** update dependency tailwindcss to v3.0.23 ([77c5c3e](https://github.com/monetr/monetr/commit/77c5c3ea4027d5abffa98d53c1bb3876d33e6fcb))
* **ui:** update dependency webpack to v5.69.1 ([81a5a8d](https://github.com/monetr/monetr/commit/81a5a8da012e2a3ae260be51bda27008ec24d00a))

### [0.9.6](https://github.com/monetr/monetr/compare/v0.9.5...v0.9.6) (2022-02-16)


### Features

* Improving UI appearance. ([fae66b9](https://github.com/monetr/monetr/commit/fae66b94f5a2216cabbd399640e080232332e09a))
* Laying ground-work for manual syncing. ([90a2f3e](https://github.com/monetr/monetr/commit/90a2f3e6bf85b90a4d1372373e87eb02e9f54c34))


### Bug Fixes

* Exclude paused spending from contribution totals. ([315d9c8](https://github.com/monetr/monetr/commit/315d9c865c9a01f62a9fb93eb97470fcaba2b97f))


### Miscellaneous

* **containers:** Bumping golang to 1.17.7 and node to 17.5.0. ([027722b](https://github.com/monetr/monetr/commit/027722baf4bcdba722dabf1488795061325ae7ed))
* Improved local development for UI. ([5dde8c0](https://github.com/monetr/monetr/commit/5dde8c01cb2d2c021f2e9f290f336afa4b2d38bf))


### Dependencies

* **renovate:** update jamesives/github-pages-deploy-action action to v4.2.5 ([c3e187b](https://github.com/monetr/monetr/commit/c3e187bb2f306d520a86bd29b81e8308bdaa3d32))
* **ui:** update dependency @babel/core to v7.17.4 ([5c7b94a](https://github.com/monetr/monetr/commit/5c7b94a50d10753f4deb10b35845e4f3c4079232))
* **ui:** update dependency @mui/icons-material to v5.4.2 ([8410a7b](https://github.com/monetr/monetr/commit/8410a7b557673072abbf63bf2120748445582b88))
* **ui:** update dependency @mui/lab to v5.0.0-alpha.69 ([4f3bd30](https://github.com/monetr/monetr/commit/4f3bd308f9ee613dac862216a23f57b62387148d))
* **ui:** update dependency @mui/material to v5.4.2 ([b519ac8](https://github.com/monetr/monetr/commit/b519ac8ff88be815e274c48564523cf7b3f62ebb))
* **ui:** update dependency @mui/styles to v5.4.2 ([f8c8e46](https://github.com/monetr/monetr/commit/f8c8e467d7692a8323eeea0d27479aad121ae627))
* **ui:** update dependency @types/react-google-recaptcha to v2.1.4 ([39bba1e](https://github.com/monetr/monetr/commit/39bba1ea8a7cd2ab4301cb8ff4c4cd2fd6ee401d))
* **ui:** update dependency dotenv to v16 ([a493072](https://github.com/monetr/monetr/commit/a49307263d6ad57955dd404c48ac78d57a738d58))
* **ui:** update dependency dotenv-expand to v8 ([c69941f](https://github.com/monetr/monetr/commit/c69941fbed4ec5c99a27b5192715982fd6bed0e5))
* **ui:** update dependency postcss-preset-env to v7.4.0 ([fdd7547](https://github.com/monetr/monetr/commit/fdd7547e3585720e874db29183cb642da718c70a))
* **ui:** update jest monorepo to v27.5.1 ([29a6645](https://github.com/monetr/monetr/commit/29a66451e3bedc2414f8b46e7f347d7cf0c97e15))
* **ui:** update typescript-eslint monorepo to v5.12.0 ([c5ce714](https://github.com/monetr/monetr/commit/c5ce714164be595888bc3ee3398526f5cfcb4e08))

### [0.9.5](https://github.com/monetr/monetr/compare/v0.9.4...v0.9.5) (2022-02-16)


### Bug Fixes

* Fixed build revision and version not being embedded in container. ([88620a0](https://github.com/monetr/monetr/commit/88620a0023a69866fb9b622ad3f8479de5548688)), closes [#683](https://github.com/monetr/monetr/issues/683)

### [0.9.4](https://github.com/monetr/monetr/compare/v0.9.3...v0.9.4) (2022-02-16)


### Bug Fixes

* Fixed deploy dependencies. ([75e845b](https://github.com/monetr/monetr/commit/75e845be950e453423c84db7294bddf3e9c6888c))
* Fixed release pipeline. ([f787c6c](https://github.com/monetr/monetr/commit/f787c6c9f1daaf588c46cb9fd7b121e8659bfe4a))
* Move back to docker for container builds. ([29be5fd](https://github.com/monetr/monetr/commit/29be5fd683b5e46aeb76649b35cf02e8247de5e3))
* Refresh balances when transactions change. ([c9cf04a](https://github.com/monetr/monetr/commit/c9cf04a5050263852057cfaffaafc84ee374eff3)), closes [#680](https://github.com/monetr/monetr/issues/680)

### [0.9.3](https://github.com/monetr/monetr/compare/v0.9.2...v0.9.3) (2022-02-14)


### Bug Fixes

* Fixed container-push make task ([6d65b44](https://github.com/monetr/monetr/commit/6d65b4433de1fbafb056fec73a042b46798a6b08))

### [0.9.2](https://github.com/monetr/monetr/compare/v0.9.1...v0.9.2) (2022-02-14)


### Miscellaneous

* Add ability to build container using docker or podman. ([3924a66](https://github.com/monetr/monetr/commit/3924a669fd8b14fea8fbec6c1dc3ba39039550d8))

### [0.9.1](https://github.com/monetr/monetr/compare/v0.9.0...v0.9.1) (2022-02-14)


### Dependencies

* **ui:** update dependency eslint to v8.9.0 ([00d3ea9](https://github.com/monetr/monetr/commit/00d3ea97662032810655927ac89cd837be85feec))

## [0.9.0](https://github.com/monetr/monetr/compare/v0.8.11...v0.9.0) (2022-02-14)


### Features

* **jobs:** Rewriting background job implementation. ([961ab0f](https://github.com/monetr/monetr/commit/961ab0fa8b105cd50ac3816615245ccc05ff5ac7))


### Bug Fixes

* **container:** Fixed ca-certificates version, upgraded bookworm. ([ebba23c](https://github.com/monetr/monetr/commit/ebba23ce1a8bae6cd50cb157b6246c57ca201c39))


### Miscellaneous

* release 0.9.0 ([0ea9ca8](https://github.com/monetr/monetr/commit/0ea9ca84f2184576d3b9aed37a21b799e4083365))

### [0.8.11](https://github.com/monetr/monetr/compare/v0.8.10...v0.8.11) (2022-02-09)


### Features

* Improve spent from dropdown, converted to react-select. ([391b6f4](https://github.com/monetr/monetr/commit/391b6f4dc4d9ec61ddecf33c0fd04c5209218918))


### Bug Fixes

* Added icon for dark-mode menu. ([a058b14](https://github.com/monetr/monetr/commit/a058b14f5fdcebe14f71005c7cb81d87b83e41a1))
* Close bank account menu after selecting "View All Accounts". ([5634930](https://github.com/monetr/monetr/commit/5634930a2916fa7e6393942ee3dc0b7c3a00e98f))
* Convert `updateTransaction` to a react hook. ([780541b](https://github.com/monetr/monetr/commit/780541b48de74fd55e7dfdefae84dd78d5f681ff))
* Fixed funding schedule arrow button appearance. ([a48e5a9](https://github.com/monetr/monetr/commit/a48e5a9456687de562140d83ba06bc3043d98937))
* Fixed missing key on funding schedules list. ([3da4e9e](https://github.com/monetr/monetr/commit/3da4e9e1ee4e6089ad2a8ddc8794c15f73c59a52))
* Improved spacing of transaction row columns. ([88371e2](https://github.com/monetr/monetr/commit/88371e2c84ec9023da50790d1f676f5db032c85d))
* Prevent spending from being specified for deposits. ([79ad36a](https://github.com/monetr/monetr/commit/79ad36ab4c19529a0c8f3a4740e5355f852bd202))


### Miscellaneous

* Added test for `formatAmount`. ([72bb618](https://github.com/monetr/monetr/commit/72bb618b569c27a329f2c2b457073fb3d0fc8c39))


### Dependencies

* **api:** update module github.com/plaid/plaid-go to v1.10.0 ([8cabfac](https://github.com/monetr/monetr/commit/8cabfac43b44fa3ff1b28b31ea89ad059deb4742))
* **api:** update module github.com/stripe/stripe-go/v72 to v72.86.0 ([56a7347](https://github.com/monetr/monetr/commit/56a734703dea8a522609610242ef40b5a236bbe8))
* **ui:** update dependency @babel/core to v7.17.2 ([6e013df](https://github.com/monetr/monetr/commit/6e013df2aac8df65376f88936307ea7c6e8aa4e3))
* **ui:** update dependency @date-io/moment to v2.13.1 ([e8fc6b9](https://github.com/monetr/monetr/commit/e8fc6b989606fcef2b3ace7db1989181d98047f5))
* **ui:** update dependency @mui/icons-material to v5.4.1 ([791e733](https://github.com/monetr/monetr/commit/791e733f5f2d83d888033740ea0e86bbb84ab1ce))
* **ui:** update dependency @mui/material to v5.4.1 ([701a14e](https://github.com/monetr/monetr/commit/701a14e612c528e7967997edfd60262030b489a4))
* **ui:** update dependency @mui/styles to v5.4.1 ([68d5a15](https://github.com/monetr/monetr/commit/68d5a15ecdefc92bf084c351397315ac01870916))
* **ui:** update dependency css-loader to v6.6.0 ([6721f10](https://github.com/monetr/monetr/commit/6721f1085a16bf34bab31f49240fb51b2ee26737))
* **ui:** update dependency postcss to v8.4.6 ([dccff62](https://github.com/monetr/monetr/commit/dccff62159f493a9a049e3740801575b332377a7))
* **ui:** update dependency react-plaid-link to v3.3.0 ([a82ac16](https://github.com/monetr/monetr/commit/a82ac16393a9a2ed93547e382e6a249dc753917b))
* **ui:** update dependency sass to v1.49.7 ([6af25d8](https://github.com/monetr/monetr/commit/6af25d88b44b63e3216395e5a32bc7241fa95088))
* **ui:** update dependency tailwindcss to v3.0.19 ([266af34](https://github.com/monetr/monetr/commit/266af348a6bd6e48ca55847ffa8a3f932630e4f4))
* **ui:** update dependency terser-webpack-plugin to v5.3.1 ([447258a](https://github.com/monetr/monetr/commit/447258aa568a14224dab75a1aaf13cb870fe4dce))
* **ui:** update dependency webpack-dev-server to v4.7.4 ([c794bf4](https://github.com/monetr/monetr/commit/c794bf479917489ea642abdddae99cf5b6febb80))
* Upgrading to golang 1.17.6 ([b79f06a](https://github.com/monetr/monetr/commit/b79f06a9c284c3255f5b57336833cc44de7286e0))

### [0.8.10](https://github.com/monetr/monetr/compare/v0.8.9...v0.8.10) (2022-02-08)


### Features

* Include contribution amount on the funding schedule item. ([32b6bb2](https://github.com/monetr/monetr/commit/32b6bb239ed058240921e39720a2ad2bc7520aff))


### Dependencies

* **ui:** update dependency @mui/lab to v5.0.0-alpha.68 ([f0620c0](https://github.com/monetr/monetr/commit/f0620c0a412df81bea7a5962988d8dc4cdf74d48))
* **ui:** update dependency @svgr/webpack to v6.2.1 ([2ddd02d](https://github.com/monetr/monetr/commit/2ddd02d1bdbfac1df106c91eae85d1741ec95e88))
* **ui:** update dependency @testing-library/jest-dom to v5.16.2 ([a6af260](https://github.com/monetr/monetr/commit/a6af260d449052ef5c7a0c4613fffebaa6ce28e4))
* **ui:** update dependency @types/react to v17.0.39 ([032bdfa](https://github.com/monetr/monetr/commit/032bdfa61cd7dbdfccf638d5e06177560085872f))
* **ui:** update dependency eslint-plugin-testing-library to v5.0.5 ([b9dce45](https://github.com/monetr/monetr/commit/b9dce452dc92c7b7db93251cc20a3334a19d9cbc))
* **ui:** update dependency node-notifier to v10.0.1 ([c9de21d](https://github.com/monetr/monetr/commit/c9de21d747f399b2a4cfc441e58c4b961b02a888))

### [0.8.9](https://github.com/monetr/monetr/compare/v0.8.8...v0.8.9) (2022-02-08)


### Bug Fixes

* Adding in a basic completed goals view. ([e06af85](https://github.com/monetr/monetr/commit/e06af85fef765da4a6f319c4341dcd070c6d02da))
* Fix additional Goal crash on delete. ([e332833](https://github.com/monetr/monetr/commit/e3328334ec5d2b398c03f624b15c57cfa9af8a73))
* Fixed code coverage being random on mock. ([ad6244a](https://github.com/monetr/monetr/commit/ad6244af2c30ed7cc7dc326634b03e34291e6d33))

### [0.8.8](https://github.com/monetr/monetr/compare/v0.8.7...v0.8.8) (2022-02-08)


### Bug Fixes

* Resolved issue causing page crash when deleting a goal. ([bac640e](https://github.com/monetr/monetr/commit/bac640e2b1564567aaea60b047a68ac8fb7441f9)), closes [#640](https://github.com/monetr/monetr/issues/640)


### Dependencies

* **renovate:** update jamesives/github-pages-deploy-action action to v4.2.3 ([b97e1da](https://github.com/monetr/monetr/commit/b97e1daf900dc643b3d6e2ffdca13cb9edc48320))

### [0.8.7](https://github.com/monetr/monetr/compare/v0.8.6...v0.8.7) (2022-02-03)


### Dependencies

* **api:** update module github.com/nleeper/goment to v1.4.3 ([2e6c892](https://github.com/monetr/monetr/commit/2e6c892590581f3c3bb264c41f64bcd9993890af))
* **api:** update module github.com/nleeper/goment to v1.4.4 ([53c9a5e](https://github.com/monetr/monetr/commit/53c9a5eea735f3f706a5267be089c001095194de))
* **ui:** update dependency @babel/core to v7.16.12 ([3904afb](https://github.com/monetr/monetr/commit/3904afbb7be61627609b0fd3bde1171b5dc839c6))
* **ui:** update dependency tailwindcss to v3.0.18 ([d2d8d0f](https://github.com/monetr/monetr/commit/d2d8d0fd736953c86148836dd2b360a873d26728))
* **ui:** update dependency webpack-cli to v4.9.2 ([ffc1a66](https://github.com/monetr/monetr/commit/ffc1a668a07a3e6ee59e3c4fbf7268cc089b252c))

### [0.8.6](https://github.com/monetr/monetr/compare/v0.8.5...v0.8.6) (2022-01-23)


### Dependencies

* **api:** update module github.com/alicebob/miniredis/v2 to v2.18.0 ([fe6733d](https://github.com/monetr/monetr/commit/fe6733dd5903500509ced1c34c84d2e17f7c5ff7))
* **api:** update module github.com/brianvoe/gofakeit/v6 to v6.13.2 ([2c5e041](https://github.com/monetr/monetr/commit/2c5e041b0388664efcdc5782d6147f2890f0c15d))
* **api:** update module github.com/brianvoe/gofakeit/v6 to v6.14.0 ([8a12e23](https://github.com/monetr/monetr/commit/8a12e23c5dec2cd8e488f3ad0a606e1cb0189ce6))
* **api:** update module github.com/brianvoe/gofakeit/v6 to v6.14.2 ([7d8595b](https://github.com/monetr/monetr/commit/7d8595b6a0ecb43c79dba25f1f8bd9859e02dc09))
* **api:** update module github.com/prometheus/client_golang to v1.12.0 ([5b91a4a](https://github.com/monetr/monetr/commit/5b91a4a8d9725e7728b845ca2accee7e02faff5e))
* **api:** update module github.com/stripe/stripe-go/v72 to v72.85.0 ([bf28cf9](https://github.com/monetr/monetr/commit/bf28cf93ba1c07bc6903048cc4bbaf203b1f1b86))
* **ui:** update babel monorepo ([4f9438a](https://github.com/monetr/monetr/commit/4f9438a102f5af11015f52566d31f40443637490))
* **ui:** update dependency @hot-loader/react-dom to v17.0.2 ([6390144](https://github.com/monetr/monetr/commit/639014478889beac3a64a04150eedef62bd79873))
* **ui:** update dependency axios to v0.25.0 ([0da6d60](https://github.com/monetr/monetr/commit/0da6d60cb4430bd2246684d5ea151dd09bbafdae))
* **ui:** update dependency dotenv to v12 ([7bb255d](https://github.com/monetr/monetr/commit/7bb255de757b29506506b39f4aae2ff600529a8b))
* **ui:** update dependency dotenv to v12.0.4 ([d2e793d](https://github.com/monetr/monetr/commit/d2e793dd7e826d9caa7351b6858e471eac356f49))
* **ui:** update dependency dotenv to v14 ([fa65ea4](https://github.com/monetr/monetr/commit/fa65ea48e1240db26caeef4dff6a34aee620621b))
* **ui:** update dependency eslint to v8.7.0 ([ea408cb](https://github.com/monetr/monetr/commit/ea408cb83f186c42f598bd1451f33b324ab10f75))
* **ui:** update dependency eslint-plugin-jest to v25.7.0 ([c7d8880](https://github.com/monetr/monetr/commit/c7d8880a5102611103ed4b568cb8ce5246426bdd))
* **ui:** update dependency mini-css-extract-plugin to v2.5.0 ([39838d8](https://github.com/monetr/monetr/commit/39838d83326ecfebb61a2e850f4aee37813423c1))
* **ui:** update dependency mini-css-extract-plugin to v2.5.2 ([44cf427](https://github.com/monetr/monetr/commit/44cf427747aecc6ac003ac61774e4f3d7371cf63))
* **ui:** update dependency resolve-url-loader to v5 ([1021cda](https://github.com/monetr/monetr/commit/1021cda06f9f0dfec445b51763e30b2d57e9a18c))
* **ui:** update dependency sass to v1.49.0 ([304dcfd](https://github.com/monetr/monetr/commit/304dcfd3680139d6318134c4eea9f3e3f359a73f))
* **ui:** update dependency tailwindcss to v3.0.14 ([c4f0289](https://github.com/monetr/monetr/commit/c4f028904358b6b9eb64989dba3b3fb8cf99d61e))
* **ui:** update dependency tailwindcss to v3.0.15 ([847e79e](https://github.com/monetr/monetr/commit/847e79e13fab14165e2c85d2fa242fce69dd3365))
* **ui:** update material-ui monorepo ([a6483cc](https://github.com/monetr/monetr/commit/a6483cc95cfb51f73588cd029348df88fb37bfa8))
* **ui:** update typescript-eslint monorepo to v5.10.0 ([203b64e](https://github.com/monetr/monetr/commit/203b64e7ca91e43ac0cc094beacf5c2affc8956c))

### [0.8.5](https://github.com/monetr/monetr/compare/v0.8.4...v0.8.5) (2022-01-14)


### Bug Fixes

* Significantly improve simplicity of versioning. ([f5abdef](https://github.com/monetr/monetr/commit/f5abdef84d53aec927d1de500003f78458bb182d))


### Miscellaneous

* **local:** Bumped local development kube version. ([54c6bba](https://github.com/monetr/monetr/commit/54c6bba544591c09dabe77d697d7cd8067ac908c))


### Dependencies

* **api:** update module github.com/brianvoe/gofakeit/v6 to v6.12.1 ([4b16782](https://github.com/monetr/monetr/commit/4b1678223a071a084f3b6774ba8d7aec400d8665))
* **api:** update module github.com/brianvoe/gofakeit/v6 to v6.12.2 ([282a7b1](https://github.com/monetr/monetr/commit/282a7b11174da338fe919c9d75c61c57e0c62e69))
* **api:** update module github.com/brianvoe/gofakeit/v6 to v6.13.0 ([9d24220](https://github.com/monetr/monetr/commit/9d2422034a474193ff66be7969bed6c0e0f485d8))
* **api:** update module github.com/stripe/stripe-go/v72 to v72.82.0 ([de45c1a](https://github.com/monetr/monetr/commit/de45c1a6e5faed6d056bab59dae8bced4bf49f52))
* **api:** update module github.com/stripe/stripe-go/v72 to v72.83.0 ([c4617d3](https://github.com/monetr/monetr/commit/c4617d3d4aa0d2c37a1add5487a6853ec77f59c5))
* **api:** update module github.com/teambition/rrule-go to v1.7.3 ([be96ec3](https://github.com/monetr/monetr/commit/be96ec380d0bb470cbd89c8f60cf326781575e32))
* **ui:** update dependency @types/react-redux to v7.1.22 ([a4f1945](https://github.com/monetr/monetr/commit/a4f19457ee65a1874c5d635fa917f92fc6160121))
* **ui:** update dependency dotenv to v11 ([99567c6](https://github.com/monetr/monetr/commit/99567c689bee4a9a0bc1d49314085cffb6e70563))
* **ui:** update dependency immer to v9.0.12 ([0975b09](https://github.com/monetr/monetr/commit/0975b091fa7c79800eb9ca700f7a6acc58f95d0d))
* **ui:** update dependency mini-css-extract-plugin to v2.4.7 ([8690f6c](https://github.com/monetr/monetr/commit/8690f6c4246f9b53a824e5af246cf00d1dbc2317))
* **ui:** update dependency postcss-preset-env to v7.2.3 ([5dc27e5](https://github.com/monetr/monetr/commit/5dc27e5c123f981a468a959b9c7d2809d58859cc))
* **ui:** update dependency react-select to v5.2.2 ([a0300b9](https://github.com/monetr/monetr/commit/a0300b9e1cccdc057e5bdc67882bfc5c6d97804a))
* **ui:** update dependency sass to v1.48.0 ([35d4561](https://github.com/monetr/monetr/commit/35d4561e5b138b19538928afd07ca2871188f4a0))
* **ui:** update dependency tailwindcss to v3.0.13 ([2eb7ea4](https://github.com/monetr/monetr/commit/2eb7ea4e4f6ec94b05027cb2b9932d90ceed6e3d))
* **ui:** update dependency webpack to v5.66.0 ([40b2f8b](https://github.com/monetr/monetr/commit/40b2f8b8ecae367d09b93bc4dc721a1a26c8fb5d))
* **ui:** update dependency webpack-dev-server to v4.7.3 ([dceb3ad](https://github.com/monetr/monetr/commit/dceb3ad114de7b91539477f28a99b5e1460fcb87))
* **ui:** update dependency webpack-manifest-plugin to v4.1.1 ([83693d9](https://github.com/monetr/monetr/commit/83693d925bc7d81ca8f758e27c24e16e97f4373d))

### [0.8.4](https://github.com/monetr/monetr/compare/v0.8.3...v0.8.4) (2022-01-10)


### Dependencies

* **api:** update github.com/xlzd/gotp commit hash to 8b477b0 ([6810b12](https://github.com/monetr/monetr/commit/6810b1252a17795808f8a61c1644ebfb3a9ef6fd))
* **api:** update github.com/xlzd/gotp commit hash to fab697c ([0defdaf](https://github.com/monetr/monetr/commit/0defdaf95f93c1db56288143c56ad6bb83bcdd95))
* **api:** update module github.com/brianvoe/gofakeit/v6 to v6.12.0 ([4e39903](https://github.com/monetr/monetr/commit/4e3990304f45f479518f1d87e4d1e0c84a5282dd))
* **renovate:** update jamesives/github-pages-deploy-action action to v4.2.1 ([6b6680b](https://github.com/monetr/monetr/commit/6b6680b92b444eedb361b31f3a269f11264e6a40))
* **renovate:** update jamesives/github-pages-deploy-action action to v4.2.2 ([56f85ed](https://github.com/monetr/monetr/commit/56f85ed4c0dbe339ae2dd8c682a07f2ea7e90c71))
* **ui:** update dependency @babel/preset-env to v7.16.8 ([22773f3](https://github.com/monetr/monetr/commit/22773f330cffd6d7ccc1dd104d9e012baf034a2a))
* **ui:** update dependency @svgr/webpack to v6.2.0 ([fd3d986](https://github.com/monetr/monetr/commit/fd3d9868e4f3d62e552bfb6c28a91ee58a3953cc))
* **ui:** update dependency autoprefixer to v10.4.2 ([dd30b55](https://github.com/monetr/monetr/commit/dd30b558da5e594a2fd647aee9f003735d7c40cf))
* **ui:** update dependency eslint-plugin-testing-library to v5.0.2 ([0a347ab](https://github.com/monetr/monetr/commit/0a347ab89d1d8802373be2f79420d4b82e194b81))
* **ui:** update dependency eslint-plugin-testing-library to v5.0.3 ([e350376](https://github.com/monetr/monetr/commit/e350376ed6d6646459e3a9eb6bf310ba9874c612))
* **ui:** update dependency sass to v1.47.0 ([3f0de34](https://github.com/monetr/monetr/commit/3f0de3492d22833859ad2b123d3def7073385b42))
* **ui:** update dependency tailwindcss to v3.0.12 ([c5988b0](https://github.com/monetr/monetr/commit/c5988b03a9617ff21795f2b0c09bb50fdf575999))
* **ui:** update dependency web-vitals to v2.1.3 ([df1bcb0](https://github.com/monetr/monetr/commit/df1bcb06fdb3dcf054fdba7bf20411a1b0d5bf87))
* **ui:** update material-ui monorepo ([a67913c](https://github.com/monetr/monetr/commit/a67913c5ead9e6c795791d585db9a68c01262388))
* **ui:** update typescript-eslint monorepo to v5.9.1 ([c97bd77](https://github.com/monetr/monetr/commit/c97bd77007722caf1db358fff4d96859dde48930))

### [0.8.3](https://www.github.com/monetr/monetr/compare/v0.8.2...v0.8.3) (2022-01-06)


### Dependencies

* **renovate:** update jamesives/github-pages-deploy-action action to v4.1.9 ([68cd345](https://www.github.com/monetr/monetr/commit/68cd3459fe2a6ec714bbb8c2f0cbc90ab414bbf3))
* **renovate:** update jamesives/github-pages-deploy-action action to v4.2.0 ([269c08c](https://www.github.com/monetr/monetr/commit/269c08c7fbe38fc8b8f5a4a3cf4112a95a5a67a6))
* **ui:** update dependency @types/jest to v27.4.0 ([c425e65](https://www.github.com/monetr/monetr/commit/c425e65b6da3ebb8c2a5a9735b5f3cd0cc79c50e))
* **ui:** update dependency camelcase to v6.3.0 ([2863bde](https://www.github.com/monetr/monetr/commit/2863bdeb8b06ea266ee6e51430bee3e7b22869b6))
* **ui:** update dependency eslint to v8.6.0 ([0b53cc5](https://www.github.com/monetr/monetr/commit/0b53cc5cd153c40990e1a5f08c65384a852ed2c2))
* **ui:** update dependency jest to v27.4.7 ([cee903c](https://www.github.com/monetr/monetr/commit/cee903cbf3e7241f60aed4af6f177a2fdca2b0d8))
* **ui:** update dependency mini-css-extract-plugin to v2.4.6 ([d2a0d12](https://www.github.com/monetr/monetr/commit/d2a0d122bf604123f9a81c1816cbe9fe137a6861))
* **ui:** update dependency postcss-preset-env to v7.2.0 ([dcba2c9](https://www.github.com/monetr/monetr/commit/dcba2c9d60fcc03e5c0f25177c2377616999cd99))
* **ui:** update dependency prop-types to v15.8.1 ([94e5412](https://www.github.com/monetr/monetr/commit/94e5412f8edaaba52db06022fdff48035c9aa6e2))
* **ui:** update dependency resolve to v1.21.0 ([6c00059](https://www.github.com/monetr/monetr/commit/6c00059be54e527602693ac434a9605ed397e79e))
* **ui:** update dependency sass to v1.45.2 ([2d96422](https://www.github.com/monetr/monetr/commit/2d9642254cc26ad411b9fd5c2b2137d326973e3f))
* **ui:** update dependency sass to v1.46.0 ([672f149](https://www.github.com/monetr/monetr/commit/672f1496d11bf6e4be6d1fff6bf26c4171baf2cb))
* **ui:** update dependency tailwindcss to v3.0.10 ([5a47a0d](https://www.github.com/monetr/monetr/commit/5a47a0d6f325e8045b54b792a4c121868ff15447))
* **ui:** update dependency tailwindcss to v3.0.11 ([be11f1a](https://www.github.com/monetr/monetr/commit/be11f1a727bad45b6ee68e46cfdae0881545e493))
* **ui:** update jest monorepo to v27.4.6 ([b2f89a0](https://www.github.com/monetr/monetr/commit/b2f89a087106155f2eead1d80b88f2e713b62ff0))

### [0.8.2](https://www.github.com/monetr/monetr/compare/v0.8.1...v0.8.2) (2022-01-04)


### Bug Fixes

* **temp:** Removed `linux/arm64` containers from builds ([462a53f](https://www.github.com/monetr/monetr/commit/462a53f3619c1167879aa5ecad1ad227bc7a0883))


### Miscellaneous

* Updated License for 2022. ([f8cfc08](https://www.github.com/monetr/monetr/commit/f8cfc08c3c538f1a8bd965f8b13d8db3565c1f56))


### Dependencies

* **api:** update module github.com/brianvoe/gofakeit/v6 to v6.11.1 ([f0947f5](https://www.github.com/monetr/monetr/commit/f0947f59b8118a8d91ed4e6d3cd272da04a8a173))
* **api:** update module github.com/gomodule/redigo to v1.8.8 ([9cc8c69](https://www.github.com/monetr/monetr/commit/9cc8c6935c4389faeb0f6a10949ae7f0ab1bb776))
* **api:** update module github.com/nyaruka/phonenumbers to v1.0.74 ([35b0258](https://www.github.com/monetr/monetr/commit/35b0258c6174c8957b750602e965aa373cd309e5))
* **ui:** update babel monorepo to v7.16.7 ([917f248](https://www.github.com/monetr/monetr/commit/917f248cd6626c6ba5d09300ed500ee48be6193a))
* **ui:** update dependency autoprefixer to v10.4.1 ([4fbece8](https://www.github.com/monetr/monetr/commit/4fbece8c72e5395bf0091ff0671533981b626f22))
* **ui:** update dependency css-what to v6 ([de53a0f](https://www.github.com/monetr/monetr/commit/de53a0f0f30831d83d3e1aacdb78d816b77ba4b8))
* **ui:** update dependency eslint-plugin-import to v2.25.4 ([4e63f9c](https://www.github.com/monetr/monetr/commit/4e63f9c986b032abebc9c512c362a15929011227))
* **ui:** update dependency eslint-plugin-jest to v25.3.4 ([3f9f53d](https://www.github.com/monetr/monetr/commit/3f9f53d6b594d334151734f9afc3d8b31becf2ad))
* **ui:** update dependency http-status-codes to v2.2.0 ([391abee](https://www.github.com/monetr/monetr/commit/391abee272733f7c10c5a0accd49108f90baded5))
* **ui:** update dependency tailwindcss to v3.0.9 ([e0177e0](https://www.github.com/monetr/monetr/commit/e0177e03cf3ff031599e202fbc5b4a35c5adab5c))
* **ui:** update dependency webpack-dev-server to v4.7.2 ([b01c457](https://www.github.com/monetr/monetr/commit/b01c45793ceb60271fda9280277e96d71fe178f2))
* **ui:** update material-ui monorepo ([f55f20f](https://www.github.com/monetr/monetr/commit/f55f20f4d934cda945433119bc96fe991a215667))
* **ui:** update typescript-eslint monorepo to v5.9.0 ([e2fe61d](https://www.github.com/monetr/monetr/commit/e2fe61d2c7573327e1f7e762830b0b567412c939))

### [0.8.1](https://www.github.com/monetr/monetr/compare/v0.8.0...v0.8.1) (2021-12-24)


### Bug Fixes

* **container:** Fixed container not being tagged with latest. ([11aa14e](https://www.github.com/monetr/monetr/commit/11aa14e7d470280a19e58b41177830725f438d5b)), closes [#501](https://www.github.com/monetr/monetr/issues/501)
* **local:** Remove PGAdmin from local development for now. ([469dc8d](https://www.github.com/monetr/monetr/commit/469dc8d831264a66d73554149d62fdbc94c8c3b4))


### Dependencies

* **api:** update module github.com/getsentry/sentry-go to v0.12.0 ([4ae70df](https://www.github.com/monetr/monetr/commit/4ae70dfad0534e1ee4bf0471626ef3819b5fff93))
* **api:** update module github.com/hashicorp/vault/api to v1.3.1 ([e02f22b](https://www.github.com/monetr/monetr/commit/e02f22b53fbbdd6d80bbef4c6000d82145956772))
* **api:** update module github.com/jarcoal/httpmock to v1.1.0 ([6cb70d4](https://www.github.com/monetr/monetr/commit/6cb70d42c7c4285e6e33f51459c5b69d30890ed0))
* **api:** update module github.com/stripe/stripe-go/v72 to v72.81.0 ([0ab0c4d](https://www.github.com/monetr/monetr/commit/0ab0c4d68e1f5ba804312ce42c3513b88c2ecaf4))
* **renovate:** update terraform vault to v3.1.0 ([86ef22e](https://www.github.com/monetr/monetr/commit/86ef22e8cad11bedba93bae580e05e32e0e6462c))
* **renovate:** update terraform vault to v3.1.1 ([a61371e](https://www.github.com/monetr/monetr/commit/a61371efaf8416cc6457097b3972aab8d7da4df4))
* **ui:** update dependency @pmmmwh/react-refresh-webpack-plugin to v0.5.4 ([0108517](https://www.github.com/monetr/monetr/commit/01085172a56be15f17e3a635125f1dde2cdccb5f))
* **ui:** update dependency @types/react to v17.0.38 ([021eb5b](https://www.github.com/monetr/monetr/commit/021eb5bb5399ddff8aef1299cc5e3074d8adbc17))
* **ui:** update dependency @types/react-redux to v7.1.21 ([d350a4c](https://www.github.com/monetr/monetr/commit/d350a4c0828b1f1a419b89412c36059f813a6556))
* **ui:** update dependency eslint-plugin-react to v7.28.0 ([aeebe37](https://www.github.com/monetr/monetr/commit/aeebe3743abaea67de4e4be38289c0377a22c45e))
* **ui:** update dependency postcss-preset-env to v7.1.0 ([6ab599a](https://www.github.com/monetr/monetr/commit/6ab599a930a0504a25137b2971cb8ec716c0b70f))
* **ui:** update dependency prop-types to v15.8.0 ([2036c9b](https://www.github.com/monetr/monetr/commit/2036c9b5ed64c2e674de1c46e573326c9452fad7))
* **ui:** update dependency sass to v1.45.1 ([0c6126a](https://www.github.com/monetr/monetr/commit/0c6126a2b19a7442431810cd30fd2cbb23949cf6))
* **ui:** update dependency webpack-dev-server to v4.7.1 ([e99ff63](https://www.github.com/monetr/monetr/commit/e99ff630366f765c6dc26efb29b10aab554886ac))
* **ui:** update material-ui monorepo ([8616db5](https://www.github.com/monetr/monetr/commit/8616db50a9699b960b9fcf19c7ed34ab86b5c3d6))
* **ui:** update typescript-eslint monorepo to v5.8.0 ([bcd85a2](https://www.github.com/monetr/monetr/commit/bcd85a24dcb6b1c405b081234dd773485be4a8c3))

## [0.8.0](https://www.github.com/monetr/monetr/compare/v0.7.10...v0.8.0) (2021-12-18)


### Features

* **container:** Changed container to slim debian from ubuntu. ([5df2b34](https://www.github.com/monetr/monetr/commit/5df2b3482895fdc7f865fbe15e689318485251d2))


### Miscellaneous

* Add wakatime badge to readme. ([4feef04](https://www.github.com/monetr/monetr/commit/4feef040ad0c3c308a095f776a166ab7fc2aecee))


### Dependencies

* **renovate:** update jamesives/github-pages-deploy-action action to v4.1.8 ([dc4df70](https://www.github.com/monetr/monetr/commit/dc4df70e3f7ea5d5af905198ad59cedc229394b4))
* **ui:** update dependency eslint to v8.5.0 ([efe74f5](https://www.github.com/monetr/monetr/commit/efe74f501f8c7436a3293aafcb9bbd3b24afe177))
* **ui:** update dependency react-router-dom to v6.2.0 ([f2d86ce](https://www.github.com/monetr/monetr/commit/f2d86ce31edcab863971bd3e3d9e05e8f7ffb87c))
* **ui:** update dependency react-router-dom to v6.2.1 ([26c30ea](https://www.github.com/monetr/monetr/commit/26c30ea9601df472188a34063ff1dd968d1f62c7))
* **ui:** update dependency tailwindcss to v3.0.7 ([59d8979](https://www.github.com/monetr/monetr/commit/59d8979398caaebd55a5cee612200956583df3ad))

### [0.7.10](https://www.github.com/monetr/monetr/compare/v0.7.9...v0.7.10) (2021-12-16)


### Bug Fixes

* **ci:** Artifacts being uploaded for binaries for release. ([0a5fd0d](https://www.github.com/monetr/monetr/commit/0a5fd0d2be19110a8bb94013329cc0d1390fbe8b))
* **ci:** Fixed other paths for built binaries. ([9085563](https://www.github.com/monetr/monetr/commit/908556395c8536eee051606df2426cb154f35b92))


### Miscellaneous

* Improving local development, cleanup. ([4147a2b](https://www.github.com/monetr/monetr/commit/4147a2b2b8fe2b06d117d7c36d6873cf53c17c37))


### Dependencies

* **api:** update module github.com/spf13/cobra to v1.3.0 ([8e3a0c9](https://www.github.com/monetr/monetr/commit/8e3a0c9f904e2518f1b888bf966f44c986527408))
* **api:** update module github.com/spf13/viper to v1.10.1 ([37d48d8](https://www.github.com/monetr/monetr/commit/37d48d86208c8664c4382d277e5cff3cf2726c9c))
* **api:** update module github.com/stripe/stripe-go/v72 to v72.80.0 ([fd174b3](https://www.github.com/monetr/monetr/commit/fd174b37840b412ea17bbe8e799b21dcff761b59))
* **ui:** update dependency babel-plugin-named-asset-import to v0.3.8 ([93a94b8](https://www.github.com/monetr/monetr/commit/93a94b8696bb7ef353f3ea8a31fbe9db1294c857))
* **ui:** update dependency babel-preset-react-app to v10.0.1 ([c826436](https://www.github.com/monetr/monetr/commit/c826436b09941cf18846c9e9d5d319156433cd7b))
* **ui:** update dependency eslint-config-react-app to v7 ([4459987](https://www.github.com/monetr/monetr/commit/445998747c43636ccb44d211af7f6d39be3c5547))
* **ui:** update dependency postcss-preset-env to v7.0.2 ([053ddc3](https://www.github.com/monetr/monetr/commit/053ddc39056fc498bbb8d3e60f2bf3213271a6ea))
* **ui:** update dependency react-app-polyfill to v3 ([d74cd05](https://www.github.com/monetr/monetr/commit/d74cd05a5c85088562b41bc98494ebe141fb41d3))
* **ui:** update dependency tailwindcss to v3.0.5 ([f162ad0](https://www.github.com/monetr/monetr/commit/f162ad0c4bc4dd21acbcaa28c3656cc9a9357038))
* **ui:** update dependency tailwindcss to v3.0.6 ([2ff6b99](https://www.github.com/monetr/monetr/commit/2ff6b9952d56c6e19f4f5bc2d572d8d5ccdb0f0f))
* **ui:** update dependency terser-webpack-plugin to v5.3.0 ([75a6157](https://www.github.com/monetr/monetr/commit/75a61573250905aa74364fea193dc7c1c8cf6f04))
* **ui:** update material-ui monorepo ([31c577d](https://www.github.com/monetr/monetr/commit/31c577d6c0d52e49b4db0c80ba9850311bb4739f))

### [0.7.9](https://www.github.com/monetr/monetr/compare/v0.7.8...v0.7.9) (2021-12-14)


### Bug Fixes

* Re-impelemented basic testing for components. ([3504b4a](https://www.github.com/monetr/monetr/commit/3504b4aa9608c8ae1eb50a5eef3649102dee1221))
* **ui:** Fixed failing build due to redux state type issue. ([357622f](https://www.github.com/monetr/monetr/commit/357622f21412faf6d69d26799b56b583ecad2ea7))
* **ui:** Improving transactions, testing and hooks. ([6307ca1](https://www.github.com/monetr/monetr/commit/6307ca1af2293b6547fc4a18edb06cb0ff76c798))


### Dependencies

* **api:** update module github.com/alicebob/miniredis/v2 to v2.17.0 ([104e0a3](https://www.github.com/monetr/monetr/commit/104e0a336bf6a426c2da2c75aeacb062ba8fc1f0))
* **api:** update module github.com/spf13/viper to v1.10.0 ([6019ec5](https://www.github.com/monetr/monetr/commit/6019ec5fd562f0d40ea4273bfc7b76a4a7d77371))
* **ui:** pin dependency @types/jest to 27.0.3 ([3f1634a](https://www.github.com/monetr/monetr/commit/3f1634a12e4fad92a63c8eae41d786eb51ecde1c))
* **ui:** pin dependency jest-environment-jsdom to 27.4.4 ([f3faa76](https://www.github.com/monetr/monetr/commit/f3faa76036503814db351b888ffb556fed43f69e))
* **ui:** update babel monorepo to v7.16.5 ([14f8e53](https://www.github.com/monetr/monetr/commit/14f8e535b91eaaca2916fa114df345432e986943))
* **ui:** update dependency @emotion/react to v11.7.1 ([ee3ac2a](https://www.github.com/monetr/monetr/commit/ee3ac2a3a29f09ead48387414bf933fac1f3c6f6))
* **ui:** update dependency @svgr/webpack to v6.1.2 ([0e1ff7b](https://www.github.com/monetr/monetr/commit/0e1ff7b9081d4d01671fd1cc0f698d6c518947bd))
* **ui:** update dependency postcss to v8.4.5 ([b967173](https://www.github.com/monetr/monetr/commit/b9671732c0f25ff0d47cdae3fff037e1416205e0))
* **ui:** update dependency react-router-dom to v6.1.1 ([0d61e82](https://www.github.com/monetr/monetr/commit/0d61e82491621c64097e3a8c99ff36884a5985ac))
* **ui:** update dependency tailwindcss to v3.0.2 ([5f3e172](https://www.github.com/monetr/monetr/commit/5f3e172dd837e11e782f8d0c176aac980f20b3bc))
* **ui:** update dependency typescript to v4.5.4 ([7232a3c](https://www.github.com/monetr/monetr/commit/7232a3c940e0c713dd3998112d3b052d5a93cc74))
* **ui:** update jest monorepo to v27.4.5 ([3985386](https://www.github.com/monetr/monetr/commit/3985386ada6946d245f6d4b4ca9f312d7d7d89a2))
* **ui:** update typescript-eslint monorepo to v5.7.0 ([f143969](https://www.github.com/monetr/monetr/commit/f1439694487ccc306aa010e456d671577be44f2e))


### Miscellaneous

* Add code of conduct ([ce2e804](https://www.github.com/monetr/monetr/commit/ce2e80464a5c02d826b1ad927f1f5671351b3f15))
* Improvements to building container locally. ([61cb6df](https://www.github.com/monetr/monetr/commit/61cb6dfee25378df1c500a4ae2029eb63ca634a2))
* Improving testing. ([4561d61](https://www.github.com/monetr/monetr/commit/4561d619135158cc319fc621f95c508d0dc8b7e5))
* Local development cleanup ([641b7be](https://www.github.com/monetr/monetr/commit/641b7be9630812e557ea2e95a014c855dd6905b6))

### [0.7.8](https://www.github.com/monetr/monetr/compare/v0.7.7...v0.7.8) (2021-12-11)


### Miscellaneous

* **build:** Improving development builds. ([e091005](https://www.github.com/monetr/monetr/commit/e091005c36d1f8ae7d38120675450813ee69b0c9))


### Dependencies

* **container:** Upgrading to the latest golang and node. ([e9d8718](https://www.github.com/monetr/monetr/commit/e9d87188b20dc3693f24f81d06cb99cdbf4ea3b8))
* **ui:** update dependency tailwindcss to v3.0.1 ([2a3b32c](https://www.github.com/monetr/monetr/commit/2a3b32c471a69ffa4a0b06ad755b9e32da1fcb0f))

### [0.7.7](https://www.github.com/monetr/monetr/compare/v0.7.6...v0.7.7) (2021-12-11)


### Dependencies

* **ui:** update dependency react-router-dom to v6.1.0 ([2e6d116](https://www.github.com/monetr/monetr/commit/2e6d1167d0e5729d69a2ed4ab840a28abfbbc835))
* **ui:** update dependency sass to v1.45.0 ([7397a1a](https://www.github.com/monetr/monetr/commit/7397a1a9ed0b79475604eaceb33529aad7a92fb8))
* **ui:** update sentry-javascript monorepo to v6.16.1 ([57a2b2b](https://www.github.com/monetr/monetr/commit/57a2b2b2122fbcee58d9d0cd22527d04333deb8d))
* **ui:** Upgraded jest to latest version and improved config. ([28094d4](https://www.github.com/monetr/monetr/commit/28094d4cba7baa40f885e9ccb4fbfc1b5f6209cd))

### [0.7.6](https://www.github.com/monetr/monetr/compare/v0.7.5...v0.7.6) (2021-12-10)


### Dependencies

* **api:** update module github.com/plaid/plaid-go to v1.9.0 ([3d448bd](https://www.github.com/monetr/monetr/commit/3d448bdd83f8a415fb6118b03bfa587150fba2f5))
* **api:** update module github.com/stripe/stripe-go/v72 to v72.78.0 ([66c5b35](https://www.github.com/monetr/monetr/commit/66c5b35435755595389732355b7e94e32872a1d4))
* **ui:** update dependency redoc-cli to v0.13.2 ([9306464](https://www.github.com/monetr/monetr/commit/93064641470086da9af992d956dbb4d93fc75390))
* **ui:** update dependency typescript to v4.5.3 ([27ad9f9](https://www.github.com/monetr/monetr/commit/27ad9f9a524f3932f9842b24a42cfdd56c77ecc0))

### [0.7.5](https://www.github.com/monetr/monetr/compare/v0.7.4...v0.7.5) (2021-12-08)


### Bug Fixes

* **plaid:** Make sure webhook unauthorized errors are reported to sentry ([a698307](https://www.github.com/monetr/monetr/commit/a698307ccb3cb26c7ca2b099bde40ec8d34b62af))


### Dependencies

* **api:** update github.com/iris-contrib/middleware/cors commit hash to 081c558 ([3d577bf](https://www.github.com/monetr/monetr/commit/3d577bf254f49ff9528cc9c367b43db893029872))
* **ui:** update dependency eslint to v8.4.1 ([a21ab8c](https://www.github.com/monetr/monetr/commit/a21ab8c185b41304470a1ebb24cfe90800a8d665))
* **ui:** update dependency sass-loader to v12.4.0 ([fdd55ed](https://www.github.com/monetr/monetr/commit/fdd55ede7efdc21b7562bfb057e41a6e12d0a934))
* **ui:** update sentry-javascript monorepo to v6.16.0 ([166a4ac](https://www.github.com/monetr/monetr/commit/166a4ac45f5af3d7ee870c22ec6af09f5df1d4fc))

### [0.7.4](https://www.github.com/monetr/monetr/compare/v0.7.3...v0.7.4) (2021-12-06)


### Bug Fixes

* Fixed references to keyfunc with version update. ([143025e](https://www.github.com/monetr/monetr/commit/143025e506bd14192a795d8065e01a465a5560d5))
* **sentry:** Improved span information for sentry. ([219dcd7](https://www.github.com/monetr/monetr/commit/219dcd76a2225efc1a862c3baa8c1a97b61d3d77))


### Miscellaneous

* **containers:** Improved order of labels in Dockerfile. ([3a3a18d](https://www.github.com/monetr/monetr/commit/3a3a18dd501be0164ab1756f0739d98200773d58))


### Dependencies

* **api:** update github.com/iris-contrib/middleware/cors commit hash to a287965 ([1b65b08](https://www.github.com/monetr/monetr/commit/1b65b082eecd6afb25ab2f15d39abb19e51d5bd9))
* **api:** update github.com/iris-contrib/middleware/cors commit hash to cd41492 ([8fd5a74](https://www.github.com/monetr/monetr/commit/8fd5a744308d2b92ec6d21a6a23446e15167d280))
* **api:** update module github.com/micahparks/keyfunc to v1 ([4a5ec0e](https://www.github.com/monetr/monetr/commit/4a5ec0e6f41400e662d310165123ecc9ccec3eda))
* **api:** update module github.com/micahparks/keyfunc to v1.0.1 ([8103f44](https://www.github.com/monetr/monetr/commit/8103f44a05c3de981a23f9a41bdd47b590f93412))
* **ui:** update dependency @testing-library/jest-dom to v5.16.1 ([9be130f](https://www.github.com/monetr/monetr/commit/9be130f9b077427fb16664ebedd50a4ed15fa791))
* **ui:** update dependency webpack to v5.65.0 ([1761d22](https://www.github.com/monetr/monetr/commit/1761d22400f3c83c10ed395830473db788815c6c))
* **ui:** update material-ui monorepo ([8c7c92d](https://www.github.com/monetr/monetr/commit/8c7c92d8a7b2bfaf943e3c10ae3604344cd1485e))
* **ui:** update typescript-eslint monorepo to v5.6.0 ([1ad1584](https://www.github.com/monetr/monetr/commit/1ad1584adeb70a6102bab7148bcf5a04a77d593a))

### [0.7.3](https://www.github.com/monetr/monetr/compare/v0.7.2...v0.7.3) (2021-12-05)


### Bug Fixes

* **deps:** update dependency @svgr/webpack to v6.1.1 ([d7115cf](https://www.github.com/monetr/monetr/commit/d7115cf3d32e9669c096f20338d6dbb43b0e1c4a))
* **deps:** update dependency eslint to v8.4.0 ([ece4fa2](https://www.github.com/monetr/monetr/commit/ece4fa26f8a241751f289d354806177677292566))
* Fixed forgot password endpoint failing with ReCAPTCHA. ([a6293d1](https://www.github.com/monetr/monetr/commit/a6293d129b1f25f460cd50df90fbbbb6494158f5))


### Documentation

* Adding some docs for forgot password. ([6fd272e](https://www.github.com/monetr/monetr/commit/6fd272e9b61aeba60b0f236e24e88fede7600e19))


### Build Automation

* Add commit types to release please action. ([5671cf6](https://www.github.com/monetr/monetr/commit/5671cf629c380f1941f6d290cf61189f227f9f0f))
* Added multiple commit types for `feature`/`docs` ([4e4fe87](https://www.github.com/monetr/monetr/commit/4e4fe87377ef9accc1aa79785654f8d7db32dd59))
* Try to group dependencies together in release notes. ([907fbf8](https://www.github.com/monetr/monetr/commit/907fbf8957f8f1cdfaa48adf906f7fdda42bcce3))


### Dependencies

* **ci:** Upgrade GitHub actions to golang:1.17.4 ([a6fd620](https://www.github.com/monetr/monetr/commit/a6fd620451b9f5d8c5b5f6ee583a63152f9c7cb7))
* **containers:** update golang docker tag to v1.17.4 ([3fdb0e2](https://www.github.com/monetr/monetr/commit/3fdb0e226baefaa10f1f32d687016fae12572192))
* **ui:** update dependency @date-io/moment to v2 ([4ef8c1d](https://www.github.com/monetr/monetr/commit/4ef8c1dbf3cf03a4551adaacb5e331fc6e76e173))
* **ui:** update dependency jest-mock-axios to v4.5.0 ([70c9f93](https://www.github.com/monetr/monetr/commit/70c9f93e3ce352dbb5419f8aab92f25a0c1321f5))


### Miscellaneous

* Change release-please type to `helm` ([a1229d7](https://www.github.com/monetr/monetr/commit/a1229d7d1920db26fb384fa7c0d686d2cc1580ba))
* **ci:** Cleaned up (removed) JUnit job steps. ([acd7160](https://www.github.com/monetr/monetr/commit/acd7160c967ef4e5182149c4b4bc4f31cb756b78))
* **deps:** update dependency prettier to v2.5.1 ([b1a13ae](https://www.github.com/monetr/monetr/commit/b1a13ae0c158dbb2df33a2c768ed55c568d8abdd))
* Finalize semantic config for renovate ([af71df6](https://www.github.com/monetr/monetr/commit/af71df6c9f8c3a857ccc96b736d7800ac967bdf8))
* Fixing semantic commit types ([5bc057b](https://www.github.com/monetr/monetr/commit/5bc057b1fb1e12cd04141ee9fd9edc407c948d6c))
* Trying to get semantic commits working. ([4b614d8](https://www.github.com/monetr/monetr/commit/4b614d873f98e0aa698f8278ccf4abdd7e0e014b))
* Trying to improve renovate config. ([662b1e1](https://www.github.com/monetr/monetr/commit/662b1e1024d550e32577afcd40fc988f5ef95268))

### [0.7.2](https://www.github.com/monetr/monetr/compare/v0.7.1...v0.7.2) (2021-12-04)


### Bug Fixes

* Fixed verify forgot password in helm chart. ([5cc6ac2](https://www.github.com/monetr/monetr/commit/5cc6ac2883197f08644f8533b848ffdd9ce7de57))

### [0.7.1](https://www.github.com/monetr/monetr/compare/v0.7.0...v0.7.1) (2021-12-04)


### Bug Fixes

* Enabled forgot password in testing environment ([7bcdfdc](https://www.github.com/monetr/monetr/commit/7bcdfdc204799bdbb06faa43abbabdf127091ede))

## [0.7.0](https://www.github.com/monetr/monetr/compare/v0.6.16...v0.7.0) (2021-12-03)


### Features

* Adding `Forgot Password` to login page. ([48b0757](https://www.github.com/monetr/monetr/commit/48b075728fad9b877f3f7f0831ffef48653988d2)), closes [#92](https://www.github.com/monetr/monetr/issues/92)


### Bug Fixes

* **deps:** update module github.com/golang-jwt/jwt/v4 to v4.2.0 ([30ea8e6](https://www.github.com/monetr/monetr/commit/30ea8e6da49637a7d41ca9aff6518b13fcdc46be))

### [0.6.16](https://www.github.com/monetr/monetr/compare/v0.6.15...v0.6.16) (2021-12-03)


### Bug Fixes

* **deps:** update dependency @svgr/webpack to v6.1.0 ([134c39c](https://www.github.com/monetr/monetr/commit/134c39cade4c2ffe1e02c48546b48a32e9d4ffe2))
* **deps:** update dependency eslint-plugin-testing-library to v5.0.1 ([cbcc1c4](https://www.github.com/monetr/monetr/commit/cbcc1c4f532fbe93dc2d2ba761ab2cd2494327e8))
* **deps:** update dependency workbox-webpack-plugin to v6.4.2 ([8a355ae](https://www.github.com/monetr/monetr/commit/8a355ae13ba7031ce60f36c0d67bd32907507399))
* **deps:** update module github.com/gomodule/redigo to v1.8.6 ([298dc96](https://www.github.com/monetr/monetr/commit/298dc96bdf72270cd16a46c3c9ab2ada45f4b18e))
* **deps:** update module github.com/kataras/iris/v12 to v12.2.0-alpha5 ([0d59b95](https://www.github.com/monetr/monetr/commit/0d59b9524e4eb0d5e258175fca6a830b5bc9cecf))
* **deps:** update module github.com/plaid/plaid-go to v1.8.0 ([91a1119](https://www.github.com/monetr/monetr/commit/91a1119b8061c3199d28e45f8efc898b3c931547))
* Improving documentation for API. ([ebf3f42](https://www.github.com/monetr/monetr/commit/ebf3f42e63b49c13bd5717af5ad8c35cd6c98f22))

### [0.6.15](https://www.github.com/monetr/monetr/compare/v0.6.14...v0.6.15) (2021-11-30)


### Bug Fixes

* **deps:** update dependency sass to v1.44.0 ([c94be80](https://www.github.com/monetr/monetr/commit/c94be8068852b0e157fc88e20e988cdf05b74185))

### [0.6.14](https://www.github.com/monetr/monetr/compare/v0.6.13...v0.6.14) (2021-11-29)


### Bug Fixes

* **deps:** update material-ui monorepo ([751d4f7](https://www.github.com/monetr/monetr/commit/751d4f7cb022b7a8b81db42dd9bed8051086a79f))
* **deps:** update module github.com/brianvoe/gofakeit/v6 to v6.10.0 ([514e1bd](https://www.github.com/monetr/monetr/commit/514e1bdb361183e027f6fd381b2a486763b0816a))
* **deps:** update typescript-eslint monorepo to v5.5.0 ([47f2ef3](https://www.github.com/monetr/monetr/commit/47f2ef38ab7d8e96383385b5c14b0582d36ce5d8))

### [0.6.13](https://www.github.com/monetr/monetr/compare/v0.6.12...v0.6.13) (2021-11-29)


### Bug Fixes

* added basic config generate, local dev config relocated. ([2d0cd8d](https://www.github.com/monetr/monetr/commit/2d0cd8d6b42d7963cb3e0696b7e2e2ea283fffdb))
* Adding way to store secrets outside working dir. ([45b7dde](https://www.github.com/monetr/monetr/commit/45b7dde6d32d1846ba502568070f6dc656d99c74))
* Cleaned up unused makefile stuff. ([aa4f596](https://www.github.com/monetr/monetr/commit/aa4f5967fd39b5e77dcf7f93d722a5977478d890))
* Improve sentry span status reporting. ([3dfcb14](https://www.github.com/monetr/monetr/commit/3dfcb149e9e4e08d826afb42b389069da092fc75))
* Improved development.yaml support. ([66f2a9f](https://www.github.com/monetr/monetr/commit/66f2a9f39e05a4a6f66ae8a4c154e1c560e9a831))

### [0.6.12](https://www.github.com/monetr/monetr/compare/v0.6.11...v0.6.12) (2021-11-28)


### Bug Fixes

* Added some basic Sentry transaction to bootstrap. ([51c7bcf](https://www.github.com/monetr/monetr/commit/51c7bcf41c172e965e935dda231516b296058ff1))
* Don't report to sentry for unauthorization errors. ([df02e88](https://www.github.com/monetr/monetr/commit/df02e88cb299a846b1c443e444ae6a67688c7b51))
* **stripe:** Deprecate Stripe public key from UI. ([7e1b38c](https://www.github.com/monetr/monetr/commit/7e1b38c7862739999400d86ee73aae52f2d79993))

### [0.6.11](https://www.github.com/monetr/monetr/compare/v0.6.10...v0.6.11) (2021-11-28)


### Bug Fixes

* Fixed how bootstrapLogin would throw exceptions. ([e6add7b](https://www.github.com/monetr/monetr/commit/e6add7bbd9c6dd46e9694e00d573d2b142a6ec27))
* Fixed sentry submit feedback, fixed Sentry sourcemaps. ([aaf46a5](https://www.github.com/monetr/monetr/commit/aaf46a5f2bbc3a671fbb0568d279ae80cfa9a344))

### [0.6.10](https://www.github.com/monetr/monetr/compare/v0.6.9...v0.6.10) (2021-11-28)


### Bug Fixes

* Fix (hopefully) rollout bug with v0.6.9 ([9e5e067](https://www.github.com/monetr/monetr/commit/9e5e067dd26bf5895329d0dd797175964332c12b))
* Improving notificcations for other components. ([af482bc](https://www.github.com/monetr/monetr/commit/af482bc81261ba724ab4d58f5e0a2fed4c0ce4ce))
* Improving snackbar notifications. ([51dab3d](https://www.github.com/monetr/monetr/commit/51dab3d9dc36a6e3c5f2eb5aceed509ef6f42744))

### [0.6.9](https://www.github.com/monetr/monetr/compare/v0.6.8...v0.6.9) (2021-11-27)


### Bug Fixes

* Upgrading to react router v6 + more. ([5ab4cbd](https://www.github.com/monetr/monetr/commit/5ab4cbd7e7ee4a443cbf3218c159807d185ce20d))

### [0.6.8](https://www.github.com/monetr/monetr/compare/v0.6.7...v0.6.8) (2021-11-27)


### Bug Fixes

* **deps:** update dependency @emotion/react to v11.7.0 ([2178922](https://www.github.com/monetr/monetr/commit/2178922a025bd43b2dec1269c0f949b0fc4fae82))
* **deps:** update dependency immer to v9.0.7 ([77dff34](https://www.github.com/monetr/monetr/commit/77dff34266766d77f31b59c2ecc8d4a2aadb96d1))
* **deps:** update dependency redux-thunk to v2.4.1 ([0a90e9e](https://www.github.com/monetr/monetr/commit/0a90e9ee6cd905e853e5c53715aaf8525b314615))
* **deps:** update dependency sass to v1.43.5 ([11898a8](https://www.github.com/monetr/monetr/commit/11898a85f592b19ba1660d499e0a6210c63c1dd8))
* **deps:** update material-ui monorepo ([015721f](https://www.github.com/monetr/monetr/commit/015721f37df0fbd43069bab6e544586bb1098a6f))
* Disable sentry locally, it is not useful without credentials. ([2f33469](https://www.github.com/monetr/monetr/commit/2f33469e201c494b577eeef79090643c69a0daab))

### [0.6.7](https://www.github.com/monetr/monetr/compare/v0.6.6...v0.6.7) (2021-11-24)


### Bug Fixes

* Added ability to limit the number of Plaid links. ([8eff39f](https://www.github.com/monetr/monetr/commit/8eff39f48088085c580c9f396d98e3e73e9cbfbd)), closes [#341](https://www.github.com/monetr/monetr/issues/341)
* **deps:** update dependency is-svg to v4.3.2 ([042e585](https://www.github.com/monetr/monetr/commit/042e585f71740d62531af96a4ba5d202490dd347))

### [0.6.6](https://www.github.com/monetr/monetr/compare/v0.6.5...v0.6.6) (2021-11-24)


### Bug Fixes

* **deps:** update dependency eslint-plugin-jest to v25.3.0 ([9195d71](https://www.github.com/monetr/monetr/commit/9195d71cc2ad3b0f9791299532e8839cb3b5f862))
* **deps:** update material-ui monorepo ([54dc2a5](https://www.github.com/monetr/monetr/commit/54dc2a59468ec34617f9e33b49a9bcb2a22bad7d))
* Improve some errors and performance monitoring. ([2e683cb](https://www.github.com/monetr/monetr/commit/2e683cb276bac0a2806033d3f891deddfff34e47))
* Improving embedded ui makefile. ([a559ec7](https://www.github.com/monetr/monetr/commit/a559ec776fba62b954001007f83f2d0e4212a822))

### [0.6.5](https://www.github.com/monetr/monetr/compare/v0.6.4...v0.6.5) (2021-11-22)


### Bug Fixes

* **deps:** update dependency eslint to v8.3.0 ([64641f2](https://www.github.com/monetr/monetr/commit/64641f2944b0e53380fa7ece77116030abec8f25))

### [0.6.4](https://www.github.com/monetr/monetr/compare/v0.6.3...v0.6.4) (2021-11-21)


### Bug Fixes

* Fixed container being tagd with a `v` prefix. ([d3e128e](https://www.github.com/monetr/monetr/commit/d3e128e2f611d45624661f7f8aab323b5d3db0cc))

### [0.6.3](https://www.github.com/monetr/monetr/compare/v0.6.2...v0.6.3) (2021-11-21)


### Bug Fixes

* Purge unused tailwind CSS styles. ([d47f544](https://www.github.com/monetr/monetr/commit/d47f5448fd127df542da4a27e29f88f5704c47b9))

### [0.6.2](https://www.github.com/monetr/monetr/compare/v0.6.1...v0.6.2) (2021-11-20)


### Bug Fixes

* **deps:** update dependency eslint-plugin-react to v7.27.1 ([5ef5619](https://www.github.com/monetr/monetr/commit/5ef56190410043bf61cadb62008ecc68df1c345b))
* Fixed version being passed incorrectly to build. ([6f0b40c](https://www.github.com/monetr/monetr/commit/6f0b40cbf18575187b5b31007987f4484f1427e0))

### [0.6.1](https://www.github.com/monetr/monetr/compare/v0.6.0...v0.6.1) (2021-11-20)


### Bug Fixes

* Fixed buildah container pushing. ([ae9c8fa](https://www.github.com/monetr/monetr/commit/ae9c8fa8515c617228329b914f1431e67737bba4))

## [0.6.0](https://www.github.com/monetr/monetr/compare/v0.5.1...v0.6.0) (2021-11-20)


### Features

* Switching to buildah for container builds. ([dbc370d](https://www.github.com/monetr/monetr/commit/dbc370d97cfacdc0d9419519ee6a6b4f8fb94ba2))


### Bug Fixes

* **deps:** update dependency mini-css-extract-plugin to v2.4.5 ([30521d0](https://www.github.com/monetr/monetr/commit/30521d06206b3ceb40ac1b010e6bca128c7a519d))
* **deps:** update module github.com/stripe/stripe-go/v72 to v72.76.0 ([ca68675](https://www.github.com/monetr/monetr/commit/ca686755f2fc5826f577de39d9435b6db1b8c4a1))
* Fixed release workflow mistake. ([e5f2db2](https://www.github.com/monetr/monetr/commit/e5f2db2802d902a15771b061180c7f8114de832f))

### [0.5.1](https://www.github.com/monetr/monetr/compare/v0.5.0...v0.5.1) (2021-11-17)


### Bug Fixes

* **deps:** update dependency postcss-preset-env to v7 ([ec533a8](https://www.github.com/monetr/monetr/commit/ec533a8d03568bf9f09d0208606350b8f25cb21c))
* **deps:** update material-ui monorepo ([434033c](https://www.github.com/monetr/monetr/commit/434033c5aa15448be6ce150e3e8dbe89ba4a4f9f))
* **deps:** update module github.com/stripe/stripe-go/v72 to v72.75.0 ([79bcb65](https://www.github.com/monetr/monetr/commit/79bcb6558c1a7b52f71ffa3cbe1af2ed6dfb6ae9))
* **deps:** update sentry-javascript monorepo to v6.15.0 ([043b66a](https://www.github.com/monetr/monetr/commit/043b66aebbee25b8b6ab91c480752186d91ecd00))

## [0.5.0](https://www.github.com/monetr/monetr/compare/v0.4.17...v0.5.0) (2021-11-16)


### ⚠ BREAKING CHANGES

* **sentry:** Created an axios based Sentry transport.

### Bug Fixes

* **deps:** update dependency workbox-webpack-plugin to v6.4.1 ([8a313e4](https://www.github.com/monetr/monetr/commit/8a313e4c1e401df764ee5e5d7cdb8b15f5026d59))
* **sentry:** Created an axios based Sentry transport. ([c4217a4](https://www.github.com/monetr/monetr/commit/c4217a4cdd0625086925ae0a7734633183f3cd88))


### Miscellaneous Chores

* release 0.5.0 ([7fac0d1](https://www.github.com/monetr/monetr/commit/7fac0d1c988491fd7ff1cb2c5994b5ca038bdbc4))

### [0.4.17](https://www.github.com/monetr/monetr/compare/v0.4.16...v0.4.17) (2021-11-15)


### Bug Fixes

* Changed HTTP testing to use httpexpect. ([26a6982](https://www.github.com/monetr/monetr/commit/26a69828ab1c1ae65d90f6078129f3e87a608d48))
* Cleaning up dependencies. ([2d3456f](https://www.github.com/monetr/monetr/commit/2d3456f21d544baf84bcaed38bfe0c240b83a92a))
* **deps:** update dependency camelcase to v6.2.1 ([e5b4f3f](https://www.github.com/monetr/monetr/commit/e5b4f3f974dd89be98126a59811cef1ab0d394df))
* **deps:** update google.golang.org/genproto commit hash to 271947f ([39c84df](https://www.github.com/monetr/monetr/commit/39c84dfe3bf1ea57a3724e3ae46ce7558029e311))
* **deps:** update typescript-eslint monorepo to v5.4.0 ([f15c12c](https://www.github.com/monetr/monetr/commit/f15c12ca1a8b47f191b482241c58f08acae78753))
* Updated renovate config. ([882a853](https://www.github.com/monetr/monetr/commit/882a853060b77629233d025d345814dbfca3f215))

### [0.4.16](https://www.github.com/monetr/monetr/compare/v0.4.15...v0.4.16) (2021-11-15)


### Bug Fixes

* Allow separate Sentry DSN for UI. ([c01dac1](https://www.github.com/monetr/monetr/commit/c01dac163e8d68adc19f0f58aa051de9206558a9))
* Sentry relay testing locally. Updated content policy. ([7efa38c](https://www.github.com/monetr/monetr/commit/7efa38cafc88b2cbf1ce46022666fe00680ddb0b))

### [0.4.15](https://www.github.com/monetr/monetr/compare/v0.4.14...v0.4.15) (2021-11-14)


### Bug Fixes

* Adding security headers and removing stripe-js. ([fc0fa6a](https://www.github.com/monetr/monetr/commit/fc0fa6a89177e59273d53fddc3024411d5a5e7e4)), closes [#304](https://www.github.com/monetr/monetr/issues/304)

### [0.4.14](https://www.github.com/monetr/monetr/compare/v0.4.13...v0.4.14) (2021-11-14)


### Bug Fixes

* **deps:** update emotion monorepo to v11.6.0 ([79d202d](https://www.github.com/monetr/monetr/commit/79d202dc4de150d3554a5cfdf70d73e4b883f32d))

### [0.4.13](https://www.github.com/monetr/monetr/compare/v0.4.12...v0.4.13) (2021-11-13)


### Bug Fixes

* All Stackdriver label values must be strings. ([29fa381](https://www.github.com/monetr/monetr/commit/29fa381dad577b037e4f66a0c833ae4d9f267230))
* Fixed test for stack driver formatter wrapper. ([bffb038](https://www.github.com/monetr/monetr/commit/bffb0387ece4e89a6d5d88060b0faa8b98ca8dea))
* Fixing labels in Stackdriver. ([2b48517](https://www.github.com/monetr/monetr/commit/2b48517bdd87e5f5711ce97f1abac1ad69796929))

### [0.4.12](https://www.github.com/monetr/monetr/compare/v0.4.11...v0.4.12) (2021-11-13)


### Bug Fixes

* **deps:** update module github.com/micahparks/keyfunc to v0.10.0 ([6b2ea09](https://www.github.com/monetr/monetr/commit/6b2ea0940f3fc6ff442f2695d0438bcff120e640))

### [0.4.11](https://www.github.com/monetr/monetr/compare/v0.4.10...v0.4.11) (2021-11-13)


### Bug Fixes

* Fixed failing test for stackdriver logging. ([b25d851](https://www.github.com/monetr/monetr/commit/b25d851190c5c81f29b2fc779f5a91728ebb922e))

### [0.4.10](https://www.github.com/monetr/monetr/compare/v0.4.9...v0.4.10) (2021-11-12)


### Bug Fixes

* Really really really really fixed logging this time. ([6e5667e](https://www.github.com/monetr/monetr/commit/6e5667e8ec31e1e69cdeef197c17624d5b816bcf))

### [0.4.9](https://www.github.com/monetr/monetr/compare/v0.4.9...v0.4.9) (2021-11-12)


### Miscellaneous Chores

* release 0.4.9 ([ba57c98](https://www.github.com/monetr/monetr/commit/ba57c9860ab6d7d5b200a2c2246fbae8433a31dd))

### [0.4.8](https://www.github.com/monetr/monetr/compare/v0.4.7...v0.4.8) (2021-11-12)


### Bug Fixes

* Added better Sentry error reporting. ([aa7d312](https://www.github.com/monetr/monetr/commit/aa7d312b50f14c4ec529bc32301c686654b730b9))
* Removed `docker` from Brewfile. ([b392127](https://www.github.com/monetr/monetr/commit/b39212720d3703f0e9c647c8a0cce0c5107f395f))

### [0.4.7](https://www.github.com/monetr/monetr/compare/v0.4.6...v0.4.7) (2021-11-12)


### Bug Fixes

* Added windows/arm64 to regular binary build. ([ade0365](https://www.github.com/monetr/monetr/commit/ade036579e005039cfab22d6f0af25bcfc5cf7d5))
* Fixed logging issue due to bad duplication. ([484caa4](https://www.github.com/monetr/monetr/commit/484caa4dd54239813c6b047f02344dcc3cb85bde))

### [0.4.6](https://www.github.com/monetr/monetr/compare/v0.4.5...v0.4.6) (2021-11-11)


### Bug Fixes

* Added source maps and JobID logging. ([a96b900](https://www.github.com/monetr/monetr/commit/a96b900d306429599a2d69913a5c209896f91a17))
* Adding better support for Stackdriver logging. ([694c86d](https://www.github.com/monetr/monetr/commit/694c86d96aeae47795008459bfbb0e9f03f03c79))
* **deps:** update dependency eslint-webpack-plugin to v3.1.1 ([3289e65](https://www.github.com/monetr/monetr/commit/3289e65103fafa72d17b3301e14959d92f63a9cf))
* **deps:** update sentry-javascript monorepo to v6.14.2 ([f52b5fc](https://www.github.com/monetr/monetr/commit/f52b5fc2dad1bf3b23ea3b0b55507d8ba1d3bbce))
* **deps:** update sentry-javascript monorepo to v6.14.3 ([1c73ae8](https://www.github.com/monetr/monetr/commit/1c73ae865e6be520c0a8ed151971980c18eec2e6))

### [0.4.5](https://www.github.com/monetr/monetr/compare/v0.4.4...v0.4.5) (2021-11-11)


### Bug Fixes

* Bit of cleanup and memo of nav bar. ([2119c4e](https://www.github.com/monetr/monetr/commit/2119c4e8af0d722428e89e83b2ec1e3d1c54ed24))
* Converting a lot more components to hooks/functional. ([3b7aeea](https://www.github.com/monetr/monetr/commit/3b7aeeaca854a8347972c214d6623e9e28d55c6a))
* Declared variables for webpack define. ([d4f21eb](https://www.github.com/monetr/monetr/commit/d4f21ebe5b394315ba2a5c5ef0ca7c4284edcfce))
* **deps:** update dependency eslint-plugin-import to v2.25.3 ([95c6b8f](https://www.github.com/monetr/monetr/commit/95c6b8fbefc159ed664b443e3f92057f22a08090))
* **deps:** update dependency eslint-plugin-jsx-a11y to v6.5.1 ([0f50b05](https://www.github.com/monetr/monetr/commit/0f50b05b083cf4c6903db23c3b3a09190211fc5d))
* **deps:** update dependency eslint-plugin-react to v7.27.0 ([f980114](https://www.github.com/monetr/monetr/commit/f980114c2806f03111d05e4f742c31954383f405))

### [0.4.4](https://www.github.com/monetr/monetr/compare/v0.4.3...v0.4.4) (2021-11-09)


### Bug Fixes

* Added `noreferrer` to github release link. ([c8f46ee](https://www.github.com/monetr/monetr/commit/c8f46ee834a5457061da92093f1443f9f1351add))
* Converting more components to functional components. ([6b7dd54](https://www.github.com/monetr/monetr/commit/6b7dd54e829379c302ed545114a188961098def9))
* **deps:** update dependency eslint-plugin-react-hooks to v4.3.0 ([410d9dc](https://www.github.com/monetr/monetr/commit/410d9dcc6f9e45c3bece2fb3780a9ec7ed2698f7))
* Reduce memory requests in testing environment. ([6323808](https://www.github.com/monetr/monetr/commit/63238080940e439d2d542091cd8181885dd70346))
* Removed old unused setup view. ([9f01501](https://www.github.com/monetr/monetr/commit/9f0150112c88f302c8943339ab0b7906016c01d7))

### [0.4.3](https://www.github.com/monetr/monetr/compare/v0.4.2...v0.4.3) (2021-11-09)


### Bug Fixes

* Added release version to footer. ([58e1921](https://www.github.com/monetr/monetr/commit/58e1921c974d56cddfbdd87b89d37e558ea13625))

### [0.4.2](https://www.github.com/monetr/monetr/compare/v0.4.1...v0.4.2) (2021-11-09)


### Bug Fixes

* **deps:** update dependency eslint-plugin-jest to v25.2.4 ([b5ba346](https://www.github.com/monetr/monetr/commit/b5ba3466f967b67f318559bfd9ce5e291059c0f6))
* **deps:** update dependency terser-webpack-plugin to v5.2.5 ([5772a2a](https://www.github.com/monetr/monetr/commit/5772a2a1ece9b1e85acdb436b46be2301737aa01))
* **deps:** update material-ui monorepo ([0be2aa7](https://www.github.com/monetr/monetr/commit/0be2aa707cbe592aad152688234439c698b91b88))
* **deps:** update typescript-eslint monorepo to v5.3.1 ([cb92603](https://www.github.com/monetr/monetr/commit/cb92603417659c22a3875aab806c7da0dbff942c))
* Improvements for sentry, consistency. ([8576b15](https://www.github.com/monetr/monetr/commit/8576b159bc025784cb2909a7db449bdd9e1a8902))
* Massive Typescript improvements. ([7919941](https://www.github.com/monetr/monetr/commit/7919941d3c441b24fc6268bc8aebe67f5da7091d))

### [0.4.1](https://www.github.com/monetr/monetr/compare/v0.4.0...v0.4.1) (2021-11-08)


### Bug Fixes

* Added DST test to make sure I'm not going insane. ([bb40ab4](https://www.github.com/monetr/monetr/commit/bb40ab49adf74f9978393bd5fa1e4dac03b4f8c4))
* Fixed race condition in pubsub test. ([59a5d78](https://www.github.com/monetr/monetr/commit/59a5d782afe8a37d9c5df79f0565451d93054e50)), closes [#272](https://www.github.com/monetr/monetr/issues/272)
* Improve code coverage for testutils. ([b287949](https://www.github.com/monetr/monetr/commit/b287949b2991cd6f322cdc80a933b3fe671c2d14))
* Increased notification delay, fixed React issue. ([637ca66](https://www.github.com/monetr/monetr/commit/637ca66da5e372187bb0cb3b1d1ee43a78ca6656))
* Laying the groundwork for password resetting. ([06db23a](https://www.github.com/monetr/monetr/commit/06db23a1956f809768e8825454a2576702c77a7a))
* Log `item_id` and `bank_account_id` for Plaid requests. ([d9acf8d](https://www.github.com/monetr/monetr/commit/d9acf8d2b36abe71e48f53f850852605412c7d54)), closes [#269](https://www.github.com/monetr/monetr/issues/269)
* Minor improvements, testing pub sub. ([aa26bf7](https://www.github.com/monetr/monetr/commit/aa26bf75c3d8cc7ef1ae1cd4256ecaceb6d6035c))
* Testing improvements and login documentation. ([a5d64e4](https://www.github.com/monetr/monetr/commit/a5d64e4d3a59df8fb6da0f52db1f43b33d16ace0))

## [0.4.0](https://www.github.com/monetr/monetr/compare/v0.3.9...v0.4.0) (2021-11-07)


### Features

* Adding support for tax collection via Stripe. ([ef385e5](https://www.github.com/monetr/monetr/commit/ef385e5a9ea232a1ea504ea49544da9c58b8b04d)), closes [#261](https://www.github.com/monetr/monetr/issues/261)


### Bug Fixes

* Added failure documentation for `/api/health` ([b7202e4](https://www.github.com/monetr/monetr/commit/b7202e418486d80e5b93f18511d1ce5d1d875098))
* Added transactions index to improve query performance. ([2e0f0b6](https://www.github.com/monetr/monetr/commit/2e0f0b697054efcac5b8bbf11f19aa00f75b509c)), closes [#265](https://www.github.com/monetr/monetr/issues/265)
* Fixed (hopefully) stripe requests showing missing implementation. ([6589ee0](https://www.github.com/monetr/monetr/commit/6589ee0281ab05c32869acaa89733d665fc7299e)), closes [#251](https://www.github.com/monetr/monetr/issues/251)
* Fixed cleanup job name in sentry. ([f67bd17](https://www.github.com/monetr/monetr/commit/f67bd17a0bc4b8362441e42e776002c7ef56d509)), closes [#250](https://www.github.com/monetr/monetr/issues/250)
* Fixed setup notification sending before ready. ([e1e341f](https://www.github.com/monetr/monetr/commit/e1e341f7fcddf0fa83490d6894ddffbb9c22bbf2)), closes [#262](https://www.github.com/monetr/monetr/issues/262)
* Improved health endpoint + logging. ([83c2989](https://www.github.com/monetr/monetr/commit/83c29892eceb295b0039a06c4a0fbc064f6e65f6))
* Tweaked default log level for commands. ([8f4731a](https://www.github.com/monetr/monetr/commit/8f4731a8d699da94360b824bf655afdf7ed51eba))
* Upgraded container images. ([c8df3b5](https://www.github.com/monetr/monetr/commit/c8df3b5918421387b283a1d0b08c7e6b0539fbcd))

### [0.3.9](https://www.github.com/monetr/monetr/compare/v0.3.8...v0.3.9) (2021-11-06)


### Bug Fixes

* Significantly improved logging and metadata on log entries. ([7f3d35e](https://www.github.com/monetr/monetr/commit/7f3d35ebba7f79993bc461fd0c26df3607455477))

### [0.3.8](https://www.github.com/monetr/monetr/compare/v0.3.7...v0.3.8) (2021-11-06)


### Bug Fixes

* Adjusted SMTP port for sendgrid. ([7ec1502](https://www.github.com/monetr/monetr/commit/7ec1502b53ef3b48d2074aa1634e488d5dbaaa1b))

### [0.3.7](https://www.github.com/monetr/monetr/compare/v0.3.6...v0.3.7) (2021-11-06)


### Bug Fixes

* **deps:** update dependency eslint to v8.2.0 ([2efd618](https://www.github.com/monetr/monetr/commit/2efd618515fd56941be2aa3828148e89eeae53f8))
* **deps:** update dependency react-select to v5.2.1 ([fcc63de](https://www.github.com/monetr/monetr/commit/fcc63de8cf80a396a0dd22fe730dc06dead2f211))
* **deps:** update sentry-javascript monorepo to v6.14.1 ([3e6a737](https://www.github.com/monetr/monetr/commit/3e6a7379647be2b1cf6316fe5d82c6abcdd4cd99))

### [0.3.6](https://www.github.com/monetr/monetr/compare/v0.3.5...v0.3.6) (2021-11-05)


### Bug Fixes

* Reverted change to how release is articulated to Sentry. ([6062475](https://www.github.com/monetr/monetr/commit/60624751d3d9f0074f477b45449d26987026272a))

### [0.3.5](https://www.github.com/monetr/monetr/compare/v0.3.4...v0.3.5) (2021-11-05)


### Bug Fixes

* Fixed incorrect build args for container build. ([3080eb4](https://www.github.com/monetr/monetr/commit/3080eb47c1442b02e80c991b3a2f323c40c6588e)), closes [#241](https://www.github.com/monetr/monetr/issues/241)

### [0.3.4](https://www.github.com/monetr/monetr/compare/v0.3.3...v0.3.4) (2021-11-04)


### Bug Fixes

* Allow log format to be configured. ([0aacf0a](https://www.github.com/monetr/monetr/commit/0aacf0a5fa8ab865b78233fb8d0a12b06d73042d)), closes [#237](https://www.github.com/monetr/monetr/issues/237)
* **deps:** update dependency eslint-plugin-jest to v25.2.3 ([90a35f0](https://www.github.com/monetr/monetr/commit/90a35f01e1aca87583f21d2cd38aafc0a18c1a65))

### [0.3.3](https://www.github.com/monetr/monetr/compare/v0.3.2...v0.3.3) (2021-11-04)


### Bug Fixes

* Added Sentry releases to release flow. ([0229715](https://www.github.com/monetr/monetr/commit/0229715fb4a9c139d75979e0e4958295f4550f01)), closes [#232](https://www.github.com/monetr/monetr/issues/232)

### [0.3.2](https://www.github.com/monetr/monetr/compare/v0.3.1...v0.3.2) (2021-11-04)


### Bug Fixes

* **deps:** update dependency mini-css-extract-plugin to v2.4.4 ([45a2aa6](https://www.github.com/monetr/monetr/commit/45a2aa64e4cb32ec960071ed4a030735dcd491ed))
* **deps:** update module github.com/stripe/stripe-go/v72 to v72.73.1 ([cd836a2](https://www.github.com/monetr/monetr/commit/cd836a2b1dfdab12d23cd67332173dd13862a136))
* Fixed SMTP port used for SendGrid. ([1f4f8fe](https://www.github.com/monetr/monetr/commit/1f4f8feb1208a7d3b495a0dc663051a26ed3108d)), closes [#231](https://www.github.com/monetr/monetr/issues/231)
* Improve error reporting to sentry for failed requests. ([71b1018](https://www.github.com/monetr/monetr/commit/71b1018b1af9443dc7812160f1d5925b0d0f5f63))

### [0.3.1](https://www.github.com/monetr/monetr/compare/v0.3.0...v0.3.1) (2021-11-04)


### Bug Fixes

* Added `X-Real-Ip` header to derive client IP address. ([894c1a9](https://www.github.com/monetr/monetr/commit/894c1a98a5d48cffe784bfebe4fb2cd53957f96a))

## [0.3.0](https://www.github.com/monetr/monetr/compare/v0.2.1...v0.3.0) (2021-11-04)


### Features

* Added "dogfooding" environment for alpha-testing. ([6f02d2d](https://www.github.com/monetr/monetr/commit/6f02d2d91a0c54fe52a0abfc54c8b351e13c096e))


### Bug Fixes

* **deps:** update dependency @stripe/stripe-js to v1.21.1 ([cb3c740](https://www.github.com/monetr/monetr/commit/cb3c740ca10a784562a7732b7b13c749733f0e03))
* **deps:** update module github.com/plaid/plaid-go to v1.7.0 ([7516299](https://www.github.com/monetr/monetr/commit/75162999fdbb19c0e44be8f43a3dee97826b2469))
* **deps:** update sentry-javascript monorepo to v6.14.0 ([80649ff](https://www.github.com/monetr/monetr/commit/80649fff5bfc32a7284410cbf7223c697e55dd1e))

### [0.2.1](https://www.github.com/monetr/monetr/compare/v0.2.0...v0.2.1) (2021-11-02)


### Bug Fixes

* Added terraform to local dependencies. ([4221f14](https://www.github.com/monetr/monetr/commit/4221f140954bca7709865e9f5df5d48b7d294c20))
* **deps:** update dependency @stripe/stripe-js to v1.21.0 ([18e146f](https://www.github.com/monetr/monetr/commit/18e146fa2938e8a4a2150b2ac974abf84d2ce0cd))
* **deps:** update dependency @testing-library/jest-dom to v5.15.0 ([1506f9f](https://www.github.com/monetr/monetr/commit/1506f9fd5333b5425f46d946701ffccc4afaafad))
* Ensure `client_name` sent to Plaid is correct. ([6af5f72](https://www.github.com/monetr/monetr/commit/6af5f72238abdc3b725c16b7ff24fe36ca507421)), closes [#185](https://www.github.com/monetr/monetr/issues/185)
* Ensure `products` parameter of `/link/token/create` is correct. ([28c8fa1](https://www.github.com/monetr/monetr/commit/28c8fa1a4c30d15c71bf41005aecd2102c65d9a8)), closes [#186](https://www.github.com/monetr/monetr/issues/186)
* Fixed `ARCH` not being set in Makefile. ([7389583](https://www.github.com/monetr/monetr/commit/738958380102816714f76a3c6f3ea2511fcded72))
* Fixed `make init-mini` vault bug. ([6129da6](https://www.github.com/monetr/monetr/commit/6129da6719e475e1d0f09d35989f0a8f8134460a))
* Fixed `RedirectToCheckoutOptions` import change in Stripe upgrade. ([b967871](https://www.github.com/monetr/monetr/commit/b9678714d664b2820dbff32fca2aa0aeb4d685a5))
* Improving Dockerfile build efficiency. ([e9277db](https://www.github.com/monetr/monetr/commit/e9277db2ba2863c17754542668bb2f21070ef7a5))
* Moved institution details endpoint and allow institution ID param. ([c82e8bd](https://www.github.com/monetr/monetr/commit/c82e8bd6deaff6d5154246b40aaf918f1242ac10))
* No longer require `docker` for local development. ([7bd3afb](https://www.github.com/monetr/monetr/commit/7bd3afbf23a74310214ae57ff3c55a064ea2bfa4))
* Removed PostgreSQL tests, makefile and github actions cleanup. ([e0dfab9](https://www.github.com/monetr/monetr/commit/e0dfab907f41d805bb3760c6e4772978b298d4ae))
* Removed unusued go tools. ([5d6c35b](https://www.github.com/monetr/monetr/commit/5d6c35bdc60f106f827c88d05256061990cf9b54))

## [0.2.0](https://www.github.com/monetr/monetr/compare/v0.1.1...v0.2.0) (2021-11-02)


### Features

* Preventing duplicate item adds. ([76b3036](https://www.github.com/monetr/monetr/commit/76b30367232bbc8edeacdf5521f587c7c4506341)), closes [#193](https://www.github.com/monetr/monetr/issues/193)


### Bug Fixes

* Added vault parameters to the helm chart environment variables. ([a14b73d](https://www.github.com/monetr/monetr/commit/a14b73d4aacd8a027413467eb98d6a4e12c2f46b)), closes [#200](https://www.github.com/monetr/monetr/issues/200)
* **deps:** update dependency react-select to v5.2.0 ([167a102](https://www.github.com/monetr/monetr/commit/167a102cda9df5529efd1443f75dbd51513faa91))
* **deps:** update module github.com/stripe/stripe-go/v72 to v72.73.0 ([a3aaa68](https://www.github.com/monetr/monetr/commit/a3aaa68cdec986422726216874a535cac03ef6c5))
* **deps:** update typescript-eslint monorepo to v5.3.0 ([f1aa47e](https://www.github.com/monetr/monetr/commit/f1aa47e2891448c2cf9d1919ec6156352f2125f8))
* Fixed failing test due to Link table changes. ([2869daa](https://www.github.com/monetr/monetr/commit/2869daa3acd35589b34e449c9dd58034ce6d2685))
* Fixed vault secret expiring and not being refreshed. ([c10c731](https://www.github.com/monetr/monetr/commit/c10c731c663b6483bac01e61a3adf40256396123))
* **vault:** Fixed vault authentication not refreshing. ([c989267](https://www.github.com/monetr/monetr/commit/c9892678319ebca8328bf99a9057a478e75bc09b))

### [0.1.1](https://www.github.com/monetr/monetr/compare/v0.1.0...v0.1.1) (2021-10-31)


### Bug Fixes

* **container:** Delete the apt-get lists after installing something ([edd4a38](https://www.github.com/monetr/monetr/commit/edd4a38859148e5edc1d3bbb649f4fbbc22727be))
* **container:** Pin apt-get package versions. ([d887f52](https://www.github.com/monetr/monetr/commit/d887f52662857d9c1eb02c6aa37074ab65d053d4))
* **deps:** Pinned react-refresh. ([c282814](https://www.github.com/monetr/monetr/commit/c282814af1d1adddf287d81dfd215ae14bb29477))
* **deps:** Updated kataras/iris to the latest version. ([1cb0fed](https://www.github.com/monetr/monetr/commit/1cb0fed806dc163c595ce3c1a80a301505796dec))
* **deps:** Upgrading to MUI V5. ([adb3294](https://www.github.com/monetr/monetr/commit/adb3294056b6e8def3cb62aca5ba555143f88841))
* Fixed key error on goals view. ([6f90ab1](https://www.github.com/monetr/monetr/commit/6f90ab160838b29fb084d645d1e58e4701e8dfd1))
* Improved CodeCov reporting on the main pipeline. ([2725235](https://www.github.com/monetr/monetr/commit/27252352d74936534998f9148f1ae696d65e75d5))
* Improved CodeCov uploading. ([0368752](https://www.github.com/monetr/monetr/commit/0368752be9fdd7f9ee56f027869c874f5af98bbc))
* Pinned dependencies for material-ui ([c624908](https://www.github.com/monetr/monetr/commit/c6249086dcf7d8ed98b5e17e56185259bb76efca))
* **webpack:** Adding react-refresh, refactor webpack config. ([75cdc09](https://www.github.com/monetr/monetr/commit/75cdc090f9f31e54552819c0e8f4f38ff93bb616))

## [0.1.0](https://www.github.com/monetr/monetr/compare/v0.0.11...v0.1.0) (2021-10-30)


### Features

* Added API endpoint to retrieve institution details via Link ID. ([7f96d6c](https://www.github.com/monetr/monetr/commit/7f96d6c1c9e345061b81e34efca41ecd644bb9c3))
* Added basic toggling of dark mode via local storage. ([c2c4728](https://www.github.com/monetr/monetr/commit/c2c47284a77a60ab64b931246b8195349e5f8518))
* Added CodeCov report to github actions. ([48c4cf3](https://www.github.com/monetr/monetr/commit/48c4cf37d751487524aff4d746b1863419d5adee))
* Adding support for institution statuses. ([73a59e8](https://www.github.com/monetr/monetr/commit/73a59e8b472af881dfef355e83bb1500bff052a0))


### Bug Fixes

* Actually fixed expenses being created on the current day. ([6155d91](https://www.github.com/monetr/monetr/commit/6155d91e2859a71abd20044d6479c433d1cf1ba0))
* Added build version and revision to generic binary builds. ([f015e7c](https://www.github.com/monetr/monetr/commit/f015e7cfddd86f62e13ec6798287d05e7089669e))
* Clean apt cache in container image. ([cda274c](https://www.github.com/monetr/monetr/commit/cda274c6482dcf5c2dbcfbdfff95382bac483482))
* Fixed helm template stats port issue. Improved local dev. ([224326d](https://www.github.com/monetr/monetr/commit/224326d53e7a5f7ddb9844d0e78f2579be8bd150))
* Refactored typescript models, fixed webpack. ([bc538d3](https://www.github.com/monetr/monetr/commit/bc538d39e727e9fa1d5e593ad855293056cf85e1))

### [0.0.11](https://www.github.com/monetr/monetr/compare/v0.0.10...v0.0.11) (2021-10-29)


### Bug Fixes

* Cleaned up unused transaction components. ([9517f7e](https://www.github.com/monetr/monetr/commit/9517f7e9133bb1c2bbfa5cc4bce8c95e8e7e13be))
* **deps:** update dependency eslint-plugin-flowtype to v8.0.3 ([02b3db6](https://www.github.com/monetr/monetr/commit/02b3db647d28a5b443636ff1231e3bf25a86fbd7))
* Fixed failing test from removed component. ([c118105](https://www.github.com/monetr/monetr/commit/c118105ef75a3f10c5031b58f4df2db2214c0ab4))
* Fixing funding stats view again. Should be correct now. ([5983c35](https://www.github.com/monetr/monetr/commit/5983c350459854ac2d60338d2cc7240312283162))

### [0.0.10](https://www.github.com/monetr/monetr/compare/v0.0.9...v0.0.10) (2021-10-28)


### Bug Fixes

* Checkout repository for the `gh` CLI for artifacts. ([b223497](https://www.github.com/monetr/monetr/commit/b2234970e0f4ec55a8a68f07e1fdf16fb4b3dbd6))

### [0.0.9](https://www.github.com/monetr/monetr/compare/v0.0.8...v0.0.9) (2021-10-28)


### Bug Fixes

* Added proper port config to helm chart. ([04c3a55](https://www.github.com/monetr/monetr/commit/04c3a55dd26405119f4eddbc1d4b7d57b08fe7e0))
* **deps:** update dependency redux to v4.1.2 ([9a1f280](https://www.github.com/monetr/monetr/commit/9a1f280846488d86d866866c82da5e88a407c6c9))
* **deps:** update module github.com/hashicorp/vault/api to v1.3.0 ([88e53b4](https://www.github.com/monetr/monetr/commit/88e53b43e903f17840099dfeafd2c28268031f40))
* Fixed build that broke due to refactor. ([ba560c5](https://www.github.com/monetr/monetr/commit/ba560c5ee171f9a73d58f2c9c183bfa20735f0a0))
* Hopefully fixing the release asset pipeline. ([4ce4b17](https://www.github.com/monetr/monetr/commit/4ce4b17d7eb95246557398134b84dc40a374e2f2))
* Improved testing around Plaid create links. ([f80b2a8](https://www.github.com/monetr/monetr/commit/f80b2a898b92b3d7b09e90b1121bd7646e91513e))
* Removed unused RedirectURI param for creating links. ([3a99c64](https://www.github.com/monetr/monetr/commit/3a99c64c01913d18a9dbf20889349e56667a07cd))

### [0.0.8](https://www.github.com/monetr/monetr/compare/v0.0.7...v0.0.8) (2021-10-28)


### Bug Fixes

* Allow configuring port for prometheus metrics. ([279edee](https://www.github.com/monetr/monetr/commit/279edeea06832e11646d7625f3c12c35b079fa4a))
* Cleaned up old files, trying to get actions working still. ([fc938ae](https://www.github.com/monetr/monetr/commit/fc938ae670db304070f0e514da389f67b4ec3fa3))

### [0.0.7](https://www.github.com/monetr/monetr/compare/v0.0.6...v0.0.7) (2021-10-27)


### Bug Fixes

* Hopefully fixed release asset uploading in pipelines. ([b6af463](https://www.github.com/monetr/monetr/commit/b6af4638d1322409fca494fa01675263d9b7f2db))

### [0.0.6](https://www.github.com/monetr/monetr/compare/v0.0.5...v0.0.6) (2021-10-27)


### Bug Fixes

* Fixed release flow for multiple OS's. Assets. ([757030c](https://www.github.com/monetr/monetr/commit/757030ca8ee7a5a0f0291d47314c3621b63ded3e))
* Hopefully fixed the GitHub release assets uploading. ([a3aa79c](https://www.github.com/monetr/monetr/commit/a3aa79c023b4ca042a33b449cddd81c12775aa77))

### [0.0.5](https://www.github.com/monetr/monetr/compare/v0.0.4...v0.0.5) (2021-10-27)


### Features

* Added ability to change listen port via config. ([c9481cd](https://www.github.com/monetr/monetr/commit/c9481cdbf7f4f56f0df4fb32b350997c057e977c))


### Miscellaneous Chores

* release 0.0.5 ([3958271](https://www.github.com/monetr/monetr/commit/395827115e102a5a870657be3f2efa6d0b02ddc1))

### [0.0.4](https://www.github.com/monetr/monetr/compare/v0.0.3...v0.0.4) (2021-10-27)


### Bug Fixes

* Added some super basic logging improvements. ([491c404](https://www.github.com/monetr/monetr/commit/491c404afeb6dc1444f08c96a5d825dea1ee7c6a))
* Added year to spending objects that are due a different year. ([bff0c7b](https://www.github.com/monetr/monetr/commit/bff0c7b6359d06ce1648a1307cbe04d0021ed07e)), closes [#147](https://www.github.com/monetr/monetr/issues/147)
* **deps:** update dependency eslint-webpack-plugin to v3.1.0 ([04902f7](https://www.github.com/monetr/monetr/commit/04902f7c40d750f901a5cca0779b7f391a31dfd8))
* **deps:** update dependency sass to v1.43.4 ([369f1ac](https://www.github.com/monetr/monetr/commit/369f1ac92dcbb2cd5c39d57ab29d4d91ba6cae5a))
* **deps:** update google.golang.org/genproto commit hash to 4688e4c ([b528a1b](https://www.github.com/monetr/monetr/commit/b528a1bdf39b2a4fe258292edfb97f5a2cafcd77))
* **deps:** update module github.com/plaid/plaid-go to v1.6.0 ([81bc574](https://www.github.com/monetr/monetr/commit/81bc574d32664711d138870842ae784398b9b7f9))
* Removed `plaid.ACCOUNTSUBTYPE_HOME` due to plaid upgrade. ([d04efaf](https://www.github.com/monetr/monetr/commit/d04efaf1cf2482f5470d7130d81c898f53923883))

### [0.0.3](https://www.github.com/monetr/monetr/compare/v0.0.2...v0.0.3) (2021-10-26)


### Bug Fixes

* Added Expires header to the static content handler. ([a70aeac](https://www.github.com/monetr/monetr/commit/a70aeacf9358e0c8d55f3320c20edb90b23f422e))
* Added job to cleanup old job records. ([21b89c3](https://www.github.com/monetr/monetr/commit/21b89c388e7a9c0707ec375609c00cdaf26bad67)), closes [#107](https://www.github.com/monetr/monetr/issues/107)
* **deps:** update dependency axios to v0.24.0 ([533ff66](https://www.github.com/monetr/monetr/commit/533ff667ad8b277e4524b46a51b1457e89196be8))
* **deps:** update dependency eslint to v8.1.0 ([936a687](https://www.github.com/monetr/monetr/commit/936a687f8e54a538a7061534e8a17c7eb3a90108))
* **deps:** update dependency eslint-plugin-flowtype to v7 ([31cd3ec](https://www.github.com/monetr/monetr/commit/31cd3ec3f9974629370c2c47af78e707a1dc447b))
* **deps:** update dependency eslint-plugin-flowtype to v8 ([8bd650f](https://www.github.com/monetr/monetr/commit/8bd650f112ce6c9fc5243f2fbb74fcc14769251d))
* **deps:** update dependency eslint-plugin-testing-library to v5 ([eef5f26](https://www.github.com/monetr/monetr/commit/eef5f26687a9a2f5a9e55ac7ac2b595f2d1f8456))
* **deps:** update dependency mini-css-extract-plugin to v2.4.3 ([ab4e977](https://www.github.com/monetr/monetr/commit/ab4e97701b6d8a9f0ac6a63a6aa9234aa52f456e))
* **deps:** update dependency react-redux to v7.2.6 ([81a1e64](https://www.github.com/monetr/monetr/commit/81a1e64a68d0b3ecbe37d729b53c8b5bfb3d3a1f))
* **deps:** update dependency redux-thunk to v2.4.0 ([8b81839](https://www.github.com/monetr/monetr/commit/8b81839f0410a4c78d66a16072b53364b36a25ba))
* **deps:** update dependency sass to v1.43.3 ([409d550](https://www.github.com/monetr/monetr/commit/409d550b6c3fe604082a7b89dba148286eecbf5a))
* **deps:** update google.golang.org/genproto commit hash to 2b14602 ([a48f491](https://www.github.com/monetr/monetr/commit/a48f491dff4df26c023f59cb842741097e86fb5c))
* **deps:** update google.golang.org/genproto commit hash to b7c3a96 ([9f123f4](https://www.github.com/monetr/monetr/commit/9f123f41c0b9d00ba145e4ef731ab1ecafcf38cc))
* **deps:** update module github.com/alicebob/miniredis/v2 to v2.16.0 ([1e38d10](https://www.github.com/monetr/monetr/commit/1e38d104e6fd4858782f85e878f1b4460a96d943))
* **deps:** update module github.com/nyaruka/phonenumbers to v1.0.73 ([5ee8433](https://www.github.com/monetr/monetr/commit/5ee8433b606936c173db6d209221044dd3249467))
* **deps:** update module github.com/stripe/stripe-go/v72 to v72.72.0 ([11297ed](https://www.github.com/monetr/monetr/commit/11297edaaf07392ef60b2da32f80bf6f2c42fa48))
* **deps:** update module github.com/vmihailenco/msgpack/v5 to v5.3.5 ([cc5440f](https://www.github.com/monetr/monetr/commit/cc5440f6ec75c38ce67075c71e506262ecf9e514))
* **deps:** update typescript-eslint monorepo to v5.2.0 ([253bde7](https://www.github.com/monetr/monetr/commit/253bde70d2d7a3ea4dff35df0b717652b99c1536))
* Keep cookies longer than the browser being closed. ([130083b](https://www.github.com/monetr/monetr/commit/130083bbc55c3d25e9122bd64f607b158689d9b2))
* You can no longer select the current date when creating an expense or goal. ([c5d0615](https://www.github.com/monetr/monetr/commit/c5d061553a3119605f224e7a26a485d7cf79ec52))

### [0.0.2](https://www.github.com/monetr/monetr/compare/v0.0.1...v0.0.2) (2021-10-20)


### Features

* Rename transactions from the UI. ([5c372c5](https://www.github.com/monetr/monetr/commit/5c372c5be98765438f0b0d31a065362c3bc90b22))
* Upgraded Plaid library for the UI to the latest version. ([f7edcd9](https://www.github.com/monetr/monetr/commit/f7edcd9b0091ef32015491e2106a390e19513e28))


### Bug Fixes

* Added `v` prefix to container RELEASE variable. ([8c4c579](https://www.github.com/monetr/monetr/commit/8c4c57983ed15d1443e5d35576cac5361e316642))
* **deps:** update dependency @stripe/stripe-js to v1.20.3 ([4058542](https://www.github.com/monetr/monetr/commit/4058542129691f411c1fb3cb0186307143c4d1a9))
* **deps:** update dependency @testing-library/user-event to v13.5.0 ([d8fc405](https://www.github.com/monetr/monetr/commit/d8fc4053df43eca921757ae1cb3d6de2afe24d83))
* **deps:** update dependency eslint-plugin-flowtype to v6.1.1 ([3876946](https://www.github.com/monetr/monetr/commit/3876946fc6c208e8b1cbe2d419ff28f5d68df3bf))
* **deps:** update dependency eslint-plugin-jest to v25.2.2 ([2064ab6](https://www.github.com/monetr/monetr/commit/2064ab663825915f9f6d5405b63a48f2eb34cf05))
* **deps:** update dependency react-plaid-link to v3.2.1 ([cb972bf](https://www.github.com/monetr/monetr/commit/cb972bf1511c3eac0e9f88795a3f8c9c2888b798))
* **deps:** update google.golang.org/genproto commit hash to 63b7e35 ([b734d36](https://www.github.com/monetr/monetr/commit/b734d36ad280f1c185001122a2e1b3b85edcc45c))
* **deps:** update google.golang.org/genproto commit hash to cf77aa7 ([70c90f0](https://www.github.com/monetr/monetr/commit/70c90f05e06b46f7741ce45a4e09827dc4fc0d2a))
* **deps:** update module github.com/plaid/plaid-go to v1.5.0 ([c1d97c4](https://www.github.com/monetr/monetr/commit/c1d97c45b0a40a0a5848487644e33039fd6e4cf1))
* **deps:** update typescript-eslint monorepo to v5.1.0 ([f34e68e](https://www.github.com/monetr/monetr/commit/f34e68efa27f8185c893a87697bd9c69e642439a))
* Don't overwrite transaction name on update. ([63ba2c9](https://www.github.com/monetr/monetr/commit/63ba2c9702ec5a7cd1ba78c6e39318a45cf17efd)), closes [#96](https://www.github.com/monetr/monetr/issues/96)
* Fixed issue where the UI file names changed each build. ([bf49a58](https://www.github.com/monetr/monetr/commit/bf49a581888e11ad0ef76a2f524c5791654b5a4a)), closes [#94](https://www.github.com/monetr/monetr/issues/94)
* Include email address verified time when link with Plaid. ([55fb142](https://www.github.com/monetr/monetr/commit/55fb1427513b87dd7e9a2821aaac3bd9b32a3514))
* Transaction name dropdown no longer renders infront of date. ([79c8402](https://www.github.com/monetr/monetr/commit/79c8402ee1bf95e0db19b2af46e8b06de26fbd31)), closes [#91](https://www.github.com/monetr/monetr/issues/91)
* Updating deepsource configuration for new monorepo. ([e67b3ce](https://www.github.com/monetr/monetr/commit/e67b3ce1dfe0fe48ed4b402ce3a2dc3aa4d029b5))


### Miscellaneous Chores

* release 0.0.2 ([0ff4273](https://www.github.com/monetr/monetr/commit/0ff427396047bb8f11bb33131d06c4a3b1949f25))

### 0.0.1 (2021-10-16)


### Features

* Push container image to both Github and DockerHub. ([7dba17f](https://www.github.com/monetr/monetr/commit/7dba17f416a5ea427342bac2d372acb0d219a524))


### Bug Fixes

* Changed architectures for main build. Tweaks. ([9a405fc](https://www.github.com/monetr/monetr/commit/9a405fc09805e57e987d1ee6c94365586cd92799))
* **deps:** update dependency @stripe/react-stripe-js to v1.6.0 ([88b4ee7](https://www.github.com/monetr/monetr/commit/88b4ee73c84b2d86301c51c831611caa99dd3cbe))
* **deps:** update dependency @stripe/stripe-js to v1.20.2 ([6a9b39b](https://www.github.com/monetr/monetr/commit/6a9b39bdd9c985fc3de2ffa66e126f9e7b433889))
* **deps:** update dependency @testing-library/user-event to v13.3.0 ([4f336b2](https://www.github.com/monetr/monetr/commit/4f336b20c125bc14d56d2aeea845f3c7f169a40c))
* **deps:** update dependency @testing-library/user-event to v13.4.1 ([e683a76](https://www.github.com/monetr/monetr/commit/e683a7649c92649ff936785a0ad6cef4fe414603))
* **deps:** update dependency css-what to v5.1.0 ([06ac4aa](https://www.github.com/monetr/monetr/commit/06ac4aa6112941ea4818407fbf2b2b7fdb715003))
* **deps:** update dependency eslint to v8 ([5ac89a0](https://www.github.com/monetr/monetr/commit/5ac89a0b5d08606cb7004e8a97c8cd96c3b91754))
* **deps:** update dependency eslint to v8.0.1 ([5e2d36c](https://www.github.com/monetr/monetr/commit/5e2d36c86e211a56bdff5b4dc50eba30dbc15de2))
* **deps:** update dependency eslint-plugin-import to v2.25.2 ([b5d5d5c](https://www.github.com/monetr/monetr/commit/b5d5d5c787c328b1432b6a82bd88834d3b0eef17))
* **deps:** update dependency eslint-plugin-jest to v24.7.0 ([59611bb](https://www.github.com/monetr/monetr/commit/59611bb8e855727df6de272007e550c267290788))
* **deps:** update dependency eslint-plugin-jest to v25 ([7c9c73f](https://www.github.com/monetr/monetr/commit/7c9c73fe65f45abd4c70a28da27da641f8eeedca))
* **deps:** update dependency eslint-plugin-jest to v25.0.6 ([9fcb8ba](https://www.github.com/monetr/monetr/commit/9fcb8ba7fd8bc5df4029f7d613a3b8b6eeceebad))
* **deps:** update dependency immutable to v4.0.0 ([c5c0d60](https://www.github.com/monetr/monetr/commit/c5c0d602742d12c6aeb3726664776b5f10a7730e))
* **deps:** update dependency jest-watch-typeahead to v1 ([d89054f](https://www.github.com/monetr/monetr/commit/d89054fadc29d5558d3be91ef65e9082e049d0f5))
* **deps:** update dependency mini-css-extract-plugin to v2.4.2 ([906eccb](https://www.github.com/monetr/monetr/commit/906eccb17eece53e421a4752fbd93d97af24054c))
* **deps:** update dependency prompts to v2.4.2 ([f803734](https://www.github.com/monetr/monetr/commit/f8037344d98236e80616878f2390620ef7e36091))
* **deps:** update dependency sass to v1.43.2 ([58456f5](https://www.github.com/monetr/monetr/commit/58456f5dae89ec56ef50a1dbfebc464277d84048))
* **deps:** update dependency typescript to v4.4.3 ([0bbc73e](https://www.github.com/monetr/monetr/commit/0bbc73e2be4e7832806f759c63df56309bb13248))
* **deps:** update dependency web-vitals to v2.1.2 ([0008829](https://www.github.com/monetr/monetr/commit/0008829bba73273798a0e38d884f04acae5c11fc))
* **deps:** update dependency yargs to v17.2.0 ([0e2ab91](https://www.github.com/monetr/monetr/commit/0e2ab91cae55439aa21b697920846e6e730d204f))
* **deps:** update dependency yargs to v17.2.1 ([a321297](https://www.github.com/monetr/monetr/commit/a321297da0b4a0735c31b5f05a73f3f854a1b916))
* **deps:** update google.golang.org/genproto commit hash to 181ce0d ([3b11ec4](https://www.github.com/monetr/monetr/commit/3b11ec46a00f23a2534c97d93875f8962f198d22))
* **deps:** update google.golang.org/genproto commit hash to 2e2e100 ([bdc6172](https://www.github.com/monetr/monetr/commit/bdc6172718b16e1b960049651c4db99bdac5a874))
* **deps:** update google.golang.org/genproto commit hash to 3192f97 ([487e88d](https://www.github.com/monetr/monetr/commit/487e88d257141a6d52c42d8f84831798f3b623a0))
* **deps:** update google.golang.org/genproto commit hash to 3238e09 ([6100df5](https://www.github.com/monetr/monetr/commit/6100df51bbd41821d5adb0641f378b85a2e179bf))
* **deps:** update google.golang.org/genproto commit hash to 37fc393 ([ee58530](https://www.github.com/monetr/monetr/commit/ee58530b2f3c18fdb22c894fb42164d7bceb7823))
* **deps:** update google.golang.org/genproto commit hash to 3dee208 ([ca6014b](https://www.github.com/monetr/monetr/commit/ca6014b6272fd9e4a49918b50bc51cf41b82cb98))
* **deps:** update google.golang.org/genproto commit hash to 433400c ([622401a](https://www.github.com/monetr/monetr/commit/622401a14be7f1966873d26a98a8efb0623ffee3))
* **deps:** update google.golang.org/genproto commit hash to 86cf123 ([fb71b16](https://www.github.com/monetr/monetr/commit/fb71b16a243dc1afef127810252f2d9e59c6624b))
* **deps:** update google.golang.org/genproto commit hash to 896c89f ([54f495a](https://www.github.com/monetr/monetr/commit/54f495adbf9e5c8d9c2acfad5cf511fe709d7091))
* **deps:** update google.golang.org/genproto commit hash to a8c4777 ([71ec38e](https://www.github.com/monetr/monetr/commit/71ec38e6de70d9e3a49b063091a63d1070c89d2a))
* **deps:** update google.golang.org/genproto commit hash to b395a37 ([e4d9548](https://www.github.com/monetr/monetr/commit/e4d9548b8711280ab76cc1f3d5343bee7f1e3cb9))
* **deps:** update google.golang.org/genproto commit hash to bfb93cc ([19cac36](https://www.github.com/monetr/monetr/commit/19cac36380453d6eb03521af21cc8290515a44e1))
* **deps:** update google.golang.org/genproto commit hash to c7af6a1 ([1732f2f](https://www.github.com/monetr/monetr/commit/1732f2f702eba284e412837108528487bb85fafe))
* **deps:** update google.golang.org/genproto commit hash to ce87815 ([7dad67a](https://www.github.com/monetr/monetr/commit/7dad67ae7be321c60370ecf1898febf63b45d71c))
* **deps:** update google.golang.org/genproto commit hash to d08c68a ([71ecf41](https://www.github.com/monetr/monetr/commit/71ecf4144c653a1e69bdc88b21fe08f28de23449))
* **deps:** update google.golang.org/genproto commit hash to fe13028 ([9829362](https://www.github.com/monetr/monetr/commit/9829362f4a7a31de996e1ef705256bd1479bbb43))
* **deps:** update module github.com/brianvoe/gofakeit/v6 to v6.8.0 ([993358c](https://www.github.com/monetr/monetr/commit/993358c3e748d0c5cf21262c1064c40176713238))
* **deps:** update module github.com/brianvoe/gofakeit/v6 to v6.9.0 ([7002d26](https://www.github.com/monetr/monetr/commit/7002d2685d9d19513a14ebcad779ce4ec145aee0))
* **deps:** update module github.com/go-pg/pg/v10 to v10.10.5 ([e4f8962](https://www.github.com/monetr/monetr/commit/e4f89627a8366b81c73d22f7a78b7657781780d7))
* **deps:** update module github.com/go-pg/pg/v10 to v10.10.6 ([eac3876](https://www.github.com/monetr/monetr/commit/eac3876849501342d69ef39f5da905d765b2c1ca))
* **deps:** update module github.com/google/go-github/v38 to v39 ([347b555](https://www.github.com/monetr/monetr/commit/347b5554e61e6c9a636c11cf3ef1124d39addab5))
* **deps:** update module github.com/hashicorp/vault/api to v1.2.0 ([cdf969b](https://www.github.com/monetr/monetr/commit/cdf969b51fafaa3a4e8d2f93bc59992eee6b39bf))
* **deps:** update module github.com/kataras/iris/v12 to v12.2.0-alpha3 ([69a02bc](https://www.github.com/monetr/monetr/commit/69a02bc987138601a4969f0b0199981cb1f606f3))
* **deps:** update module github.com/kataras/iris/v12 to v12.2.0-alpha4 ([9cdbe11](https://www.github.com/monetr/monetr/commit/9cdbe11543ac5db6830a17e3f7f2d5431d8c6415))
* **deps:** update module github.com/micahparks/keyfunc to v0.9.0 ([410bcd8](https://www.github.com/monetr/monetr/commit/410bcd813b7ddb34169d4029df2bf6daab599c7a))
* **deps:** update module github.com/nyaruka/phonenumbers to v1.0.72 ([f509875](https://www.github.com/monetr/monetr/commit/f509875695dca38848e3431e7973862a63b7832c))
* **deps:** update module github.com/oneofone/xxhash to v1.2.8 ([7e3060d](https://www.github.com/monetr/monetr/commit/7e3060d8f8e53151cf78436e5f0a18e34080dbca))
* **deps:** update module github.com/plaid/plaid-go to v1.2.0 ([c7d38e2](https://www.github.com/monetr/monetr/commit/c7d38e289de88d857103d77ae2359f26d19d8880))
* **deps:** update module github.com/plaid/plaid-go to v1.3.0 ([9120829](https://www.github.com/monetr/monetr/commit/9120829819a1e619281ea73a6593ad02ec63687f))
* **deps:** update module github.com/plaid/plaid-go to v1.4.0 ([711db28](https://www.github.com/monetr/monetr/commit/711db28a36472be4bfa6f788df47a0520f96fc6d))
* **deps:** update module github.com/spf13/viper to v1.9.0 ([5aad7c5](https://www.github.com/monetr/monetr/commit/5aad7c52d12b2d35bf13f8e96f2a12f28d2eec75))
* **deps:** update module github.com/stripe/stripe-go/v72 to v72.63.0 ([bbb2b08](https://www.github.com/monetr/monetr/commit/bbb2b0884dbe177ad56c1da917ed774309e99552))
* **deps:** update module github.com/stripe/stripe-go/v72 to v72.64.0 ([242ac15](https://www.github.com/monetr/monetr/commit/242ac157ad0a89102ff06a0f2a27410e8456f3e0))
* **deps:** update module github.com/stripe/stripe-go/v72 to v72.64.1 ([a0fcb4e](https://www.github.com/monetr/monetr/commit/a0fcb4ea599d362115a1c6dd5aeaea0995ad665e))
* **deps:** update module github.com/stripe/stripe-go/v72 to v72.65.0 ([791c9de](https://www.github.com/monetr/monetr/commit/791c9de9400f49420c6c864fb46e864054c0bee0))
* **deps:** update module github.com/stripe/stripe-go/v72 to v72.67.0 ([aa6618a](https://www.github.com/monetr/monetr/commit/aa6618a28775a8bba208edce2fd1542aa747995c))
* **deps:** update module github.com/stripe/stripe-go/v72 to v72.70.0 ([286743a](https://www.github.com/monetr/monetr/commit/286743a1dc981451f67cd19073052b04da5663bb))
* **deps:** update module github.com/stripe/stripe-go/v72 to v72.71.0 ([f3275fe](https://www.github.com/monetr/monetr/commit/f3275fed84b44be3e3ce53e1174f9395bfe9413b))
* **deps:** update sentry-javascript monorepo to v6.13.3 ([80ccab8](https://www.github.com/monetr/monetr/commit/80ccab85d0d844d7d6829b17a526fdedd47aaa85))
* **deps:** update typescript-eslint monorepo to v4.33.0 ([9a048bb](https://www.github.com/monetr/monetr/commit/9a048bbed1adf784804b32c27a00757368155db1))
* **deps:** update typescript-eslint monorepo to v5 ([ce8def1](https://www.github.com/monetr/monetr/commit/ce8def11b55b1e5a9085e7e0d8d54b169d2706b4))
* Fixed bug where funding schedules were not being processed. ([5e0f509](https://www.github.com/monetr/monetr/commit/5e0f5094021d0289421273518d3b24b9cd6d807a))
* Fixed github action context variable for release. ([95971c9](https://www.github.com/monetr/monetr/commit/95971c9feb742600b06f5179b2371cf98d023bf4))
* Removed additional architectures from binary. Adjusting release. ([e01c613](https://www.github.com/monetr/monetr/commit/e01c613827ebb2ae002673e3e5ce9cd5d2e018df))
* Stripe race condition. ([be401a2](https://www.github.com/monetr/monetr/commit/be401a2a617c74e8fcacd8dfc3ab53d4a8c43bf6))


### Miscellaneous Chores

* release 0.0.1 ([f31604c](https://www.github.com/monetr/monetr/commit/f31604cbccfc00b531b19d8a03fac453888b2d4f))
