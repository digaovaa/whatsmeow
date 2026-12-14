// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at http://mozilla.org/MPL/2.0/.

package appstate

import (
	"bytes"
	"context"
	"testing"

	"google.golang.org/protobuf/proto"

	"go.mau.fi/whatsmeow/proto/waServerSync"
	"go.mau.fi/whatsmeow/store"
	"go.mau.fi/whatsmeow/types"
	waLog "go.mau.fi/whatsmeow/util/log"
)

type fakeAppStateKeys struct {
	store.AppStateSyncKeyStore
	keyID []byte
	key   store.AppStateSyncKey
}

func (f *fakeAppStateKeys) GetAppStateSyncKey(_ context.Context, id []byte) (*store.AppStateSyncKey, error) {
	if bytes.Equal(id, f.keyID) {
		return &f.key, nil
	}
	return nil, nil
}

type fakeAppState struct {
	store.AppStateStore
}

func (fakeAppState) GetAppStateMutationMAC(context.Context, string, []byte) ([]byte, error) {
	return nil, nil
}

func newTestProcessor() (*Processor, []byte) {
	keyID := []byte{0, 0, 0, 1}
	keys := &fakeAppStateKeys{keyID: keyID, key: store.AppStateSyncKey{Data: bytes.Repeat([]byte{7}, 32)}}
	return NewProcessor(&store.Device{AppStateKeys: keys, AppState: fakeAppState{}}, waLog.Noop), keyID
}

func encodeAndDecode(t *testing.T, patch PatchInfo) []Mutation {
	t.Helper()
	proc, keyID := newTestProcessor()
	ctx := context.Background()
	encoded, err := proc.EncodePatch(ctx, keyID, HashState{}, patch)
	if err != nil {
		t.Fatalf("EncodePatch: %v", err)
	}
	var syncdPatch waServerSync.SyncdPatch
	if err = proto.Unmarshal(encoded, &syncdPatch); err != nil {
		t.Fatalf("unmarshal patch: %v", err)
	}
	var out patchOutput
	if err = proc.decodeMutations(ctx, syncdPatch.GetMutations(), &out, true, 1, nil); err != nil {
		t.Fatalf("decodeMutations: %v", err)
	}
	return out.Mutations
}

func TestBuildBusinessBroadcastList(t *testing.T) {
	lid := types.NewJID("123456789012345", types.HiddenUserServer)
	pn := types.NewADJID("5511999999999", 0, 3)
	patch := BuildBusinessBroadcastList("1712345678", "Clientes", []BroadcastListParticipant{
		{LID: lid, PN: pn},
		{LID: types.NewJID("987", types.HiddenUserServer)},
	}, nil)
	if patch.Type != WAPatchRegular {
		t.Fatalf("patch type = %s, want regular", patch.Type)
	}
	mutations := encodeAndDecode(t, patch)
	if len(mutations) != 1 {
		t.Fatalf("got %d mutations", len(mutations))
	}
	mut := mutations[0]
	if mut.Operation != waServerSync.SyncdMutation_SET {
		t.Fatalf("operation = %s, want SET", mut.Operation)
	}
	if len(mut.Index) != 2 || mut.Index[0] != "business_broadcast_list" || mut.Index[1] != "1712345678" {
		t.Fatalf("index = %v", mut.Index)
	}
	if mut.Version != 1 {
		t.Fatalf("version = %d, want 1", mut.Version)
	}
	action := mut.Action.GetBusinessBroadcastListAction()
	if action.GetListName() != "Clientes" {
		t.Fatalf("listName = %q", action.GetListName())
	}
	if action.LabelIDs == nil && len(action.GetLabelIDs()) != 0 {
		t.Fatalf("labelIDs = %v", action.GetLabelIDs())
	}
	parts := action.GetParticipants()
	if len(parts) != 2 {
		t.Fatalf("participants = %d", len(parts))
	}
	if parts[0].GetLidJID() != "123456789012345@lid" || parts[0].GetPnJID() != "5511999999999@s.whatsapp.net" {
		t.Fatalf("participant 0 = %s / %s", parts[0].GetLidJID(), parts[0].GetPnJID())
	}
	if parts[1].PnJID != nil {
		t.Fatalf("participant 1 should have no pnJID, got %q", parts[1].GetPnJID())
	}
	if mut.Action.GetTimestamp() == 0 {
		t.Fatal("timestamp not set")
	}
}

func TestBuildRemoveBusinessBroadcastList(t *testing.T) {
	mutations := encodeAndDecode(t, BuildRemoveBusinessBroadcastList("1712345678"))
	if len(mutations) != 1 {
		t.Fatalf("got %d mutations", len(mutations))
	}
	mut := mutations[0]
	if mut.Operation != waServerSync.SyncdMutation_REMOVE {
		t.Fatalf("operation = %s, want REMOVE", mut.Operation)
	}
	if len(mut.Index) != 2 || mut.Index[0] != IndexBusinessBroadcastList || mut.Index[1] != "1712345678" {
		t.Fatalf("index = %v", mut.Index)
	}
	if mut.Version != 1 {
		t.Fatalf("version = %d, want 1", mut.Version)
	}
	if mut.Action != nil {
		t.Fatalf("REMOVE should carry no value, got %v", mut.Action)
	}
}

func TestEncodePatchSetWithoutValueFails(t *testing.T) {
	proc, keyID := newTestProcessor()
	_, err := proc.EncodePatch(context.Background(), keyID, HashState{}, PatchInfo{
		Type:      WAPatchRegular,
		Mutations: []MutationInfo{{Index: []string{"x"}, Version: 1}},
	})
	if err == nil {
		t.Fatal("expected error for SET mutation without value")
	}
}
