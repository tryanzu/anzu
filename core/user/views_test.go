package user_test

import (
	"encoding/json"
	"sort"
	"strings"
	"testing"
	"time"

	. "github.com/smartystreets/goconvey/convey"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"golang.org/x/crypto/bcrypt"

	"github.com/tryanzu/core/board/legacy/model"
	coreuser "github.com/tryanzu/core/core/user"
	"github.com/tryanzu/core/modules/user"
)

const (
	fixtureEmail    = "private.fixture.mail@example.test"
	fixtureCode     = "VERCODEx9q2Zt7"
	fixtureFirst    = "Fixturefirstname"
	fixtureLast     = "Fixturelastname"
	fixtureFacebook = "fb-777000111222"
	fixtureFbEmail  = "facebook.fixture.mail@example.test"
	fixtureGoogle   = "google-888000333444"
	fixtureRef      = "REFabc"
	fixturePerm     = "fixture:permission"
	fixtureCountry  = "MX"
)

// viewer is what every stored user struct offers.
type viewer interface {
	Public() coreuser.PublicUser
	Self() coreuser.SelfUser
	Admin() coreuser.AdminUser
}

type fixture struct {
	name string
	// hasEmail is false for stored structs that carry no email field.
	hasEmail bool
	// hasSeen is false for stored structs that carry no last_seen_at field.
	hasSeen bool
	seen    viewer
	unseen  viewer
}

var publicKeys = []string{
	"id", "username", "username_slug", "image", "description", "roles",
	"gaming", "validated", "created_at", "last_seen_at", "profile",
}

var forbiddenPublicKeys = []string{
	"email", "password", "ver_code", "facebook", "google", "permissions",
	"notifications", "first_name", "last_name", "step", "ref_code", "session_id",
}

func fixtures(hash string) []fixture {
	id := primitive.NewObjectID()
	cat := primitive.NewObjectID()
	created := time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC)
	seen := time.Date(2021, 6, 7, 8, 9, 10, 0, time.UTC)
	profile := func() map[string]interface{} {
		return map[string]interface{}{
			"country": fixtureCountry,
			"bio":     "fixture bio",
			"email":   fixtureEmail,
			"google":  map[string]interface{}{"id": fixtureGoogle},
		}
	}
	facebook := func() interface{} {
		return map[string]interface{}{"id": fixtureFacebook, "email": fixtureFbEmail}
	}
	modRoles := []user.UserRole{{Name: "user", Categories: []primitive.ObjectID{cat}}, {Name: "administrator"}}
	modGaming := user.UserGaming{Swords: 11, Tribute: 12, Shit: 13, Coins: 14, Level: 15,
		Badges: []user.UserBadge{{Id: primitive.NewObjectID(), Date: created}}}

	coreUser := func(s *time.Time) coreuser.User {
		return coreuser.User{
			Id: id, FirstName: fixtureFirst, LastName: fixtureLast, UserName: "fixtureuser",
			UserNameSlug: "fixtureuser-slug", NameChanges: 2, Password: hash, Step: 3,
			Email: fixtureEmail, Categories: []primitive.ObjectID{cat},
			Roles:       []coreuser.UserRole{{Name: "user"}, {Name: "administrator"}},
			Permissions: []string{fixturePerm}, Description: "fixture description",
			Image: "https://img.example.test/a.png", Facebook: facebook(), Notifications: 9,
			Profile: profile(), Gaming: coreuser.Gaming{Swords: 11, Tribute: 12, Shit: 13, Coins: 14, Level: 15},
			Version: "v1", Validated: true, VerificationCode: fixtureCode, EmailNotifications: true,
			Warnings: 1, ConfirmSent: &created, Created: created, Updated: created, Seen: s,
			Banned: true, BannedAt: &created, BannedUntil: &created, BannedTimes: 1,
		}
	}
	modUser := func() user.User {
		return user.User{
			Id: id, UserName: "fixtureuser", UserNameSlug: "fixtureuser-slug", NameChanges: 2,
			Description: "fixture description", Image: "https://img.example.test/a.png",
			Roles: modRoles, Permissions: []string{fixturePerm}, Profile: profile(),
			Gaming: modGaming, Version: "v1", Validated: true, Banned: true, Created: created,
		}
	}
	modPrivate := func(s *time.Time) user.UserPrivate {
		return user.UserPrivate{
			User: modUser(), Password: hash, Step: 3, Notifications: 9, Email: fixtureEmail,
			Categories: []primitive.ObjectID{cat}, Facebook: facebook(), Stats: user.UserStats{Saw: 4},
			ReferralCode: fixtureRef, VerificationCode: fixtureCode, SessionId: "fixture-session",
			Duplicates: []primitive.ObjectID{cat}, ConfirmationSent: &created, Updated: created,
			Seen: s, Gamificated: created, EmailNotifications: true,
		}
	}
	modSimple := func(s *time.Time) user.UserSimple {
		return user.UserSimple{
			Id: id, Roles: modRoles, UserName: "fixtureuser", UserNameSlug: "fixtureuser-slug",
			Gaming: modGaming, Image: "https://img.example.test/a.png", Description: "fixture description",
			Country: fixtureCountry, OriginId: "origin-1", BattlenetId: "bnet-1", SteamId: "steam-1",
			Validated: true, Created: created, Seen: s,
		}
	}
	modBasic := func(s *time.Time) user.UserBasic {
		return user.UserBasic{
			Id: id, UserName: "fixtureuser", UserNameSlug: "fixtureuser-slug", Roles: modRoles,
			Image: "https://img.example.test/a.png", Description: "fixture description",
			Email: fixtureEmail, Facebook: facebook(), Gaming: modGaming, Country: fixtureCountry,
			OriginId: "origin-1", BattlenetId: "bnet-1", SteamId: "steam-1", Validated: true,
			Banned: true, Created: created, Updated: created, Seen: s,
		}
	}
	legacyUser := func(s *time.Time) model.User {
		return model.User{
			Id: id, FirstName: fixtureFirst, LastName: fixtureLast, UserName: "fixtureuser",
			UserNameSlug: "fixtureuser-slug", NameChanges: 2, Password: hash, Step: 3,
			Email: fixtureEmail, Categories: []primitive.ObjectID{cat},
			Roles:       []model.UserRole{{Name: "user", Categories: []primitive.ObjectID{cat}}, {Name: "administrator"}},
			Permissions: []string{fixturePerm}, Description: "fixture description",
			Image: "https://img.example.test/a.png", Facebook: facebook(), Notifications: 9,
			Profile: profile(), Gaming: model.UserGaming{Swords: 11, Tribute: 12, Shit: 13, Coins: 14, Level: 15},
			Stats: model.UserStats{Saw: 4}, Version: "v1", Validated: true, Seen: s,
			Created: created, Updated: created,
		}
	}

	return []fixture{
		{"core/user.User", true, true, coreUser(&seen), coreUser(nil)},
		{"modules/user.UserPrivate", true, true, modPrivate(&seen), modPrivate(nil)},
		{"modules/user.User", false, false, modUser(), modUser()},
		{"modules/user.UserSimple", false, true, modSimple(&seen), modSimple(nil)},
		{"modules/user.UserBasic", true, true, modBasic(&seen), modBasic(nil)},
		{"board/legacy/model.User", true, true, legacyUser(&seen), legacyUser(nil)},
	}
}

func encode(v interface{}) (string, map[string]interface{}) {
	b, err := json.Marshal(v)
	So(err, ShouldBeNil)
	decoded := map[string]interface{}{}
	So(json.Unmarshal(b, &decoded), ShouldBeNil)
	return string(b), decoded
}

func keysOf(m map[string]interface{}) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func without(list []string, drop string) []string {
	out := []string{}
	for _, k := range list {
		if k != drop {
			out = append(out, k)
		}
	}
	return out
}

// hasKeyAnywhere reports whether key is a map key at any depth of v.
func hasKeyAnywhere(v interface{}, key string) bool {
	switch t := v.(type) {
	case map[string]interface{}:
		for k, inner := range t {
			if k == key || hasKeyAnywhere(inner, key) {
				return true
			}
		}
	case []interface{}:
		for _, inner := range t {
			if hasKeyAnywhere(inner, key) {
				return true
			}
		}
	}
	return false
}

func TestUserViews(t *testing.T) {
	raw, err := bcrypt.GenerateFromPassword([]byte("fixture-password"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	hash := string(raw)
	secrets := []string{fixtureEmail, hash, fixtureCode}

	for _, f := range fixtures(hash) {
		f := f
		Convey("Views built from "+f.name, t, func() {
			Convey("PublicUser has exactly the allowlisted keys", func() {
				_, decoded := encode(f.seen.Public())
				expected := append([]string{}, publicKeys...)
				if !f.hasSeen {
					expected = without(expected, "last_seen_at")
				}
				sort.Strings(expected)
				So(keysOf(decoded), ShouldResemble, expected)

				profile, ok := decoded["profile"].(map[string]interface{})
				So(ok, ShouldBeTrue)
				So(keysOf(profile), ShouldResemble, []string{"country"})
				So(profile["country"], ShouldEqual, fixtureCountry)

				roles, ok := decoded["roles"].([]interface{})
				So(ok, ShouldBeTrue)
				So(len(roles), ShouldEqual, 2)
				for _, r := range roles {
					So(keysOf(r.(map[string]interface{})), ShouldResemble, []string{"name"})
				}

				gaming, ok := decoded["gaming"].(map[string]interface{})
				So(ok, ShouldBeTrue)
				So(keysOf(gaming), ShouldResemble, []string{"coins", "level", "shit", "swords", "tribute"})
				So(decoded["username_slug"], ShouldEqual, "fixtureuser-slug")
			})

			Convey("PublicUser carries no private key and no secret value", func() {
				text, decoded := encode(f.seen.Public())
				for _, key := range forbiddenPublicKeys {
					So(hasKeyAnywhere(decoded, key), ShouldBeFalse)
				}
				for _, value := range append(secrets, fixtureFacebook, fixtureFbEmail, fixtureGoogle, fixturePerm, fixtureFirst, fixtureLast, fixtureRef) {
					So(text, ShouldNotContainSubstring, value)
				}
			})

			Convey("PublicUser omits last_seen_at when never seen", func() {
				_, decoded := encode(f.unseen.Public())
				_, present := decoded["last_seen_at"]
				So(present, ShouldBeFalse)
			})

			Convey("SelfUser and AdminUser keep the email and no secret", func() {
				for _, v := range []interface{}{f.seen.Self(), f.seen.Admin()} {
					text, decoded := encode(v)
					if f.hasEmail {
						So(decoded["email"], ShouldEqual, fixtureEmail)
					}
					So(hasKeyAnywhere(decoded, "password"), ShouldBeFalse)
					So(hasKeyAnywhere(decoded, "ver_code"), ShouldBeFalse)
					So(text, ShouldNotContainSubstring, hash)
					So(text, ShouldNotContainSubstring, fixtureCode)
				}
			})

			Convey("AdminUser is PublicUser plus email", func() {
				_, decoded := encode(f.seen.Admin())
				expected := append([]string{"email"}, publicKeys...)
				if !f.hasSeen {
					expected = without(expected, "last_seen_at")
				}
				sort.Strings(expected)
				So(keysOf(decoded), ShouldResemble, expected)
			})

			Convey("SelfUser has no session_id unless its caller sets one", func() {
				self := f.seen.Self()
				_, decoded := encode(self)
				_, present := decoded["session_id"]
				So(present, ShouldBeFalse)

				self.SessionID = "caller-session"
				_, decoded = encode(self)
				So(decoded["session_id"], ShouldEqual, "caller-session")
			})
		})
	}

	Convey("SelfUser from UserPrivate keeps what GET /v1/user/my returned, minus password and ver_code", t, func() {
		var private user.UserPrivate
		for _, f := range fixtures(hash) {
			if p, ok := f.seen.(user.UserPrivate); ok {
				private = p
			}
		}
		_, before := encode(private)
		self := private.Self()
		self.SessionID = private.SessionId
		_, after := encode(self)

		// The stored struct no longer writes email and facebook to JSON, but
		// GET /v1/user/my returned them, so SelfUser must still carry them.
		So(before, ShouldNotContainKey, "email")
		So(before, ShouldNotContainKey, "facebook")
		So(before, ShouldNotContainKey, "profile")
		before["email"] = fixtureEmail
		before["profile"] = map[string]interface{}{
			"country": fixtureCountry, "bio": "fixture bio", "email": fixtureEmail,
			"google": map[string]interface{}{"id": fixtureGoogle},
		}
		before["facebook"] = map[string]interface{}{"id": fixtureFacebook, "email": fixtureFbEmail}
		delete(before, "ver_code")
		delete(before, "password")
		for key, value := range before {
			So(after, ShouldContainKey, key)
			So(after[key], ShouldResemble, value)
		}
		So(strings.Join(without(keysOf(after), "username_slug"), ","), ShouldEqual, strings.Join(keysOf(before), ","))
	})
}

func TestStoredUsersHideSecrets(t *testing.T) {
	raw, err := bcrypt.GenerateFromPassword([]byte("fixture-password"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	hash := string(raw)
	hidden := []string{"email", "password", "ver_code", "facebook", "google", "profile"}

	for _, f := range fixtures(hash) {
		f := f
		Convey("Marshaling "+f.name+" directly writes no secret", t, func() {
			text, decoded := encode(f.seen)
			for _, key := range hidden {
				So(decoded, ShouldNotContainKey, key)
			}
			for key, value := range decoded {
				So(key+"="+toString(value), ShouldNotEqual, key+"="+fixtureEmail)
			}
			for _, value := range []string{hash, fixtureCode, fixtureEmail, fixtureFacebook, fixtureFbEmail, fixtureGoogle} {
				So(text, ShouldNotContainSubstring, value)
			}
		})
	}

	Convey("The bson mapping of the stored structs is unchanged", t, func() {
		for _, f := range fixtures(hash) {
			raw, err := bson.Marshal(f.seen)
			So(err, ShouldBeNil)
			var doc bson.M
			So(bson.Unmarshal(raw, &doc), ShouldBeNil)
			if f.hasEmail {
				So(f.name+"="+toString(doc["email"]), ShouldEqual, f.name+"="+fixtureEmail)
				So(doc, ShouldContainKey, "facebook")
			}
			switch f.name {
			case "core/user.User", "modules/user.UserPrivate", "board/legacy/model.User":
				So(f.name+"="+toString(doc["password"]), ShouldEqual, f.name+"="+hash)
			}
			if f.name == "modules/user.UserPrivate" || f.name == "core/user.User" {
				So(doc["ver_code"], ShouldEqual, fixtureCode)
			}
		}
	})
}

func toString(v interface{}) string {
	s, _ := v.(string)
	return s
}

// decodeAll decodes one stored users document into every stored struct.
func decodeAll(doc bson.M) map[string]viewer {
	raw, err := bson.Marshal(doc)
	So(err, ShouldBeNil)
	var (
		core    coreuser.User
		mod     user.User
		private user.UserPrivate
		simple  user.UserSimple
		basic   user.UserBasic
		legacy  model.User
	)
	for _, target := range []interface{}{&core, &mod, &private, &simple, &basic, &legacy} {
		So(bson.Unmarshal(raw, target), ShouldBeNil)
	}
	return map[string]viewer{
		"core/user.User":           core,
		"modules/user.User":        mod,
		"modules/user.UserPrivate": private,
		"modules/user.UserSimple":  simple,
		"modules/user.UserBasic":   basic,
		"board/legacy/model.User":  legacy,
	}
}

func TestPublicUserCountry(t *testing.T) {
	Convey("PublicUser shows the country profile updates write", t, func() {
		Convey("the top-level country wins over a conflicting profile.country", func() {
			doc := bson.M{
				"_id": primitive.NewObjectID(), "username": "fixtureuser",
				"country": "BR", "profile": bson.M{"country": fixtureCountry},
			}
			for name, v := range decodeAll(doc) {
				So(name+"="+v.Public().Profile.Country, ShouldEqual, name+"=BR")
			}
		})

		Convey("profile.country is used for documents without a top-level country", func() {
			doc := bson.M{
				"_id": primitive.NewObjectID(), "username": "fixtureuser",
				"profile": bson.M{"country": fixtureCountry},
			}
			for name, v := range decodeAll(doc) {
				if name == "modules/user.UserSimple" || name == "modules/user.UserBasic" {
					// These structs read only the top-level country.
					continue
				}
				So(name+"="+v.Public().Profile.Country, ShouldEqual, name+"="+fixtureCountry)
			}
		})

		Convey("the top-level country never reaches a direct serialization", func() {
			doc := bson.M{"_id": primitive.NewObjectID(), "username": "fixtureuser", "country": "BR"}
			for name, v := range decodeAll(doc) {
				if name == "modules/user.UserSimple" || name == "modules/user.UserBasic" {
					// These structs already wrote country to JSON before this change.
					continue
				}
				_, decoded := encode(v)
				So(name+":"+strings.Join(keysOf(decoded), ","), ShouldNotContainSubstring, "country")
			}
		})
	})
}
