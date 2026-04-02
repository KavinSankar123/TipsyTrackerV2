package repository

import (
	"context"
	"tipsytracker-api/db"
	"tipsytracker-api/models"

	"golang.org/x/crypto/bcrypt"
)

func CreateNewUser(ctx context.Context, userSignUpInfo models.SignUpInfo) error {
	query := `
		INSERT INTO users (full_name, email, phone_number, password_hash)
		VALUES ($1, $2, $3, $4)
	`

	name := userSignUpInfo.Name
	email := userSignUpInfo.Email
	phone := userSignUpInfo.Phone
	passwordHash, _ := bcrypt.GenerateFromPassword([]byte(userSignUpInfo.Password), bcrypt.DefaultCost)

	_, err := db.DB.Exec(ctx, query, name, email, phone, passwordHash)
	return err
}

func CheckLogin(ctx context.Context, inputEmail string, inputPassword string) (bool, string, string) {
	query := `
		SELECT full_name, email, phone_number, password_hash FROM users WHERE email=$1
	`

	var expectedEmail, expectedPasswordHash, name, phone string
	err := db.DB.QueryRow(ctx, query, inputEmail).Scan(&name, &expectedEmail, &phone, &expectedPasswordHash)

	if err != nil {
		return false, "", ""
	}

	err = bcrypt.CompareHashAndPassword([]byte(expectedPasswordHash), []byte(inputPassword))
	if err != nil {
		return false, "", ""
	}

	return true, name, phone
}
