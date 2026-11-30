package tree

import (
	"github.com/infracost/go-proto/pkg/providers"
	"github.com/infracost/go-proto/pkg/tree/ai/code"
	"github.com/infracost/proto/gen/go/infracost/provider"
	prototree "github.com/infracost/proto/gen/go/infracost/tree"
)

// CallSitesFromProto returns the LLM call sites in a proto tree, as
// code.Code.CallSites does. It decodes only the tree's AI section, so it is
// cheap to call on any tree, and returns nil for a tree without one.
func CallSitesFromProto(p *prototree.Tree) ([]code.CallSite, error) {
	key := providers.FromProto(provider.Provider_PROVIDER_AI)
	aiSection := p.GetProviders()[key]
	if aiSection == nil {
		return nil, nil
	}
	t, err := FromProto(&prototree.Tree{
		Providers: map[string]*prototree.Provider{key: aiSection},
	})
	if err != nil {
		return nil, err
	}
	return t.AI.Code.CallSites(), nil
}
