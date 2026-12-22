package bridges

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/IAMichan/atrium/core/internal/backup"
)

// Snapshot copies what the connectors keep (sessions, keys, which messages are known) into
// bridges/ under dir, for a backup.
func (m *Manager) Snapshot(ctx context.Context, dir string) error {
	to := filepath.Join(dir, "bridges")
	if err := os.MkdirAll(to, 0o700); err != nil {
		return err
	}
	m.mu.RLock()
	nets := make([]*netBridge, 0, len(m.nets))
	for _, nb := range m.nets {
		nets = append(nets, nb)
	}
	m.mu.RUnlock()
	for _, nb := range nets {
		if err := backup.CopyDB(ctx, nb.db.RawDB, filepath.Join(to, nb.network+".db")); err != nil {
			return err
		}
	}
	// Values that were asked for once, such as the Telegram keys.
	files, err := filepath.Glob(filepath.Join(m.dataDir, "bridges", "*.json"))
	if err != nil {
		return err
	}
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		if err = os.WriteFile(filepath.Join(to, filepath.Base(f)), raw, 0o600); err != nil {
			return err
		}
	}
	return nil
}
