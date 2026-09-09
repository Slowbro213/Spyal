package models

import "fmt"

type User struct {
	ID       int64  `db:"id" json:"id"`
	Username string `db:"username" json:"username"`
	Password string `db:"password" json:"password"`
}

func (u *User) CacheKey() string {
	return fmt.Sprintf("user_%d", u.ID)
}

func (u *User) TableName() string {
	return "users"
}

// RoundPlayer is a participant of a round joined with the bits of the user
// record the room actually renders, so listing a room is one query.
type RoundPlayer struct {
	UserID   int64  `db:"user_id"  json:"user_id"`
	Username string `db:"username" json:"username"`
	IsSpy    bool   `db:"is_spy"   json:"is_spy"`
	Score    int    `db:"score"    json:"score"`
}
