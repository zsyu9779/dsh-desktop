package main

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// legacyStorageBackupDir is where backupLegacyStorages keeps pre-0.4.0 copies
// under DSH_HOME. It is deliberately outside storages/ so DSH never scans it.
const legacyStorageBackupDir = "backups/pre-0.4.0"

// legacyStorageNames are the JSON storage units DSH 0.4.0 migrates from v2 to
// v3 on first start. DSH rewrites workspace.json (environment table) and
// schedule.json (workspace ids) silently, and an older shell then refuses the
// rewritten file with version-mismatch — so keep a copy before that launch.
var legacyStorageNames = []string{"workspace", "schedule"}

type storageUnitHeader struct {
	Unit struct {
		Name    string `json:"name"`
		Version int    `json:"version"`
	} `json:"unit"`
}

// backupLegacyStorages copies the still-v2 workspace/schedule storage files to
// <DSH_HOME>/backups/pre-0.4.0 before DSH 0.4.0 migrates them in place. It is
// idempotent: an existing backup is never overwritten, and files already on
// v3 (or unreadable) are skipped. Failures are logged and never block startup.
func backupLegacyStorages(logf func(format string, args ...any)) {
	if logf == nil {
		logf = func(string, ...any) {}
	}
	home := resolveDSHHome()
	dstDir := filepath.Join(home, legacyStorageBackupDir)
	for _, name := range legacyStorageNames {
		src := filepath.Join(home, "storages", name+".json")
		data, err := os.ReadFile(src)
		if err != nil {
			continue // unit not present (or unreadable): nothing to back up
		}
		var header storageUnitHeader
		if err := json.Unmarshal(data, &header); err != nil || header.Unit.Version == 0 {
			logf("预升级备份: 跳过无法识别的 %s", src)
			continue
		}
		if header.Unit.Version >= 3 {
			continue // already migrated or never affected
		}
		dst := filepath.Join(dstDir, name+".json")
		if _, err := os.Stat(dst); err == nil {
			continue // keep the original pre-upgrade copy
		}
		if err := os.MkdirAll(dstDir, 0o700); err != nil {
			logf("预升级备份失败: %v", err)
			continue
		}
		if err := os.WriteFile(dst, data, 0o600); err != nil {
			logf("预升级备份失败: %v", err)
			continue
		}
		logf("已备份 DSH v%d 存储到 %s（DSH 0.4.0 升级会把它改写成 v3，旧版无法读取）", header.Unit.Version, dst)
	}
}
