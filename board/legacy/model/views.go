package model

import (
	coreuser "github.com/tryanzu/core/core/user"
)

// Public builds the view shown to other people.
func (u User) Public() coreuser.PublicUser {
	names := make([]string, 0, len(u.Roles))
	for _, r := range u.Roles {
		names = append(names, r.Name)
	}
	return coreuser.PublicUser{
		ID:           u.Id,
		Username:     u.UserName,
		UsernameSlug: u.UserNameSlug,
		Image:        u.Image,
		Description:  u.Description,
		Roles:        coreuser.PublicRoles(names...),
		Gaming: coreuser.PublicGaming{
			Swords:  u.Gaming.Swords,
			Tribute: u.Gaming.Tribute,
			Shit:    u.Gaming.Shit,
			Coins:   u.Gaming.Coins,
			Level:   u.Gaming.Level,
		},
		Validated: u.Validated,
		Created:   u.Created,
		Seen:      u.Seen,
		Profile:   coreuser.PublicProfile{Country: coreuser.PublicCountry(u.Country, u.Profile)},
	}
}

// Admin builds the view used behind users:admin.
func (u User) Admin() coreuser.AdminUser {
	return coreuser.AdminUser{PublicUser: u.Public(), Email: u.Email}
}

// Self builds the view of the user's own data.
func (u User) Self() coreuser.SelfUser {
	roles := make([]coreuser.SelfRole, 0, len(u.Roles))
	for _, r := range u.Roles {
		roles = append(roles, coreuser.SelfRole{Name: r.Name, Categories: r.Categories})
	}
	return coreuser.SelfUser{
		ID:           u.Id,
		Username:     u.UserName,
		UsernameSlug: u.UserNameSlug,
		NameChanges:  u.NameChanges,
		Description:  u.Description,
		Image:        u.Image,
		Roles:        roles,
		Permissions:  u.Permissions,
		Profile:      u.Profile,
		Gaming: coreuser.SelfGaming{
			Swords:  u.Gaming.Swords,
			Tribute: u.Gaming.Tribute,
			Shit:    u.Gaming.Shit,
			Coins:   u.Gaming.Coins,
			Level:   u.Gaming.Level,
		},
		Version:       u.Version,
		Validated:     u.Validated,
		Created:       u.Created,
		Step:          u.Step,
		Notifications: coreuser.NotificationCount(u.Notifications),
		Email:         u.Email,
		Categories:    u.Categories,
		Facebook:      u.Facebook,
		Stats:         coreuser.SelfStats{Saw: u.Stats.Saw},
		Updated:       u.Updated,
		Seen:          u.Seen,
	}
}
