package events

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"testing"
)

func TestScheduledMessageRevealKeyAlphabets(t *testing.T) {
	key := bytes.Repeat([]byte{0xfb, 0xff}, 16)
	for name, tc := range map[string]struct {
		enc *base64.Encoding
		st  string
	}{
		"url, string st": {base64.URLEncoding, `"1798337507"`}, "raw url": {base64.RawURLEncoding, "1798337507"}, "std": {base64.StdEncoding, "1798337507"},
	} {
		var evt ScheduledMessageReveal
		data := `{"chat_jid":"1@lid","sender_user_jid":"1@lid","rkid":"id","rk":"` + tc.enc.EncodeToString(key) + `","st":` + tc.st + `}`
		if err := json.Unmarshal([]byte(data), &evt); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if !bytes.Equal(evt.RevealKey, key) || evt.RevealKeyID != "id" || evt.ChatJID.User != "1" || evt.ScheduledTimestamp.Unix() != 1798337507 {
			t.Fatalf("%s: %+v", name, evt)
		}
	}
}
