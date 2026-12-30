package connector

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"go.mau.fi/mautrix-telegram/pkg/connector/ids"
)

func TestDirectMediaFilterMatchReason(t *testing.T) {
	filter := DirectMediaFilterConfig{
		Enabled:           true,
		Channels:          true,
		GroupsOverMembers: 100,
		Always:            []string{"channel:5"},
		Never:             []string{"channel:6"},
	}
	channel := &PortalMetadata{}
	small := &PortalMetadata{IsSuperGroup: true, ParticipantsCount: 100}
	big := &PortalMetadata{IsSuperGroup: true, ParticipantsCount: 101}
	unknown := &PortalMetadata{IsSuperGroup: true}

	assert.Equal(t, "channel", filter.MatchReason(ids.PeerTypeChannel, 1, channel))
	assert.Equal(t, "group over member limit", filter.MatchReason(ids.PeerTypeChannel, 1, big))
	assert.Empty(t, filter.MatchReason(ids.PeerTypeChannel, 1, small))
	assert.Empty(t, filter.MatchReason(ids.PeerTypeChannel, 1, unknown))
	assert.Equal(t, "always list", filter.MatchReason(ids.PeerTypeChannel, 5, small))
	assert.Empty(t, filter.MatchReason(ids.PeerTypeChannel, 6, channel))
	assert.Empty(t, filter.MatchReason(ids.PeerTypeUser, 1, channel))
	assert.Empty(t, filter.MatchReason(ids.PeerTypeChat, 1, big))

	only := DirectMediaFilterConfig{Enabled: true, GroupsOverMembers: -1, Always: []string{"channel:5"}}
	assert.Empty(t, only.MatchReason(ids.PeerTypeChannel, 1, channel))
	assert.Empty(t, only.MatchReason(ids.PeerTypeChannel, 1, big))
	assert.Equal(t, "always list", only.MatchReason(ids.PeerTypeChannel, 5, channel))
}
