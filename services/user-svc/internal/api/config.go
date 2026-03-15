package api

import "github.com/procodezero/video-platform/user-svc/internal/database"

type ApiConfig struct {
	db *database.Queries
}

func NewApiConfig(db *database.Queries) *ApiConfig {
	apiCfg := ApiConfig{db: db}
	return &apiCfg
}

