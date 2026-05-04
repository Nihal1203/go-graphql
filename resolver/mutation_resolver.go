package resolver

import (
	"context"
	"go-graphql/graph/model"
	"go-graphql/models"
	"go-graphql/repository"
	"strconv"
)

func CreateUser(ctx context.Context, name string, email string) (*model.User, error) {
	user := models.User{
		Name:  name,
		Email: email,
	}
	err := repository.CreateUser(&user)
	if err != nil {
		return nil, err
	}
	return &model.User{
		ID:    strconv.Itoa(int(user.ID)),
		Name:  user.Name,
		Email: user.Email,
	}, nil
}
