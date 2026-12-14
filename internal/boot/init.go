package boot

import (
	"context"
	"errors"
	"os"

	"github.com/joho/godotenv"

	"example.com/go-api-starter/internal/boot/config"
)

// Init 按依赖顺序加载本地环境和配置，已有进程环境变量优先。
func Init(ctx context.Context) (config.Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return config.Config{}, errors.New("cannot read or parse .env")
	}
	return config.Load(ctx)
}
