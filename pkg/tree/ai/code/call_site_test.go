package code

import (
	"testing"

	"github.com/infracost/go-proto/pkg/address"
	"github.com/infracost/go-proto/pkg/flag"
	"github.com/infracost/go-proto/pkg/tree/resource"
	"github.com/infracost/go-proto/pkg/tree/value"
	"github.com/infracost/proto/gen/go/infracost/parser"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCallSites_WithoutPostProcess(t *testing.T) {
	// CallSites joins by ClientID itself, and falls back to Gateway, so a
	// Code that was never post-processed gives the same answer.
	c := Code{
		Clients: []Client{{
			Resource: resource.Resource{ID: "client-1"},
			Channel:  value.New(ChannelProxy, 0, "", nil),
			Gateway:  value.New("bedrock", 0, "", nil),
		}},
		ModelCalls: []ModelCall{{
			Resource: resource.Resource{ID: "call-1"},
			ModelID:  value.New("amazon.nova-lite-v1:0", 0, "", nil),
			ClientID: value.New("client-1", 0, "", nil),
		}},
	}

	assert.Equal(t, []CallSite{{
		Provider: "bedrock",
		Channel:  ChannelProxy,
		Model:    "amazon.nova-lite-v1:0",
		Resolved: true,
	}}, c.CallSites())
	assert.Nil(t, (&Code{}).CallSites())
}

func TestCallSites_Resolved(t *testing.T) {
	expr := &parser.SourceRange{Filename: "app/chat.py", StartLine: 7, EndLine: 7}
	c := Code{ModelCalls: []ModelCall{
		// Not set: the call passes no model.
		{
			Resource:        resource.Resource{ID: "not-set"},
			ModelID:         value.New("", 0, "", nil),
			ModelExpression: value.New("", 0, "", nil),
		},
		// Unknown, with a value the parser couldn't stand behind and no source
		// of its own: the expression gives the location.
		{
			Resource:        resource.Resource{ID: "unknown"},
			ModelID:         value.New("gpt-4o", flag.Synthetic, "", nil),
			ModelExpression: value.New("settings.model", 0, "", expr),
		},
		// Resolved with no source of its own: the expression doesn't stand in.
		{
			Resource:        resource.Resource{ID: "resolved"},
			ModelID:         value.New("gpt-4o", 0, "", nil),
			ModelExpression: value.New(`"gpt-4o"`, 0, "", expr),
		},
	}}

	sites := c.CallSites()
	require.Len(t, sites, 3)
	byExpr := map[string]CallSite{}
	for _, s := range sites {
		byExpr[s.ModelExpression] = s
	}

	notSet := byExpr[""]
	assert.False(t, notSet.Resolved)
	assert.Empty(t, notSet.Model)

	unknown := byExpr["settings.model"]
	assert.False(t, unknown.Resolved)
	assert.Empty(t, unknown.Model, "Model is set only when Resolved")
	assert.Equal(t, "app/chat.py", unknown.ModelFilename)
	assert.Equal(t, int64(7), unknown.ModelStartLine)

	resolved := byExpr[`"gpt-4o"`]
	assert.True(t, resolved.Resolved)
	assert.Equal(t, "gpt-4o", resolved.Model)
	assert.Empty(t, resolved.ModelFilename)
}

func TestCallSites_GatewayOnlyForProxies(t *testing.T) {
	c := Code{
		Clients: []Client{{
			Resource: resource.Resource{ID: "client-1"},
			Channel:  value.New(ChannelDirect, 0, "", nil),
			Gateway:  value.New("litellm", 0, "", nil),
		}},
		ModelCalls: []ModelCall{{
			Resource: resource.Resource{ID: "call-1"},
			ClientID: value.New("client-1", 0, "", nil),
		}},
	}

	// As PostProcess, which copies Gateway into Provider for proxies only.
	sites := c.CallSites()
	require.Len(t, sites, 1)
	assert.Empty(t, sites[0].Provider)
	assert.Equal(t, ChannelDirect, sites[0].Channel)
}

func TestCallSites_Sort(t *testing.T) {
	call := func(t *testing.T, addr string, src *parser.SourceRange) ModelCall {
		t.Helper()
		a, err := address.Parse(addr)
		require.NoError(t, err)
		return ModelCall{Resource: resource.Resource{
			ID:         addr,
			Definition: resource.Definition{Address: a, SourceRange: src},
		}}
	}
	line := &parser.SourceRange{Filename: "app/a.py", StartLine: 3, EndLine: 3}
	second := `model_call["app/a.py"]["<module>"]["messages.create"][1]`
	first := `model_call["app/a.py"]["<module>"]["messages.create"][0]`
	noSource := `model_call["app/z.py"]["<module>"]["messages.create"][0]`

	c := Code{ModelCalls: []ModelCall{
		call(t, second, line),
		call(t, first, line),
		call(t, noSource, nil),
	}}

	var got []string
	for _, s := range c.CallSites() {
		got = append(got, s.Address)
	}
	// A call with no source range sorts first; two calls on one line sort by
	// address.
	assert.Equal(t, []string{noSource, first, second}, got)
}
