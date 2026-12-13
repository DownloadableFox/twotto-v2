package permissions

import (
	"regexp"
	"strings"

	"github.com/go-playground/validator/v10"
	"gorm.io/gorm"
)

var permissionRegex = regexp.MustCompile(`^(\*|[a-z0-9_-]+(\.[a-z0-9_-]+)*(\.\*)?)$`)

type Permission struct {
	gorm.Model
	Permission string `validate:"required,max=100,permission" gorm:"size:100;not null;uniqueIndex:idx_grant,priority:3"`
	RoleID     string `validate:"required,number,min=17,max=20" gorm:"size:20;not null;uniqueIndex:idx_grant,priority:2"`
	GuildID    string `validate:"required,number,min=17,max=20" gorm:"size:20;not null;uniqueIndex:idx_grant,priority:1"`
}

func (p *Permission) BeforeSave(tx *gorm.DB) error {
	p.Permission = strings.ToLower(strings.TrimSpace(p.Permission))
	return validate.Struct(p)
}

var validate = newValidator()

func newValidator() *validator.Validate {
	v := validator.New(validator.WithRequiredStructEnabled())

	err := v.RegisterValidation("permission", func(field validator.FieldLevel) bool {
		return permissionRegex.MatchString(field.Field().String())
	})
	if err != nil {
		panic(err)
	}

	return v
}
