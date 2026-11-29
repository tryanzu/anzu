package model

import (
	"encoding/json"
	"sort"
	"testing"
	"time"

	. "github.com/smartystreets/goconvey/convey"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func feedAuthorKeys(post FeedPost) (map[string]interface{}, []string) {
	raw, err := json.Marshal(map[string]interface{}{"feed": []FeedPost{post}})
	So(err, ShouldBeNil)
	var decoded struct {
		Feed []map[string]interface{} `json:"feed"`
	}
	So(json.Unmarshal(raw, &decoded), ShouldBeNil)
	So(decoded.Feed, ShouldHaveLength, 1)
	author, ok := decoded.Feed[0]["author"].(map[string]interface{})
	if !ok {
		return nil, nil
	}
	keys := make([]string, 0, len(author))
	for k := range author {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return author, keys
}

func TestFeedPostAuthorIsPublic(t *testing.T) {
	seen := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)
	stored := User{
		Id:            primitive.NewObjectID(),
		FirstName:     "Fixture",
		LastName:      "Person",
		UserName:      "fixture",
		UserNameSlug:  "fixture",
		NameChanges:   2,
		Password:      "$2a$10$fixturehashfixturehashfixturehashfixturehashfixtu",
		Step:          1,
		Email:         "fixture@example.test",
		Categories:    []primitive.ObjectID{primitive.NewObjectID()},
		Roles:         []UserRole{{Name: "user"}},
		Permissions:   []string{"users:admin"},
		Description:   "about me",
		Image:         "https://example.test/avatar.png",
		Facebook:      map[string]interface{}{"id": "fb-1", "email": "fb@example.test"},
		Notifications: 7,
		Profile:       map[string]interface{}{"step": 1, "country": "MX", "ver_code": "fixture-code"},
		Gaming:        UserGaming{Swords: 3, Level: 2},
		Validated:     true,
		Seen:          &seen,
		Created:       seen.Add(-time.Hour),
	}

	Convey("A feed post author is serialized as a PublicUser", t, func() {
		author := stored.Public()
		_, keys := feedAuthorKeys(FeedPost{Id: primitive.NewObjectID(), UserId: stored.Id, Author: &author})

		So(keys, ShouldResemble, []string{
			"created_at", "description", "gaming", "id", "image", "last_seen_at",
			"profile", "roles", "username", "username_slug", "validated",
		})
	})

	Convey("A feed post author keeps name, avatar and last-seen time", t, func() {
		author := stored.Public()
		got, _ := feedAuthorKeys(FeedPost{Id: primitive.NewObjectID(), UserId: stored.Id, Author: &author})

		So(got["username"], ShouldEqual, "fixture")
		So(got["image"], ShouldEqual, "https://example.test/avatar.png")
		So(got["last_seen_at"], ShouldEqual, seen.Format(time.RFC3339))
	})

	Convey("A feed post author carries no private or legacy field", t, func() {
		author := stored.Public()
		raw, err := json.Marshal(FeedPost{Id: primitive.NewObjectID(), UserId: stored.Id, Author: &author})
		So(err, ShouldBeNil)
		body := string(raw)

		for _, key := range []string{`"email"`, `"password"`, `"ver_code"`, `"facebook"`, `"step"`} {
			So(body, ShouldNotContainSubstring, key)
		}
		So(body, ShouldNotContainSubstring, stored.Password)
		So(body, ShouldNotContainSubstring, "fixture-code")
	})

	Convey("A feed post whose author was not found has no author key", t, func() {
		got, _ := feedAuthorKeys(FeedPost{Id: primitive.NewObjectID()})

		So(got, ShouldBeNil)
	})
}
