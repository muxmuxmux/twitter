package connector

import (
	"testing"

	"maunium.net/go/mautrix/event"

	"go.mau.fi/mautrix-twitter/pkg/twittermeow/data/types"
)

func TestXChatCallPart(t *testing.T) {
	part := xchatCallPart(&types.CallData{State: "ended", DurationSec: 65})
	if part.Content.Body != "Voice call ended" || part.Extra["most.call_state"] != "ended" || part.Extra["most.call_duration"] != int64(65) ||
		part.Content.BeeperActionMessage.CallType != event.BeeperActionMessageCallTypeVoice {
		t.Errorf("%+v %v", part.Content, part.Extra)
	}
	if part = xchatCallPart(&types.CallData{State: "missed", Video: true}); part.Content.Body != "Missed video call" {
		t.Errorf("%q", part.Content.Body)
	}
}
