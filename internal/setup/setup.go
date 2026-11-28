package setup

import (
	"kakapo/internal/config"
	"kakapo/internal/user"
)

type Setup struct {
	Config config.Config
	User   user.UserCreateInput
}
