package entity

import "time"

const (
	UserRoleCustomer = "customer"
	UserRoleAdmin    = "admin"
)

type UserRole struct {
	Id        string
	Name      string
	Code      string
	CreatedAt time.Time
	CreatedBy *string
	UpdatedAt time.Time
	UpdatedBy *string
	DeleteAt  time.Time
	DeletedBy *string
	IsDeleted bool
}
type User struct {
	Id        string
	Email     string
	FullName  string
	Password  string
	RoleCode  string
	CreatedAt time.Time
	CreatedBy *string
	UpdatedAt time.Time
	UpdatedBy *string
	DeleteAt  time.Time
	DeletedBy *string
	IsDeleted bool
}
