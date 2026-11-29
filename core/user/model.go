package user

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type User struct {
	Id            primitive.ObjectID     `bson:"_id,omitempty" json:"id"`
	FirstName     string                 `bson:"first_name" json:"first_name"`
	LastName      string                 `bson:"last_name" json:"last_name"`
	UserName      string                 `bson:"username" json:"username"`
	UserNameSlug  string                 `bson:"username_slug" json:"username_slug"`
	NameChanges   int                    `bson:"name_changes" json:"name_changes"`
	Password      string                 `bson:"password" json:"-"`
	Step          int                    `bson:"step,omitempty" json:"step"`
	Email         string                 `bson:"email" json:"email,omitempty"`
	Categories    []primitive.ObjectID   `bson:"categories,omitempty" json:"categories,omitempty"`
	Roles         []UserRole             `bson:"roles" json:"roles,omitempty"`
	Permissions   []string               `bson:"permissions" json:"permissions,omitempty"`
	Description   string                 `bson:"description" json:"description,omitempty"`
	Image         string                 `bson:"image" json:"image"`
	Facebook      interface{}            `bson:"facebook,omitempty" json:"facebook,omitempty"`
	Notifications interface{}            `bson:"notifications,omitempty" json:"notifications,omitempty"`
	Profile       map[string]interface{} `bson:"profile,omitempty" json:"profile,omitempty"`
	Gaming        Gaming                 `bson:"gaming,omitempty" json:"gaming,omitempty"`
	//Stats         UserStats              `bson:"stats,omitempty" json:"stats,omitempty"`
	Version          string `bson:"version,omitempty" json:"version,omitempty"`
	Validated        bool   `bson:"validated" json:"validated"`
	VerificationCode string `bson:"ver_code,omitempty" json:"-"`

	EmailNotifications bool `bson:"emailNotifications" json:"-"`

	Warnings    int        `bson:"warnings" json:"-"`
	ConfirmSent *time.Time `bson:"confirm_sent_at" json:"-"`
	Created     time.Time  `bson:"created_at" json:"created_at"`
	Updated     time.Time  `bson:"updated_at" json:"updated_at"`
	Seen        *time.Time `bson:"last_seen_at" json:"last_seen_at,omitempty"`

	Banned       bool       `bson:"banned" json:"-"`
	BannedAt     *time.Time `bson:"banned_at" json:"-"`
	BannedUntil  *time.Time `bson:"banned_until" json:"-"`
	BannedReason *string    `bson:"banned_re" json:"-"`
	BannedTimes  int        `bson:"banned_times" json:"-"`

	// Country is the top-level country written by profile updates. It is
	// read for the views only: json-hidden, omitempty so inserts write none.
	Country string `bson:"country,omitempty" json:"-"`
}

type UserRole struct {
	Name string `bson:"name" json:"name"`
}

func (usr User) HasRole(roles ...string) bool {
	for _, role := range usr.Roles {
		for _, validRole := range roles {
			if validRole == role.Name {
				return true
			}
		}
	}
	return false
}

type Gaming struct {
	Swords  int `bson:"swords" json:"swords"`
	Tribute int `bson:"tribute" json:"tribute"`
	Shit    int `bson:"shit" json:"shit"`
	Coins   int `bson:"coins" json:"coins"`
	Level   int `bson:"level" json:"level"`
}

type Users []User

type UsersSet struct {
	List  Users `json:"list"`
	Count int   `json:"count"`
}

func (list Users) Map() map[primitive.ObjectID]User {
	m := make(map[primitive.ObjectID]User, len(list))
	for _, item := range list {
		m[item.Id] = item
	}

	return m
}

func (list Users) UpdateCache(d deps) (err error) {
	for _, u := range list {
		err = d.LedisDB().Set([]byte("user:"+u.Id.Hex()+":names"), []byte(u.UserName))
		if err != nil {
			return
		}
	}
	return
}

type recoveryToken struct {
	ID      primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID  primitive.ObjectID `bson:"user_id" json:"user_id"`
	Token   string             `bson:"token" json:"token"`
	Used    bool               `bson:"used" json:"used"`
	Created time.Time          `bson:"created_at" json:"created_at"`
	Updated time.Time          `bson:"updated_at" json:"updated_at"`
}

type status string

const (
	ACTIVE   status = "active"
	PENDING  status = "pending"
	REJECTED status = "rejected"
	REVOKED  status = "revoked"
)

// Ban represents a ban sent by a user.
type Ban struct {
	ID        primitive.ObjectID  `bson:"_id,omitempty" json:"id,omitempty"`
	UserID    primitive.ObjectID  `bson:"user_id" json:"user_id"`
	RelatedTo string              `bson:"related_to" json:"related_to"`
	RelatedID *primitive.ObjectID `bson:"related_id,omitempty" json:"related_id,omitempty"`
	Content   string              `bson:"content" json:"content"`
	Status    status              `bson:"status" json:"status"`
	Reason    string              `bson:"reason" json:"reason"`
	Created   time.Time           `bson:"created_at" json:"created_at"`
	Updated   time.Time           `bson:"updated_at" json:"updated_at"`
	Until     time.Time           `bson:"until" json:"until"`
	Deleted   *time.Time          `bson:"deleted_at,omitempty" json:"-"`
}
