package api

import "github.com/procodezero/video-platform/user-svc/internal/database"

type ApiConfig struct {
	db        *database.Queries
	jwtSecret string
}

func NewApiConfig(db *database.Queries, jwtSecret string) *ApiConfig {
	apiCfg := ApiConfig{db: db, jwtSecret: jwtSecret}
	return &apiCfg
}
