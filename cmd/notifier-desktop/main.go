package main

import (
	"fmt"

	"github.com/alexandersustavov/notifier/notifier-desktop/internal/config"
	"github.com/alexandersustavov/notifier/notifier-desktop/internal/sync"
)

func main() {
	cfg := config.Load()
	fmt.Printf("notifier-desktop bootstrap\napi=%s\nlang=%s\ndb=%s\nsync=%s\n",
		cfg.APIBaseURL,
		cfg.DefaultLang,
		cfg.DBPath,
		sync.StrategyName(),
	)
}
