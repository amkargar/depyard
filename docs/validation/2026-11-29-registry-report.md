# Registry validation and Maia migration — 2026-11-29

Tested source: `8f408c84d6fe8f37398d9245b9cd15aa5032f58b` (main at checkout).
Changes live on `feat/maia-neutral-registry-validation`. Backend code is unchanged.

## Findings

**Modern pip installation has a reproducible PyPI proxy failure.** The project
index advertises PEP 658/714 wheel core metadata, but requesting the advertised
`.whl.metadata` URL returns HTTP 404. Installing `six==1.17.0` with pip's default
resolver fails; downloading that same wheel with `--use-deprecated=legacy-resolver`
succeeds. This is a backend issue independent of the frontend migration.

**The reported Pub 502 did not reproduce in this environment.** Both metadata and
the `plugin_platform_interface` 2.1.8 archive returned HTTP 200, and a second
archive fetch returned `X-Registry-Cache: HIT`. This does not establish that the
user's deployed version or network is healthy.

## Test environment and limits

- Go 1.27.2 and Node 24.22.3; dependencies installed from the existing lockfile
  before the UI migration.
- Disposable local backend processes with in-memory metadata and filesystem blob
  storage. Seeded instances were enabled only inside these disposable processes.
- Public upstream HTTP checks used this execution environment's outbound proxy.
  They do not test the user's Docker/WSL proxy, MongoDB, Nginx, TLS deployment,
  installed release, bandwidth constraints, or large transfers.
- Public upstream requests were read-only. Publishing, permissions and upload
  workflows were tested against local fixtures, not public registries.
- A successful index probe is not equivalent to a complete native client install.
  Native clients were run only where explicitly named below.
- Exact statuses, paths, response sizes and timings are in
  [the machine-readable results](2026-11-29-registry-results.json).

## Results by registry format

| Format | Real public-upstream probe | Additional validation | Result / limit |
| --- | --- | --- | --- |
| Dart / Flutter Pub | Package metadata and 2.1.8 tarball for `plugin_platform_interface`: 200; repeat archive HIT | Existing protocol, publishing and routing integration tests | Passed selected requests; Flutter/Dart CLI not installed |
| Flutter Storage | Linux release manifest: 200 | Existing category, URL rewrite and version registry tests | Manifest passed; complete SDK download not attempted |
| npm | `is-number` metadata and 7.0.0 tarball: 200; repeat HIT | `npm install is-number@7.0.0` through Depyard; publish/proxy integration tests | Passed |
| PyPI | `/simple/six/`: 200 | Native pip download of six 1.17.0 | **Default resolver failed on wheel metadata 404**; legacy resolver passed |
| Go modules | `github.com/pkg/errors` v0.9.1 info and zip: 200; repeat zip HIT | `go mod download` through public proxy and hosted-module native test | Passed; public smoke test used `GOSUMDB=off` to isolate proxy behavior |
| Alpine APK | v3.23 main x86_64 APKINDEX: 200 | Layout, read-through cache, protected hosted content, Range/conditional request tests | Index passed; apk native client not run |
| Cargo | Sparse config and `serde` index: 200 | Local publish/download, sparse upstream template tests | Selected requests passed; cargo native client not run |
| Composer | `packages.json`: 200 | Linked metadata/index tests | Root index passed; composer native install not run |
| Conan | `/v1/ping`: 200 | Conan 1 and 2 native create/upload/remove/download against local hosted registry | Passed; public ping is not a full Conan Center dependency install |
| Conda | linux-64 current_repodata: 200 | Layout/cache tests | Index passed; conda native client not run |
| CRAN | `src/contrib/PACKAGES.gz`: 200 | Layout/cache tests | Index passed; R native install not run |
| Debian / APT | stable InRelease: 200 | Native apt-get against local fixture repository | Passed selected index and fixture workflow |
| Git LFS | No upstream configured in seeded hosted instance | Basic transfer upload/download and upstream batch-action tests | Local protocol passed; no real remote Git LFS repository tested |
| Helm | `index.yaml`: 200 | Linked chart index tests | Index passed; helm native install not run |
| Hugging Face | GPT-2 config.json: 200 | Native `snapshot_download` against local fixture; revision/CDN/pagination tests | Passed after installing missing `socksio` in test environment |
| Apache Ivy | Seeded instance is hosted, has no upstream: missing POM gives expected 404 | Shared repository layout tests | No external mirror configured; not reported as upstream success |
| Maven | commons-lang3 3.17.0 POM: 200 | Shared layout/cache/protection tests | POM passed; mvn native resolution not run |
| Nix | `nix-cache-info`: 200 | Layout/cache tests | Index passed; NAR download/build not run |
| NuGet | Service index and Newtonsoft.Json version list via advertised `/flat/`: 200 | Local push/restore wire contract and upstream service discovery tests | Selected requests passed; dotnet native restore not run |
| Docker / OCI | Root `/v2/`: 200 | Local chunked push/pull, bearer negotiation, digest verification and continuation tests | Discovery and local protocol passed; real Docker image pull not run |
| Arch / Pacman | core x86_64 database: 200 | Layout/cache tests | Index passed; pacman native client not run |
| RPM / YUM / DNF | Fedora 44 Everything x86_64 repomd.xml: 200 | Layout/cache tests | Index passed; dnf native install not run |
| RubyGems | `specs.4.8.gz`: 200 | Layout/cache tests | Index passed; bundle/gem native install not run |

## PyPI failure evidence and recommended fix

Observed client output:

```text
Collecting six==1.17.0
ERROR: HTTP error 404 while getting .../packages/six/1.17.0/six-1.17.0-py2.py3-none-any.whl.metadata
ERROR: 404 Client Error: Not Found
```

Code inspection agrees with the observed failure: the mirror records and exposes
upstream metadata availability; `handlePackageFile` sends metadata requests to
`serveMetadata`, which reads only a local metadata artifact. The proxy download
path caches the distribution without materializing its metadata sidecar.

Recommended correction: fetch and verify the upstream metadata sidecar lazily,
cache it and serve it at the rewritten URL. Alternatively, extract the wheel's
core metadata with correct digest handling. Advertise the metadata capability
only when the advertised endpoint can fulfill it. Add a regression case where
pip asks for metadata before the wheel is cached. Changing the frontend or
increasing Nginx timeouts will not fix this 404.

Temporary workaround verified with pip in the test environment:

```sh
python -m pip download six==1.17.0 \
  --index-url http://localhost:8080/r/python-packages/simple/ \
  --use-deprecated=legacy-resolver --no-deps --no-cache-dir
```

Adjust the registry URL to the actual deployment. The legacy resolver is a
temporary workaround and does not provide the default resolver's dependency
resolution guarantees. No backend fix or production configuration change was
made in this task.

## Automated checks

- `go vet ./...`: passed.
- `go test -race -count=1 -json ./...`: 196 named tests/subtests passed, three
  optional native-client cases skipped in the baseline run, zero failures.
- Optional client cases were then enabled: Conan 1, Conan 2 and Hugging Face all
  passed. The first Hugging Face run failed because `socksio` was absent from the
  test virtual environment; it passed after installing that client dependency.
- Native APT and Go hosted-module tests passed.
- `bash tests/installer_test.sh`: passed.
- Frontend production generation and typecheck: passed; browser checks are
  summarized below.

## Frontend migration

- Official `shadcn-vue@latest` CLI generated **Reka Maia**, **Neutral** and
  **Figtree** configuration, CSS and UI components. CLI commands are recorded in
  `frontend/AGENTS.md`.
- Standard Button, Badge, Card, Table, Tabs, Checkbox, Input, Select and Skeleton
  components replace custom controls and variants; application colors use
  semantic theme tokens. No application CSS rules or inline styles were added.
- Generated CSS and UI files were not hand-edited or formatted. Hash checks
  verify they remained unchanged after the final CLI operation.
- Figtree Variable is bundled with Fontsource so the actual font still renders
  when Google Fonts is unavailable. Application icons use the supported
  `@lucide/vue` package.
- Old bespoke Markdown CSS and manually styled transfer bars were removed. Daily
  transfer counts use a standard table; README content retains basic spacing.
- Mobile account links retain accessible names while hiding long labels. The
  registry form uses the standard scrollable dialog and an explicit `none`
  selection value, avoiding Reka's prohibition on empty SelectItem values.
- No deploy, release tag, main-branch push, backend behavior change or runtime
  failed-download logging feature is included.

## Browser verification

Eight browser scenarios passed on the production-generated SPA: public directory
and self-hosted Figtree, administrator sign-in/overview, registry dialog and
Select, Pub detail with Maia tab switching, Flutter tab switching, registry
settings tab switching, dark theme, and 390px mobile directory/admin layout.
There were no JavaScript runtime errors. Three expected anonymous `/auth/me`
401 responses were observed before login. Figtree was explicitly loaded while
Google Fonts requests were replaced with empty CSS to simulate unavailability.
Desktop, mobile, dark-theme and dialog screenshots were inspected internally.
