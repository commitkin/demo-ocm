# What happened to --help?

[The pflag patch](https://github.com/spf13/pflag/pull/453) first appeared in [666b603](https://github.com/spf13/pflag/commit/666b603e380566b3faf684b385848e6d9fc63004), authored October 3 and committed October 5, 2025. Its parent is be274af. The October 7 merge has the same tree as the patch (ff40d07565c686e57f51a8e41b9da6851e00759b). Searching flag.go history for the literal suffix leads to this single addition. [v1.1.0](https://github.com/spf13/pflag/releases/tag/v1.1.0) shipped November 6, 2026. [OCM #2167](https://github.com/open-component-model/ocm/pull/2167), opened November 9 and merged November 16, reported a documentation panic and empty plugin options.

The [old parser](https://github.com/open-component-model/ocm/blob/814a90abae16ff1cd6e020f506ed16622b0b73b7/api/utils/cobrautils/groups/flagusages.go#L60-L81) read through the first space after two dashes. The new help text made the resulting key `help[=true|false]` instead of `help`. Lookup returned nil. Reading the missing flag's annotations panicked at line 71.

## Hosted comparison

[Commitkin demo PR](https://github.com/commitkin/demo-pflag/pull/1) uses these producer snapshots. The trees omit .github and the diff matches upstream byte for byte.

| Source | Demo | Result |
| --- | --- | --- |
| be274af2a6d762e76dcb020967844bbcf3b3dbd4 | 0d2610f0265d1a50297c8527272c4a5e539ac6f0 | Pass |
| 6fcfbc9910e1af538fde31db820be7d1bec231e4 | 4b9eac95789111bc97c8584202c302bac88ff3b6 | Panic twice |

The [consumer](https://github.com/commitkin/demo-ocm/tree/972afb7b65d97cf610437d816e766de8f15f8aa7) contains production Go files from OCM 814a90abae16ff1cd6e020f506ed16622b0b73b7 in api/utils, api/utils/logging and api/utils/cobrautils/groups. We removed unrelated tools and an unused mergo replacement, ran go mod tidy and completed go.sum with go mod download all. This is a focused reconstruction. The production workflow uses Go 1.27.5 on Linux amd64 and the command `go test -v ./api/utils/cobrautils/groups`.

[The test](../api/utils/cobrautils/groups/flagusages_test.go) ports the setup and second spec from [the fix](https://github.com/open-component-model/ocm/blob/b0407f94bcff563b60cf2c5189d94a0b33828121/api/utils/cobrautils/groups/flagusages_test.go#L24-L50) to Go testing. The failure happens in the first render, before any parsing assertions. The [isolated Ginkgo spec](ginkgo_test.go.txt) also [reproduced locally](ginkgo.log) in parent, candidate, retry and control order. Ginkgo puts variable seeds and times in the failure text. Using Go testing with the same flags, calls and Gomega expectations gives the runner a repeatable panic trace.

See [command verification](verification.log) and [the comparison](commitkin.log). The runner builds Go module ZIPs for github.com/spf13/pflag, selects each via a fresh replacement, verifies extracted files against the ZIP, and runs go test with -mod=readonly -json -count=1. The selected version v1.0.10 identifies the replaced requirement. The artifact and installed hashes identify the actual source. SHA-256 of [72 other modules](other-modules.jsonl) matches the dependencies hash. Rows give requested path and version, resolved path and version, source checksum and go.mod checksum.

## Independent local controls

All controls ran in the workflow's pinned Go image on Linux amd64 under emulation. For the ZIP tests we used Commitkin's Go suite from 0c9b278c276def1ceb228313ce885b7ba9230d72. Compare the package hashes against the hosted candidate.

- [The exact flagusages.go diff](ocm.patch) from b0407f94bcff563b60cf2c5189d94a0b33828121 [passed](candidate-with-fix.log) with no template, Rekor, Sigstore or module changes. That file includes unrelated continuation handling. [A separate one-line adaptation](lookup.patch) of its bracket delimiter alone [also passed](lookup-only.log) on the candidate. This isolates the panic. It does not guarantee identical output formatting.
- [Released modules](releases.log) show v1.0.10 passing, v1.1.0 failing, and v1.1.0 passing with the OCM file fix. Only the target changed in the module list. [A later pflag change](https://github.com/spf13/pflag/commit/ad27a401853e78fbd8025291e61fe703cfdaea98) made the suffix depend on IsBoolFlag as well as the value type. OCM's rendering wrapper hides that method on the release. The original October patch checked only the type, so recognizing the bracket matters even with that wrapper.
- [An additional local probe](docs_test.go.txt) calls the [original printOptionGroups function](https://github.com/open-component-model/ocm/blob/814a90abae16ff1cd6e020f506ed16622b0b73b7/hack/generate-docs/cobradoc/md_docs.go#L20-L37) extracted into a test with the same flags. [The output](docs.log) shows the changed usage, the same panic via GroupedFlagUsagesWrapped, and restored options after the fix. This probe was written for the replay. We did not run make generate or the plugin suite.

## Repeat the comparison

Run from a clone of this repository using Go 1.27.5. This version uses exported producer directories in place of the runner's ZIP packaging. The two candidate commands should fail.

```sh
git clone https://github.com/commitkin/demo-pflag.git producer
mkdir original
git archive 972afb7 | tar xf - -C original
(cd original && go mod download all && go mod verify)
for stage in parent candidate retry control lookup; do
  rev=4b9eac957891
  if [ "$stage" = parent ]; then rev=0d2610f0265d; fi
  mkdir "$stage-lib"
  git -C producer archive "$rev" | tar xf - -C "$stage-lib"
  cp -R original "$stage"
  if [ "$stage" = control ]; then git apply --directory="$stage" evidence/ocm.patch; fi
  if [ "$stage" = lookup ]; then git apply --directory="$stage" evidence/lookup.patch; fi
  (
    cd "$stage"
    export GOPROXY=off GOWORK=off GOTOOLCHAIN=local
    go mod edit -replace="github.com/spf13/pflag=../$stage-lib"
    go test -v -mod=readonly -count=1 ./api/utils/cobrautils/groups
  )
done
```
