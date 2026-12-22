package whatsmeow

import (
	"context"
	"testing"

	waBinary "go.mau.fi/whatsmeow/binary"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	waLog "go.mau.fi/whatsmeow/util/log"
)

func TestHandleMexNotificationDispatchesCappingUpdate(t *testing.T) {
	cli := &Client{Log: waLog.Noop}
	var got *events.NewChatMessageCappingUpdate
	cli.AddEventHandler(func(evt any) {
		if c, ok := evt.(*events.NewChatMessageCappingUpdate); ok {
			got = c
		}
	})
	payload := []byte(`{"data":{"xwa2_notify_new_chat_messages_capping_info_update":{"total_quota":250,"used_quota":12,"cycle_start_timestamp":"1766000000","cycle_end_timestamp":"1768592000","server_sent_timestamp":"1766300000","ote_status":"ELIGIBLE","mv_status":"NOT_ACTIVE","capping_status":"FIRST_WARNING"}}}`)
	node := &waBinary.Node{
		Tag:   "notification",
		Attrs: waBinary.Attrs{"type": "mex", "t": "1766300001"},
		Content: []waBinary.Node{{
			Tag:     "update",
			Attrs:   waBinary.Attrs{"op_name": "MessageCappingInfoNotification"},
			Content: payload,
		}},
	}
	cli.handleMexNotification(context.Background(), node)
	if got == nil {
		t.Fatal("capping update event was not dispatched")
	}
	if got.UsedQuota != 12 || got.TotalQuota != 250 || got.CappingStatus != types.NewChatMessageCappingStatusFirstWarning {
		t.Fatalf("unexpected capping payload: %+v", got.NewChatMessageCappingInfo)
	}
	if got.Mex.OpName != "MessageCappingInfoNotification" || got.CycleEndTimestamp.Unix() != 1768592000 {
		t.Fatalf("unexpected mex metadata or cycle end: %+v", got)
	}
}
