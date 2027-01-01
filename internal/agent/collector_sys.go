package agent

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"runtime"

	"github.com/The-40-Thieves/morgiana/internal/core"
)

// CollectSystem gathers a lightweight, zero-CGo cross-platform telemetry snapshot.
// GPU, Docker/Podman, and AI session collectors attach at this boundary.
func CollectSystem() core.TelemetrySnapshot {
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	hostname, _ := os.Hostname()
	h := sha256.Sum256([]byte(fmt.Sprintf("%s:%s:%s:%d", hostname, runtime.GOOS, runtime.GOARCH, runtime.NumCPU())))
	return core.TelemetrySnapshot{
		CPUPct:       0,
		RAMUsedMB:    int64(ms.Alloc / (1024 * 1024)),
		RAMTotalMB:   int64(ms.Sys / (1024 * 1024)),
		ManifestHash: hex.EncodeToString(h[:8]),
	}
}
