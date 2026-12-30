package connector

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"testing"

	"github.com/stretchr/testify/assert"

	"go.mau.fi/mautrix-telegram/pkg/gotd/tg"
)

func hashOf(parts ...[]byte) []byte {
	hasher := sha256.New()
	for _, part := range parts {
		hasher.Write(part)
	}
	return hasher.Sum(nil)
}

// The hashes must stay equal to the ones already stored in message metadata,
// otherwise every old message is converted again on its next edit.
func TestContentHash(t *testing.T) {
	ctx := context.Background()
	tc := &TelegramClient{}
	photo := &tg.MessageMediaPhoto{}
	photo.SetPhoto(&tg.Photo{ID: 1234})
	photoID := binary.BigEndian.AppendUint64(nil, 1234)
	webpage := &tg.MessageMediaWebPage{Webpage: &tg.WebPage{URL: "https://example.com/"}}

	withPhoto := &tg.Message{Message: "caption"}
	withPhoto.SetMedia(photo)
	withPage := &tg.Message{Message: "see https://example.com/"}
	withPage.SetMedia(webpage)

	assert.Equal(t, hashOf([]byte("hi")), tc.contentHash(ctx, &tg.Message{Message: "hi"}))
	assert.Equal(t, hashOf([]byte("caption"), photoID), tc.contentHash(ctx, withPhoto))
	assert.Equal(t, hashOf([]byte("see https://example.com/"), []byte("https://example.com/")), tc.contentHash(ctx, withPage))

	buttons := &tg.Message{Message: "caption", Views: 10}
	buttons.SetMedia(photo)
	buttons.SetReplyMarkup(&tg.ReplyInlineMarkup{Rows: []tg.KeyboardInlineButtonRow{{Buttons: []tg.KeyboardInlineButton{{Text: "Join (5)"}}}}})
	assert.Equal(t, tc.contentHash(ctx, withPhoto), tc.contentHash(ctx, buttons), "buttons and counters must not change the hash")
	other := &tg.Message{Message: "caption 2"}
	other.SetMedia(photo)
	assert.NotEqual(t, tc.contentHash(ctx, withPhoto), tc.contentHash(ctx, other))
}
