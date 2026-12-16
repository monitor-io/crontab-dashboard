package main

import (
	"embed"
	"github.com/monitor-io/crontab-dashboard/internal/dashboard"
)

//go:embed web/static
var assets embed.FS

func main() {
	dashboard.SetWebAssets(assets)
	dashboard.Execute()
}
