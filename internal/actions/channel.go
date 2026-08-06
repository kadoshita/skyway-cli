package actions

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"

	"github.com/kadoshita/skyway-cli/internal"
)

// ChannelCreateInput is what `skyway-cli channel create` consumes.
type ChannelCreateInput struct {
	Name      string
	Metadata  string
	AppId     string
	SecretKey string
	URL       string
	Pretty    bool
}

// ChannelCreate creates a channel via the (deprecated) Channel API and prints
// the response as JSON.
func ChannelCreate(ctx context.Context, in ChannelCreateInput, out io.Writer) error {
	token, err := GenerateAdminToken(in.AppId, in.SecretKey, 3600, []string{})
	if err != nil {
		return err
	}
	channel, err := internal.CreateChannel(in.Name, in.Metadata, token, in.URL)
	if err != nil {
		return err
	}
	return WriteJSON(out, channel, in.Pretty)
}

// ChannelFindInput drives both `channel get <id>` (positional -> Id) and
// `channel find --id/--name`.
type ChannelFindInput struct {
	Id        string
	Name      string
	AppId     string
	SecretKey string
	URL       string
	Pretty    bool
}

// ChannelFind looks up a channel by id and/or name.
func ChannelFind(ctx context.Context, in ChannelFindInput, out io.Writer) error {
	token, err := GenerateAdminToken(in.AppId, in.SecretKey, 3600, []string{})
	if err != nil {
		return err
	}
	channel, err := internal.GetChannel(in.Id, in.Name, token, in.URL)
	if err != nil {
		return err
	}
	return WriteJSON(out, channel, in.Pretty)
}

// ChannelWatchInput drives `skyway-cli channel watch`.
type ChannelWatchInput struct {
	Id        string
	Name      string
	AppId     string
	SecretKey string
	URL       string
	Pretty    bool
}

// channelWatchTokenTmpl is the v2 Auth Token template used to subscribe to
// channel events on rtc-api. Extracted verbatim from cmd/channel_watch.go so
// behavior does not change.
const channelWatchTokenTmpl = `{
  "jti": "JTI_PLACEHOLDER",
  "iat": 0,
  "exp": 0,
  "version": 2,
  "scope": {
    "app": {
      "id": "APP_ID_PLACEHOLDER",
      "actions": [
        "read"
      ],
      "turn": true,
      "channels": [
        {
          "id": "%s",
          "name": "%s",
          "actions": [
            "read"
          ],
          "members": []
        }
      ]
    }
  }
}`

// ChannelWatch subscribes to channel events over WebSocket and streams each
// event as JSON to out. Blocks until the WebSocket closes or SIGINT arrives.
func ChannelWatch(ctx context.Context, in ChannelWatchInput, out io.Writer) error {
	token, err := GenerateToken(fmt.Sprintf(channelWatchTokenTmpl, in.Id, in.Name), in.AppId, in.SecretKey, 3*24*60*60, []string{})
	if err != nil {
		return err
	}

	handleEvents := make(chan string)
	go func() {
		for event := range handleEvents {
			if in.Pretty {
				var buffer bytes.Buffer
				if err := json.Indent(&buffer, []byte(event), "", "  "); err != nil {
					fmt.Fprintln(out, event)
					continue
				}
				fmt.Fprintln(out, buffer.String())
			} else {
				fmt.Fprintln(out, event)
			}
		}
	}()
	return internal.SubscribeEvents(in.Id, in.Name, token, in.AppId, in.URL, handleEvents)
}
