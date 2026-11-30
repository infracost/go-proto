package code

import (
	"testing"

	"github.com/infracost/go-proto/pkg/tree/resource"
	"github.com/infracost/go-proto/pkg/tree/value"
	"github.com/stretchr/testify/assert"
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
