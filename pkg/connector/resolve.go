package connector

import (
	"context"
	"encoding/json"
	"encoding/json/jsontext"
	"errors"
	"fmt"

	"maunium.net/go/mautrix"
	"maunium.net/go/mautrix/bridgev2"
	"maunium.net/go/mautrix/bridgev2/database"
	"maunium.net/go/mautrix/event"

	"github.com/httpjamesm/matrix-tiktok/pkg/libtiktok"
)

// unresolvedMediaKey makes Beeper draw "Click to load" over a message and call
// ResolveMedia when it is pressed.
const unresolvedMediaKey = "com.beeper.unresolved_media"

var _ bridgev2.MediaResolvingNetworkAPI = (*TikTokClient)(nil)

// ResolveMedia downloads a shared video and replaces its cover image with it,
// keeping the linked caption. The post is read from the stored message, so the
// marker the client sends back is ignored.
func (tc *TikTokClient) ResolveMedia(
	ctx context.Context,
	portal *bridgev2.Portal,
	msg *database.Message,
	_ jsontext.Value,
) (*bridgev2.ResolvedMedia, error) {
	meta, ok := msg.Metadata.(*MessageMetadata)
	if !ok {
		return nil, mautrix.MNotFound.WithMessage("This message has no video to load")
	}
	msgType, title, link := libtiktok.ParseContentJSON(ctx, []byte(meta.ContentJSON))
	if msgType != "video" || link == "" {
		return nil, mautrix.MNotFound.WithMessage("This message has no video to load")
	}
	var post struct {
		Width  int `json:"cover_width"`
		Height int `json:"cover_height"`
	}
	// Dimensions only shape the player; a payload without them still plays.
	_ = json.Unmarshal([]byte(meta.ContentJSON), &post)

	data, mime, err := tc.apiClient.DownloadVideo(ctx, link)
	if errors.Is(err, libtiktok.ErrVideoUnavailable) {
		return nil, mautrix.MNotFound.WithMessage("TikTok no longer serves this video")
	} else if err != nil {
		return nil, fmt.Errorf("download TikTok video: %w", err)
	}

	content := &event.MessageEventContent{
		MsgType: event.MsgVideo,
		Body:    "tiktok.mp4",
		Info: &event.FileInfo{
			MimeType: mime,
			Size:     len(data),
			Width:    post.Width,
			Height:   post.Height,
		},
	}
	content.URL, content.File, err = portal.Bridge.Bot.UploadMedia(ctx, portal.MXID, data, "tiktok.mp4", mime)
	if err != nil {
		return nil, fmt.Errorf("upload video to Matrix: %w", err)
	}
	applyTikTokVideoCaption(content, libtiktok.Message{Type: msgType, Text: stripHashtags(title), MediaURL: link})

	return &bridgev2.ResolvedMedia{
		Edit: &bridgev2.ConvertedEditPart{
			Part:    msg,
			Type:    event.EventMessage,
			Content: content,
			// Loading the video is not an edit the sender made.
			TopLevelExtra: map[string]any{"com.beeper.dont_render_edited": true},
		},
	}, nil
}
