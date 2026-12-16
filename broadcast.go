// Copyright (c) 2022 Tulir Asokan
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at http://mozilla.org/MPL/2.0/.

package whatsmeow

import (
	"context"
	"errors"
	"fmt"

	waBinary "go.mau.fi/whatsmeow/binary"
	"go.mau.fi/whatsmeow/types"
)

func (cli *Client) getBroadcastListParticipants(ctx context.Context, jid types.JID) ([]types.JID, error) {
	return cli.getBroadcastListParticipantsWithRecipients(ctx, jid, nil)
}

// getBroadcastListParticipantsWithRecipients returns the users a broadcast message is fanned out to.
// The member list of a (business) broadcast list lives only in app state, so the caller supplies it
// through SendRequestExtra.BroadcastListRecipients. Status broadcasts ignore recipients.
func (cli *Client) getBroadcastListParticipantsWithRecipients(ctx context.Context, jid types.JID, recipients []types.JID) ([]types.JID, error) {
	var list []types.JID
	var err error
	if jid == types.StatusBroadcastJID {
		list, err = cli.getStatusBroadcastRecipients(ctx)
	} else if len(recipients) > 0 {
		list = dedupeBroadcastListRecipients(recipients)
	} else {
		return nil, ErrBroadcastListUnsupported
	}
	if err != nil {
		return nil, err
	}
	ownID := cli.getOwnID().ToNonAD()
	if ownID.IsEmpty() {
		return nil, ErrNotLoggedIn
	}
	return broadcastFanoutUsers(jid, list, ownID, cli.getOwnLID().ToNonAD()), nil
}

// broadcastFanoutUsers drops the own account from the members: broadcast lists fan out only to the
// members (like WA Business and zapo), and status adds it back exactly once, in the namespace of the
// recipients (like Baileys). Own devices in <participants> of a list, or twice (own LID plus own PN),
// get ack error 400.
func broadcastFanoutUsers(jid types.JID, list []types.JID, ownID, ownLID types.JID) []types.JID {
	self := ownID
	members := make([]types.JID, 0, len(list)+1)
	for _, participant := range list {
		if participant.User == ownID.User || (!ownLID.IsEmpty() && participant.User == ownLID.User) {
			continue
		}
		if participant.Server == types.HiddenUserServer && !ownLID.IsEmpty() {
			self = ownLID
		}
		members = append(members, participant)
	}
	if jid != types.StatusBroadcastJID {
		return members
	}
	return append(members, self)
}

// dedupeBroadcastListRecipients strips device/agent parts and removes duplicate users, keeping the input order.
func dedupeBroadcastListRecipients(recipients []types.JID) []types.JID {
	seen := make(map[types.JID]struct{}, len(recipients))
	list := make([]types.JID, 0, len(recipients))
	for _, recipient := range recipients {
		if recipient.IsEmpty() {
			continue
		}
		nonAD := recipient.ToNonAD()
		if _, ok := seen[nonAD]; ok {
			continue
		}
		seen[nonAD] = struct{}{}
		list = append(list, nonAD)
	}
	return list
}

func isHostedDevice(jid types.JID) bool {
	return jid.Server == types.HostedServer || jid.Server == types.HostedLIDServer || jid.Device == 99
}

// broadcastListParticipantHash computes the phash attribute for a broadcast list fanout:
// every fanned-out device except hosted ones, plus the sending device itself.
func broadcastListParticipantHash(allDevices []types.JID, sender types.JID) string {
	targets := make([]types.JID, 0, len(allDevices)+1)
	hasSender := false
	for _, device := range allDevices {
		if isHostedDevice(device) {
			continue
		}
		if device == sender {
			hasSender = true
		}
		targets = append(targets, device)
	}
	if !hasSender && !sender.IsEmpty() {
		targets = append(targets, sender)
	}
	return participantListHashV2(targets)
}

func (cli *Client) getStatusBroadcastRecipients(ctx context.Context) ([]types.JID, error) {
	statusPrivacyOptions, err := cli.GetStatusPrivacy(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get status privacy: %w", err)
	}
	statusPrivacy := statusPrivacyOptions[0]
	if statusPrivacy.Type == types.StatusPrivacyTypeWhitelist {
		// Whitelist mode, just return the list
		return statusPrivacy.List, nil
	}

	// Blacklist or all contacts mode. Find all contacts from database, then filter them appropriately.
	contacts, err := cli.Store.Contacts.GetAllContacts(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get contact list from db: %w", err)
	}

	blacklist := make(map[types.JID]struct{})
	if statusPrivacy.Type == types.StatusPrivacyTypeBlacklist {
		for _, jid := range statusPrivacy.List {
			blacklist[jid] = struct{}{}
		}
	}

	var contactsArray []types.JID
	for jid, contact := range contacts {
		_, isBlacklisted := blacklist[jid]
		if isBlacklisted {
			continue
		}
		// TODO should there be a better way to separate contacts and found push names in the db?
		if len(contact.FullName) > 0 {
			contactsArray = append(contactsArray, jid)
		}
	}
	return contactsArray, nil
}

var DefaultStatusPrivacy = []types.StatusPrivacy{{
	Type:      types.StatusPrivacyTypeContacts,
	IsDefault: true,
}}

// GetStatusPrivacy gets the user's status privacy settings (who to send status broadcasts to).
//
// There can be multiple different stored settings, the first one is always the default.
func (cli *Client) GetStatusPrivacy(ctx context.Context) ([]types.StatusPrivacy, error) {
	resp, err := cli.sendIQ(ctx, infoQuery{
		Namespace: "status",
		Type:      iqGet,
		To:        types.ServerJID,
		Content: []waBinary.Node{{
			Tag: "privacy",
		}},
	})
	if err != nil {
		if errors.Is(err, ErrIQNotFound) {
			return DefaultStatusPrivacy, nil
		}
		return nil, err
	}
	privacyLists := resp.GetChildByTag("privacy")
	var outputs []types.StatusPrivacy
	for _, list := range privacyLists.GetChildren() {
		if list.Tag != "list" {
			continue
		}

		ag := list.AttrGetter()
		var out types.StatusPrivacy
		out.IsDefault = ag.OptionalBool("default")
		out.Type = types.StatusPrivacyType(ag.String("type"))
		children := list.GetChildren()
		if len(children) > 0 {
			out.List = make([]types.JID, 0, len(children))
			for _, child := range children {
				jid, ok := child.Attrs["jid"].(types.JID)
				if child.Tag == "user" && ok {
					out.List = append(out.List, jid)
				}
			}
		}
		outputs = append(outputs, out)
		if out.IsDefault {
			// Move default to always be first in the list
			outputs[len(outputs)-1] = outputs[0]
			outputs[0] = out
		}
		if len(ag.Errors) > 0 {
			return nil, ag.Error()
		}
	}
	if len(outputs) == 0 {
		return DefaultStatusPrivacy, nil
	}
	return outputs, nil
}
