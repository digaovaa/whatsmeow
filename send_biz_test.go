package whatsmeow

import (
	"testing"

	"google.golang.org/protobuf/proto"

	waBinary "go.mau.fi/whatsmeow/binary"
	"go.mau.fi/whatsmeow/proto/waE2E"
)

func countBiz(nodes []waBinary.Node) (int, []waBinary.Node) {
	n := 0
	var found []waBinary.Node
	for _, node := range nodes {
		if node.Tag == "biz" {
			n++
			found = append(found, node)
		}
	}
	return n, found
}

func listMessage() *waE2E.Message {
	return &waE2E.Message{DocumentWithCaptionMessage: &waE2E.FutureProofMessage{Message: &waE2E.Message{
		ListMessage: &waE2E.ListMessage{
			Description: proto.String("x"),
			ButtonText:  proto.String("y"),
			ListType:    waE2E.ListMessage_SINGLE_SELECT.Enum(),
		},
	}}}
}

func TestGetMessageContentAddsBizForListWithoutCallerBiz(t *testing.T) {
	cli := &Client{}
	content := cli.getMessageContent(waBinary.Node{Tag: "enc"}, listMessage(), waBinary.Attrs{"type": "text"}, false, nodeExtraParams{})
	n, biz := countBiz(content)
	if n != 1 || biz[0].GetChildren()[0].Attrs["type"] != "single_select" {
		t.Fatalf("expected one generated <biz><list type=single_select/>, got %d %+v", n, biz)
	}
}

func TestGetMessageContentKeepsCallerBizForList(t *testing.T) {
	cli := &Client{}
	extra := []waBinary.Node{{Tag: "biz", Content: []waBinary.Node{{Tag: "list", Attrs: waBinary.Attrs{"type": "product_list", "v": "2"}}}}}
	content := cli.getMessageContent(waBinary.Node{Tag: "enc"}, listMessage(), waBinary.Attrs{"type": "text"}, false, nodeExtraParams{additionalNodes: &extra})
	n, biz := countBiz(content)
	if n != 1 || biz[0].GetChildren()[0].Attrs["type"] != "product_list" {
		t.Fatalf("expected only the caller <biz><list type=product_list/>, got %d %+v", n, biz)
	}
}
