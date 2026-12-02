package search

import (
	"encoding/json"
	"sort"
	"testing"
	"time"

	. "github.com/smartystreets/goconvey/convey"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func TestUserJSONKeys(t *testing.T) {
	Convey("A search index entry serializes with lowercase public keys only", t, func() {
		u := User{
			ID:       primitive.NewObjectID(),
			Username: "admin",
			Seen:     time.Now(),
			Score:    0.75,
		}
		b, err := json.Marshal(u)
		So(err, ShouldBeNil)

		var decoded map[string]interface{}
		So(json.Unmarshal(b, &decoded), ShouldBeNil)

		keys := make([]string, 0, len(decoded))
		for k := range decoded {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		So(keys, ShouldResemble, []string{"id", "last_seen_at", "score", "username"})
		So(decoded["id"], ShouldEqual, u.ID.Hex())
		So(decoded["username"], ShouldEqual, "admin")
		So(decoded["score"], ShouldEqual, 0.75)
	})
	Convey("An entry for a user never seen omits last_seen_at", t, func() {
		b, err := json.Marshal(User{ID: primitive.NewObjectID(), Username: "ghost"})
		So(err, ShouldBeNil)

		var decoded map[string]interface{}
		So(json.Unmarshal(b, &decoded), ShouldBeNil)
		_, ok := decoded["last_seen_at"]
		So(ok, ShouldBeFalse)
	})
}
