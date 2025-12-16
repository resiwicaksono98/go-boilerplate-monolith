package app

import (
	"context"
	"database/sql"

	"go.uber.org/zap"
)

func Startup(ctx context.Context, logger *zap.Logger) error {
	_ = ctx
	_ = logger
	return nil
}

func Shutdown(ctx context.Context, logger *zap.Logger, db *sql.DB) {
	_ = ctx
	_ = logger
	_ = db.Close()
	_ = logger.Sync()
}

