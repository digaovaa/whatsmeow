// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at http://mozilla.org/MPL/2.0/.

package whatsmeow

import (
	"context"
	"errors"
	"testing"

	"go.mau.fi/whatsmeow/store"
	"go.mau.fi/whatsmeow/types"
)

func TestParticipantListHashV2Vector(t *testing.T) {
	// Known-good vector for 5511:0@c.us and 5511:2@s.whatsapp.net
	got := participantListHashV2([]types.JID{
		types.NewADJID("5511", 0, 0),
		types.NewADJID("5511", 0, 2),
	})
	if got != "2:IUB8yTj/" {
		t.Fatalf("phash = %s, want 2:IUB8yTj/", got)
	}
}

func TestBroadcastListParticipantHash(t *testing.T) {
	sender := types.NewADJID("5511", 0, 2)
	recipient := types.NewADJID("5511", 0, 0)
	hosted := types.JID{User: "5522", Device: 99, Server: types.HostedServer}
	hostedDevice := types.NewADJID("5533", 0, 99)
	want := participantListHashV2([]types.JID{recipient, sender})

	// Sender not part of the fanout: it is added.
	if got := broadcastListParticipantHash([]types.JID{recipient, hosted}, sender); got != want {
		t.Fatalf("phash without sender = %s, want %s", got, want)
	}
	// Sender already in the fanout: not duplicated, hosted devices ignored.
	if got := broadcastListParticipantHash([]types.JID{hostedDevice, sender, recipient}, sender); got != want {
		t.Fatalf("phash with sender = %s, want %s", got, want)
	}
	if got := broadcastListParticipantHash(nil, sender); got != participantListHashV2([]types.JID{sender}) {
		t.Fatalf("phash of empty fanout = %s", got)
	}
}

func TestBroadcastFanoutUsersStatusOwnOnce(t *testing.T) {
	ownPN := types.NewJID("5500", types.DefaultUserServer)
	ownLID := types.NewJID("900", types.HiddenUserServer)
	lid := types.NewJID("111", types.HiddenUserServer)
	pn := types.NewJID("5511", types.DefaultUserServer)
	cases := []struct {
		name string
		in   []types.JID
		want []types.JID
	}{
		{"own LID in a LID list stays once as LID", []types.JID{lid, ownLID}, []types.JID{lid, ownLID}},
		{"own PN in a LID list becomes the own LID", []types.JID{ownPN, lid}, []types.JID{lid, ownLID}},
		{"PN list gets the own PN", []types.JID{pn}, []types.JID{pn, ownPN}},
	}
	for _, c := range cases {
		got := broadcastFanoutUsers(types.StatusBroadcastJID, c.in, ownPN, ownLID)
		if len(got) != len(c.want) {
			t.Fatalf("%s: got %v, want %v", c.name, got, c.want)
		}
		for i := range c.want {
			if got[i] != c.want[i] {
				t.Fatalf("%s: got %v, want %v", c.name, got, c.want)
			}
		}
	}
}

func TestGetBroadcastListParticipantsWithRecipients(t *testing.T) {
	own := types.NewADJID("5500", 0, 7)
	cli := &Client{Store: &store.Device{ID: &own}}
	lid := types.NewJID("111", types.HiddenUserServer)
	pn := types.NewJID("5511", types.DefaultUserServer)
	list := types.NewJID("1712345678", types.BroadcastServer)

	got, err := cli.getBroadcastListParticipantsWithRecipients(context.Background(), list, []types.JID{
		lid, {User: "111", Device: 3, Server: types.HiddenUserServer}, pn, types.NewADJID("5511", 0, 4), {},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []types.JID{lid, pn}
	if len(got) != len(want) {
		t.Fatalf("participants = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("participants = %v, want %v", got, want)
		}
	}

	got, err = cli.getBroadcastListParticipantsWithRecipients(context.Background(), list, []types.JID{own, pn})
	if err != nil || len(got) != 1 || got[0] != pn {
		t.Fatalf("own user must not be a broadcast list participant: got %v, err %v", got, err)
	}

	_, err = cli.getBroadcastListParticipantsWithRecipients(context.Background(), list, nil)
	if !errors.Is(err, ErrBroadcastListUnsupported) {
		t.Fatalf("err = %v, want ErrBroadcastListUnsupported", err)
	}
	_, err = cli.getBroadcastListParticipants(context.Background(), list)
	if !errors.Is(err, ErrBroadcastListUnsupported) {
		t.Fatalf("err = %v, want ErrBroadcastListUnsupported", err)
	}
}
