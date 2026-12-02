package realtime

import (
	"encoding/json"
	"sort"
	"testing"
	"time"

	. "github.com/smartystreets/goconvey/convey"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func paramKeys(t *testing.T, content string) []string {
	var decoded struct {
		Event  string                 `json:"event"`
		Params map[string]interface{} `json:"params"`
	}
	if err := json.Unmarshal([]byte(content), &decoded); err != nil {
		t.Fatalf("cannot decode %q: %v", content, err)
	}
	keys := make([]string, 0, len(decoded.Params))
	for k := range decoded.Params {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func TestSafeChatFields(t *testing.T) {
	safe := []string{"at", "avatar", "from", "id", "msg", "userId"}

	Convey("A live chat message keeps only the six safe fields", t, func() {
		params := safeChatParams(map[string]interface{}{
			"id":       primitive.NewObjectID(),
			"msg":      "hola",
			"userId":   primitive.NewObjectID(),
			"from":     "admin",
			"avatar":   "https://example.com/a.png",
			"at":       time.Now(),
			"email":    "leak@example.com",
			"ver_code": "secret-code",
		})
		content := SocketEvent{Event: "message", Params: params}.encode()
		So(paramKeys(t, content), ShouldResemble, safe)
		So(content, ShouldNotContainSubstring, "leak@example.com")
		So(content, ShouldNotContainSubstring, "secret-code")
	})

	Convey("A client-supplied star message drops extra and nested fields", t, func() {
		raw := `{"id":"5f0000000000000000000000","msg":{"email":"leak@example.com"},"userId":"u","from":"f","avatar":"a","at":"2026-01-01T00:00:00Z","email":"leak@example.com","ver_code":"secret-code"}`
		var msg map[string]interface{}
		So(json.Unmarshal([]byte(raw), &msg), ShouldBeNil)
		content := SocketEvent{Event: "star", Params: safeChatParams(msg)}.encode()
		So(paramKeys(t, content), ShouldResemble, []string{"at", "avatar", "from", "id", "userId"})
		So(content, ShouldNotContainSubstring, "leak@example.com")
		So(content, ShouldNotContainSubstring, "secret-code")
	})

	Convey("A stored envelope is re-encoded with only the safe fields", t, func() {
		stored := `{"event":"message","params":{"id":"i","msg":"m","userId":"u","from":"f","avatar":"a","at":"2026-01-01T00:00:00Z","email":"leak@example.com","password":"$2a$hash"}}`
		content, ok := safeChatContent(stored)
		So(ok, ShouldBeTrue)
		So(paramKeys(t, content), ShouldResemble, safe)
		So(content, ShouldContainSubstring, `"event":"message"`)
		So(content, ShouldNotContainSubstring, "leak@example.com")
		So(content, ShouldNotContainSubstring, "$2a$hash")
	})

	Convey("An undecodable stored envelope is not written", t, func() {
		_, ok := safeChatContent("not json")
		So(ok, ShouldBeFalse)
	})
}
