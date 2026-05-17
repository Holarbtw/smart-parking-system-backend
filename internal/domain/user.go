package domain

import "time"

type UserRole string
type Category string

const (
	RoleAdmin UserRole = "admin"
	RoleUser  UserRole = "user"

	CategoryStaff    Category = "staff"
	CategoryHR       Category = "hr"
	CategorySysadmin Category = "sysadmin"
	CategoryManager  Category = "manager"
	CategoryNone     Category = "none"
)

type User struct {
	ID           int
	FirstName    string
	LastName     string
	Login        string
	PasswordHash string
	PhoneNumber  string
	Email        string
	CenterID     int
	Role         UserRole
	Category     Category
	HasRemote    bool
	DefaultCarID *int
	CreatedAt    time.Time
}

type UserUpdateDTO struct {
	ID          int
	PhoneNumber *string
	Email       *string
	HasRemote   *bool
}

type UserWithCars struct {
	User
	Cars []Car
}
