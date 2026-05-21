package model

type User struct {
	ID string `gorm:"column:id"`

	Email string `gorm:"column:email" db:"email"`

	status string

	ProfileEnrichment *UserProfileEnrichment `gorm:"-"`
	GroupEnrichments  []UserGroupEnrichment  `gorm:"-:all"`
	Stats             map[string]UserStats   `gorm:"-"`
}

type UserProfileEnrichment struct {
	DisplayName string
	AvatarURL   string
}

type UserGroupEnrichment struct {
	GroupID uint64
	Name    string
}

type UserStats struct {
	LoginCount int
}
