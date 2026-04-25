# notifier-desktop

Desktop client for local notifications, offline storage, and sync.

## Architecture Choice

- Language: Go
- Local storage: SQLite
- Planned shell: Wails
- Sync model: upload local operations, download remote changes, resolve by version

## Why SQLite Instead of JSON

- Safer for concurrent writes
- Better query support for pending sync operations
- Easier migrations over time
- Better fit for local notification schedules
