package connector

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"maunium.net/go/mautrix"
	"maunium.net/go/mautrix/bridgev2"
	"maunium.net/go/mautrix/bridgev2/database"
	"maunium.net/go/mautrix/event"
	"maunium.net/go/mautrix/id"

	"github.com/httpjamesm/matrix-tiktok/pkg/libtiktok"
)

func TestConvertMessage_ignoresPlaceholderCompanion(t *testing.T) {
	tc := &TikTokClient{}
	msg := libtiktok.Message{
		Type:           "",
		MessageSubtype: "",
		RawContentJSON: []byte(`{"hack":"1"}`),
	}
	_, err := tc.convertMessage(context.Background(), nil, nil, msg)
	if !errors.Is(err, bridgev2.ErrIgnoringRemoteEvent) {
		t.Fatalf("convertMessage: err = %v, want ErrIgnoringRemoteEvent", err)
	}
}

func TestConvertMessage_doesNotIgnoreFailedPrivateImage(t *testing.T) {
	tc := &TikTokClient{}
	msg := libtiktok.Message{
		Type:           "",
		MessageSubtype: "private_image",
		RawContentJSON: []byte(`{"hack":"1"}`),
	}
	cm, err := tc.convertMessage(context.Background(), nil, nil, msg)
	if err != nil {
		t.Fatalf("convertMessage: %v", err)
	}
	if cm == nil || len(cm.Parts) != 1 {
		t.Fatalf("expected one converted part, got %+v", cm)
	}
}

func TestConvertMessage_sharedVideoIsSentAsLink(t *testing.T) {
	// A nil apiClient: any download attempt would panic.
	tc := &TikTokClient{}
	cm, err := tc.convertMessage(context.Background(), nil, nil, libtiktok.Message{
		Type:     "video",
		Text:     "clip",
		MediaURL: "https://www.tiktok.com/@/video/123",
	})
	if err != nil {
		t.Fatalf("convertMessage: %v", err)
	}
	got := cm.Parts[0].Content
	want := `<a href="https://www.tiktok.com/@/video/123">clip</a>`
	if got.MsgType != event.MsgText || got.Body != "clip" || got.FormattedBody != want {
		t.Fatalf("got msgtype=%s body=%q html=%q", got.MsgType, got.Body, got.FormattedBody)
	}
}

// uploadOnlyIntent implements the one MatrixAPI method a cover upload needs.
type uploadOnlyIntent struct{ bridgev2.MatrixAPI }

func (uploadOnlyIntent) UploadMediaStream(_ context.Context, _ id.RoomID, _ int64, _ bool, write bridgev2.FileStreamCallback) (id.ContentURIString, *event.EncryptedFileInfo, error) {
	_, err := write(io.Discard)
	return "mxc://test/cover", nil, err
}

func TestConvertMessage_sharedPostShowsCoverWithoutHashtags(t *testing.T) {
	cdn := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "image/jpeg")
		_, _ = w.Write([]byte("jpeg"))
	}))
	defer cdn.Close()

	tc := &TikTokClient{apiClient: libtiktok.NewClient("sessionid=x", "")}
	portal := &bridgev2.Portal{Portal: &database.Portal{MXID: "!room:test"}}
	raw := []byte(`{"cover_url":{"url_list":["` + cdn.URL + `"]},"cover_width":1080,"cover_height":1920}`)

	for name, tt := range map[string]struct {
		msg              libtiktok.Message
		label, linkedURL string
	}{
		"video": {
			libtiktok.Message{Type: "video", Text: "We're locked in!! #tiktok #finals ", MediaURL: "https://www.tiktok.com/@/video/1", RawContentJSON: raw},
			"We're locked in!!", "https://www.tiktok.com/@/video/1",
		},
		"video with only hashtags": {
			libtiktok.Message{Type: "video", Text: "#fyp #día", MediaURL: "https://www.tiktok.com/@/video/1", RawContentJSON: raw},
			"Video", "https://www.tiktok.com/@/video/1",
		},
		"photo": {
			libtiktok.Message{Type: "photo", Text: "a sound #fyp", MediaURL: "https://www.tiktok.com/@/photo/2", RawContentJSON: raw},
			"a sound", "https://www.tiktok.com/@/photo/2",
		},
		"photo without caption": {
			libtiktok.Message{Type: "photo", MediaURL: "https://www.tiktok.com/@/photo/2", RawContentJSON: raw},
			"Photo", "https://www.tiktok.com/@/photo/2",
		},
	} {
		cm, err := tc.convertMessage(context.Background(), portal, uploadOnlyIntent{}, tt.msg)
		if err != nil {
			t.Fatalf("%s: convertMessage: %v", name, err)
		}
		if _, marked := cm.Parts[0].Extra[unresolvedMediaKey]; marked != (tt.msg.Type == "video") {
			t.Fatalf("%s: click to load marker = %v", name, marked)
		}
		got := cm.Parts[0].Content
		if got.MsgType != event.MsgImage || got.URL != "mxc://test/cover" || got.Body != tt.label {
			t.Fatalf("%s: msgtype=%s url=%s body=%q", name, got.MsgType, got.URL, got.Body)
		}
		if want := `<a href="` + tt.linkedURL + `">` + event.TextToHTML(tt.label) + `</a>`; got.FormattedBody != want {
			t.Fatalf("%s: html=%q, want %q", name, got.FormattedBody, want)
		}
		if got.Info.Width != 1080 || got.Info.Height != 1920 {
			t.Fatalf("%s: size %dx%d", name, got.Info.Width, got.Info.Height)
		}
	}
}

func TestApplyTikTokVideoCaption(t *testing.T) {
	content := &event.MessageEventContent{
		MsgType: event.MsgVideo,
		Body:    "video.mp4",
	}
	msg := libtiktok.Message{
		Type:     "video",
		Text:     "A < B",
		MediaURL: "https://www.tiktok.com/@user/video/123?x=1&y=2",
	}

	applyTikTokVideoCaption(content, msg)

	if content.FileName != "video.mp4" {
		t.Fatalf("FileName = %q, want original body as filename", content.FileName)
	}
	if content.Body != "A < B" {
		t.Fatalf("Body = %q, want the caption without the URL", content.Body)
	}
	if content.Format != event.FormatHTML {
		t.Fatalf("Format = %q, want HTML", content.Format)
	}
	wantHTML := `<a href="https://www.tiktok.com/@user/video/123?x=1&amp;y=2">A &lt; B</a>`
	if content.FormattedBody != wantHTML {
		t.Fatalf("FormattedBody = %q, want %q", content.FormattedBody, wantHTML)
	}
}

func TestResolveMedia_refusesMessagesWithoutAVideo(t *testing.T) {
	tc := &TikTokClient{apiClient: libtiktok.NewClient("sessionid=x", "")}
	for name, content := range map[string]string{
		"text":       `{"aweType":700,"text":"hi"}`,
		"photo post": `{"aweType":810,"itemId":"2"}`,
		"nothing":    "",
	} {
		msg := &database.Message{Metadata: &MessageMetadata{ContentJSON: content}}
		if _, err := tc.ResolveMedia(context.Background(), nil, msg, nil); !errors.Is(err, mautrix.MNotFound) {
			t.Fatalf("%s: err=%v, want not found", name, err)
		}
	}
}
