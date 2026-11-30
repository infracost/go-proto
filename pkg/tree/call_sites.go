package tree

import (
	"github.com/infracost/go-proto/pkg/tree/ai/code"
	prototree "github.com/infracost/proto/gen/go/infracost/tree"
)

// treeProviderAI is the tree tag of Tree.AI.
const treeProviderAI = "ai"

// LLMCallSitesFromProto returns the LLM call sites in a proto tree, as
// code.Code.CallSites does. It decodes only the tree's AI section, so it is
// cheap to call on any tree, and returns nil for a tree without one.
func LLMCallSitesFromProto(p *prototree.Tree) ([]code.CallSite, error) {
	aiSection, ok := p.GetProviders()[treeProviderAI]
	if !ok {
		return nil, nil
	}
	t, err := FromProto(&prototree.Tree{
		Providers: map[string]*prototree.Provider{treeProviderAI: aiSection},
	})
	if err != nil {
		return nil, err
	}
	return t.AI.Code.CallSites(), nil
}
