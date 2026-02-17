package models

import "time"

type User struct {

	ID string `bson:"id" json:"id"`

	Name string `bson:"name" json:"name"`

	Email string `bson:"email" json:"email"`

	Password string `bson:"password" json:"-"`

	CreatedAt time.Time `bson:"createdAt" json:"createdAt"`

	UpdatedAt time.Time `bson:"updatedAt" json:"updatedAt"`
}
