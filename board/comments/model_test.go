package comments

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	. "github.com/smartystreets/goconvey/convey"
	"go.mongodb.org/mongo-driver/bson/primitive"

	"github.com/tryanzu/core/core/user"
)

func TestWithAuthors(t *testing.T) {
	Convey("Comment authors are attached in the public user shape", t, func() {
		authorID := primitive.NewObjectID()
		author := user.User{
			Id:                 authorID,
			FirstName:          "Fixturefirst",
			LastName:           "Fixturelast",
			UserName:           "fixture",
			UserNameSlug:       "fixture",
			Password:           "$2a$10$fixturehashfixturehashfixturehash",
			Email:              "private.fixture@example.test",
			Image:              "https://example.test/a.png",
			Facebook:           map[string]interface{}{"id": "fb-1", "email": "fb@example.test"},
			Notifications:      7,
			Permissions:        []string{"fixture:perm"},
			VerificationCode:   "VERCODEfixture",
			EmailNotifications: true,
			Created:            time.Now(),
		}
		list := Comments{
			{Id: primitive.NewObjectID(), UserId: authorID, Content: "hello"},
			{Id: primitive.NewObjectID(), UserId: primitive.NewObjectID(), Content: "orphan", User: author},
		}

		out := list.withAuthors(user.Users{author})

		So(out[0].User, ShouldResemble, author.Public())
		So(out[1].User, ShouldBeNil)
		So(list[0].User, ShouldBeNil)
		So(list[1].User, ShouldResemble, author)

		raw, err := json.Marshal(out)
		So(err, ShouldBeNil)

		var decoded []map[string]interface{}
		So(json.Unmarshal(raw, &decoded), ShouldBeNil)
		got := decoded[0]["author"].(map[string]interface{})
		So(got["username"], ShouldEqual, "fixture")
		So(got["image"], ShouldEqual, "https://example.test/a.png")
		for _, key := range []string{"email", "facebook", "google", "password", "ver_code", "permissions", "notifications", "first_name", "last_name"} {
			So(got, ShouldNotContainKey, key)
		}
		for _, value := range []string{"private.fixture@example.test", "fixturehash", "VERCODEfixture", "Fixturefirst", "fb@example.test"} {
			So(strings.Contains(string(raw), value), ShouldBeFalse)
		}
		So(decoded[1], ShouldNotContainKey, "author")
	})
}
