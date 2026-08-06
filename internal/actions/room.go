package actions

import (
	"context"
	"fmt"
	"io"

	"github.com/kadoshita/skyway-cli/internal"
)

// RoomCreateInput drives `skyway-cli room create`.
type RoomCreateInput struct {
	Name      string
	Metadata  string
	AppId     string
	SecretKey string
	URL       string
	Pretty    bool
}

// RoomCreate calls createRoom and prints the resulting Room as JSON.
func RoomCreate(ctx context.Context, in RoomCreateInput, out io.Writer) error {
	token, err := GenerateAdminToken(in.AppId, in.SecretKey, 3600, []string{})
	if err != nil {
		return err
	}
	room, err := internal.CreateRoom(in.Name, in.Metadata, token, in.URL)
	if err != nil {
		return err
	}
	return WriteJSON(out, room, in.Pretty)
}

// RoomFindInput drives both `room find --id/--name` and `room get <id>`.
type RoomFindInput struct {
	Id        string
	Name      string
	AppId     string
	SecretKey string
	URL       string
	Pretty    bool
}

// RoomFind calls findRoom.
func RoomFind(ctx context.Context, in RoomFindInput, out io.Writer) error {
	token, err := GenerateAdminToken(in.AppId, in.SecretKey, 3600, []string{})
	if err != nil {
		return err
	}
	room, err := internal.FindRoom(in.Id, in.Name, token, in.URL)
	if err != nil {
		return err
	}
	return WriteJSON(out, room, in.Pretty)
}

// RoomUpsertInput drives `skyway-cli room upsert` (findOrCreateRoom).
type RoomUpsertInput struct {
	Name      string
	Metadata  string
	AppId     string
	SecretKey string
	URL       string
	Pretty    bool
}

// RoomUpsert calls findOrCreateRoom — returns an existing Room by name or
// creates one if it does not yet exist.
func RoomUpsert(ctx context.Context, in RoomUpsertInput, out io.Writer) error {
	if in.Name == "" {
		return fmt.Errorf("--name is required for room upsert")
	}
	token, err := GenerateAdminToken(in.AppId, in.SecretKey, 3600, []string{})
	if err != nil {
		return err
	}
	room, err := internal.FindOrCreateRoom(in.Name, in.Metadata, token, in.URL)
	if err != nil {
		return err
	}
	return WriteJSON(out, room, in.Pretty)
}

// RoomCloseInput drives `skyway-cli room close`.
type RoomCloseInput struct {
	Id        string
	AppId     string
	SecretKey string
	URL       string
}

// RoomClose calls closeRoom. No response body is expected — success is
// reported as a short OK line on out.
func RoomClose(ctx context.Context, in RoomCloseInput, out io.Writer) error {
	if in.Id == "" {
		return fmt.Errorf("--id is required for room close")
	}
	token, err := GenerateAdminToken(in.AppId, in.SecretKey, 3600, []string{})
	if err != nil {
		return err
	}
	if err := internal.CloseRoom(in.Id, token, in.URL); err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, "Room closed:", in.Id)
	return err
}

// RoomMemberRemoveInput drives `skyway-cli room member remove`.
type RoomMemberRemoveInput struct {
	RoomId    string
	MemberId  string
	AppId     string
	SecretKey string
	URL       string
}

// RoomMemberRemove calls removeMember.
func RoomMemberRemove(ctx context.Context, in RoomMemberRemoveInput, out io.Writer) error {
	if in.RoomId == "" || in.MemberId == "" {
		return fmt.Errorf("--room-id and --member-id are required")
	}
	token, err := GenerateAdminToken(in.AppId, in.SecretKey, 3600, []string{})
	if err != nil {
		return err
	}
	if err := internal.RemoveMember(in.RoomId, in.MemberId, token, in.URL); err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "Member removed: room=%s member=%s\n", in.RoomId, in.MemberId)
	return err
}
