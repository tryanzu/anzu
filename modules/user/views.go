package user

import (
	coreuser "github.com/tryanzu/core/core/user"
)

func roleNames(roles []UserRole) []string {
	names := make([]string, 0, len(roles))
	for _, r := range roles {
		names = append(names, r.Name)
	}
	return names
}

func selfRoles(roles []UserRole) []coreuser.SelfRole {
	list := make([]coreuser.SelfRole, 0, len(roles))
	for _, r := range roles {
		list = append(list, coreuser.SelfRole{Name: r.Name, Categories: r.Categories})
	}
	return list
}

func (g UserGaming) public() coreuser.PublicGaming {
	return coreuser.PublicGaming{
		Swords:  g.Swords,
		Tribute: g.Tribute,
		Shit:    g.Shit,
		Coins:   g.Coins,
		Level:   g.Level,
	}
}

func (g UserGaming) self() coreuser.SelfGaming {
	badges := make([]coreuser.SelfBadge, 0, len(g.Badges))
	for _, b := range g.Badges {
		badges = append(badges, coreuser.SelfBadge{ID: b.Id, Date: b.Date})
	}
	return coreuser.SelfGaming{
		Swords:  g.Swords,
		Tribute: g.Tribute,
		Shit:    g.Shit,
		Coins:   g.Coins,
		Level:   g.Level,
		Badges:  badges,
	}
}

// Public builds the view shown to other people. User carries no
// last_seen_at, so the view has none.
func (u User) Public() coreuser.PublicUser {
	return coreuser.PublicUser{
		ID:           u.Id,
		Username:     u.UserName,
		UsernameSlug: u.UserNameSlug,
		Image:        u.Image,
		Description:  u.Description,
		Roles:        coreuser.PublicRoles(roleNames(u.Roles)...),
		Gaming:       u.Gaming.public(),
		Validated:    u.Validated,
		Created:      u.Created,
		Profile:      coreuser.PublicProfile{Country: coreuser.PublicCountry(u.Country, u.Profile)},
	}
}

// Admin builds the view used behind users:admin. User carries no email.
func (u User) Admin() coreuser.AdminUser {
	return coreuser.AdminUser{PublicUser: u.Public()}
}

// Self builds the view of the user's own data from the fields User carries.
func (u User) Self() coreuser.SelfUser {
	return coreuser.SelfUser{
		ID:           u.Id,
		Username:     u.UserName,
		UsernameSlug: u.UserNameSlug,
		NameChanges:  u.NameChanges,
		Description:  u.Description,
		Image:        u.Image,
		Roles:        selfRoles(u.Roles),
		Permissions:  u.Permissions,
		Profile:      u.Profile,
		Gaming:       u.Gaming.self(),
		Version:      u.Version,
		Validated:    u.Validated,
		Banned:       u.Banned,
		Created:      u.Created,
	}
}

// Public builds the view shown to other people.
func (u UserPrivate) Public() coreuser.PublicUser {
	view := u.User.Public()
	view.Seen = u.Seen
	return view
}

// Admin builds the view used behind users:admin.
func (u UserPrivate) Admin() coreuser.AdminUser {
	return coreuser.AdminUser{PublicUser: u.Public(), Email: u.Email}
}

// Self builds the view of the user's own data: what GET /v1/user/my
// returned, without the password hash and the verification code.
// SessionID is left empty for the caller to set.
func (u UserPrivate) Self() coreuser.SelfUser {
	view := u.User.Self()
	view.Step = u.Step
	view.Notifications = u.Notifications
	view.Email = u.Email
	view.Categories = u.Categories
	view.Facebook = u.Facebook
	view.Stats = coreuser.SelfStats{Saw: u.Stats.Saw}
	view.ReferralCode = u.ReferralCode
	view.Updated = u.Updated
	view.Seen = u.Seen
	view.Gamificated = u.Gamificated
	view.EmailNotifications = u.EmailNotifications
	return view
}

// Public builds the view shown to other people.
func (u UserSimple) Public() coreuser.PublicUser {
	return coreuser.PublicUser{
		ID:           u.Id,
		Username:     u.UserName,
		UsernameSlug: u.UserNameSlug,
		Image:        u.Image,
		Description:  u.Description,
		Roles:        coreuser.PublicRoles(roleNames(u.Roles)...),
		Gaming:       u.Gaming.public(),
		Validated:    u.Validated,
		Created:      u.Created,
		Seen:         u.Seen,
		Profile:      coreuser.PublicProfile{Country: u.Country},
	}
}

// Admin builds the view used behind users:admin. UserSimple carries no email.
func (u UserSimple) Admin() coreuser.AdminUser {
	return coreuser.AdminUser{PublicUser: u.Public()}
}

// Self builds the view of the user's own data from the fields UserSimple carries.
func (u UserSimple) Self() coreuser.SelfUser {
	return coreuser.SelfUser{
		ID:           u.Id,
		Username:     u.UserName,
		UsernameSlug: u.UserNameSlug,
		Description:  u.Description,
		Image:        u.Image,
		Roles:        selfRoles(u.Roles),
		Profile:      map[string]interface{}{"country": u.Country},
		Gaming:       u.Gaming.self(),
		Validated:    u.Validated,
		Created:      u.Created,
		Seen:         u.Seen,
	}
}

// Public builds the view shown to other people.
func (u UserBasic) Public() coreuser.PublicUser {
	return u.ToSimple().Public()
}

// Admin builds the view used behind users:admin.
func (u UserBasic) Admin() coreuser.AdminUser {
	return coreuser.AdminUser{PublicUser: u.Public(), Email: u.Email}
}

// Self builds the view of the user's own data from the fields UserBasic carries.
func (u UserBasic) Self() coreuser.SelfUser {
	view := u.ToSimple().Self()
	view.Email = u.Email
	view.Facebook = u.Facebook
	view.Banned = u.Banned
	view.Updated = u.Updated
	return view
}
