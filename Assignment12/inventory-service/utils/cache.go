package utils

import (
	"context"
	"log/slog"

	"inventory-service/config"
)

// InvalidateCachePrefix menghapus semua key Redis yang cocok dengan prefix pola tertentu.
func InvalidateCachePrefix(ctx context.Context, pattern string) {
	if config.RDB == nil {
		return
	}

	var cursor uint64
	for {
		keys, nextCursor, err := config.RDB.Scan(ctx, cursor, pattern, 100).Result()
		if err != nil {
			slog.Warn("gagal scan cache Redis", "pattern", pattern, "error", err)
			return
		}
		if len(keys) > 0 {
			if err := config.RDB.Del(ctx, keys...).Err(); err != nil {
				slog.Warn("gagal hapus cache Redis", "pattern", pattern, "error", err)
			}
		}
		cursor = nextCursor
		if cursor == 0 {
			break
		}
	}
}
