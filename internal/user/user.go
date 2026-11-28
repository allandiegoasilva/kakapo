package user

import (
	"time"

	"kakapo/internal/shared"
	"kakapo/internal/shared/vo"
)

type (
	UserStatus string
	UserEvent  string
)

const userPrefixId = "usr"

const (
	UserActive   UserStatus = "ACTIVE"
	UserInvite   UserStatus = "INVITED"
	UserInactive UserStatus = "INACTIVE"
	UserBanned   UserStatus = "BANNED"
)

const (
	UserCreated UserEvent = "USER_CREATED"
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
	events    []*shared.DomainEvent[any]
}

type UserCreateInput struct {
	Name        string  `json:"name"`
	Lastname    string  `json:"lastname"`
	Avatar      *string `json:"avatar"`
	Password    *string
	Observation *string `json:"observation"`
}

func NewUser(i UserCreateInput) (*User, error) {
	now := time.Now()

	description := vo.NewCleanStringVO(*i.Observation, vo.CleanStringOptions{
		MaxLength: 350,
	}).Value()

	entity := &User{
		Id:          vo.GenerateID(userPrefixId),
		Name:        vo.NewCleanStringVO(i.Name).Value(),
		Lastname:    vo.NewCleanStringVO(i.Lastname).Value(),
		Avatar:      i.Avatar,
		Observation: &description,
		Status:      UserInvite,
		LastLogin:   nil,
		CreatedAt:   now,
		UpdatedAt:   now,
		events:      []*shared.DomainEvent[any]{},
	}

	event := shared.NewDomainEvent(shared.NewDomainInput[any]{
		EventName:   string(UserCreated),
		AggregateID: entity.Id,
		Payload:     *entity,
	})

	entity.events = append(entity.events, event)

	return entity, nil
}

func (u *User) PullEvents() []*shared.DomainEvent[any] {
	events := u.events
	u.events = nil

	return events
}
