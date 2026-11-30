package tree

import (
	"testing"

	"github.com/infracost/go-proto/pkg/address"
	"github.com/infracost/go-proto/pkg/flag"
	"github.com/infracost/go-proto/pkg/tree/ai"
	"github.com/infracost/go-proto/pkg/tree/ai/code"
	"github.com/infracost/go-proto/pkg/tree/resource"
	"github.com/infracost/go-proto/pkg/tree/value"
	"github.com/infracost/proto/gen/go/infracost/parser"
	prototree "github.com/infracost/proto/gen/go/infracost/tree"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// modelCall returns a ModelCall with the definition a parser gives it: an
// address and the call's source range.
func modelCall(t *testing.T, id, addr, file string, line int64) code.ModelCall {
	t.Helper()
	a, err := address.Parse(addr)
	require.NoError(t, err)
	return code.ModelCall{
		Resource: resource.Resource{
			ID: id,
			Definition: resource.Definition{
				ResourceType: "model_call",
				Address:      a,
				SourceRange:  &parser.SourceRange{Filename: file, StartLine: line, EndLine: line},
			},
		},
	}
}

func TestCallSitesFromProto(t *testing.T) {
	direct := modelCall(t, "call-direct", `model_call["app/main.py"]["Service.run"]["messages.create"][0]`, "app/main.py", 40)
	direct.SDK = value.New("anthropic", 0, "", nil)
	direct.Operation = value.New("messages.create", 0, "", nil)
	direct.ModelID = value.New("claude-sonnet-4-5", 0, "", &parser.SourceRange{Filename: "app/main.py", StartLine: 41, EndLine: 41})
	direct.ModelSource = value.New("literal", 0, "", nil)
	direct.ClientID = value.New("client-direct", 0, "", nil)

	// Before direct in the same file, to check the sort.
	proxied := modelCall(t, "call-proxy", `model_call["app/main.py"]["<module>"]["chat.completions.create"][0]`, "app/main.py", 12)
	proxied.SDK = value.New("openai", 0, "", nil)
	proxied.Operation = value.New("chat.completions.create", 0, "", nil)
	// Set in another file.
	proxied.ModelID = value.New("gpt-4o-mini", flag.EnvVar, "", &parser.SourceRange{Filename: "app/.env", StartLine: 3, EndLine: 3})
	proxied.ModelSource = value.New("env:OPENAI_MODEL", 0, "", nil)
	proxied.ClientID = value.New("client-proxy", 0, "", nil)

	// An env var set nowhere: unresolved, though its source still names it.
	unresolvedEnv := modelCall(t, "call-env", `model_call["app/jobs.py"]["<module>"]["messages.create"][0]`, "app/jobs.py", 7)
	unresolvedEnv.ModelID = value.New("", flag.EnvVar|flag.Synthetic, "", nil)
	unresolvedEnv.ModelSource = value.New("env:CHAT_MODEL", 0, "", nil)
	unresolvedEnv.ModelExpression = value.New(`os.environ["CHAT_MODEL"]`, 0, "", nil)
	unresolvedEnv.ClientID = value.New("client-direct", 0, "", nil)

	// No client found: provider and channel unknown.
	unresolvedNoClient := modelCall(t, "call-noclient", `model_call["lib/llm.py"]["ask"]["invoke_model"][0]`, "lib/llm.py", 3)
	unresolvedNoClient.ModelID = value.New("", flag.Synthetic, "", nil)
	unresolvedNoClient.ModelSource = value.New("unresolved", 0, "", nil)
	unresolvedNoClient.ModelExpression = value.New("settings.model", 0, "", nil)

	// A proxy named only in Gateway, by a parser that predates Provider.
	legacy := modelCall(t, "call-legacy", `model_call["app/legacy.py"]["<module>"]["chat.completions.create"][0]`, "app/legacy.py", 1)
	legacy.ModelID = value.New("anthropic/claude-3.5-sonnet", 0, "", nil)
	legacy.ModelSource = value.New("literal", 0, "", nil)
	legacy.ClientID = value.New("client-legacy", 0, "", nil)

	original := &Tree{
		AI: ai.AI{Code: code.Code{
			Clients: []code.Client{
				{
					Resource: resource.Resource{ID: "client-direct"},
					Channel:  value.New(code.ChannelDirect, 0, "", nil),
					Provider: value.New("anthropic", 0, "", nil),
				},
				{
					Resource: resource.Resource{ID: "client-proxy"},
					Channel:  value.New(code.ChannelProxy, 0, "", nil),
					Provider: value.New("openrouter", 0, "", nil),
				},
				{
					Resource: resource.Resource{ID: "client-legacy"},
					Channel:  value.New(code.ChannelProxy, 0, "", nil),
					Gateway:  value.New("litellm", 0, "", nil),
				},
			},
			ModelCalls: []code.ModelCall{direct, proxied, unresolvedEnv, unresolvedNoClient, legacy},
		}},
	}

	p, err := original.ToProto()
	require.NoError(t, err)

	sites, err := CallSitesFromProto(p)
	require.NoError(t, err)

	assert.Equal(t, []code.CallSite{
		{
			Address:         `model_call["app/jobs.py"]["<module>"]["messages.create"][0]`,
			Filename:        "app/jobs.py",
			StartLine:       7,
			Provider:        "anthropic",
			Channel:         code.ChannelDirect,
			ModelSource:     "env:CHAT_MODEL",
			ModelExpression: `os.environ["CHAT_MODEL"]`,
			// The flags say unresolved, whatever the source says.
			Resolved: false,
		},
		{
			Address:   `model_call["app/legacy.py"]["<module>"]["chat.completions.create"][0]`,
			Filename:  "app/legacy.py",
			StartLine: 1,
			// From Gateway: PostProcess fills Provider from it on decode.
			Provider:    "litellm",
			Channel:     code.ChannelProxy,
			Model:       "anthropic/claude-3.5-sonnet",
			ModelSource: "literal",
			Resolved:    true,
		},
		{
			Address:        `model_call["app/main.py"]["<module>"]["chat.completions.create"][0]`,
			Filename:       "app/main.py",
			StartLine:      12,
			SDK:            "openai",
			Operation:      "chat.completions.create",
			Provider:       "openrouter",
			Channel:        code.ChannelProxy,
			Model:          "gpt-4o-mini",
			ModelFilename:  "app/.env",
			ModelStartLine: 3,
			ModelSource:    "env:OPENAI_MODEL",
			Resolved:       true,
		},
		{
			Address:        `model_call["app/main.py"]["Service.run"]["messages.create"][0]`,
			Filename:       "app/main.py",
			StartLine:      40,
			SDK:            "anthropic",
			Operation:      "messages.create",
			Provider:       "anthropic",
			Channel:        code.ChannelDirect,
			Model:          "claude-sonnet-4-5",
			ModelFilename:  "app/main.py",
			ModelStartLine: 41,
			ModelSource:    "literal",
			Resolved:       true,
		},
		{
			Address:         `model_call["lib/llm.py"]["ask"]["invoke_model"][0]`,
			Filename:        "lib/llm.py",
			StartLine:       3,
			ModelSource:     "unresolved",
			ModelExpression: "settings.model",
			Resolved:        false,
		},
	}, sites)
}

func TestCallSitesFromProto_NoAISection(t *testing.T) {
	sites, err := CallSitesFromProto(&prototree.Tree{
		Providers: map[string]*prototree.Provider{"aws": {}},
	})
	require.NoError(t, err)
	assert.Nil(t, sites)

	sites, err = CallSitesFromProto(nil)
	require.NoError(t, err)
	assert.Nil(t, sites)

	// A tree built in Go code can hold a nil section.
	sites, err = CallSitesFromProto(&prototree.Tree{
		Providers: map[string]*prototree.Provider{"ai": nil},
	})
	require.NoError(t, err)
	assert.Nil(t, sites)
}
