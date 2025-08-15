package directus

import (
	"context"
	"time"

	"github.com/go-resty/resty/v2"
	"github.com/itokun99/menika-api/config"
	"github.com/itokun99/menika-api/internal/entity"
	"github.com/itokun99/menika-api/internal/usecase"
)

type directusArticleRepo struct {
	client *resty.Client
}

func NewArticleRepository(cfg *config.Config) usecase.ArticleRepository {
	client := resty.New().
		SetBaseURL(cfg.DirectusApiUrl).
		SetAuthToken(cfg.DirectusApiToken).
		SetTimeout(10 * time.Second)
	return &directusArticleRepo{client: client}
}

func (r *directusArticleRepo) GetAll(ctx context.Context) ([]entity.Article, error) {
	var articles []entity.Article
	return articles, nil
}

func (r *directusArticleRepo) GetById(ctx context.Context) (entity.Article, error) {
	var article entity.Article
	return article, nil
}
