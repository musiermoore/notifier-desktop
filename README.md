# notifier-desktop

Desktop client for local notifications, offline storage, and sync.

Desktop-клиент для локальных уведомлений, офлайн-хранения и синхронизации.

## Current Commands And Status

- Current state: bootstrap only
- Current executable: prints startup configuration and sync strategy
- No end-user desktop commands or UI flows are implemented yet

- Текущее состояние: только базовый каркас
- Текущий исполняемый файл: печатает стартовую конфигурацию и стратегию синхронизации
- Пользовательские команды и полноценный desktop-интерфейс пока не реализованы

## Architecture Choice

- Language: Go
- Local storage: SQLite
- Planned shell: Wails
- Sync model: upload local operations, download remote changes, resolve by version

- Язык: Go
- Локальное хранилище: SQLite
- Планируемая оболочка: Wails
- Модель синхронизации: отправка локальных операций, загрузка удаленных изменений, разрешение конфликтов по версии

## Why SQLite Instead Of JSON

- Safer for concurrent writes
- Better query support for pending sync operations
- Easier migrations over time
- Better fit for local notification schedules

- Безопаснее при параллельных записях
- Лучше подходит для запросов по ожидающим операциям синхронизации
- Проще поддерживать миграции со временем
- Лучше подходит для расписания локальных уведомлений
