package usecase

import (
	"context"

	"github.com/itokun99/menika-api/internal/entity"
)

type UserRepository interface {
	GetById(ctx context.Context, id int) (entity.User, error)
	GetByEmail(ctx context.Context, email string) (entity.User, error)
}

type ArticleRepository interface {
	GetAll(ctx context.Context) ([]entity.Article, error)
	GetById(ctx context.Context) (entity.Article, error)
}
