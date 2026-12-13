# Open Component Model help rendering

A focused replay of [OCM #2167](https://github.com/open-component-model/ocm/pull/2167) against [pflag #453](https://github.com/spf13/pflag/pull/453).

The source comes from [OCM before the fix](https://github.com/open-component-model/ocm/tree/814a90abae16ff1cd6e020f506ed16622b0b73b7/api/utils/cobrautils/groups). Only the three packages needed for the example are included. The module graph is trimmed and go.sum is completed for offline testing.

Run `go test -v ./api/utils/cobrautils/groups`. TestBoolParseAfterRendering ports the setup and the [boolean parsing spec added by the fix](https://github.com/open-component-model/ocm/blob/b0407f94bcff563b60cf2c5189d94a0b33828121/api/utils/cobrautils/groups/flagusages_test.go#L24-L50) to standard Go testing. It calls the original renderer before parsing. This preserves the Gomega assertions while allowing Go to report a panic directly, without Ginkgo's changing seed and timestamps. The full CLI and documentation generator are outside this test.

[Read the replay evidence, controls and reproduction steps](evidence/README.md).
