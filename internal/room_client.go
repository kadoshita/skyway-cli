package internal

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github.com/ybbus/jsonrpc/v3"
)

// Room is the top-level JSON-RPC entity of the Room API (the successor to
// Channel). The member/publication/subscription shape is identical to
// Channel — the wire rename is just Channel → Room.
type Room struct {
	Id            string         `json:"id"`
	Name          string         `json:"name"`
	Metadata      string         `json:"metadata"`
	Members       []Member       `json:"members"`
	Publications  []Publication  `json:"publications"`
	Subscriptions []Subscription `json:"subscriptions"`
}

type FindRoomParams struct {
	Id   string `json:"id,omitempty"`
	Name string `json:"name,omitempty"`
}

type FindRoomResult struct {
	Room Room `json:"room"`
}

type CreateRoomParams struct {
	Name     string `json:"name,omitempty"`
	Metadata string `json:"metadata,omitempty"`
}

type CreateRoomResult struct {
	Room Room `json:"room"`
}

type CloseRoomParams struct {
	Id string `json:"id"`
}

type RemoveMemberParams struct {
	RoomId   string `json:"roomId"`
	MemberId string `json:"memberId"`
}

// subscribeRoomEventsRequest is the JSON-RPC request body sent over the
// rtc-api WebSocket. The method name and params shape need to stay in sync
// with SkyWay's Room API reference — verify before shipping.
const subscribeRoomEventsRequest = `{
	"id":"%s",
	"jsonrpc":"2.0",
	"method":"subscribeRoomEvents",
	"params":{
		"authToken":"%s",
		"appId":"%s",
		"roomId":"%s"
	}
}`

func newRoomRPCClient(token string, url string) jsonrpc.RPCClient {
	return jsonrpc.NewClientWithOpts(url, &jsonrpc.RPCClientOpts{
		CustomHeaders: map[string]string{
			"Authorization": "Bearer " + token,
			"User-Agent":    userAgent,
		},
	})
}

// FindRoom looks up a Room by id and/or name via findRoom.
func FindRoom(id string, name string, token string, url string) (Room, error) {
	var result *FindRoomResult
	err := newRoomRPCClient(token, url).CallFor(context.Background(), &result, "findRoom", &FindRoomParams{Id: id, Name: name})
	if err != nil || result == nil {
		return Room{}, err
	}
	return result.Room, nil
}

// CreateRoom creates a new Room via createRoom.
func CreateRoom(name string, metadata string, token string, url string) (Room, error) {
	var result *CreateRoomResult
	err := newRoomRPCClient(token, url).CallFor(context.Background(), &result, "createRoom", &CreateRoomParams{Name: name, Metadata: metadata})
	if err != nil || result == nil {
		return Room{}, err
	}
	return result.Room, nil
}

// FindOrCreateRoom returns an existing Room with that name, or creates one.
func FindOrCreateRoom(name string, metadata string, token string, url string) (Room, error) {
	var result *CreateRoomResult
	err := newRoomRPCClient(token, url).CallFor(context.Background(), &result, "findOrCreateRoom", &CreateRoomParams{Name: name, Metadata: metadata})
	if err != nil || result == nil {
		return Room{}, err
	}
	return result.Room, nil
}

// CloseRoom deletes an existing Room by id. This capability does not exist in
// the legacy Channel API.
func CloseRoom(id string, token string, url string) error {
	_, err := newRoomRPCClient(token, url).Call(context.Background(), "closeRoom", &CloseRoomParams{Id: id})
	return err
}

// RemoveMember forcibly removes a member from a Room. Legacy Channel API had
// no equivalent.
func RemoveMember(roomId string, memberId string, token string, url string) error {
	_, err := newRoomRPCClient(token, url).Call(context.Background(), "removeMember", &RemoveMemberParams{RoomId: roomId, MemberId: memberId})
	return err
}

// SubscribeRoomEvents dials the rtc-api WebSocket and streams every
// Room-scoped event into handler. Blocks until SIGINT or the socket closes.
// Mirrors SubscribeEvents (channel_client.go) with the method name swapped.
func SubscribeRoomEvents(id string, name string, token string, appId string, url string, handler chan string) error {
	client, _, err := websocket.DefaultDialer.Dial(url, http.Header{"Sec-WebSocket-Protocol": []string{token}})
	if err != nil {
		return err
	}
	defer client.Close()

	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt)

	go func() {
		err := client.WriteMessage(websocket.TextMessage, []byte(fmt.Sprintf(subscribeRoomEventsRequest, uuid.New().String(), token, appId, id)))
		if err != nil {
			return
		}

		for {
			_, message, err := client.ReadMessage()
			if err != nil {
				return
			}

			handler <- string(message)
		}
	}()

	<-interrupt
	fmt.Println("shutting down...")

	err = client.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""))
	if err != nil {
		return err
	}
	return nil
}
