// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at http://mozilla.org/MPL/2.0/.

package appstate

import (
	"go.mau.fi/whatsmeow/proto/waServerSync"
	"go.mau.fi/whatsmeow/proto/waSyncAction"
	"go.mau.fi/whatsmeow/types"
)

// BusinessBroadcastListVersion is the mutation version of the business_broadcast_list index.
const BusinessBroadcastListVersion = 1

// BroadcastListParticipant is a member of a business broadcast list.
// LID is required by WhatsApp, PN is optional.
type BroadcastListParticipant struct {
	LID types.JID
	PN  types.JID
}

// BuildBusinessBroadcastList builds an app state patch that creates or replaces a business broadcast list.
//
// The list ID is the user part of the list JID (<id>@broadcast). Broadcast lists are only available on
// WhatsApp Business accounts; the server rejects the patch for regular accounts.
func BuildBusinessBroadcastList(listID, name string, participants []BroadcastListParticipant, labelIDs []string) PatchInfo {
	protoParticipants := make([]*waSyncAction.BroadcastListParticipant, 0, len(participants))
	for _, participant := range participants {
		item := &waSyncAction.BroadcastListParticipant{
			LidJID: new(participant.LID.ToNonAD().String()),
		}
		if !participant.PN.IsEmpty() {
			item.PnJID = new(participant.PN.ToNonAD().String())
		}
		protoParticipants = append(protoParticipants, item)
	}
	if labelIDs == nil {
		labelIDs = []string{}
	}
	return PatchInfo{
		Type: WAPatchRegular,
		Mutations: []MutationInfo{{
			Index:   []string{IndexBusinessBroadcastList, listID},
			Version: BusinessBroadcastListVersion,
			Value: &waSyncAction.SyncActionValue{
				BusinessBroadcastListAction: &waSyncAction.BusinessBroadcastListAction{
					Participants: protoParticipants,
					ListName:     new(name),
					LabelIDs:     labelIDs,
				},
			},
		}},
	}
}

// BuildRemoveBusinessBroadcastList builds an app state patch that deletes a business broadcast list.
func BuildRemoveBusinessBroadcastList(listID string) PatchInfo {
	return PatchInfo{
		Type: WAPatchRegular,
		Mutations: []MutationInfo{{
			Index:     []string{IndexBusinessBroadcastList, listID},
			Version:   BusinessBroadcastListVersion,
			Operation: waServerSync.SyncdMutation_REMOVE,
		}},
	}
}
