package twittermeow

import (
	"testing"

	"go.mau.fi/util/ptr"

	"go.mau.fi/mautrix-twitter/pkg/twittermeow/data/payload"
)

func TestXChatCallData(t *testing.T) {
	if c := xchatCallData(&payload.MessageEntryContents{AvCallStarted: &payload.AVCallStarted{IsAudioOnly: ptr.Ptr(true)}}); c == nil || c.State != "ringing" || c.Video {
		t.Errorf("started: %+v", c)
	}
	if c := xchatCallData(&payload.MessageEntryContents{AvCallMissed: &payload.AVCallMissed{}}); c == nil || c.State != "missed" || !c.Video {
		t.Errorf("missed: %+v", c)
	}
	if c := xchatCallData(&payload.MessageEntryContents{AvCallEnded: &payload.AVCallEnded{IsAudioOnly: ptr.Ptr(true), DurationSeconds: ptr.Ptr(int64(65))}}); c == nil || c.State != "ended" || c.DurationSec != 65 {
		t.Errorf("ended: %+v", c)
	}
	if xchatCallData(&payload.MessageEntryContents{}) != nil {
		t.Error("no call")
	}
}
