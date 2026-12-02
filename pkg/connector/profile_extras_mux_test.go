package connector

import (
	"encoding/json"
	"testing"

	"go.mau.fi/mautrix-twitter/pkg/twittermeow/data/types"
)

func TestUserExtraProfile(t *testing.T) {
	var fields map[string]any
	ep := userExtraProfile(&types.User{Description: " Hello ", Location: "Ottawa", IsBlueVerified: true})
	if err := json.Unmarshal(ep["io.most.profile"], &fields); err != nil {
		t.Fatal(err)
	}
	if fields["bio"] != "Hello" || fields["location"] != "Ottawa" || fields["verified"] != true {
		t.Fatalf("fields = %v", fields)
	}
	if userExtraProfile(&types.User{ScreenName: "bob"}) != nil {
		t.Error("a bare user should set no profile")
	}
}
