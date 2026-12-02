# Changelog

## [1.0.0](https://github.com/greppleai/grepple/compare/v0.0.9...v1.0.0) (2026-12-02)


### ⚠ BREAKING CHANGES

* **cli:** grepple ask and the ask settings object are removed. Remove ask from settings.json and use init --provider and --model for metadata generation.

### Features

* **cli:** add GitHub release self-update ([617f720](https://github.com/greppleai/grepple/commit/617f72071306b6798fe7de8855ad008b49bfd080))


### Code Refactoring

* **cli:** remove ask and its configuration ([006c5aa](https://github.com/greppleai/grepple/commit/006c5aa4b6a6e335bd13646c70af78d604e2067b))

## [0.0.9](https://github.com/greppleai/grepple/compare/v0.0.8...v0.0.9) (2026-11-05)


### Features

* **directory-metadata:** describe directories in init and tree ([e21f421](https://github.com/greppleai/grepple/commit/e21f421c6fdab68f1d7968617b5e9749906d50ee))
* **lua:** add parsing, navigation, flow, and structural search support ([c02fb9c](https://github.com/greppleai/grepple/commit/c02fb9cd4df20f04391a73e9c8635e01bc79f19a))
* **setup:** install Grip skills with a custom destination ([063556c](https://github.com/greppleai/grepple/commit/063556ccff66239f1c4ab7e30c415ccb6aa102ef))


### Bug Fixes

* **search:** [#60](https://github.com/greppleai/grepple/issues/60) - preserve server-side remote pagination offsets ([ca94a52](https://github.com/greppleai/grepple/commit/ca94a52d9a90ea15a20c11c6c97c79069cf942df))


### Performance Improvements

* bound source discovery and cache tree metadata roots ([fd108e1](https://github.com/greppleai/grepple/commit/fd108e1c394658d5bc1e03f8a21af2a251bcee79))
* overlap inventory checksum reads with bounded workers ([f8076ce](https://github.com/greppleai/grepple/commit/f8076ce4884ce5db5cb0dfb3e8d1604a36d32ad5))
* short-circuit orientation in uninitialized git checkouts ([8eea71a](https://github.com/greppleai/grepple/commit/8eea71a8a837707af26121a2fd19ace0add91d8a))

## [0.0.8](https://github.com/greppleai/grepple/compare/v0.0.7...v0.0.8) (2026-10-19)


### Features

* **memory:** add local repository memories and path scopes ([f446a98](https://github.com/greppleai/grepple/commit/f446a989645c7db05f28f82bd677a180664bea47))
* **pi:** add grepple guard extension ([48a521e](https://github.com/greppleai/grepple/commit/48a521ee01c5e364b06ad6804a73da66a1d37b54))

## [0.0.7](https://github.com/greppleai/grepple/compare/v0.0.6...v0.0.7) (2026-10-16)


### Features

* **cli:** add bounded opt-in tracing phases ([65d717a](https://github.com/greppleai/grepple/commit/65d717af05986cdd98f8f8c68e7b55ad36c5b9cb))
* **cli:** add bounded opt-in tracing phases ([4749276](https://github.com/greppleai/grepple/commit/47492769902e6dee3537b04fc8f5eb9535952cbc))
* **outline:** make verified selectors the default human output ([0f10c22](https://github.com/greppleai/grepple/commit/0f10c22317e45be13a0c2d6e7269a9e0fbd8f44a))
* **parser:** verify native scope selectors via language adapters ([2a419d5](https://github.com/greppleai/grepple/commit/2a419d55d5efd87d224ee625594ca9efb0df88ac))
* **search:** add default line-only scope annotations ([47de97f](https://github.com/greppleai/grepple/commit/47de97f4b9852fea84e38958132e5f0ff13d328f))
* **search:** verify local --at scope selectors ([96c5c43](https://github.com/greppleai/grepple/commit/96c5c431970b74f70a69a142cddf8183803b0551))
* **write:** recover omitted heredoc terminators ([63f258e](https://github.com/greppleai/grepple/commit/63f258e3c60b4851b8c9b656ca8573d274f592b2))


### Bug Fixes

* **config:** issue-41-and-ask-settings - load Ask preferences from settings.json ([d717d2b](https://github.com/greppleai/grepple/commit/d717d2bcdfce4b5a888b4de9c881229393f1a488))
* **graph:** issue-41-and-ask-settings - deduplicate compact relationship evidence ([9a8a611](https://github.com/greppleai/grepple/commit/9a8a6110f5843d8e0373055783c7c16de43e5006))

## [0.0.6](https://github.com/greppleai/grepple/compare/v0.0.5...v0.0.6) (2026-10-07)


### Features

* add remote cursor search and immutable navigation caching ([3f469c8](https://github.com/greppleai/grepple/commit/3f469c802ac5f9b3ca2fec5858d89adbdde1107f))
* add remote cursor search and immutable navigation caching ([7b6c73c](https://github.com/greppleai/grepple/commit/7b6c73c2c5c8a561a8b42f56da378694a847d366))
* add version-pinned coding agent skill setup ([630739d](https://github.com/greppleai/grepple/commit/630739db57d612cc2d53132f3fae8bd46c7acdff))
* add version-pinned coding agent skill setup ([71eb927](https://github.com/greppleai/grepple/commit/71eb927179981e3c56494ef8055249a9633a0a95))

## [0.0.5](https://github.com/greppleai/grepple/compare/v0.0.4...v0.0.5) (2026-10-07)


### Features

* add native CSS language support ([43e8d7e](https://github.com/greppleai/grepple/commit/43e8d7e4030aa919947894cdc7292960c03765fd))
* add native Svelte language support ([8f94fc6](https://github.com/greppleai/grepple/commit/8f94fc6ed0b1e529b2bd9272e880b59f8579bf8b))
* **auth:** use server-owned local CLI sessions ([49dcda2](https://github.com/greppleai/grepple/commit/49dcda221ac8cca043e65f0ff6ea3e8b567c9b72))
* **hooks:** support bounded backend architecture policies ([b3bdc45](https://github.com/greppleai/grepple/commit/b3bdc458d048ca0156e6123f5ec79bd84d09b48a))
* parse embedded CSS and JS/TS in Svelte components ([bc369f2](https://github.com/greppleai/grepple/commit/bc369f29bc0f6e387126fabfc1c8be0c359e18d6))
* scope related search navigation and add isolated DuckDB benchmarks ([c3be707](https://github.com/greppleai/grepple/commit/c3be707327965f07aa180d94668f18469a03dcc6))
* scope related search navigation and add isolated DuckDB benchmarks ([6838336](https://github.com/greppleai/grepple/commit/683833641a033a05ee427264a8046b2302d613a0))


### Bug Fixes

* **hooks:** keep stop-time formatting checks read-only ([897e11a](https://github.com/greppleai/grepple/commit/897e11a5c9d146281ca3ca61b3a7787c73fc3955))

## [0.0.4](https://github.com/greppleai/grepple/compare/v0.0.3...v0.0.4) (2026-09-29)


### Features

* add conservative Swift language support ([6bf5dff](https://github.com/greppleai/grepple/commit/6bf5dffe2dd1c17c8f70d8b7b91444cf0cf4b72d))
* add conservative Swift language support ([299d5a2](https://github.com/greppleai/grepple/commit/299d5a2cfb8e82e6ae4acde6e275b550699b1851))
* add Terraform HCL language support ([709b7f3](https://github.com/greppleai/grepple/commit/709b7f3eff7cd7ad37adda1aab6a2f427cb474f0))
* add Terraform HCL language support ([3333b3f](https://github.com/greppleai/grepple/commit/3333b3f5bc9b2c6e380e4a8a56a6a337e92e12c9))
* **parser:** parse Markdown headings with Tree-sitter ([1924b4d](https://github.com/greppleai/grepple/commit/1924b4d8c92273f9b2cd5423015596090ff2fb58))

## [0.0.3](https://github.com/greppleai/grepple/compare/v0.0.2...v0.0.3) (2026-09-28)


### Features

* add ask authentication providers ([d778e02](https://github.com/greppleai/grepple/commit/d778e021724a7f8f8b0d4658446492ea08c420e9))
* add C# import relations ([72884cb](https://github.com/greppleai/grepple/commit/72884cbd585746f3129773d2577066600b8113c8))
* add conservative C and C++ include relations ([f817f4b](https://github.com/greppleai/grepple/commit/f817f4b6445b06fa7de391cc89414faa3a342ab1))
* add conservative C and C++ projections ([0b4491f](https://github.com/greppleai/grepple/commit/0b4491f76658c4e651e94a5c64ecf89be943a4b3))
* add conservative class field facts ([4884fc5](https://github.com/greppleai/grepple/commit/4884fc55fb721600ad08dfe3d02e34d147281648))
* add focused Rust extraction ([153dd9e](https://github.com/greppleai/grepple/commit/153dd9e423311f7972a75188617de7e94d64434e))
* add inspectable delegated research logs ([1e6e074](https://github.com/greppleai/grepple/commit/1e6e07491539ea2290a200da0134f35bd328ed47))
* add JVM import relations ([e18277d](https://github.com/greppleai/grepple/commit/e18277d7e3738b41f01fb68bea225e42367e1d62))
* add literal anchored edit input ([9951c48](https://github.com/greppleai/grepple/commit/9951c48f1623ad85f5278b54adb08cc80c32a5ef))
* add literal multi-file write transactions ([6982b14](https://github.com/greppleai/grepple/commit/6982b149373abda5b3b2f156fd7151274ae8d4c0))
* add provider-backed delegated research agent ([36b76ad](https://github.com/greppleai/grepple/commit/36b76ad29400295e2fd958e17fe9545e150de0a6))
* add Python import relations ([4c94903](https://github.com/greppleai/grepple/commit/4c949035d59b2ad6adb46426a58ab4fa7be82673))
* add Rust import relations ([1ab4ac4](https://github.com/greppleai/grepple/commit/1ab4ac488c3498a9db8a4dee5bd4565fe2f3617d))
* add transactional hashline writes ([7f453a7](https://github.com/greppleai/grepple/commit/7f453a7974dfa3d7d12ce3a551a8d6a09e4c7821))
* batch anchored ask reads ([a319bb0](https://github.com/greppleai/grepple/commit/a319bb0be8bedf41ab8c7c1f9790466e42eb7aa0))
* clamp partial source ranges at EOF ([3cc38e1](https://github.com/greppleai/grepple/commit/3cc38e10c4dbd5208508c41b87e548c7cf37415a))
* complete anchored edit workflows ([d1ff0ee](https://github.com/greppleai/grepple/commit/d1ff0eee3ea0d654c40616850341c6aad7db274a))
* create parent directories for new files ([f231ec4](https://github.com/greppleai/grepple/commit/f231ec410d5d4881f3c5c6a8e30ff0a599fd1314))
* declare and inspect versioned repository indexes ([4bb1de3](https://github.com/greppleai/grepple/commit/4bb1de39152b3e98246a8c9e54f8d4e632460a9b))
* deduplicate related type previews ([29a3330](https://github.com/greppleai/grepple/commit/29a3330635f5f728301b854b0d0da45b01a8812d))
* deduplicate repeated session context ([485085b](https://github.com/greppleai/grepple/commit/485085b5fa90e0a31a38cbaead5c95a0383832c8))
* default to repository navigation context ([e85da8b](https://github.com/greppleai/grepple/commit/e85da8bc16704518ea145bbbe68b5b58dd2aca6e))
* detect guarded CommonJS entrypoints ([822e37d](https://github.com/greppleai/grepple/commit/822e37d57eea3d50f965652ea5c68e3e4ba35222))
* detect guarded Python process entrypoints ([97d5311](https://github.com/greppleai/grepple/commit/97d53118d5548abe2fb563b367e6992977ef0a01))
* detect JVM and C sharp entrypoints ([88f8acf](https://github.com/greppleai/grepple/commit/88f8acf154c64eaaa7d6bb6ae2b346699d1e64d0))
* detect Rust process entrypoints ([7f5f1e3](https://github.com/greppleai/grepple/commit/7f5f1e34ebe4dad275752a676de34ad13308792d))
* enable native anchors by default ([ef51def](https://github.com/greppleai/grepple/commit/ef51deff66542bacd2acf6f7cf33568be3762e1a))
* enforce Rust restricted visibility ([8198449](https://github.com/greppleai/grepple/commit/81984497a80ce92f98713775520f55db9446e866))
* expand typed navigation facts ([105100f](https://github.com/greppleai/grepple/commit/105100f4df540f4f7de68e0ff8a1da48358434fc))
* focus structural search on matching scopes ([0696d41](https://github.com/greppleai/grepple/commit/0696d41df99177e7f1d2538a4704d94947843529))
* harden Rust module ownership ([c9d3224](https://github.com/greppleai/grepple/commit/c9d3224739a4cd91bdc75f5ba8206217a92f7896))
* honor Corepack npm selection ([a73da08](https://github.com/greppleai/grepple/commit/a73da083c3232c24caa1c5ed06f39a4a9577cd54))
* inline related type declarations ([9d4ec77](https://github.com/greppleai/grepple/commit/9d4ec779dbcd7ed71df8f195346b0b2e29a5ec3c))
* label deduplicated related types ([323a54f](https://github.com/greppleai/grepple/commit/323a54f7ce0c70ad8b35151289fde1282e833049))
* log ask performance timings ([744f351](https://github.com/greppleai/grepple/commit/744f351d3efb929a76e9176bef570d8fc930d868))
* make context deduplication configurable ([e1a15d6](https://github.com/greppleai/grepple/commit/e1a15d69c9ba04e12d83d4edf1e8e2daacc93af0))
* measure ask streaming latency ([1c6d146](https://github.com/greppleai/grepple/commit/1c6d1469aa68d2b9b2d1bed88e30a479fb92231f))
* **metrics:** analyze agent-attributed JSONL evidence ([289081a](https://github.com/greppleai/grepple/commit/289081abdd2d1bc5b38e71fd3b0f8a55c9f653f5))
* **metrics:** feature/agent-utility-metrics - analyze Pi utility sessions ([acfcac7](https://github.com/greppleai/grepple/commit/acfcac71539bffa9741cff333f96f54e6d15e8e7))
* **metrics:** feature/agent-utility-metrics - compare generated reports ([3a99a76](https://github.com/greppleai/grepple/commit/3a99a76ae69f4f861a33bc00391076cecf5ab5f8))
* **metrics:** feature/agent-utility-metrics - decouple metrics from Pi ([d86327d](https://github.com/greppleai/grepple/commit/d86327dd8402009eadff7a94cdb98f31deb63bb6))
* **pi:** feature/agent-utility-metrics - record utility annotations ([d6047cb](https://github.com/greppleai/grepple/commit/d6047cbfce23ec72242915ff8a30213311ace89c))
* preserve npm alias identities ([08d6c72](https://github.com/greppleai/grepple/commit/08d6c726c608a97ebd34ee9d9cda2de80bd469fc))
* preserve npm registry evidence ([d7bb600](https://github.com/greppleai/grepple/commit/d7bb6007323b03e391eec8a0894af6cf0ac629f1))
* preserve versioned dependency navigation ([dede4f2](https://github.com/greppleai/grepple/commit/dede4f25dec683c888303783b4d21a286a3bed8d))
* qualify npm lockfile versions one through three ([935ad47](https://github.com/greppleai/grepple/commit/935ad4759c675844e891bff8fd97ebd5441be69d))
* qualify npm shrinkwrap dependencies ([2807a94](https://github.com/greppleai/grepple/commit/2807a94df61244c8d04258d85ec03df97379e282))
* record context guard savings ([0b1a75d](https://github.com/greppleai/grepple/commit/0b1a75da7877f6caa3dcdfc704404dcbb4b1af62))
* report per-language navigation facts ([cf1e39b](https://github.com/greppleai/grepple/commit/cf1e39b5b4a735207c6a62cbc60f380fd67499e0))
* resolve local dependency navigation remotely ([04de654](https://github.com/greppleai/grepple/commit/04de654dedd3e6fedd96431c82d7c12c11ee94b4))
* resolve scoped Rust modules ([fd5d59f](https://github.com/greppleai/grepple/commit/fd5d59ffd3283fac2d430fc3e48710b83f065dff))
* resolve versioned dependencies across languages ([6ccad46](https://github.com/greppleai/grepple/commit/6ccad46599c8bffaae0b84c6a9bec606be1ec09d))
* reuse anchored context coverage ([dd17c28](https://github.com/greppleai/grepple/commit/dd17c282503c26cbdafae7ecf15b3666ea39ee59))
* reuse broad anchored line coverage ([704241d](https://github.com/greppleai/grepple/commit/704241d7a485a13e806b5300bba290d012c38d6e))
* reuse complete JSON coverage ([cde139d](https://github.com/greppleai/grepple/commit/cde139ded78c262c916d82807698778d865bf638))
* reuse enclosing line coverage ([83c9597](https://github.com/greppleai/grepple/commit/83c9597386095bbac549cecef815320e0f9c1472))
* reuse write anchors in context coverage ([5558ec3](https://github.com/greppleai/grepple/commit/5558ec312c81002c6a68e149b901ec1df6247de7))
* scope ask preferences and retain logs ([2536631](https://github.com/greppleai/grepple/commit/2536631b5db883a139b4b2dea385e282faa47865))
* share context coverage across focused reads ([b6aac33](https://github.com/greppleai/grepple/commit/b6aac338f2b7d5f48511cc00a1d75ac071d2b437))
* share daemon report cache across repositories and graph queries ([1f9b0df](https://github.com/greppleai/grepple/commit/1f9b0df524d9930a429e637219afb8359701c9a6))
* simplify context savings statistics ([ff266d8](https://github.com/greppleai/grepple/commit/ff266d82312b3cba9a0957fb1b70c271343819a6))
* support local tree inspection ([2097728](https://github.com/greppleai/grepple/commit/20977280ef277a70deead41a04345465900c2bcb))
* support remote repository analysis ([ec745f4](https://github.com/greppleai/grepple/commit/ec745f43439758976d869b2418261fa827c356be))
* support remote source navigation ([fa950e2](https://github.com/greppleai/grepple/commit/fa950e241709a5f537b45de0be91d1e5a530b6b1))
* unify output and execution contracts ([d79f110](https://github.com/greppleai/grepple/commit/d79f1101b4207d491fb4ad1f4205e571993e01ce))
* **write:** emit compact change receipts by default ([1386dff](https://github.com/greppleai/grepple/commit/1386dff0708477003501efbd82fe97728b26c00e))


### Bug Fixes

* configure delegated research model and login prompt ([e192b5c](https://github.com/greppleai/grepple/commit/e192b5ce6ab72c5b4f3811e5634748462782615c))
* deduplicate complete structural segments ([a4a5910](https://github.com/greppleai/grepple/commit/a4a5910f7c0071f597c66987eeb5e1a686095d1e))
* deduplicate context during Grepple rendering ([d382ee9](https://github.com/greppleai/grepple/commit/d382ee9dc41d904302dc92bfddaf4925561de7e3))
* isolate context state by Pi session ([b2dc73c](https://github.com/greppleai/grepple/commit/b2dc73c40fee22665931806157808933bb44d610))
* let delegated research finish naturally ([97f0144](https://github.com/greppleai/grepple/commit/97f014450c274378fb84eea10968239eb526e62c))
* **metrics:** feature/agent-utility-metrics - correct session analysis ([8e2c894](https://github.com/greppleai/grepple/commit/8e2c89443cea7be2f94b9a1e38312bdc3a9f8de5))
* **metrics:** support journal locking on Windows ([3538599](https://github.com/greppleai/grepple/commit/35385991980bd8db9c2371b9c40e095b8f090857))
* **pi:** feature/agent-utility-metrics - keep runs branch-local ([808f877](https://github.com/greppleai/grepple/commit/808f877b310907365168fb5f61963f79395cbf39))
* preserve external import navigation ([c6f3a9d](https://github.com/greppleai/grepple/commit/c6f3a9d454cd877ebfdcab66d9a33ae427061858))
* qualify dependency artifacts by ref kind ([9ca53a0](https://github.com/greppleai/grepple/commit/9ca53a028500d432eba91d3b7f3005e7b6bd19a8))
* record every rendered search in context stats ([a020886](https://github.com/greppleai/grepple/commit/a0208864dfe3f6c0a71bf01424d7c9bfaded6cac))
* reject unsupported npm dependency sources ([970db45](https://github.com/greppleai/grepple/commit/970db45582f68ca45f43ee1bb6e9a07358e22162))
* render related calls as compact navigation ([d241bc6](https://github.com/greppleai/grepple/commit/d241bc6eba38a429a96332a213a46b92d90e89ed))
* resolve pi hooks from workspace root ([c0f7e83](https://github.com/greppleai/grepple/commit/c0f7e834483919b33bd8d73e5027660cc8b0fe71))
* serialize additive context statistics ([3374ccc](https://github.com/greppleai/grepple/commit/3374cccb1cf4380e1c1b459bd20550e8f8114cf1))
* skip generated tree-sitter sources in schema checks ([b2abdf3](https://github.com/greppleai/grepple/commit/b2abdf3f08d4dad13c61c703656ac65b5fd427e6))
* stream delegated Codex research requests ([cfd99cd](https://github.com/greppleai/grepple/commit/cfd99cd8d5c928b6a25ac97ac1559fa72ea22ade))


### Performance Improvements

* cache delegated research tool calls ([08f8925](https://github.com/greppleai/grepple/commit/08f8925f8d52e4fc54fe59a28e937a694f204a20))
* reuse parsed sources across ask tools ([3386108](https://github.com/greppleai/grepple/commit/33861080107fb45c458c3d567201e258b4fb5302))
* skip related graph for non-callable locations ([2a44d58](https://github.com/greppleai/grepple/commit/2a44d58751754b2e3c9ee9e0230d552b226c6e4c))
* store navigation facts as packed protobuf ([87650bc](https://github.com/greppleai/grepple/commit/87650bcbdfcfaef41a298c9c514988b006dd46b0))

## [0.0.2](https://github.com/greppleai/grepple/compare/v0.0.1...v0.0.2) (2026-09-15)


### Bug Fixes

* skip unavailable private release attestations ([33e59b1](https://github.com/greppleai/grepple/commit/33e59b1c07d45b22dc6cda6fafd74e470be37dcf))

## 0.0.1 (2026-09-15)


### Features

* add compact architecture summaries ([03d43e9](https://github.com/greppleai/grepple/commit/03d43e9ff01cee90907b432338e7e6393df9b34c))
* add complete count summaries ([62bab44](https://github.com/greppleai/grepple/commit/62bab449701b39eaf111aebafd85ea61ea59b2ab))
* add CSharp focused architecture extraction ([61a750e](https://github.com/greppleai/grepple/commit/61a750e71443bbaa07b76bedcbb36313de646e29))
* add deterministic match-count ranking ([320c893](https://github.com/greppleai/grepple/commit/320c8935131f5e7cf1c8efcf2a4f0bfbce0e3c30))
* add explicit search and help commands ([32672d5](https://github.com/greppleai/grepple/commit/32672d5602946fe2f3e2deb898def5ce3926f352))
* add focused graph call queries ([ff5d896](https://github.com/greppleai/grepple/commit/ff5d896a51a341ca3a9b6758393f27dd0341faac))
* add graph dependency and impact queries ([fc53876](https://github.com/greppleai/grepple/commit/fc538760a7e1a19571034ad6dd1b62f890a4cfa3))
* add JavaScript structural feature parity ([ea505d5](https://github.com/greppleai/grepple/commit/ea505d5b126c2d6aa94ada2b8e6714017e77522c))
* add JVM focused architecture extraction ([2bd5e02](https://github.com/greppleai/grepple/commit/2bd5e0216b30450105ae15ffb59881d533e9e226))
* add local and remote gritql workflows ([8c5a15e](https://github.com/greppleai/grepple/commit/8c5a15ee95815e37929ddabacb418a5dcb7b115d))
* add native gritql structural engine ([079594c](https://github.com/greppleai/grepple/commit/079594c1915f9470ae9712001a9ad2fc857c147d))
* add policy-backed boundary classification ([2225795](https://github.com/greppleai/grepple/commit/2225795158c8183baadb8fa29f1d29890c18c457))
* add Python focused architecture extraction ([3a2ad6f](https://github.com/greppleai/grepple/commit/3a2ad6f8dc11d4bc533386a755335c55080bab61))
* add Python GritQL support ([49e8133](https://github.com/greppleai/grepple/commit/49e8133cdf48b56424486c7f2886e98ebf0b0837))
* add recursive command help ([8d1a8cd](https://github.com/greppleai/grepple/commit/8d1a8cd75f8672a0a309dcf37e39fad4f5c2465f))
* add source-linked architecture relations ([0f79e5d](https://github.com/greppleai/grepple/commit/0f79e5dd5aa9373f5abd21399c26f506e923e915))
* add task-oriented CLI examples ([405fe4e](https://github.com/greppleai/grepple/commit/405fe4ec795e9ae310a46393bad51e3b3e8ccab0))
* add TypeScript GritQL adapters ([d4f8692](https://github.com/greppleai/grepple/commit/d4f8692534597c4ed8522cc46061763a66294734))
* analyze type spread across boundaries ([9186bfc](https://github.com/greppleai/grepple/commit/9186bfcf27d4392b8b88b23e9b05cf1a5aebf62f))
* cache per-file navigation facts ([c85a5b0](https://github.com/greppleai/grepple/commit/c85a5b07da714554b709ddf6ccec172858f3a14f))
* classify boundary dependency origins ([03405cd](https://github.com/greppleai/grepple/commit/03405cd826cba5f99802ba3945e577ef97fd7f49))
* **cli:** add only-matching output ([64e4e5c](https://github.com/greppleai/grepple/commit/64e4e5c1e05c33124f305876d499d84499ed2cbd))
* configure source scope and spill large output ([c77b8fe](https://github.com/greppleai/grepple/commit/c77b8fefa1292d5914c8d472ccc7bd3b105407ca))
* detect leaked file-owned workflows ([cf592b1](https://github.com/greppleai/grepple/commit/cf592b195d428082825a5a3b072593cd040c7abc))
* detect repeated responsibility topology ([775faf6](https://github.com/greppleai/grepple/commit/775faf63342c78e7c1bb849d7b9b836ed34474c8))
* diagnose anchor providers ([b431e39](https://github.com/greppleai/grepple/commit/b431e39fbf6a284f6ea7ce35cb557e61c6184934))
* diagnose directory architecture determinism ([18220ca](https://github.com/greppleai/grepple/commit/18220ca920534cf7ee4d565ec03b6a300e7fc4be))
* diff semantic navigation graphs ([939898a](https://github.com/greppleai/grepple/commit/939898aee23bfebf5fcd734e8cdaa0ce6eab5aaa))
* emit provider-backed edit anchors ([5b3bd16](https://github.com/greppleai/grepple/commit/5b3bd168278a7f585737b919e35f68ed9cfa8fe3))
* enable edit anchors from user settings ([9597f21](https://github.com/greppleai/grepple/commit/9597f21ebe526966012e18035ecabe9199048c03))
* explain and classify repository source scope ([fabe423](https://github.com/greppleai/grepple/commit/fabe423c938a1f51dc529139b87229346320f469))
* explain compiled GritQL queries ([dd474d0](https://github.com/greppleai/grepple/commit/dd474d0f6efc9a0c8909ace71757c4d9bb8b88e3))
* expose adapter-evidenced architecture facts ([2e650dd](https://github.com/greppleai/grepple/commit/2e650dda9037626b8e0942010f9a2308fbb0083a))
* expose normalized navigation graphs ([0f804aa](https://github.com/greppleai/grepple/commit/0f804aab8e3c8d4f199bfb7bec39cf0e5f31b84e))
* filter focused graph queries ([49896db](https://github.com/greppleai/grepple/commit/49896db50898c86b3a75d7593b0c1404a9976d68))
* filter navigation by declaration visibility ([20f38f5](https://github.com/greppleai/grepple/commit/20f38f5736573d4eec30a9556399c34d45d68fd9))
* generate canonical grammar metadata ([57043fa](https://github.com/greppleai/grepple/commit/57043fa94ba6464230fc345a28a5052a0c84f11e))
* harden Go repository identity context ([c5be605](https://github.com/greppleai/grepple/commit/c5be605e95edb42875eefe28c1d79de96a0a104b))
* harden navigation and agent search workflows ([b9a82ee](https://github.com/greppleai/grepple/commit/b9a82ee87d6a7234ec59070cc8e83158297fe502))
* improve cross-file navigation resolution ([b993e62](https://github.com/greppleai/grepple/commit/b993e62e7f4524b9679fcd51a9e33aaab8bbc1ea))
* infer callable return receivers ([ffa1143](https://github.com/greppleai/grepple/commit/ffa11436febfc160fee102498095a4c2c8f30701))
* initial commit ([5216978](https://github.com/greppleai/grepple/commit/521697894dbf70891003fe23776954f3b87ee6da))
* list command families in top-level help ([867cf7a](https://github.com/greppleai/grepple/commit/867cf7a9885800887031b95341fa121933f7e109))
* locate enclosing scopes for line matches ([3987e65](https://github.com/greppleai/grepple/commit/3987e6577b82995cc9925755bdc13840ec7388f2))
* preview graph selector alternatives ([8ca29fd](https://github.com/greppleai/grepple/commit/8ca29fd1c9d646dc139dd9c1b32814b32c221433))
* propagate local navigation bindings ([480838b](https://github.com/greppleai/grepple/commit/480838b733c07c4caa696a391200799bc037a8fa))
* rank boundary signals by risk ([7634ac2](https://github.com/greppleai/grepple/commit/7634ac20db9d58b1e057a34d2ae6cce344e703bd))
* rank responsibilities by directory ([86e110a](https://github.com/greppleai/grepple/commit/86e110a41d3c91925ee25d3d15d8b4c02b297718))
* replace package bundles with directory architecture ([9e1b3e8](https://github.com/greppleai/grepple/commit/9e1b3e8857660e2b68897c2388a9c1d7bea0dd1f))
* report construct ranges in line output ([908db02](https://github.com/greppleai/grepple/commit/908db0234fc86f30bcf480d558588d2342020107))
* report source analysis completeness ([54601ec](https://github.com/greppleai/grepple/commit/54601ec52dfc1a64513fdc651227de893f014746))
* resolve navigation with imports and receiver types ([e688f4a](https://github.com/greppleai/grepple/commit/e688f4ab83dd493d31c0dee820b0b7c58eb0d352))
* resolve nested lexical navigation bindings ([8b48a6b](https://github.com/greppleai/grepple/commit/8b48a6b069b03b54db029482014720ea4844c01e))
* **search:** add asymmetric match context ([6b76345](https://github.com/greppleai/grepple/commit/6b76345ceae4026c234a4329a5997044dd381a80))
* **search:** add invert-match filtering ([7edf7a0](https://github.com/greppleai/grepple/commit/7edf7a0131fd61fd6ea87637956bcb8803236966))
* set up anchor providers explicitly ([ba6de6c](https://github.com/greppleai/grepple/commit/ba6de6cb5c7155623ae32173c94e247870a0f8fd))
* standardize result completeness metadata ([59007cd](https://github.com/greppleai/grepple/commit/59007cd248f88f7da26e9f023d4f96e4fd18c08c))
* suggest focused queries for omitted edges ([99628c6](https://github.com/greppleai/grepple/commit/99628c640ea4933195a0a80ef0dc8a5d3bc95cd3))
* unify architecture extraction and code navigation ([8c0ff3f](https://github.com/greppleai/grepple/commit/8c0ff3f8a9865a59ee3f00f088c2c467b7bffdf4))
* unify gritql compatibility contract ([73d3b6a](https://github.com/greppleai/grepple/commit/73d3b6a74992de9a691eed121098c4cc372c3629))
* unify GritQL Tree-sitter language coverage ([8565ade](https://github.com/greppleai/grepple/commit/8565ade3af47c42c15229d167cfcf2a2afa66230))


### Bug Fixes

* avoid null anchor file batches ([75a0c0a](https://github.com/greppleai/grepple/commit/75a0c0a759721eecf100c5cf961a6b0002af2b03))
* avoid verbose markers for blank gaps ([9f8d1e4](https://github.com/greppleai/grepple/commit/9f8d1e445a750b5514583f1a306ce593448f9834))
* **cli:** make count report per-file lines ([e5d7abb](https://github.com/greppleai/grepple/commit/e5d7abb253b028a8602cb2eedcebd7241eb6c77e))
* disable implicit local grit timeouts ([d8467bc](https://github.com/greppleai/grepple/commit/d8467bc9cbfe53bc03178b43132ae066c5d062c5))
* disclose bounded navigation omissions ([bb318fa](https://github.com/greppleai/grepple/commit/bb318faf97f8267be6035ec6d16ab1aad6d0b781))
* enrich Go navigation repository identity ([c345487](https://github.com/greppleai/grepple/commit/c34548733c73c54642c1ee4e70076615c5c0d7b8))
* harden pristine release builds ([8153d92](https://github.com/greppleai/grepple/commit/8153d92bc6e33f08ed8de9e275a82a7c8f4dc8b4))
* keep document read method with type ([61ac1e8](https://github.com/greppleai/grepple/commit/61ac1e86e25aa3d320a2777b819289919b1c2205))
* leave ambiguous Go import origins unresolved ([62fa08f](https://github.com/greppleai/grepple/commit/62fa08ff843682f77f479486e35b68c8a97bcac9))
* pin initial release to 0.0.1 ([f0d65d3](https://github.com/greppleai/grepple/commit/f0d65d3d19c454f56f57de34f08fea00a6057c11))
* sanitize Windows preview archive version ([9295232](https://github.com/greppleai/grepple/commit/9295232c56fafc4589ecc5e70575fa3c30adbff9))


### Performance Improvements

* benchmark agent retrieval workflows ([6d23d15](https://github.com/greppleai/grepple/commit/6d23d1591d629b4f4bfd43b491d94114e7ab65da))
* benchmark architecture generation workflows ([5dab7d3](https://github.com/greppleai/grepple/commit/5dab7d33db0dae86dec39a96f2e8bf037df97045))
* lower agent-facing output budget ([092ff8c](https://github.com/greppleai/grepple/commit/092ff8ce296d84712857bcad5d67685c8fdb0607))
* parse directory architecture sources once ([72b2369](https://github.com/greppleai/grepple/commit/72b2369f2de48211de1b7a4921c42a9c31d06d65))
* prefilter grit during bounded acquisition ([26bb0c9](https://github.com/greppleai/grepple/commit/26bb0c958e81283c66910dd816e74837100bb844))
* reuse anchored grit source reads ([6ec70c5](https://github.com/greppleai/grepple/commit/6ec70c5f5a511ca7a4fa1577272161574f27ddc2))
* share document read views across syntax consumers ([cb3d40c](https://github.com/greppleai/grepple/commit/cb3d40cc40c026517f811e346b10c56d8ed33882))
