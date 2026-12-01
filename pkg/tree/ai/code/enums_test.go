package code

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestChannelString(t *testing.T) {
	assert.Equal(t, "", ChannelUnknown.String())
	assert.Equal(t, "direct", ChannelDirect.String())
	assert.Equal(t, "proxy", ChannelProxy.String())
	assert.Equal(t, "", Channel(99).String())
}
