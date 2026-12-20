package models

import "time"

const (
	RoleAdmin = "admin"
	RoleUser  = "user"
)

// User represents an application user stored in PostgreSQL.
type User struct {
	ID uint64 `gorm:"primaryKey;autoIncrement"`

	Email        string `gorm:"type:varchar(255);not null"`
	PasswordHash string `gorm:"column:password_hash;type:varchar(255);not null"`

	Role     string `gorm:"type:varchar(20);not null"`
	IsActive bool   `gorm:"not null"`

	LastLoginAt *time.Time `gorm:"column:last_login_at"`

	CreatedAt time.Time
	UpdatedAt time.Time
}

// TableName explicitly defines the PostgreSQL table name.
func (User) TableName() string {
	return "users"
}
