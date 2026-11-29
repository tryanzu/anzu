package user

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// PublicRole is the only role data shown to other people.
type PublicRole struct {
	Name string `json:"name"`
}

// PublicGaming holds the gaming stats shown to other people.
type PublicGaming struct {
	Swords  int `json:"swords"`
	Tribute int `json:"tribute"`
	Shit    int `json:"shit"`
	Coins   int `json:"coins"`
	Level   int `json:"level"`
}

// PublicProfile holds the profile data shown to other people.
type PublicProfile struct {
	Country string `json:"country,omitempty"`
}

// PublicUser is the allowlisted shape used whenever a user is shown to
// someone other than that user. Add a field here only if it is safe for
// anybody, including guests, to read it.
type PublicUser struct {
	ID           primitive.ObjectID `json:"id"`
	Username     string             `json:"username"`
	UsernameSlug string             `json:"username_slug"`
	Image        string             `json:"image"`
	Description  string             `json:"description"`
	Roles        []PublicRole       `json:"roles"`
	Gaming       PublicGaming       `json:"gaming"`
	Validated    bool               `json:"validated"`
	Created      time.Time          `json:"created_at"`
	Seen         *time.Time         `json:"last_seen_at,omitempty"`
	Profile      PublicProfile      `json:"profile"`
}

// AdminUser is PublicUser plus the email. Use it only behind users:admin.
type AdminUser struct {
	PublicUser
	Email string `json:"email"`
}

// SelfRole is a role as shown to the user it belongs to.
type SelfRole struct {
	Name       string               `json:"name"`
	Categories []primitive.ObjectID `json:"categories,omitempty"`
}

// SelfBadge is a gaming badge as shown to the user it belongs to.
type SelfBadge struct {
	ID   primitive.ObjectID `json:"id"`
	Date time.Time          `json:"date"`
}

// SelfGaming holds the gaming stats shown to the user they belong to.
type SelfGaming struct {
	Swords  int         `json:"swords"`
	Tribute int         `json:"tribute"`
	Shit    int         `json:"shit"`
	Coins   int         `json:"coins"`
	Level   int         `json:"level"`
	Badges  []SelfBadge `json:"badges,omitempty"`
}

// SelfStats holds the stats shown to the user they belong to.
type SelfStats struct {
	Saw int `json:"saw,omitempty"`
}

// SelfUser is a user's own data, as GET /v1/user/my returns it, without the
// password hash and the verification code. SessionID is set only by the
// caller that serves GET /v1/user/my.
type SelfUser struct {
	ID                 primitive.ObjectID     `json:"id"`
	Username           string                 `json:"username"`
	UsernameSlug       string                 `json:"username_slug"`
	NameChanges        int                    `json:"name_changes"`
	Description        string                 `json:"description,omitempty"`
	Image              string                 `json:"image,omitempty"`
	Roles              []SelfRole             `json:"roles,omitempty"`
	Permissions        []string               `json:"permissions,omitempty"`
	Profile            map[string]interface{} `json:"profile,omitempty"`
	Gaming             SelfGaming             `json:"gaming"`
	Version            string                 `json:"version,omitempty"`
	Validated          bool                   `json:"validated"`
	Banned             bool                   `json:"banned"`
	Created            time.Time              `json:"created_at"`
	Step               int                    `json:"step"`
	Notifications      int                    `json:"notifications"`
	Email              string                 `json:"email"`
	Categories         []primitive.ObjectID   `json:"categories,omitempty"`
	Facebook           interface{}            `json:"facebook,omitempty"`
	Stats              SelfStats              `json:"stats"`
	ReferralCode       string                 `json:"ref_code"`
	SessionID          string                 `json:"session_id,omitempty"`
	Updated            time.Time              `json:"updated_at"`
	Seen               *time.Time             `json:"last_seen_at,omitempty"`
	Gamificated        time.Time              `json:"gamificated_at"`
	EmailNotifications bool                   `json:"emailNotifications"`
}

// PublicRoles builds the public role list from role names. It never
// returns nil, so the JSON always carries a list.
func PublicRoles(names ...string) []PublicRole {
	roles := make([]PublicRole, 0, len(names))
	for _, name := range names {
		roles = append(roles, PublicRole{Name: name})
	}
	return roles
}

// ProfileCountry reads the country out of a stored profile map.
func ProfileCountry(profile map[string]interface{}) string {
	if country, ok := profile["country"].(string); ok {
		return country
	}
	return ""
}

// PublicCountry picks the country to show: the top-level country that
// profile updates write, or else profile.country from older documents.
func PublicCountry(country string, profile map[string]interface{}) string {
	if country != "" {
		return country
	}
	return ProfileCountry(profile)
}

// NotificationCount reads a stored notifications counter of any numeric type.
func NotificationCount(v interface{}) int {
	switch n := v.(type) {
	case int:
		return n
	case int32:
		return int(n)
	case int64:
		return int(n)
	case float64:
		return int(n)
	}
	return 0
}

func (usr User) roleNames() []string {
	names := make([]string, 0, len(usr.Roles))
	for _, r := range usr.Roles {
		names = append(names, r.Name)
	}
	return names
}

// Public builds the view shown to other people.
func (usr User) Public() PublicUser {
	return PublicUser{
		ID:           usr.Id,
		Username:     usr.UserName,
		UsernameSlug: usr.UserNameSlug,
		Image:        usr.Image,
		Description:  usr.Description,
		Roles:        PublicRoles(usr.roleNames()...),
		Gaming: PublicGaming{
			Swords:  usr.Gaming.Swords,
			Tribute: usr.Gaming.Tribute,
			Shit:    usr.Gaming.Shit,
			Coins:   usr.Gaming.Coins,
			Level:   usr.Gaming.Level,
		},
		Validated: usr.Validated,
		Created:   usr.Created,
		Seen:      usr.Seen,
		Profile:   PublicProfile{Country: PublicCountry(usr.Country, usr.Profile)},
	}
}

// Admin builds the view used behind users:admin.
func (usr User) Admin() AdminUser {
	return AdminUser{PublicUser: usr.Public(), Email: usr.Email}
}

// Self builds the view of the user's own data.
func (usr User) Self() SelfUser {
	roles := make([]SelfRole, 0, len(usr.Roles))
	for _, r := range usr.Roles {
		roles = append(roles, SelfRole{Name: r.Name})
	}
	return SelfUser{
		ID:           usr.Id,
		Username:     usr.UserName,
		UsernameSlug: usr.UserNameSlug,
		NameChanges:  usr.NameChanges,
		Description:  usr.Description,
		Image:        usr.Image,
		Roles:        roles,
		Permissions:  usr.Permissions,
		Profile:      usr.Profile,
		Gaming: SelfGaming{
			Swords:  usr.Gaming.Swords,
			Tribute: usr.Gaming.Tribute,
			Shit:    usr.Gaming.Shit,
			Coins:   usr.Gaming.Coins,
			Level:   usr.Gaming.Level,
		},
		Version:            usr.Version,
		Validated:          usr.Validated,
		Banned:             usr.Banned,
		Created:            usr.Created,
		Step:               usr.Step,
		Notifications:      NotificationCount(usr.Notifications),
		Email:              usr.Email,
		Categories:         usr.Categories,
		Facebook:           usr.Facebook,
		Updated:            usr.Updated,
		Seen:               usr.Seen,
		EmailNotifications: usr.EmailNotifications,
	}
}
