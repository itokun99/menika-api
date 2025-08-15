package usecase

import (
	"context"

	"github.com/itokun99/menika-api/internal/entity"
)

type ArticleUsecase struct {
	repo ArticleRepository
}

func NewArticleUsecase(repo ArticleRepository) *ArticleUsecase {
	return &ArticleUsecase{repo: repo}
}

func (uc *ArticleUsecase) GetAllArticles(ctx context.Context) ([]entity.Article, error) {
	return uc.repo.GetAll(ctx)
}
