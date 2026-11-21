package user

import (
	"time"

	"kakapo/internal/shared"
	"kakapo/internal/shared/vo"
)

type UserStatus string

const userPrefixId = "usr"

const (
	UserActive   UserStatus = "ACTIVE"
	UserInvite   UserStatus = "INVITED"
	UserInactive UserStatus = "INACTIVE"
	UserBanned   UserStatus = "BANNED"
)

type User struct {
	Id          string     `json:"id"`
	Name        string     `json:"name"`
	Lastname    string     `json:"lastname"`
	Avatar      *string    `json:"avatar"`
	LastLogin   *time.Time `json:"last_login"`
	Password    *string
	Status      UserStatus `json:"status"`
	Observation *string    `json:"observation"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	events    []shared.DomainEvent[any]
}

type UserCreateInput struct {
	Name        string      `json:"name"`
	Lastname    string      `json:"lastname"`
	Avatar      *string     `json:"avatar"`
	Password    *string     `json:"password"`
	Status      *UserStatus `json:"status"`
	Observation *string     `json:"observation"`
}

func NewUser(i UserCreateInput) (*User, error) {
	now := time.Now()

	return &User{
		Id:          vo.GenerateID(userPrefixId),
		Name:        vo.NewCleanStringVO(i.Name).Value(),
		Lastname:    vo.NewCleanStringVO(i.Lastname).Value(),
		Avatar:      i.Avatar,
		Password:    i.Password,
		Observation: i.Observation,
		Status:      *i.Status,
		CreatedAt:   now,
		UpdatedAt:   now,
		events:      []shared.DomainEvent[any]{},
	}, nil
}

func (u *User) PullEvents() []shared.DomainEvent[any] {
	events := u.events
	u.events = nil

	return events
}
