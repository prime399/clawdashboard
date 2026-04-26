package dashboard

import (
	"context"

	appruntime "github.com/prime399/clawdashboard/internal/appruntime"
)

func resolveDashboardDir(dir string) string {
	return appruntime.ResolveDashboardDir(dir)
}

func resolveDashboardDirWithError(dir string) (string, error) {
	return appruntime.ResolveDashboardDirWithError(dir)
}

func resolveRepoRoot(dir string) string {
	return appruntime.ResolveRepoRoot(dir)
}

func detectVersion(ctx context.Context, dir string) string {
	return appruntime.DetectVersion(ctx, dir)
}
