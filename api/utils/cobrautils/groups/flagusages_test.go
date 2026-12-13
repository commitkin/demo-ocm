package groups_test

import (
	"testing"

	. "github.com/onsi/gomega"
	"github.com/spf13/pflag"

	"ocm.software/ocm/api/utils/cobrautils/groups"
)

// Adapted from the Ginkgo spec "keeps bool parse semantics after rendering"
// in open-component-model/ocm#2167. Let go test report panics directly.
func TestBoolParseAfterRendering(t *testing.T) {
	g := NewWithT(t)
	fs := pflag.NewFlagSet("test", pflag.ContinueOnError)
	fs.StringP("date", "d", "", "the date to ask for (MM/DD)")
	fs.BoolP("help", "h", false, "help for check")
	groups.FlagUsagesWrapped(fs, 0)

	g.Expect(fs.Parse([]string{"-h"})).To(Succeed())
	g.Expect(fs.Lookup("help").Value.String()).To(Equal("true"))

	fs2 := pflag.NewFlagSet("test2", pflag.ContinueOnError)
	fs2.Bool("help", false, "help")
	groups.FlagUsagesWrapped(fs2, 0)
	g.Expect(fs2.Parse([]string{"--help=false"})).To(Succeed())
	g.Expect(fs2.Lookup("help").Value.String()).To(Equal("false"))
}
