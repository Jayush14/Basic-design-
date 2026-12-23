package models

type UserTier string

const (
	Regular UserTier = "regular"
	Pro     UserTier = "pro"
)

type User struct {
	id   string
	tier UserTier
}

func NewUser(id string, tier string) User {
	u := User{
		id:   id,
		tier: UserTier(tier),
	}
	return u
}
func (u User) GetTier() UserTier {
	return u.tier
}
