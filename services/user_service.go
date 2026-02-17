package services

import (
	"errors"
	"time"

	"go-auth-server/models"
	"go-auth-server/utils"

	"go.mongodb.org/mongo-driver/bson"
)

const (
	dbName         = "auth_db"
	collectionName = "users"
)


func RegisterUser(name, email, password string) (*models.User, error) {

	var existing models.User

	err := utils.FindOne(utils.AuthDB, collectionName, bson.M{
		"email": email,
	}, &existing)

	if err == nil {
		return nil, errors.New("user already exists")
	}

	hashed, err := utils.HashPassword(password)
	if err != nil {
		return nil, err
	}

	newUser := models.User{
		ID:        utils.GenerateUUID(),
		Name:      name,
		Email:     email,
		Password:  hashed,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	_, err = utils.CreateDocument(utils.AuthDB, collectionName, newUser)
	if err != nil {
		return nil, err
	}

	return &newUser, nil
}


func LoginUser(email, password string) (string, error) {

	var user models.User

	err := utils.FindOne(utils.AuthDB, collectionName, bson.M{
		"email": email,
	}, &user)

	if err != nil {
		return "", errors.New("user not found")
	}

	if !utils.ComparePassword(user.Password, password) {
		return "", errors.New("invalid password")
	}

	token, err := utils.GenerateJWT(user.ID)
	if err != nil {
		return "", err
	}

	return token, nil
}


