# API управления Gately

API управления Gately предназначен для скриптов и массового управления в автоматизации.

Аутентификация: создайте токен на странице «API-токены» панели управления и передавайте в заголовке запроса `Authorization: Bearer gtl_xxxx`.

Права: каждый токен имеет только те права, которые отмечены при создании, в формате `<модуль>:read` или `<модуль>:write`, право на запись включает чтение. Интерфейсы учётных записей, двухфакторной аутентификации, управления токенами, а также резервного копирования, восстановления, перезапуска и системных настроек доступны только в сессии входа.

В теле запроса используется `Content-Type: application/json`, ошибки всегда возвращаются в виде `{"error": "описание"}`.

Модули, отключённые в разделе «Настройки → Модули», не предоставляют API: их эндпоинты возвращают 403 и больше не отображаются в документации API работающего экземпляра. Модули, не включённые в пользовательскую сборку (build.gately.cn), возвращают на своих эндпоинтах 404 с пояснением, что модуль не включён в эту сборку, и так же не отображаются в документации API работающего экземпляра.

Сайт: https://gately.cn

Машиночитаемое описание находится в `openapi.json` (OpenAPI 3.0) в том же каталоге.

## Быстрый старт

```bash
# Просмотр состояния системы (требуется status:read)
curl -H "Authorization: Bearer gtl_xxxx" http://localhost:16680/api/status

# Список всех задач DDNS (требуется ddns:read)
curl -H "Authorization: Bearer gtl_xxxx" http://localhost:16680/api/ddns/tasks

# Немедленно синхронизировать задачу DDNS (требуется ddns:write, key берётся из списка, полученного на предыдущем шаге)
curl -X POST -H "Authorization: Bearer gtl_xxxx" http://localhost:16680/api/ddns/tasks/<key>/sync
```

## Права

| Область прав | Название | Доступные права |
| --- | --- | --- |
| `portforward` | Проброс портов | `portforward:read`、`portforward:write` |
| `protoroute` | Маршрутизация по протоколу | `protoroute:read`、`protoroute:write` |
| `ddns` | Динамический DNS | `ddns:read`、`ddns:write` |
| `stun` | Проброс STUN | `stun:read`、`stun:write` |
| `tailscale` | Сеть Tailscale | `tailscale:read`、`tailscale:write` |
| `netbird` | Сеть NetBird | `netbird:read`、`netbird:write` |
| `easytier` | Сеть EasyTier | `easytier:read`、`easytier:write` |
| `wireguard` | Сеть WireGuard | `wireguard:read`、`wireguard:write` |
| `frp` | Проброс внутренней сети frp | `frp:read`、`frp:write` |
| `cloudflared` | Туннель Cloudflare | `cloudflared:read`、`cloudflared:write` |
| `ssl` | SSL-сертификат | `ssl:read`、`ssl:write` |
| `waf` | Брандмауэр WAF | `waf:read`、`waf:write` |
| `webservice` | Веб-служба | `webservice:read`、`webservice:write` |
| `guard` | Защита от вторжений | `guard:read`、`guard:write` |
| `knock` | Стук по портам | `knock:read`、`knock:write` |
| `wol` | Wake-on-LAN | `wol:read`、`wol:write` |
| `webterminal` | Веб-терминал | `webterminal:read`、`webterminal:write` |
| `cron` | Запланированная задача | `cron:read`、`cron:write` |
| `docker` | Управление Docker | `docker:read`、`docker:write` |
| `webdav` | WebDAV-сервер | `webdav:read`、`webdav:write` |
| `ftp` | Служба FTP | `ftp:read`、`ftp:write` |
| `smb` | Служба SMB | `smb:read`、`smb:write` |
| `filebrowser` | File Browser | `filebrowser:read`、`filebrowser:write` |
| `storage` | Монтирование хранилищ | `storage:read`、`storage:write` |
| `rclone` | Монтирование rclone | `rclone:read`、`rclone:write` |
| `notify` | Центр уведомлений | `notify:read`、`notify:write` |
| `ntfy` | ntfy | `ntfy:read`、`ntfy:write` |
| `perf` | Производительность | `perf:read`、`perf:write` |
| `uptime` | Мониторинг доступности | `uptime:read`、`uptime:write` |
| `nettools` | Диагностика сети | `nettools:read`、`nettools:write` |
| `backup` | Резервная копия конфигурации | `backup:read`、`backup:write` |
| `status` | Состояние системы | `status:read` |
| `logs` | Системный журнал | `logs:read` |
| `metrics` | Метрики (Prometheus) | `metrics:read` |
| `import` | Импорт конфигурации Lucky | `import:write` |
| `fileusers` | Общие пользователи файловых служб | `fileusers:read`、`fileusers:write` |
| `dnscreds` | Учётные данные DNS-провайдеров | `dnscreds:read`、`dnscreds:write` |

Шаблоны: `*:read` означает доступ только на чтение ко всем модулям, `*:write` или `*` означает чтение и запись для всех модулей.

## Проброс портов

| Метод | Путь | Необходимое право | Описание |
| --- | --- | --- | --- |
| GET | `/api/portforward/logs` | `portforward:read` | Просмотр журнала работы модуля |
| GET | `/api/portforward/logs/sources` | `portforward:read` | Список всех источников журналов модуля |
| GET | `/api/portforward/logs/export` | `portforward:read` | Экспорт журналов модуля |
| GET | `/api/portforward/logs/context` | `portforward:read` | Просмотр контекста записи журнала модуля |
| GET | `/api/portforward/logs/stats` | `portforward:read` | Обзор аномалий журнала модуля |
| GET | `/api/portforward/logs/debug` | `portforward:read` | Просмотр состояния временной отладки журналов модуля |
| POST | `/api/portforward/logs/debug` | `portforward:write` | Временно включить уровень отладки журналов модуля |
| DELETE | `/api/portforward/logs/debug` | `portforward:write` | Завершить временную отладку журналов модуля |
| DELETE | `/api/portforward/logs` | `portforward:write` | Очистить журнал работы модуля |
| GET | `/api/portforward/rules` | `portforward:read` | Список: Правило проброса портов |
| POST | `/api/portforward/rules` | `portforward:write` | Добавить: Правило проброса портов |
| POST | `/api/portforward/rules/{key}/copy` | `portforward:write` | Дублировать: Правило проброса портов |
| PUT | `/api/portforward/rules/{key}` | `portforward:write` | Изменить: Правило проброса портов |
| DELETE | `/api/portforward/rules/{key}` | `portforward:write` | Удалить: Правило проброса портов |
| PUT | `/api/portforward/rules/{key}/enable` | `portforward:write` | Включить или отключить: Правило проброса портов |
| PUT | `/api/portforward/rules-order` | `portforward:write` | Изменить порядок: Правило проброса портов |
| PUT | `/api/portforward/rules-enable` | `portforward:write` | Пакетно включить или отключить: Правило проброса портов |
| POST | `/api/portforward/rules-delete` | `portforward:write` | Пакетно удалить: Правило проброса портов |
| PUT | `/api/portforward/rules-group` | `portforward:write` | Задать группу сразу для нескольких: Правило проброса портов |
| GET | `/api/portforward/settings` | `portforward:read` | Чтение глобальных настроек проброса портов |
| PUT | `/api/portforward/settings` | `portforward:write` | Сохранить глобальные настройки проброса портов |

## Маршрутизация по протоколу

| Метод | Путь | Необходимое право | Описание |
| --- | --- | --- | --- |
| GET | `/api/protoroute/logs` | `protoroute:read` | Просмотр журнала работы модуля |
| GET | `/api/protoroute/logs/sources` | `protoroute:read` | Список всех источников журналов модуля |
| GET | `/api/protoroute/logs/export` | `protoroute:read` | Экспорт журналов модуля |
| GET | `/api/protoroute/logs/context` | `protoroute:read` | Просмотр контекста записи журнала модуля |
| GET | `/api/protoroute/logs/stats` | `protoroute:read` | Обзор аномалий журнала модуля |
| GET | `/api/protoroute/logs/debug` | `protoroute:read` | Просмотр состояния временной отладки журналов модуля |
| POST | `/api/protoroute/logs/debug` | `protoroute:write` | Временно включить уровень отладки журналов модуля |
| DELETE | `/api/protoroute/logs/debug` | `protoroute:write` | Завершить временную отладку журналов модуля |
| DELETE | `/api/protoroute/logs` | `protoroute:write` | Очистить журнал работы модуля |
| GET | `/api/protoroute/rules` | `protoroute:read` | Список: правило маршрутизации по протоколу |
| POST | `/api/protoroute/rules` | `protoroute:write` | Добавить: правило маршрутизации по протоколу |
| POST | `/api/protoroute/rules/{key}/copy` | `protoroute:write` | Дублировать: правило маршрутизации по протоколу |
| PUT | `/api/protoroute/rules/{key}` | `protoroute:write` | Изменить: правило маршрутизации по протоколу |
| DELETE | `/api/protoroute/rules/{key}` | `protoroute:write` | Удалить: правило маршрутизации по протоколу |
| PUT | `/api/protoroute/rules/{key}/enable` | `protoroute:write` | Включить или отключить: правило маршрутизации по протоколу |
| PUT | `/api/protoroute/rules-order` | `protoroute:write` | Изменить порядок: правило маршрутизации по протоколу |
| PUT | `/api/protoroute/rules-enable` | `protoroute:write` | Пакетно включить или отключить: правило маршрутизации по протоколу |
| POST | `/api/protoroute/rules-delete` | `protoroute:write` | Пакетно удалить: правило маршрутизации по протоколу |
| PUT | `/api/protoroute/rules-group` | `protoroute:write` | Задать группу сразу для нескольких: правило маршрутизации по протоколу |
| GET | `/api/protoroute/settings` | `protoroute:read` | Получить настройки маршрутизации по протоколу |
| PUT | `/api/protoroute/settings` | `protoroute:write` | Сохранить настройки маршрутизации по протоколу |

## Динамический DNS

| Метод | Путь | Необходимое право | Описание |
| --- | --- | --- | --- |
| GET | `/api/ddns/logs` | `ddns:read` | Просмотр журнала работы модуля |
| GET | `/api/ddns/logs/sources` | `ddns:read` | Список всех источников журналов модуля |
| GET | `/api/ddns/logs/export` | `ddns:read` | Экспорт журналов модуля |
| GET | `/api/ddns/logs/context` | `ddns:read` | Просмотр контекста записи журнала модуля |
| GET | `/api/ddns/logs/stats` | `ddns:read` | Обзор аномалий журнала модуля |
| GET | `/api/ddns/logs/debug` | `ddns:read` | Просмотр состояния временной отладки журналов модуля |
| POST | `/api/ddns/logs/debug` | `ddns:write` | Временно включить уровень отладки журналов модуля |
| DELETE | `/api/ddns/logs/debug` | `ddns:write` | Завершить временную отладку журналов модуля |
| DELETE | `/api/ddns/logs` | `ddns:write` | Очистить журнал работы модуля |
| GET | `/api/ddns/tasks` | `ddns:read` | Список: Задача DDNS |
| POST | `/api/ddns/tasks` | `ddns:write` | Добавить: Задача DDNS |
| POST | `/api/ddns/tasks/{key}/copy` | `ddns:write` | Дублировать: Задача DDNS |
| PUT | `/api/ddns/tasks/{key}` | `ddns:write` | Изменить: Задача DDNS |
| DELETE | `/api/ddns/tasks/{key}` | `ddns:write` | Удалить: Задача DDNS |
| PUT | `/api/ddns/tasks/{key}/enable` | `ddns:write` | Включить или отключить: Задача DDNS |
| PUT | `/api/ddns/tasks-order` | `ddns:write` | Изменить порядок: Задача DDNS |
| PUT | `/api/ddns/tasks-enable` | `ddns:write` | Пакетно включить или отключить: Задача DDNS |
| POST | `/api/ddns/tasks-delete` | `ddns:write` | Пакетно удалить: Задача DDNS |
| PUT | `/api/ddns/tasks-group` | `ddns:write` | Задать группу сразу для нескольких: Задача DDNS |
| GET | `/api/ddns/tasks/{key}/secrets` | `ddns:write` | Показать секреты открытым текстом |
| POST | `/api/ddns/tasks/{key}/sync` | `ddns:write` | Немедленно синхронизировать задачу DDNS |
| DELETE | `/api/ddns/tasks/{key}/records/{rec}` | `ddns:write` | Удалить одну запись из задачи DDNS |
| POST | `/api/ddns/tasks/{key}/remote-delete` | `ddns:write` | Удалить DNS-записи задания DDNS у DNS-провайдера |
| PUT | `/api/ddns/tasks/{key}/records-layout` | `ddns:write` | Изменить порядок и группы DNS-записей задачи |
| GET | `/api/ddns/providers` | `ddns:read` | Список поддерживаемых DNS-провайдеров и необходимых им параметров |
| GET | `/api/ddns/netinterfaces` | `ddns:read` | Список сетевых адаптеров и адресов этой машины |
| GET | `/api/ddns/dhcpv6-leases` | `ddns:read` | Список устройств с текущими арендами DHCPv6 от odhcpd в OpenWrt (сгруппированы по DUID) |
| POST | `/api/ddns/iptest` | `ddns:write` | Проверить получение публичного IP |
| POST | `/api/ddns/test-webhook` | Только сессия входа | Однократно вызывает Webhook по (возможно, ещё не сохранённой) настройке задачи; возвращает значения переменных, сформированный запрос и ответ |
| GET | `/api/ddns/defaults` | `ddns:read` | Чтение значений DDNS по умолчанию |
| GET | `/api/ddns/settings` | `ddns:read` | Чтение глобальных настроек DDNS |
| PUT | `/api/ddns/settings` | `ddns:write` | Сохранить глобальные настройки DDNS |

## Проброс STUN

| Метод | Путь | Необходимое право | Описание |
| --- | --- | --- | --- |
| GET | `/api/stun/logs` | `stun:read` | Просмотр журнала работы модуля |
| GET | `/api/stun/logs/sources` | `stun:read` | Список всех источников журналов модуля |
| GET | `/api/stun/logs/export` | `stun:read` | Экспорт журналов модуля |
| GET | `/api/stun/logs/context` | `stun:read` | Просмотр контекста записи журнала модуля |
| GET | `/api/stun/logs/stats` | `stun:read` | Обзор аномалий журнала модуля |
| GET | `/api/stun/logs/debug` | `stun:read` | Просмотр состояния временной отладки журналов модуля |
| POST | `/api/stun/logs/debug` | `stun:write` | Временно включить уровень отладки журналов модуля |
| DELETE | `/api/stun/logs/debug` | `stun:write` | Завершить временную отладку журналов модуля |
| DELETE | `/api/stun/logs` | `stun:write` | Очистить журнал работы модуля |
| GET | `/api/stun/rules` | `stun:read` | Список: Правило STUN |
| POST | `/api/stun/rules` | `stun:write` | Добавить: Правило STUN |
| POST | `/api/stun/rules/{key}/copy` | `stun:write` | Дублировать: Правило STUN |
| PUT | `/api/stun/rules/{key}` | `stun:write` | Изменить: Правило STUN |
| DELETE | `/api/stun/rules/{key}` | `stun:write` | Удалить: Правило STUN |
| PUT | `/api/stun/rules/{key}/enable` | `stun:write` | Включить или отключить: Правило STUN |
| PUT | `/api/stun/rules-order` | `stun:write` | Изменить порядок: Правило STUN |
| PUT | `/api/stun/rules-enable` | `stun:write` | Пакетно включить или отключить: Правило STUN |
| POST | `/api/stun/rules-delete` | `stun:write` | Пакетно удалить: Правило STUN |
| PUT | `/api/stun/rules-group` | `stun:write` | Задать группу сразу для нескольких: Правило STUN |
| POST | `/api/stun/rules/{key}/restart` | `stun:write` | Перезапустить правило STUN |
| GET | `/api/stun/netinterfaces` | `stun:read` | Список сетевых адаптеров и адресов этой машины |
| GET | `/api/stun/settings` | `stun:read` | Чтение глобальных настроек STUN |
| PUT | `/api/stun/settings` | `stun:write` | Сохранить глобальные настройки STUN |
| POST | `/api/stun/test-hook` | Только сессия входа | Однократно вызывает Webhook или выполняет скрипт по (возможно, ещё не сохранённой) настройке; возвращает значения переменных и запрос с ответом или вывод скрипта |

## Сеть Tailscale

| Метод | Путь | Необходимое право | Описание |
| --- | --- | --- | --- |
| GET | `/api/tailscale/logs` | `tailscale:read` | Просмотр журнала работы модуля |
| GET | `/api/tailscale/logs/sources` | `tailscale:read` | Список всех источников журналов модуля |
| GET | `/api/tailscale/logs/export` | `tailscale:read` | Экспорт журналов модуля |
| GET | `/api/tailscale/logs/context` | `tailscale:read` | Просмотр контекста записи журнала модуля |
| GET | `/api/tailscale/logs/stats` | `tailscale:read` | Обзор аномалий журнала модуля |
| GET | `/api/tailscale/logs/debug` | `tailscale:read` | Просмотр состояния временной отладки журналов модуля |
| POST | `/api/tailscale/logs/debug` | `tailscale:write` | Временно включить уровень отладки журналов модуля |
| DELETE | `/api/tailscale/logs/debug` | `tailscale:write` | Завершить временную отладку журналов модуля |
| DELETE | `/api/tailscale/logs` | `tailscale:write` | Очистить журнал работы модуля |
| GET | `/api/tailscale/instances` | `tailscale:read` | Список: экземпляр Tailscale |
| POST | `/api/tailscale/instances` | `tailscale:write` | Добавить экземпляр Tailscale |
| POST | `/api/tailscale/instances/{key}/copy` | `tailscale:write` | Дублировать: экземпляр Tailscale |
| PUT | `/api/tailscale/instances/{key}` | `tailscale:write` | Изменить: экземпляр Tailscale |
| DELETE | `/api/tailscale/instances/{key}` | `tailscale:write` | Удалить: экземпляр Tailscale |
| PUT | `/api/tailscale/instances/{key}/enable` | `tailscale:write` | Включить или отключить: экземпляр Tailscale |
| PUT | `/api/tailscale/instances-order` | `tailscale:write` | Изменить порядок: экземпляр Tailscale |
| PUT | `/api/tailscale/instances-enable` | `tailscale:write` | Пакетно включить или отключить: экземпляр Tailscale |
| POST | `/api/tailscale/instances-delete` | `tailscale:write` | Пакетно удалить: экземпляр Tailscale |
| PUT | `/api/tailscale/instances-group` | `tailscale:write` | Задать группу сразу для нескольких: экземпляр Tailscale |
| GET | `/api/tailscale/instances/{key}/secrets` | `tailscale:write` | Показать секреты открытым текстом |
| GET | `/api/tailscale/status` | `tailscale:read` | Состояние подключения всех экземпляров Tailscale |
| GET | `/api/tailscale/instances/{key}/status` | `tailscale:read` | Состояние подключения экземпляра Tailscale |
| POST | `/api/tailscale/instances/{key}/restart` | `tailscale:write` | Перезапустить экземпляр Tailscale |
| POST | `/api/tailscale/instances/{key}/logout` | `tailscale:write` | Выйти из учётной записи в экземпляре Tailscale |
| GET | `/api/tailscale/instances/{key}/serve` | `tailscale:read` | Показать правила Serve / Funnel экземпляра и их состояние |
| PUT | `/api/tailscale/instances/{key}/serve` | `tailscale:write` | Сохранить и применить правила Serve / Funnel экземпляра |
| GET | `/api/tailscale/instances/{key}/services` | `tailscale:read` | Показать Tailscale Services, публикуемые экземпляром, и их состояние |
| PUT | `/api/tailscale/instances/{key}/services` | `tailscale:write` | Сохранить и применить Tailscale Services, публикуемые экземпляром |
| POST | `/api/tailscale/instances/{key}/services/sync` | `tailscale:write` | Повторно синхронизировать определения Service сейчас, включая те, что не удалось удалить |
| POST | `/api/tailscale/instances/{key}/services/{name}/claim` | `tailscale:write` | Взять под управление существующее одноимённое определение Service; затем экземпляр обновляет его и удаляет вместе с Service |
| POST | `/api/tailscale/instances/{key}/services/{name}/keep-definition` | `tailscale:write` | Отказаться от удаления определения Service и оставить его в tailnet |
| GET | `/api/tailscale/settings` | `tailscale:read` | Получить настройки программы Tailscale |
| PUT | `/api/tailscale/settings` | Только сессия входа | Сохранить настройки программы Tailscale |
| GET | `/api/tailscale/install` | `tailscale:read` | Просмотр сведений об установке и хода установки управляемой программы |
| POST | `/api/tailscale/install` | `tailscale:write` | Установить или обновить управляемую программу онлайн |
| POST | `/api/tailscale/install/check` | `tailscale:write` | Проверить обновления управляемой программы |
| POST | `/api/tailscale/install/rollback` | `tailscale:write` | Переключиться на сохранённую предыдущую версию |
| DELETE | `/api/tailscale/install` | `tailscale:write` | Удалить управляемую программу |
| DELETE | `/api/tailscale/install/backups/{id}` | `tailscale:write` | Удалить сохранённую предыдущую версию |
| POST | `/api/tailscale/reset` | `tailscale:write` | Сбросить настройки модуля по умолчанию |

## Сеть NetBird

| Метод | Путь | Необходимое право | Описание |
| --- | --- | --- | --- |
| GET | `/api/netbird/logs` | `netbird:read` | Просмотр журнала работы модуля |
| GET | `/api/netbird/logs/sources` | `netbird:read` | Список всех источников журналов модуля |
| GET | `/api/netbird/logs/export` | `netbird:read` | Экспорт журналов модуля |
| GET | `/api/netbird/logs/context` | `netbird:read` | Просмотр контекста записи журнала модуля |
| GET | `/api/netbird/logs/stats` | `netbird:read` | Обзор аномалий журнала модуля |
| GET | `/api/netbird/logs/debug` | `netbird:read` | Просмотр состояния временной отладки журналов модуля |
| POST | `/api/netbird/logs/debug` | `netbird:write` | Временно включить уровень отладки журналов модуля |
| DELETE | `/api/netbird/logs/debug` | `netbird:write` | Завершить временную отладку журналов модуля |
| DELETE | `/api/netbird/logs` | `netbird:write` | Очистить журнал работы модуля |
| GET | `/api/netbird/instances` | `netbird:read` | Список: Экземпляр NetBird |
| POST | `/api/netbird/instances` | `netbird:write` | Добавить экземпляр NetBird |
| POST | `/api/netbird/instances/{key}/copy` | `netbird:write` | Дублировать: Экземпляр NetBird |
| PUT | `/api/netbird/instances/{key}` | `netbird:write` | Изменить: Экземпляр NetBird |
| DELETE | `/api/netbird/instances/{key}` | `netbird:write` | Удалить: Экземпляр NetBird |
| PUT | `/api/netbird/instances/{key}/enable` | `netbird:write` | Включить или отключить: Экземпляр NetBird |
| PUT | `/api/netbird/instances-order` | `netbird:write` | Изменить порядок: Экземпляр NetBird |
| PUT | `/api/netbird/instances-enable` | `netbird:write` | Пакетно включить или отключить: Экземпляр NetBird |
| POST | `/api/netbird/instances-delete` | `netbird:write` | Пакетно удалить: Экземпляр NetBird |
| PUT | `/api/netbird/instances-group` | `netbird:write` | Задать группу сразу для нескольких: Экземпляр NetBird |
| GET | `/api/netbird/instances/{key}/secrets` | `netbird:write` | Показать секреты открытым текстом |
| GET | `/api/netbird/status` | `netbird:read` | Просмотреть состояние подключения всех экземпляров NetBird |
| GET | `/api/netbird/instances/{key}/status` | `netbird:read` | Просмотреть состояние подключения экземпляра NetBird |
| POST | `/api/netbird/instances/{key}/restart` | `netbird:write` | Перезапустить экземпляр NetBird |
| POST | `/api/netbird/instances/{key}/logout` | `netbird:write` | Выйти из экземпляра NetBird |
| GET | `/api/netbird/settings` | `netbird:read` | Прочитать настройки программы NetBird |
| PUT | `/api/netbird/settings` | Только сессия входа | Сохранить настройки программы NetBird |
| GET | `/api/netbird/install` | `netbird:read` | Просмотр сведений об установке и хода установки управляемой программы |
| POST | `/api/netbird/install` | `netbird:write` | Установить или обновить управляемую программу онлайн |
| POST | `/api/netbird/install/check` | `netbird:write` | Проверить обновления управляемой программы |
| POST | `/api/netbird/install/rollback` | `netbird:write` | Переключиться на сохранённую предыдущую версию |
| DELETE | `/api/netbird/install` | `netbird:write` | Удалить управляемую программу |
| DELETE | `/api/netbird/install/backups/{id}` | `netbird:write` | Удалить сохранённую предыдущую версию |
| POST | `/api/netbird/reset` | `netbird:write` | Сбросить настройки модуля по умолчанию |

## Сеть EasyTier

| Метод | Путь | Необходимое право | Описание |
| --- | --- | --- | --- |
| GET | `/api/easytier/logs` | `easytier:read` | Просмотр журнала работы модуля |
| GET | `/api/easytier/logs/sources` | `easytier:read` | Список всех источников журналов модуля |
| GET | `/api/easytier/logs/export` | `easytier:read` | Экспорт журналов модуля |
| GET | `/api/easytier/logs/context` | `easytier:read` | Просмотр контекста записи журнала модуля |
| GET | `/api/easytier/logs/stats` | `easytier:read` | Обзор аномалий журнала модуля |
| GET | `/api/easytier/logs/debug` | `easytier:read` | Просмотр состояния временной отладки журналов модуля |
| POST | `/api/easytier/logs/debug` | `easytier:write` | Временно включить уровень отладки журналов модуля |
| DELETE | `/api/easytier/logs/debug` | `easytier:write` | Завершить временную отладку журналов модуля |
| DELETE | `/api/easytier/logs` | `easytier:write` | Очистить журнал работы модуля |
| GET | `/api/easytier/instances` | `easytier:read` | Список: Экземпляр EasyTier |
| POST | `/api/easytier/instances` | `easytier:write` | Добавить экземпляр EasyTier |
| POST | `/api/easytier/instances/{key}/copy` | `easytier:write` | Дублировать: Экземпляр EasyTier |
| PUT | `/api/easytier/instances/{key}` | `easytier:write` | Изменить: Экземпляр EasyTier |
| DELETE | `/api/easytier/instances/{key}` | `easytier:write` | Удалить: Экземпляр EasyTier |
| PUT | `/api/easytier/instances/{key}/enable` | `easytier:write` | Включить или отключить: Экземпляр EasyTier |
| PUT | `/api/easytier/instances-order` | `easytier:write` | Изменить порядок: Экземпляр EasyTier |
| PUT | `/api/easytier/instances-enable` | `easytier:write` | Пакетно включить или отключить: Экземпляр EasyTier |
| POST | `/api/easytier/instances-delete` | `easytier:write` | Пакетно удалить: Экземпляр EasyTier |
| PUT | `/api/easytier/instances-group` | `easytier:write` | Задать группу сразу для нескольких: Экземпляр EasyTier |
| GET | `/api/easytier/instances/{key}/secrets` | `easytier:write` | Показать секреты открытым текстом |
| GET | `/api/easytier/status` | `easytier:read` | Просмотреть состояние работы всех экземпляров EasyTier |
| GET | `/api/easytier/instances/{key}/status` | `easytier:read` | Просмотреть состояние работы экземпляра EasyTier |
| POST | `/api/easytier/instances/{key}/restart` | `easytier:write` | Перезапустить экземпляр EasyTier |
| GET | `/api/easytier/settings` | `easytier:read` | Прочитать настройки программы EasyTier |
| PUT | `/api/easytier/settings` | Только сессия входа | Сохранить настройки программы EasyTier |
| GET | `/api/easytier/install` | `easytier:read` | Просмотр сведений об установке и хода установки управляемой программы |
| POST | `/api/easytier/install` | `easytier:write` | Установить или обновить управляемую программу онлайн |
| POST | `/api/easytier/install/check` | `easytier:write` | Проверить обновления управляемой программы |
| POST | `/api/easytier/install/rollback` | `easytier:write` | Переключиться на сохранённую предыдущую версию |
| DELETE | `/api/easytier/install` | `easytier:write` | Удалить управляемую программу |
| DELETE | `/api/easytier/install/backups/{id}` | `easytier:write` | Удалить сохранённую предыдущую версию |
| POST | `/api/easytier/reset` | `easytier:write` | Сбросить настройки модуля по умолчанию |

## Сеть WireGuard

| Метод | Путь | Необходимое право | Описание |
| --- | --- | --- | --- |
| GET | `/api/wireguard/logs` | `wireguard:read` | Просмотр журнала работы модуля |
| GET | `/api/wireguard/logs/sources` | `wireguard:read` | Список всех источников журналов модуля |
| GET | `/api/wireguard/logs/export` | `wireguard:read` | Экспорт журналов модуля |
| GET | `/api/wireguard/logs/context` | `wireguard:read` | Просмотр контекста записи журнала модуля |
| GET | `/api/wireguard/logs/stats` | `wireguard:read` | Обзор аномалий журнала модуля |
| GET | `/api/wireguard/logs/debug` | `wireguard:read` | Просмотр состояния временной отладки журналов модуля |
| POST | `/api/wireguard/logs/debug` | `wireguard:write` | Временно включить уровень отладки журналов модуля |
| DELETE | `/api/wireguard/logs/debug` | `wireguard:write` | Завершить временную отладку журналов модуля |
| DELETE | `/api/wireguard/logs` | `wireguard:write` | Очистить журнал работы модуля |
| GET | `/api/wireguard/instances` | `wireguard:read` | Список: Интерфейсы WireGuard |
| POST | `/api/wireguard/instances` | `wireguard:write` | Добавление интерфейса WireGuard |
| POST | `/api/wireguard/instances/{key}/copy` | `wireguard:write` | Дублировать: Интерфейсы WireGuard |
| PUT | `/api/wireguard/instances/{key}` | `wireguard:write` | Изменить: Интерфейсы WireGuard |
| DELETE | `/api/wireguard/instances/{key}` | `wireguard:write` | Удалить: Интерфейсы WireGuard |
| PUT | `/api/wireguard/instances/{key}/enable` | `wireguard:write` | Включить или отключить: Интерфейсы WireGuard |
| PUT | `/api/wireguard/instances-order` | `wireguard:write` | Изменить порядок: Интерфейсы WireGuard |
| PUT | `/api/wireguard/instances-enable` | `wireguard:write` | Пакетно включить или отключить: Интерфейсы WireGuard |
| POST | `/api/wireguard/instances-delete` | `wireguard:write` | Пакетно удалить: Интерфейсы WireGuard |
| PUT | `/api/wireguard/instances-group` | `wireguard:write` | Задать группу сразу для нескольких: Интерфейсы WireGuard |
| GET | `/api/wireguard/instances/{key}/secrets` | `wireguard:write` | Показать секреты открытым текстом |
| GET | `/api/wireguard/status` | `wireguard:read` | Просмотр состояния всех интерфейсов WireGuard |
| GET | `/api/wireguard/instances/{key}/status` | `wireguard:read` | Просмотр состояния интерфейса WireGuard |
| POST | `/api/wireguard/instances/{key}/restart` | `wireguard:write` | Пересоздание интерфейса WireGuard |
| GET | `/api/wireguard/instances/{key}/peers/{peer}/config` | `wireguard:write` | Экспорт файла конфигурации пира |
| POST | `/api/wireguard/keypair` | `wireguard:write` | Создание пары ключей WireGuard |
| POST | `/api/wireguard/psk` | `wireguard:write` | Создание общего ключа (PSK) |
| POST | `/api/wireguard/reset` | `wireguard:write` | Сбросить настройки модуля по умолчанию |

## Проброс внутренней сети frp

| Метод | Путь | Необходимое право | Описание |
| --- | --- | --- | --- |
| GET | `/api/frp/logs` | `frp:read` | Просмотр журнала работы модуля |
| GET | `/api/frp/logs/sources` | `frp:read` | Список всех источников журналов модуля |
| GET | `/api/frp/logs/export` | `frp:read` | Экспорт журналов модуля |
| GET | `/api/frp/logs/context` | `frp:read` | Просмотр контекста записи журнала модуля |
| GET | `/api/frp/logs/stats` | `frp:read` | Обзор аномалий журнала модуля |
| GET | `/api/frp/logs/debug` | `frp:read` | Просмотр состояния временной отладки журналов модуля |
| POST | `/api/frp/logs/debug` | `frp:write` | Временно включить уровень отладки журналов модуля |
| DELETE | `/api/frp/logs/debug` | `frp:write` | Завершить временную отладку журналов модуля |
| DELETE | `/api/frp/logs` | `frp:write` | Очистить журнал работы модуля |
| GET | `/api/frp/clients` | `frp:read` | Список: Клиент frp |
| POST | `/api/frp/clients` | `frp:write` | Добавить: Клиент frp |
| POST | `/api/frp/clients/{key}/copy` | `frp:write` | Дублировать: Клиент frp |
| PUT | `/api/frp/clients/{key}` | `frp:write` | Изменить: Клиент frp |
| DELETE | `/api/frp/clients/{key}` | `frp:write` | Удалить: Клиент frp |
| PUT | `/api/frp/clients/{key}/enable` | `frp:write` | Включить или отключить: Клиент frp |
| PUT | `/api/frp/clients-order` | `frp:write` | Изменить порядок: Клиент frp |
| PUT | `/api/frp/clients-enable` | `frp:write` | Пакетно включить или отключить: Клиент frp |
| POST | `/api/frp/clients-delete` | `frp:write` | Пакетно удалить: Клиент frp |
| PUT | `/api/frp/clients-group` | `frp:write` | Задать группу сразу для нескольких: Клиент frp |
| GET | `/api/frp/clients/{key}/secrets` | `frp:write` | Показать секреты открытым текстом |
| GET | `/api/frp/servers` | `frp:read` | Список: Сервер frp |
| POST | `/api/frp/servers` | `frp:write` | Добавить: Сервер frp |
| POST | `/api/frp/servers/{key}/copy` | `frp:write` | Дублировать: Сервер frp |
| PUT | `/api/frp/servers/{key}` | `frp:write` | Изменить: Сервер frp |
| DELETE | `/api/frp/servers/{key}` | `frp:write` | Удалить: Сервер frp |
| PUT | `/api/frp/servers/{key}/enable` | `frp:write` | Включить или отключить: Сервер frp |
| PUT | `/api/frp/servers-order` | `frp:write` | Изменить порядок: Сервер frp |
| PUT | `/api/frp/servers-enable` | `frp:write` | Пакетно включить или отключить: Сервер frp |
| POST | `/api/frp/servers-delete` | `frp:write` | Пакетно удалить: Сервер frp |
| PUT | `/api/frp/servers-group` | `frp:write` | Задать группу сразу для нескольких: Сервер frp |
| GET | `/api/frp/servers/{key}/secrets` | `frp:write` | Показать секреты открытым текстом |
| GET | `/api/frp/proxies` | `frp:read` | Список: прокси frp |
| POST | `/api/frp/proxies` | `frp:write` | Добавить: прокси frp |
| POST | `/api/frp/proxies/{key}/copy` | `frp:write` | Дублировать: прокси frp |
| PUT | `/api/frp/proxies/{key}` | `frp:write` | Изменить: прокси frp |
| DELETE | `/api/frp/proxies/{key}` | `frp:write` | Удалить: прокси frp |
| PUT | `/api/frp/proxies/{key}/enable` | `frp:write` | Включить или отключить: прокси frp |
| PUT | `/api/frp/proxies-order` | `frp:write` | Изменить порядок: прокси frp |
| PUT | `/api/frp/proxies-enable` | `frp:write` | Пакетно включить или отключить: прокси frp |
| POST | `/api/frp/proxies-delete` | `frp:write` | Пакетно удалить: прокси frp |
| PUT | `/api/frp/proxies-group` | `frp:write` | Задать группу сразу для нескольких: прокси frp |
| GET | `/api/frp/proxies/{key}/secrets` | `frp:write` | Показать секреты открытым текстом |
| POST | `/api/frp/import` | `frp:write` | Импорт существующей конфигурации frpc / frps (поддерживаются старый ini и новый toml); если apply равен false, выполняется только предпросмотр |
| GET | `/api/frp/status` | `frp:read` | Прочитать состояние всех включённых экземпляров (состояние прокси frpc и сводка frps) |
| GET | `/api/frp/servers/{key}/status` | `frp:read` | Прочитать прокси, клиентов и источники соединений экземпляра frps |
| GET | `/api/frp/install` | `frp:read` | Просмотр сведений об установке и хода установки управляемой программы |
| POST | `/api/frp/install` | `frp:write` | Установить или обновить управляемую программу онлайн |
| POST | `/api/frp/install/check` | `frp:write` | Проверить обновления управляемой программы |
| POST | `/api/frp/install/rollback` | `frp:write` | Переключиться на сохранённую предыдущую версию |
| DELETE | `/api/frp/install` | `frp:write` | Удалить управляемую программу |
| DELETE | `/api/frp/install/backups/{id}` | `frp:write` | Удалить сохранённую предыдущую версию |
| POST | `/api/frp/clients/{key}/restart` | `frp:write` | Перезапустить экземпляр frpc |
| POST | `/api/frp/servers/{key}/restart` | `frp:write` | Перезапустить экземпляр frps |
| GET | `/api/frp/settings` | `frp:read` | Получить пути и версии программ |
| PUT | `/api/frp/settings` | `frp:write` | Сохранить пути к программам |
| POST | `/api/frp/reset` | `frp:write` | Сбросить настройки модуля по умолчанию |

## Туннель Cloudflare

| Метод | Путь | Необходимое право | Описание |
| --- | --- | --- | --- |
| GET | `/api/cloudflared/logs` | `cloudflared:read` | Просмотр журнала работы модуля |
| GET | `/api/cloudflared/logs/sources` | `cloudflared:read` | Список всех источников журналов модуля |
| GET | `/api/cloudflared/logs/export` | `cloudflared:read` | Экспорт журналов модуля |
| GET | `/api/cloudflared/logs/context` | `cloudflared:read` | Просмотр контекста записи журнала модуля |
| GET | `/api/cloudflared/logs/stats` | `cloudflared:read` | Обзор аномалий журнала модуля |
| GET | `/api/cloudflared/logs/debug` | `cloudflared:read` | Просмотр состояния временной отладки журналов модуля |
| POST | `/api/cloudflared/logs/debug` | `cloudflared:write` | Временно включить уровень отладки журналов модуля |
| DELETE | `/api/cloudflared/logs/debug` | `cloudflared:write` | Завершить временную отладку журналов модуля |
| DELETE | `/api/cloudflared/logs` | `cloudflared:write` | Очистить журнал работы модуля |
| GET | `/api/cloudflared/tunnels` | `cloudflared:read` | Список: Туннель Cloudflare |
| POST | `/api/cloudflared/tunnels` | `cloudflared:write` | Добавить: Туннель Cloudflare |
| POST | `/api/cloudflared/tunnels/{key}/copy` | `cloudflared:write` | Дублировать: Туннель Cloudflare |
| PUT | `/api/cloudflared/tunnels/{key}` | `cloudflared:write` | Изменить: Туннель Cloudflare |
| DELETE | `/api/cloudflared/tunnels/{key}` | `cloudflared:write` | Удалить: Туннель Cloudflare |
| PUT | `/api/cloudflared/tunnels/{key}/enable` | `cloudflared:write` | Включить или отключить: Туннель Cloudflare |
| PUT | `/api/cloudflared/tunnels-order` | `cloudflared:write` | Изменить порядок: Туннель Cloudflare |
| PUT | `/api/cloudflared/tunnels-enable` | `cloudflared:write` | Пакетно включить или отключить: Туннель Cloudflare |
| POST | `/api/cloudflared/tunnels-delete` | `cloudflared:write` | Пакетно удалить: Туннель Cloudflare |
| PUT | `/api/cloudflared/tunnels-group` | `cloudflared:write` | Задать группу сразу для нескольких: Туннель Cloudflare |
| GET | `/api/cloudflared/tunnels/{key}/secrets` | `cloudflared:write` | Показать секреты открытым текстом |
| POST | `/api/cloudflared/tunnels/{key}/restart` | `cloudflared:write` | Перезапустить туннель Cloudflare |
| GET | `/api/cloudflared/tunnels/{key}/ingress` | `cloudflared:read` | Прочитать маршруты туннеля с токеном |
| PUT | `/api/cloudflared/tunnels/{key}/ingress` | `cloudflared:write` | Сохранить маршруты туннеля с токеном |
| GET | `/api/cloudflared/settings` | `cloudflared:read` | Чтение настроек туннеля Cloudflare |
| PUT | `/api/cloudflared/settings` | `cloudflared:write` | Сохранить настройки туннеля Cloudflare |
| GET | `/api/cloudflared/install` | `cloudflared:read` | Просмотр сведений об установке и хода установки управляемой программы |
| POST | `/api/cloudflared/install` | `cloudflared:write` | Установить или обновить управляемую программу онлайн |
| POST | `/api/cloudflared/install/check` | `cloudflared:write` | Проверить обновления управляемой программы |
| POST | `/api/cloudflared/install/rollback` | `cloudflared:write` | Переключиться на сохранённую предыдущую версию |
| DELETE | `/api/cloudflared/install` | `cloudflared:write` | Удалить управляемую программу |
| DELETE | `/api/cloudflared/install/backups/{id}` | `cloudflared:write` | Удалить сохранённую предыдущую версию |
| POST | `/api/cloudflared/reset` | `cloudflared:write` | Сбросить настройки модуля по умолчанию |

## SSL-сертификат

| Метод | Путь | Необходимое право | Описание |
| --- | --- | --- | --- |
| GET | `/api/ssl/logs` | `ssl:read` | Просмотр журнала работы модуля |
| GET | `/api/ssl/logs/sources` | `ssl:read` | Список всех источников журналов модуля |
| GET | `/api/ssl/logs/export` | `ssl:read` | Экспорт журналов модуля |
| GET | `/api/ssl/logs/context` | `ssl:read` | Просмотр контекста записи журнала модуля |
| GET | `/api/ssl/logs/stats` | `ssl:read` | Обзор аномалий журнала модуля |
| GET | `/api/ssl/logs/debug` | `ssl:read` | Просмотр состояния временной отладки журналов модуля |
| POST | `/api/ssl/logs/debug` | `ssl:write` | Временно включить уровень отладки журналов модуля |
| DELETE | `/api/ssl/logs/debug` | `ssl:write` | Завершить временную отладку журналов модуля |
| DELETE | `/api/ssl/logs` | `ssl:write` | Очистить журнал работы модуля |
| GET | `/api/ssl/certs` | `ssl:read` | Список: Сертификат |
| POST | `/api/ssl/certs` | `ssl:write` | Добавить: Сертификат |
| POST | `/api/ssl/certs/{key}/copy` | `ssl:write` | Дублировать: Сертификат |
| PUT | `/api/ssl/certs/{key}` | `ssl:write` | Изменить: Сертификат |
| DELETE | `/api/ssl/certs/{key}` | `ssl:write` | Удалить: Сертификат |
| PUT | `/api/ssl/certs/{key}/enable` | `ssl:write` | Включить или отключить: Сертификат |
| PUT | `/api/ssl/certs-order` | `ssl:write` | Изменить порядок: Сертификат |
| PUT | `/api/ssl/certs-enable` | `ssl:write` | Пакетно включить или отключить: Сертификат |
| POST | `/api/ssl/certs-delete` | `ssl:write` | Пакетно удалить: Сертификат |
| PUT | `/api/ssl/certs-group` | `ssl:write` | Задать группу сразу для нескольких: Сертификат |
| GET | `/api/ssl/certs/{key}/secrets` | `ssl:write` | Показать секреты открытым текстом |
| POST | `/api/ssl/certs/{key}/renew` | `ssl:write` | Немедленно выпустить или продлить сертификат |
| GET | `/api/ssl/certs/{key}/download` | `ssl:write` | Скачать сертификат и закрытый ключ |
| POST | `/api/ssl/certs/{key}/deploy` | `ssl:write` | Развернуть сертификат сейчас |
| POST | `/api/ssl/test-script` | `ssl:write` | Однократно выполняет скрипт смены сертификата по (возможно, ещё не сохранённым) настройкам выгрузки; возвращает значения переменных, код выхода и вывод |
| GET | `/api/ssl/deploy-targets` | `ssl:read` | Список доступных целей развёртывания |
| GET | `/api/ssl/fnos-certs` | `ssl:read` | Список системных сертификатов fnOS |
| GET | `/api/ssl/providers` | `ssl:read` | Список поддерживаемых провайдеров DNS-проверки |
| GET | `/api/ssl/settings` | `ssl:read` | Чтение глобальных настроек сертификатов |
| PUT | `/api/ssl/settings` | `ssl:write` | Сохранить глобальные настройки сертификатов |

## Брандмауэр WAF

| Метод | Путь | Необходимое право | Описание |
| --- | --- | --- | --- |
| GET | `/api/waf/logs` | `waf:read` | Просмотр журнала работы модуля |
| GET | `/api/waf/logs/sources` | `waf:read` | Список всех источников журналов модуля |
| GET | `/api/waf/logs/export` | `waf:read` | Экспорт журналов модуля |
| GET | `/api/waf/logs/context` | `waf:read` | Просмотр контекста записи журнала модуля |
| GET | `/api/waf/logs/stats` | `waf:read` | Обзор аномалий журнала модуля |
| GET | `/api/waf/logs/debug` | `waf:read` | Просмотр состояния временной отладки журналов модуля |
| POST | `/api/waf/logs/debug` | `waf:write` | Временно включить уровень отладки журналов модуля |
| DELETE | `/api/waf/logs/debug` | `waf:write` | Завершить временную отладку журналов модуля |
| DELETE | `/api/waf/logs` | `waf:write` | Очистить журнал работы модуля |
| GET | `/api/waf/instances` | `waf:read` | Список: Экземпляр WAF |
| POST | `/api/waf/instances` | `waf:write` | Добавить: Экземпляр WAF |
| POST | `/api/waf/instances/{key}/copy` | `waf:write` | Дублировать: Экземпляр WAF |
| PUT | `/api/waf/instances/{key}` | `waf:write` | Изменить: Экземпляр WAF |
| DELETE | `/api/waf/instances/{key}` | `waf:write` | Удалить: Экземпляр WAF |
| PUT | `/api/waf/instances/{key}/enable` | `waf:write` | Включить или отключить: Экземпляр WAF |
| PUT | `/api/waf/instances-order` | `waf:write` | Изменить порядок: Экземпляр WAF |
| PUT | `/api/waf/instances-enable` | `waf:write` | Пакетно включить или отключить: Экземпляр WAF |
| POST | `/api/waf/instances-delete` | `waf:write` | Пакетно удалить: Экземпляр WAF |
| PUT | `/api/waf/instances-group` | `waf:write` | Задать группу сразу для нескольких: Экземпляр WAF |
| POST | `/api/waf/safeline/test` | `waf:write` | Проверить движок обнаружения SafeLine |
| GET | `/api/waf/crs` | `waf:read` | Список файлов правил OWASP CRS |
| GET | `/api/waf/crs/{file}` | `waf:read` | Прочитать один файл правил CRS |

## Веб-служба

| Метод | Путь | Необходимое право | Описание |
| --- | --- | --- | --- |
| GET | `/api/webservice/logs` | `webservice:read` | Просмотр журнала работы модуля |
| GET | `/api/webservice/logs/sources` | `webservice:read` | Список всех источников журналов модуля |
| GET | `/api/webservice/logs/export` | `webservice:read` | Экспорт журналов модуля |
| GET | `/api/webservice/logs/context` | `webservice:read` | Просмотр контекста записи журнала модуля |
| GET | `/api/webservice/logs/stats` | `webservice:read` | Обзор аномалий журнала модуля |
| GET | `/api/webservice/logs/debug` | `webservice:read` | Просмотр состояния временной отладки журналов модуля |
| POST | `/api/webservice/logs/debug` | `webservice:write` | Временно включить уровень отладки журналов модуля |
| DELETE | `/api/webservice/logs/debug` | `webservice:write` | Завершить временную отладку журналов модуля |
| DELETE | `/api/webservice/logs` | `webservice:write` | Очистить журнал работы модуля |
| GET | `/api/webservice/listeners` | `webservice:read` | Список: Прослушивание веб-службы |
| POST | `/api/webservice/listeners` | `webservice:write` | Добавить: Прослушивание веб-службы |
| POST | `/api/webservice/listeners/{key}/copy` | `webservice:write` | Дублировать: Прослушивание веб-службы |
| PUT | `/api/webservice/listeners/{key}` | `webservice:write` | Изменить: Прослушивание веб-службы |
| DELETE | `/api/webservice/listeners/{key}` | `webservice:write` | Удалить: Прослушивание веб-службы |
| PUT | `/api/webservice/listeners/{key}/enable` | `webservice:write` | Включить или отключить: Прослушивание веб-службы |
| PUT | `/api/webservice/listeners-order` | `webservice:write` | Изменить порядок: Прослушивание веб-службы |
| PUT | `/api/webservice/listeners-enable` | `webservice:write` | Пакетно включить или отключить: Прослушивание веб-службы |
| POST | `/api/webservice/listeners-delete` | `webservice:write` | Пакетно удалить: Прослушивание веб-службы |
| GET | `/api/webservice/iplists` | `webservice:read` | Список подписных списков IP |
| POST | `/api/webservice/iplists` | `webservice:write` | Добавить: Подписной список IP |
| POST | `/api/webservice/iplists/{key}/copy` | `webservice:write` | Дублировать: Подписной список IP |
| PUT | `/api/webservice/iplists/{key}` | `webservice:write` | Изменить: Подписной список IP |
| DELETE | `/api/webservice/iplists/{key}` | `webservice:write` | Удалить: Подписной список IP |
| PUT | `/api/webservice/iplists/{key}/enable` | `webservice:write` | Включить или отключить: Подписной список IP |
| PUT | `/api/webservice/iplists-order` | `webservice:write` | Изменить порядок: Подписной список IP |
| PUT | `/api/webservice/iplists-enable` | `webservice:write` | Пакетно включить или отключить: Подписной список IP |
| POST | `/api/webservice/iplists-delete` | `webservice:write` | Пакетно удалить: Подписной список IP |
| POST | `/api/webservice/iplists/{key}/refresh` | `webservice:write` | Обновить подписной список IP сейчас |
| GET | `/api/webservice/errorpages` | `webservice:read` | Список пользовательских страниц ошибок (без содержимого страниц) |
| POST | `/api/webservice/errorpages` | `webservice:write` | Добавить пользовательскую страницу ошибки: загруженная страница очищается перед сохранением, для файловой страницы проверяется доступность файла |
| GET | `/api/webservice/errorpages/{key}` | `webservice:read` | Получить пользовательскую страницу ошибки (вместе с содержимым страницы) |
| PUT | `/api/webservice/errorpages/{key}` | `webservice:write` | Изменить пользовательскую страницу ошибки |
| DELETE | `/api/webservice/errorpages/{key}` | `webservice:write` | Удалить пользовательскую страницу ошибки (отклоняется, пока её используют сайты) |
| POST | `/api/webservice/errorpages/check` | `webservice:write` | Проверяет безопасность и работоспособность страницы и создаёт предпросмотр без сохранения |
| GET | `/api/webservice/errorpages/styles` | `webservice:read` | Предпросмотр стиля по умолчанию и всех встроенных стилей; ?code= задаёт код состояния (по умолчанию 502) |
| GET | `/api/webservice/errorpages/{key}/preview` | `webservice:read` | Предпросмотр пользовательской страницы ошибки; ?code= задаёт код состояния (по умолчанию 502) |
| GET | `/api/webservice/panels` | `webservice:read` | Список: Панели навигации |
| POST | `/api/webservice/panels` | `webservice:write` | Добавить: Панели навигации |
| POST | `/api/webservice/panels/{key}/copy` | `webservice:write` | Дублировать: Панели навигации |
| PUT | `/api/webservice/panels/{key}` | `webservice:write` | Изменить: Панели навигации |
| DELETE | `/api/webservice/panels/{key}` | `webservice:write` | Удалить: Панели навигации |
| PUT | `/api/webservice/panels/{key}/enable` | `webservice:write` | Включить или отключить: Панели навигации |
| PUT | `/api/webservice/panels-order` | `webservice:write` | Изменить порядок: Панели навигации |
| PUT | `/api/webservice/panels-enable` | `webservice:write` | Пакетно включить или отключить: Панели навигации |
| POST | `/api/webservice/panels-delete` | `webservice:write` | Пакетно удалить: Панели навигации |
| PUT | `/api/webservice/panels-group` | `webservice:write` | Задать группу сразу для нескольких: Панели навигации |
| POST | `/api/webservice/panels/preview` | `webservice:write` | Предпросмотр панели навигации |
| GET | `/api/webservice/panels/icons` | `webservice:read` | Встроенные значки панелей навигации |
| POST | `/api/webservice/panels/sunpanel` | `webservice:write` | Преобразовать конфигурацию Sun-Panel |
| POST | `/api/webservice/panels/favicon` | `webservice:write` | Получить значок сайта по адресам ссылки: адреса проверяются по порядку, читаются значки, объявленные на странице и в её Web App Manifest, иначе используется /favicon.ico; возвращается изображение data:image без сохранения. Адреса должны быть http/https без переменных |
| GET | `/api/webservice/maintenance` | `webservice:read` | Список: Планы обслуживания |
| POST | `/api/webservice/maintenance` | `webservice:write` | Добавить: Планы обслуживания |
| POST | `/api/webservice/maintenance/{key}/copy` | `webservice:write` | Дублировать: Планы обслуживания |
| PUT | `/api/webservice/maintenance/{key}` | `webservice:write` | Изменить: Планы обслуживания |
| DELETE | `/api/webservice/maintenance/{key}` | `webservice:write` | Удалить: Планы обслуживания |
| PUT | `/api/webservice/maintenance/{key}/enable` | `webservice:write` | Включить или отключить: Планы обслуживания |
| PUT | `/api/webservice/maintenance-order` | `webservice:write` | Изменить порядок: Планы обслуживания |
| PUT | `/api/webservice/maintenance-enable` | `webservice:write` | Пакетно включить или отключить: Планы обслуживания |
| POST | `/api/webservice/maintenance-delete` | `webservice:write` | Пакетно удалить: Планы обслуживания |
| GET | `/api/webservice/users` | `webservice:read` | Получить общих пользователей и поставщика удостоверений OIDC |
| PUT | `/api/webservice/users` | `webservice:write` | Сохранить общих пользователей и поставщика удостоверений OIDC, массово настроить сайты |
| DELETE | `/api/webservice/users/{id}/passkeys/{cred}` | `webservice:write` | Удаляет Passkey общего пользователя (id — ID общего пользователя, cred — идентификатор Passkey); Passkey регистрирует только сам пользователь, администратор может лишь удалять их, например при потере устройства |
| POST | `/api/webservice/sites/batch` | `webservice:write` | Пакетные операции с сайтами: включение, отключение, удаление, добавление, удаление или замена доменов, изменение некоторых опций и перенос в другой слушатель; сохраняется только если все сайты прошли проверку, при ошибке ничего не меняется |
| GET | `/api/webservice/cache` | `webservice:read` | Число записей и объём кэша ответов сайта (?listener=&site=) |
| POST | `/api/webservice/cache/purge` | `webservice:write` | Очищает кэш ответов сайта: оставьте path пустым, чтобы очистить всё, иначе удаляются только записи с совпадающим путём (синтаксис как у путей правил кэша, поддерживается *) |
| POST | `/api/webservice/listeners/{key}/ech/rotate` | `webservice:write` | Меняет ключ ECH слушателя: новый ключ действует сразу, предыдущий продолжает расшифровывать; возвращает представление слушателя, где ech.configList — новая конфигурация для записи HTTPS |
| POST | `/api/webservice/import/nginx` | `webservice:write` | Импорт конфигурации nginx |
| GET | `/api/webservice/settings` | `webservice:read` | Чтение глобальных настроек веб-службы |
| GET | `/api/webservice/settings/secrets/totp` | `webservice:write` | Показать секреты TOTP общих пользователей открытым текстом (по имени пользователя) |
| GET | `/api/webservice/settings/secrets/oauth` | `webservice:write` | Показать Client Secret сторонних входов открытым текстом (по идентификатору способа входа) |
| GET | `/api/webservice/settings/secrets/marker` | `webservice:write` | Показать ключ метки аутентификации открытым текстом (authMarkerKey) |
| POST | `/api/webservice/totp-secret` | `webservice:write` | Создать новый ключ TOTP для общего пользователя (не сохраняется; действует после сохранения настроек) |
| PUT | `/api/webservice/settings` | `webservice:write` | Сохранить глобальные настройки веб-службы |
| GET | `/api/webservice/stats` | `webservice:read` | Поминутная статистика сайта (?listener=&site=&minutes=) |
| GET | `/api/webservice/metrics` | `webservice:read` | Метрики в текстовом формате Prometheus |
| GET | `/api/webservice/topology` | `webservice:read` | Снимок топологии веб-сервисов |
| GET | `/api/webservice/route-match` | `webservice:read` | Пробное сопоставление маршрута запроса: по адресу доступа (?url=&method=&listener=&ip=) возвращает слушатель, сайт, правило пути и причину, по которым пойдёт запрос; результат берётся из работающих слушателей и совпадает с реальной обработкой, а этапы, зависящие от адреса посетителя, состояния входа и т. п., помечаются как определяемые во время выполнения |
| GET | `/api/webservice/cert-impact` | `webservice:read,ssl:read` | Влияние смены сертификата (?cert=key сертификата): перечисляет домены сайтов, которые сейчас обслуживаются по HTTPS с этим сертификатом, и сертификаты, которые будут использоваться при рукопожатии после его удаления или отключения (пусто, если замены нет) |
| GET | `/api/webservice/site-templates` | `webservice:read` | Использовать существующий сайт как шаблон: перечисляет настройки, которые сайт обратного прокси может унаследовать (site, структура как у конфигурации сайта), без key, имени, доменов, бэкендов, примечаний, учётных записей и паролей, ссылок для общего доступа, бэкендов по путям, распределения по пользователям, исходящего прокси, значка сайта и точки «Разрешать после входа»; omitted содержит поля, которые заданы у сайта, но не вошли в шаблон |
| GET | `/api/webservice/visitors` | `webservice:read` | Список аудита посетителей |
| GET | `/api/webservice/visitors/detail` | `webservice:read` | Запись аудита одного посетителя |
| POST | `/api/webservice/visitors/delete` | `webservice:write` | Удалить записи аудита посетителей |
| GET | `/api/webservice/visitors/settings` | `webservice:read` | Получить настройки и состояние хранилища аудита посетителей |
| PUT | `/api/webservice/visitors/settings` | `webservice:write` | Сохранить настройки аудита посетителей |
| GET | `/api/webservice/topology/replay` | `webservice:read` | Обзор повтора топологии |
| GET | `/api/webservice/topology/replay/frame` | `webservice:read` | Снимок повтора топологии на момент |
| PUT | `/api/webservice/topology/replay/settings` | `webservice:write` | Изменить настройки повтора топологии |
| GET | `/api/webservice/loginpage` | `webservice:read` | Получить оформление страниц веб-аутентификации (вход, смена пароля, управление Passkey) и список встроенных стилей |
| PUT | `/api/webservice/loginpage` | `webservice:write` | Сохранить оформление страниц веб-аутентификации: стиль, основной цвет, фоновое изображение, логотип, заголовок, описание, логотип в подвале и пользовательский CSS |
| POST | `/api/webservice/loginpage/preview` | `webservice:write` | Сформировать предпросмотр страницы входа для оформления (можно несохранённого); если styles пуст, формируются стиль по умолчанию и все встроенные стили |
| POST | `/api/webservice/diagnose` | `webservice:write` | Проверка сайта |
| GET | `/api/webservice/connections` | `webservice:read` | Выполняющиеся и недавно завершённые длительные запросы сайта (?listener=&site=&q=) |
| POST | `/api/webservice/connections/close` | `webservice:write` | Разорвать выполняющийся запрос сайта с возможной блокировкой адреса источника (banSeconds -1 — навсегда) |
| GET | `/api/webservice/bans` | `webservice:read` | Заблокированные в данный момент IP |
| POST | `/api/webservice/bans` | `webservice:write` | Заблокировать IP вручную (seconds: 0 — 24 часа, -1 — навсегда) |
| DELETE | `/api/webservice/bans` | `webservice:write` | Снять блокировку (body: {"key": адрес}) |
| GET | `/api/webservice/geoip` | `webservice:read` | Состояние базы данных GeoIP |
| POST | `/api/webservice/geoip/upload` | `webservice:write` | Загрузить базу данных GeoIP (поле multipart file, .mmdb) |
| POST | `/api/webservice/geoip/download` | `webservice:write` | Скачать базу данных GeoIP (.mmdb) по адресу |
| DELETE | `/api/webservice/geoip` | `webservice:write` | Удалить базу данных GeoIP |
| GET | `/api/webservice/geoip/asn` | `webservice:read` | Статус базы данных ASN |
| GET | `/api/webservice/geoip/asn/search` | `webservice:read` | Поиск по всем номерам ASN и организациям в загруженной базе ASN (?q=запрос&ids=список&limit=50) |
| POST | `/api/webservice/geoip/asn/upload` | `webservice:write` | Загрузить базу ASN (multipart-поле file, .mmdb) |
| POST | `/api/webservice/geoip/asn/download` | `webservice:write` | Скачать базу ASN (.mmdb) по URL |
| DELETE | `/api/webservice/geoip/asn` | `webservice:write` | Удалить базу ASN |

## Защита от вторжений

| Метод | Путь | Необходимое право | Описание |
| --- | --- | --- | --- |
| GET | `/api/guard/logs` | `guard:read` | Просмотр журнала работы модуля |
| GET | `/api/guard/logs/sources` | `guard:read` | Список всех источников журналов модуля |
| GET | `/api/guard/logs/export` | `guard:read` | Экспорт журналов модуля |
| GET | `/api/guard/logs/context` | `guard:read` | Просмотр контекста записи журнала модуля |
| GET | `/api/guard/logs/stats` | `guard:read` | Обзор аномалий журнала модуля |
| GET | `/api/guard/logs/debug` | `guard:read` | Просмотр состояния временной отладки журналов модуля |
| POST | `/api/guard/logs/debug` | `guard:write` | Временно включить уровень отладки журналов модуля |
| DELETE | `/api/guard/logs/debug` | `guard:write` | Завершить временную отладку журналов модуля |
| DELETE | `/api/guard/logs` | `guard:write` | Очистить журнал работы модуля |
| GET | `/api/guard/jails` | `guard:read` | Список: правило защиты от вторжений |
| POST | `/api/guard/jails` | `guard:write` | Добавить: правило защиты от вторжений |
| POST | `/api/guard/jails/{key}/copy` | `guard:write` | Дублировать: правило защиты от вторжений |
| PUT | `/api/guard/jails/{key}` | `guard:write` | Изменить: правило защиты от вторжений |
| DELETE | `/api/guard/jails/{key}` | `guard:write` | Удалить: правило защиты от вторжений |
| PUT | `/api/guard/jails/{key}/enable` | `guard:write` | Включить или отключить: правило защиты от вторжений |
| PUT | `/api/guard/jails-order` | `guard:write` | Изменить порядок: правило защиты от вторжений |
| PUT | `/api/guard/jails-enable` | `guard:write` | Пакетно включить или отключить: правило защиты от вторжений |
| POST | `/api/guard/jails-delete` | `guard:write` | Пакетно удалить: правило защиты от вторжений |
| PUT | `/api/guard/jails-group` | `guard:write` | Задать группу сразу для нескольких: правило защиты от вторжений |
| GET | `/api/guard/presets` | `guard:read` | Шаблоны правил для распространённых сервисов |
| POST | `/api/guard/jails/test` | `guard:write` | Проверить правило журнала на примерах |
| GET | `/api/guard/status` | `guard:read` | Состояние синхронизации с брандмауэром и окружение |
| GET | `/api/guard/settings` | `guard:read` | Глобальные настройки |
| PUT | `/api/guard/settings` | `guard:write` | Изменить общие настройки |
| GET | `/api/guard/bans` | `guard:read` | Заблокированные сейчас IP |
| POST | `/api/guard/bans` | `guard:write` | Заблокировать IP или сеть вручную (seconds: 0 — срок по умолчанию, -1 — навсегда) |
| DELETE | `/api/guard/bans` | `guard:write` | Снять блокировку (body: {"key": адрес}) |
| GET | `/api/guard/firewall/rules` | `guard:read` | Правила, записанные Gately в системный брандмауэр (текст) |

## Стук по портам

| Метод | Путь | Необходимое право | Описание |
| --- | --- | --- | --- |
| GET | `/api/knock/logs` | `knock:read` | Просмотр журнала работы модуля |
| GET | `/api/knock/logs/sources` | `knock:read` | Список всех источников журналов модуля |
| GET | `/api/knock/logs/export` | `knock:read` | Экспорт журналов модуля |
| GET | `/api/knock/logs/context` | `knock:read` | Просмотр контекста записи журнала модуля |
| GET | `/api/knock/logs/stats` | `knock:read` | Обзор аномалий журнала модуля |
| GET | `/api/knock/logs/debug` | `knock:read` | Просмотр состояния временной отладки журналов модуля |
| POST | `/api/knock/logs/debug` | `knock:write` | Временно включить уровень отладки журналов модуля |
| DELETE | `/api/knock/logs/debug` | `knock:write` | Завершить временную отладку журналов модуля |
| DELETE | `/api/knock/logs` | `knock:write` | Очистить журнал работы модуля |
| GET | `/api/knock/rules` | `knock:read` | Список: Правила стука по портам |
| POST | `/api/knock/rules` | `knock:write` | Добавить: Правила стука по портам |
| POST | `/api/knock/rules/{key}/copy` | `knock:write` | Дублировать: Правила стука по портам |
| PUT | `/api/knock/rules/{key}` | `knock:write` | Изменить: Правила стука по портам |
| DELETE | `/api/knock/rules/{key}` | `knock:write` | Удалить: Правила стука по портам |
| PUT | `/api/knock/rules/{key}/enable` | `knock:write` | Включить или отключить: Правила стука по портам |
| PUT | `/api/knock/rules-order` | `knock:write` | Изменить порядок: Правила стука по портам |
| PUT | `/api/knock/rules-enable` | `knock:write` | Пакетно включить или отключить: Правила стука по портам |
| POST | `/api/knock/rules-delete` | `knock:write` | Пакетно удалить: Правила стука по портам |
| PUT | `/api/knock/rules-group` | `knock:write` | Задать группу сразу для нескольких: Правила стука по портам |
| GET | `/api/knock/rules/{key}/secrets` | `knock:write` | Показать секреты открытым текстом |
| GET | `/api/knock/settings` | `knock:read` | Глобальные настройки |
| PUT | `/api/knock/settings` | `knock:write` | Изменить общие настройки |
| GET | `/api/knock/status` | `knock:read` | Прослушивание, состояние блокировки брандмауэром и действующие разрешения |
| DELETE | `/api/knock/grants` | `knock:write` | Отзыв разрешения (body — {"addr": адрес, "rule": ключ правила}; если rule пуст, отзываются все разрешения этого адреса; адрес разрешения для подсети записывается как адрес/длина префикса) |
| GET | `/api/knock/firewall/rules` | `knock:read` | Правила блокировки, записанные Gately в системный брандмауэр (текст) |

## Wake-on-LAN

| Метод | Путь | Необходимое право | Описание |
| --- | --- | --- | --- |
| GET | `/api/wol/logs` | `wol:read` | Просмотр журнала работы модуля |
| GET | `/api/wol/logs/sources` | `wol:read` | Список всех источников журналов модуля |
| GET | `/api/wol/logs/export` | `wol:read` | Экспорт журналов модуля |
| GET | `/api/wol/logs/context` | `wol:read` | Просмотр контекста записи журнала модуля |
| GET | `/api/wol/logs/stats` | `wol:read` | Обзор аномалий журнала модуля |
| GET | `/api/wol/logs/debug` | `wol:read` | Просмотр состояния временной отладки журналов модуля |
| POST | `/api/wol/logs/debug` | `wol:write` | Временно включить уровень отладки журналов модуля |
| DELETE | `/api/wol/logs/debug` | `wol:write` | Завершить временную отладку журналов модуля |
| DELETE | `/api/wol/logs` | `wol:write` | Очистить журнал работы модуля |
| GET | `/api/wol/devices` | `wol:read` | Список: Разбудить устройство |
| POST | `/api/wol/devices` | `wol:write,webterminal:write` | Добавить: Разбудить устройство |
| POST | `/api/wol/devices/{key}/copy` | `wol:write,webterminal:write` | Дублировать: Разбудить устройство |
| PUT | `/api/wol/devices/{key}` | `wol:write,webterminal:write` | Изменить: Разбудить устройство |
| DELETE | `/api/wol/devices/{key}` | `wol:write` | Удалить: Разбудить устройство |
| PUT | `/api/wol/devices/{key}/enable` | `wol:write` | Включить или отключить: Разбудить устройство |
| PUT | `/api/wol/devices-order` | `wol:write` | Изменить порядок: Разбудить устройство |
| PUT | `/api/wol/devices-enable` | `wol:write` | Пакетно включить или отключить: Разбудить устройство |
| POST | `/api/wol/devices-delete` | `wol:write` | Пакетно удалить: Разбудить устройство |
| PUT | `/api/wol/devices-group` | `wol:write` | Задать группу сразу для нескольких: Разбудить устройство |
| GET | `/api/wol/devices/{key}/secrets` | `wol:write` | Показать секреты открытым текстом |
| POST | `/api/wol/devices/{key}/wake` | `wol:write` | Отправить на устройство magic-пакет пробуждения |
| POST | `/api/wol/devices/{key}/shutdown` | `wol:write,webterminal:write` | Удалённое выключение (способ через агента также позволяет перезагрузку и спящий режим) |
| GET | `/api/wol/agents` | `wol:read` | Сведения о подключении агентов, индексируются по key устройства |
| POST | `/api/wol/devices/{key}/agent-token` | `wol:write` | Создать токен агента заново; подключённые агенты будут сразу отключены |
| GET | `/api/wol/agent-script/{name}` | `wol:read` | Скачать скрипт агента (gately-agent.sh или gately-agent.ps1) |
| GET | `/api/wol/agent-scripts` | `wol:read` | SHA-256 скриптов агента по имени файла; команды установки проверяют по нему скачанный скрипт |
| GET | `/api/wol/status` | `wol:read` | Просмотр состояния устройства в сети |
| GET | `/api/wol/ssh-targets` | `wol:read,webterminal:read` | Список SSH-подключений для удалённого выключения |
| GET | `/api/wol/bemfa` | `wol:read` | Настройки Bemfa и состояние подключения |
| GET | `/api/wol/bemfa/secrets` | `wol:write` | Показать закрытый ключ Bemfa |
| PUT | `/api/wol/bemfa` | `wol:write` | Изменить настройки Bemfa |
| POST | `/api/wol/public/agent/poll` | Без входа | Длинный опрос команд агентом Wake-on-LAN |
| POST | `/api/wol/public/agent/ack` | Без входа | Агент Wake-on-LAN подтверждает команду или сообщает результат |
| GET | `/api/wol/public/agent/{name}` | Без входа | Скачать скрипт агента Wake-on-LAN |
| POST | `/api/wol/public/agent/{name}` | Без входа | Скачать скрипт агента Wake-on-LAN |

## Веб-терминал

| Метод | Путь | Необходимое право | Описание |
| --- | --- | --- | --- |
| GET | `/api/webterminal/logs` | `webterminal:read` | Просмотр журнала работы модуля |
| GET | `/api/webterminal/logs/sources` | `webterminal:read` | Список всех источников журналов модуля |
| GET | `/api/webterminal/logs/export` | `webterminal:read` | Экспорт журналов модуля |
| GET | `/api/webterminal/logs/context` | `webterminal:read` | Просмотр контекста записи журнала модуля |
| GET | `/api/webterminal/logs/stats` | `webterminal:read` | Обзор аномалий журнала модуля |
| GET | `/api/webterminal/logs/debug` | `webterminal:read` | Просмотр состояния временной отладки журналов модуля |
| POST | `/api/webterminal/logs/debug` | `webterminal:write` | Временно включить уровень отладки журналов модуля |
| DELETE | `/api/webterminal/logs/debug` | `webterminal:write` | Завершить временную отладку журналов модуля |
| DELETE | `/api/webterminal/logs` | `webterminal:write` | Очистить журнал работы модуля |
| GET | `/api/webterminal/connections` | `webterminal:read` | Список: Подключение терминала |
| POST | `/api/webterminal/connections` | `webterminal:write` | Добавить: Подключение терминала |
| POST | `/api/webterminal/connections/{key}/copy` | `webterminal:write` | Дублировать: Подключение терминала |
| PUT | `/api/webterminal/connections/{key}` | `webterminal:write` | Изменить: Подключение терминала |
| DELETE | `/api/webterminal/connections/{key}` | `webterminal:write` | Удалить: Подключение терминала |
| PUT | `/api/webterminal/connections/{key}/enable` | `webterminal:write` | Включить или отключить: Подключение терминала |
| PUT | `/api/webterminal/connections-order` | `webterminal:write` | Изменить порядок: Подключение терминала |
| PUT | `/api/webterminal/connections-enable` | `webterminal:write` | Пакетно включить или отключить: Подключение терминала |
| POST | `/api/webterminal/connections-delete` | `webterminal:write` | Пакетно удалить: Подключение терминала |
| PUT | `/api/webterminal/connections-group` | `webterminal:write` | Задать группу сразу для нескольких: Подключение терминала |
| GET | `/api/webterminal/connections/{key}/secrets` | `webterminal:write` | Показать секреты открытым текстом |
| DELETE | `/api/webterminal/connections/{key}/hostkey` | `webterminal:write` | Удалить записанные ключи хоста |
| POST | `/api/webterminal/connections/{key}/test` | `webterminal:write` | Проверить сохранённое подключение |
| POST | `/api/webterminal/connections/test` | `webterminal:write` | Проверить временные параметры подключения |
| PUT | `/api/webterminal/connections/{key}/quickaccess` | `webterminal:write` | Быстрый вход для настройки подключения |
| GET | `/api/webterminal/credentials` | `webterminal:read` | Список: Шаблон учётных данных терминала |
| POST | `/api/webterminal/credentials` | `webterminal:write` | Добавить: Шаблон учётных данных терминала |
| POST | `/api/webterminal/credentials/{key}/copy` | `webterminal:write` | Дублировать: Шаблон учётных данных терминала |
| PUT | `/api/webterminal/credentials/{key}` | `webterminal:write` | Изменить: Шаблон учётных данных терминала |
| DELETE | `/api/webterminal/credentials/{key}` | `webterminal:write` | Удалить: Шаблон учётных данных терминала |
| PUT | `/api/webterminal/credentials/{key}/enable` | `webterminal:write` | Включить или отключить: Шаблон учётных данных терминала |
| PUT | `/api/webterminal/credentials-order` | `webterminal:write` | Изменить порядок: Шаблон учётных данных терминала |
| PUT | `/api/webterminal/credentials-enable` | `webterminal:write` | Пакетно включить или отключить: Шаблон учётных данных терминала |
| POST | `/api/webterminal/credentials-delete` | `webterminal:write` | Пакетно удалить: Шаблон учётных данных терминала |
| GET | `/api/webterminal/credentials/{key}/secrets` | `webterminal:write` | Показать секреты открытым текстом |
| GET | `/api/webterminal/connections/{key}/ws` | `webterminal:write` | Открыть сессию терминала (WebSocket) |
| GET | `/api/webterminal/sessions/{id}/ws` | `webterminal:write` | Подключиться к существующей сессии терминала (WebSocket) |
| GET | `/api/webterminal/sessions` | `webterminal:read` | Список сессий терминала |
| GET | `/api/webterminal/sessions/{id}` | `webterminal:read` | Просмотр сведений о сессии терминала |
| PUT | `/api/webterminal/sessions/{id}/remark` | `webterminal:write` | Изменить заметку сессии терминала |
| GET | `/api/webterminal/sessions/{id}/stats` | `webterminal:read` | Просмотр статистики сессий терминала |
| DELETE | `/api/webterminal/sessions/{id}` | `webterminal:write` | Закрыть сессию терминала |
| GET | `/api/webterminal/security` | Только сессия входа | Просмотр состояния настроек безопасности терминала |
| POST | `/api/webterminal/security/agreement` | Только сессия входа | Подтвердить соглашение об использовании терминала |
| POST | `/api/webterminal/security/2fa/setup` | Только сессия входа | Сгенерировать ключ двухфакторной аутентификации терминала |
| POST | `/api/webterminal/security/2fa/enable` | Только сессия входа | Включить двухфакторную аутентификацию терминала |
| POST | `/api/webterminal/security/2fa/disable` | Только сессия входа | Отключить двухфакторную аутентификацию терминала |
| POST | `/api/webterminal/security/verify2fa` | Только сессия входа | Проверить код двухфакторной аутентификации терминала |
| GET | `/api/webterminal/security/check2fa` | Только сессия входа | Проверить, пройдена ли двухфакторная аутентификация терминала |
| GET | `/api/webterminal/sftp/{key}/list` | `webterminal:write` | Список удалённых каталогов |
| GET | `/api/webterminal/sftp/{key}/read` | `webterminal:write` | Чтение удалённого файла |
| POST | `/api/webterminal/sftp/{key}/write` | `webterminal:write` | Записать удалённый файл |
| POST | `/api/webterminal/sftp/{key}/upload` | `webterminal:write` | Загрузить файл на удалённый хост |
| POST | `/api/webterminal/sftp/{key}/mkdir` | `webterminal:write` | Создать удалённый каталог |
| POST | `/api/webterminal/sftp/{key}/touch` | `webterminal:write` | Создать пустой удалённый файл |
| POST | `/api/webterminal/sftp/{key}/rename` | `webterminal:write` | Переименовать или переместить удалённый файл |
| POST | `/api/webterminal/sftp/{key}/copy` | `webterminal:write` | Копировать удалённый файл |
| POST | `/api/webterminal/sftp/{key}/chmod` | `webterminal:write` | Изменить права удалённого файла |
| DELETE | `/api/webterminal/sftp/{key}/remove` | `webterminal:write` | Удалить удалённый файл |
| POST | `/api/webterminal/sftp/{key}/compress` | `webterminal:write` | Архивировать файлы на удалённом хосте |
| POST | `/api/webterminal/sftp/{key}/decompress` | `webterminal:write` | Распаковать файлы на удалённом хосте |
| GET | `/api/webterminal/sftp/{key}/preview-archive` | `webterminal:write` | Предпросмотр содержимого удалённого архива |
| GET | `/api/webterminal/settings` | `webterminal:read` | Чтение настроек веб-терминала |
| PUT | `/api/webterminal/settings` | `webterminal:write` | Сохранить настройки веб-терминала |
| GET | `/api/webterminal/shells` | `webterminal:read` | Список доступных на этой машине оболочек (Shell) |
| GET | `/api/webterminal/globalshortcuts` | `webterminal:read` | Чтение глобальных быстрых команд |
| PUT | `/api/webterminal/globalshortcuts` | `webterminal:write` | Сохранить глобальные быстрые команды |
| GET | `/api/webterminal/splitlayout` | `webterminal:read` | Чтение раскладки разделённых панелей |
| PUT | `/api/webterminal/splitlayout` | `webterminal:write` | Сохранить раскладку разделённых панелей |
| DELETE | `/api/webterminal/splitlayout` | `webterminal:write` | Сбросить раскладку разделённых панелей |

## Запланированная задача

| Метод | Путь | Необходимое право | Описание |
| --- | --- | --- | --- |
| GET | `/api/cron/logs` | `cron:read` | Просмотр журнала работы модуля |
| GET | `/api/cron/logs/sources` | `cron:read` | Список всех источников журналов модуля |
| GET | `/api/cron/logs/export` | `cron:read` | Экспорт журналов модуля |
| GET | `/api/cron/logs/context` | `cron:read` | Просмотр контекста записи журнала модуля |
| GET | `/api/cron/logs/stats` | `cron:read` | Обзор аномалий журнала модуля |
| GET | `/api/cron/logs/debug` | `cron:read` | Просмотр состояния временной отладки журналов модуля |
| POST | `/api/cron/logs/debug` | `cron:write` | Временно включить уровень отладки журналов модуля |
| DELETE | `/api/cron/logs/debug` | `cron:write` | Завершить временную отладку журналов модуля |
| DELETE | `/api/cron/logs` | `cron:write` | Очистить журнал работы модуля |
| GET | `/api/cron/tasks` | `cron:read` | Список: Запланированная задача |
| POST | `/api/cron/tasks` | `cron:write` | Добавить: Запланированная задача |
| POST | `/api/cron/tasks/{key}/copy` | `cron:write` | Дублировать: Запланированная задача |
| PUT | `/api/cron/tasks/{key}` | `cron:write` | Изменить: Запланированная задача |
| DELETE | `/api/cron/tasks/{key}` | `cron:write` | Удалить: Запланированная задача |
| PUT | `/api/cron/tasks/{key}/enable` | `cron:write` | Включить или отключить: Запланированная задача |
| PUT | `/api/cron/tasks-order` | `cron:write` | Изменить порядок: Запланированная задача |
| PUT | `/api/cron/tasks-enable` | `cron:write` | Пакетно включить или отключить: Запланированная задача |
| POST | `/api/cron/tasks-delete` | `cron:write` | Пакетно удалить: Запланированная задача |
| PUT | `/api/cron/tasks-group` | `cron:write` | Задать группу сразу для нескольких: Запланированная задача |
| POST | `/api/cron/tasks/{key}/run` | `cron:write` | Немедленно выполнить запланированную задачу |
| POST | `/api/cron/test` | Только сессия входа | Однократно выполняет (возможно, ещё не сохранённое) задание в тестовом режиме (без записи в историю и повторов); возвращает значения переменных и запрос с ответом или вывод команды |
| POST | `/api/cron/parse` | `cron:write` | Разобрать выражение Cron и показать предпросмотр |

## Управление Docker

| Метод | Путь | Необходимое право | Описание |
| --- | --- | --- | --- |
| GET | `/api/docker/logs` | `docker:read` | Просмотр журнала работы модуля |
| GET | `/api/docker/logs/sources` | `docker:read` | Список всех источников журналов модуля |
| GET | `/api/docker/logs/export` | `docker:read` | Экспорт журналов модуля |
| GET | `/api/docker/logs/context` | `docker:read` | Просмотр контекста записи журнала модуля |
| GET | `/api/docker/logs/stats` | `docker:read` | Обзор аномалий журнала модуля |
| GET | `/api/docker/logs/debug` | `docker:read` | Просмотр состояния временной отладки журналов модуля |
| POST | `/api/docker/logs/debug` | `docker:write` | Временно включить уровень отладки журналов модуля |
| DELETE | `/api/docker/logs/debug` | `docker:write` | Завершить временную отладку журналов модуля |
| DELETE | `/api/docker/logs` | `docker:write` | Очистить журнал работы модуля |
| GET | `/api/docker/tasks` | `docker:read` | Список фоновых задач |
| GET | `/api/docker/tasks/{id}` | `docker:read` | Просмотр хода выполнения и вывода фоновой задачи |
| POST | `/api/docker/tasks/{id}/cancel` | `docker:write` | Отменить выполняемую фоновую задачу |
| DELETE | `/api/docker/tasks` | `docker:write` | Очистить завершённые фоновые задачи |
| GET | `/api/docker/images` | `docker:read` | Список образов |
| POST | `/api/docker/images/pull` | `docker:write` | Загрузить образ |
| POST | `/api/docker/images/push` | `docker:write` | Отправить образ |
| POST | `/api/docker/images/search` | `docker:write` | Поиск образов |
| POST | `/api/docker/images/load` | `docker:write` | Импортировать файл образа |
| POST | `/api/docker/images/build` | `docker:write` | Собрать образ |
| GET | `/api/docker/images/{id}` | `docker:read` | Просмотр сведений об образе |
| POST | `/api/docker/images/{id}/tag` | `docker:write` | Присвоить тег образу |
| DELETE | `/api/docker/images/{id}` | `docker:write` | Удалить образ |
| GET | `/api/docker/images/{id}/export` | `docker:write` | Экспортировать образ |
| GET | `/api/docker/networks` | `docker:read` | Список сетей |
| POST | `/api/docker/networks` | `docker:write` | Создать сеть |
| DELETE | `/api/docker/networks/{id}` | `docker:write` | Удалить сеть |
| POST | `/api/docker/networks/{id}/connect` | `docker:write` | Подключить контейнер к сети |
| POST | `/api/docker/networks/{id}/disconnect` | `docker:write` | Отключить контейнер от сети |
| GET | `/api/docker/volumes` | `docker:read` | Список томов |
| POST | `/api/docker/volumes` | `docker:write` | Создать том данных |
| DELETE | `/api/docker/volumes/{name}` | `docker:write` | Удалить том данных |
| GET | `/api/docker/volumes/{name}/export` | `docker:write` | Экспортировать том данных |
| POST | `/api/docker/volumes/{name}/import` | `docker:write` | Импортировать данные в том |
| GET | `/api/docker/compose/projects` | `docker:read` | Список проектов Compose |
| POST | `/api/docker/compose/projects` | `docker:write` | Создать проект Compose |
| POST | `/api/docker/compose/{project}/up` | `docker:write` | Запустить проект Compose |
| POST | `/api/docker/compose/{project}/pull` | `docker:write` | Загрузить образы проекта Compose |
| POST | `/api/docker/compose/{project}/{action}` | `docker:write` | Выполнить операцию над проектом Compose |
| GET | `/api/docker/compose/{project}/config` | `docker:write` | Чтение файла конфигурации Compose |
| PUT | `/api/docker/compose/{project}/config` | `docker:write` | Сохранить файл конфигурации Compose |
| GET | `/api/docker/compose/{project}/logs` | `docker:read` | Просмотр журнала проекта Compose |
| DELETE | `/api/docker/compose/{project}` | `docker:write` | Удалить проект Compose |
| GET | `/api/docker/info` | `docker:read` | Просмотр информации о движке Docker |
| GET | `/api/docker/disk-usage` | `docker:read` | Просмотр использования диска Docker |
| POST | `/api/docker/prune` | `docker:write` | Очистить неиспользуемые ресурсы Docker |
| GET | `/api/docker/settings` | `docker:read` | Чтение настроек модуля Docker |
| PUT | `/api/docker/settings` | `docker:write` | Сохранить настройки модуля Docker |
| GET | `/api/docker/settings/secrets` | `docker:write` | Показать пароли реестров открытым текстом (ключи `registry:<адрес реестра>`) |
| GET | `/api/docker/containers` | `docker:read` | Список контейнеров |
| POST | `/api/docker/containers` | `docker:write` | Создать контейнер |
| POST | `/api/docker/containers/check-all` | `docker:write` | Проверить обновления образов всех контейнеров |
| POST | `/api/docker/containers/upgrade-batch` | `docker:write` | Пакетное обновление контейнеров |
| POST | `/api/docker/images/upgrade-check` | `docker:write` | Проверить, есть ли новая версия образа |
| GET | `/api/docker/containers/{id}` | `docker:read` | Просмотр сведений о контейнере |
| GET | `/api/docker/containers/{id}/secrets` | `docker:write` | Просмотр переменных окружения и команды запуска контейнера в открытом виде |
| DELETE | `/api/docker/containers/{id}` | `docker:write` | Удалить контейнер |
| POST | `/api/docker/containers/{id}/edit` | `docker:write` | Изменить конфигурацию контейнера и пересоздать его |
| POST | `/api/docker/containers/{id}/rename` | `docker:write` | Переименовать контейнер |
| POST | `/api/docker/containers/{id}/commit` | `docker:write` | Сохранить контейнер как образ |
| POST | `/api/docker/containers/{id}/check` | `docker:write` | Проверить, есть ли обновления образа контейнера |
| POST | `/api/docker/containers/{id}/upgrade` | `docker:write` | Обновить образ контейнера и пересоздать контейнер |
| POST | `/api/docker/containers/{id}/{action}` | `docker:write` | Выполнить операцию над контейнером |
| GET | `/api/docker/containers/{id}/logs` | `docker:read` | Просмотр журнала контейнера |
| GET | `/api/docker/containers/{id}/stats` | `docker:read` | Просмотр использования ресурсов контейнером |
| GET | `/api/docker/containers/{id}/processes` | `docker:read` | Просмотр процессов внутри контейнера |
| GET | `/api/docker/containers/{id}/files/list` | `docker:write` | Список каталогов внутри контейнера |
| GET | `/api/docker/containers/{id}/files/read` | `docker:write` | Чтение файла внутри контейнера |
| GET | `/api/docker/containers/{id}/files/download` | `docker:write` | Скачать файл из контейнера |
| POST | `/api/docker/containers/{id}/files/write` | `docker:write` | Записать файл внутри контейнера |
| POST | `/api/docker/containers/{id}/files/mkdir` | `docker:write` | Создать каталог внутри контейнера |
| POST | `/api/docker/containers/{id}/files/rename` | `docker:write` | Переименовать файл внутри контейнера |
| POST | `/api/docker/containers/{id}/files/upload` | `docker:write` | Загрузить файл в контейнер |
| DELETE | `/api/docker/containers/{id}/files` | `docker:write` | Удалить файл внутри контейнера |
| GET | `/api/docker/containers/{id}/exec` | `docker:write` | Открыть терминал внутри контейнера (WebSocket) |

## WebDAV-сервер

| Метод | Путь | Необходимое право | Описание |
| --- | --- | --- | --- |
| GET | `/api/webdav/logs` | `webdav:read` | Просмотр журнала работы модуля |
| GET | `/api/webdav/logs/sources` | `webdav:read` | Список всех источников журналов модуля |
| GET | `/api/webdav/logs/export` | `webdav:read` | Экспорт журналов модуля |
| GET | `/api/webdav/logs/context` | `webdav:read` | Просмотр контекста записи журнала модуля |
| GET | `/api/webdav/logs/stats` | `webdav:read` | Обзор аномалий журнала модуля |
| GET | `/api/webdav/logs/debug` | `webdav:read` | Просмотр состояния временной отладки журналов модуля |
| POST | `/api/webdav/logs/debug` | `webdav:write` | Временно включить уровень отладки журналов модуля |
| DELETE | `/api/webdav/logs/debug` | `webdav:write` | Завершить временную отладку журналов модуля |
| DELETE | `/api/webdav/logs` | `webdav:write` | Очистить журнал работы модуля |
| GET | `/api/webdav/settings` | `webdav:read` | Чтение настроек WebDAV |
| GET | `/api/webdav/settings/secrets` | `webdav:write` | Показать пароли локальных пользователей открытым текстом |
| GET | `/api/webdav/shared-users` | `webdav:read` | Получить общих пользователей файловых служб (старый метод) |
| PUT | `/api/webdav/shared-users` | `webdav:write,ftp:write,smb:write` | Сохранить общих пользователей файловых служб (старый метод) |
| PUT | `/api/webdav/settings` | `webdav:write` | Сохранить настройки WebDAV |

## Служба FTP

| Метод | Путь | Необходимое право | Описание |
| --- | --- | --- | --- |
| GET | `/api/ftp/logs` | `ftp:read` | Просмотр журнала работы модуля |
| GET | `/api/ftp/logs/sources` | `ftp:read` | Список всех источников журналов модуля |
| GET | `/api/ftp/logs/export` | `ftp:read` | Экспорт журналов модуля |
| GET | `/api/ftp/logs/context` | `ftp:read` | Просмотр контекста записи журнала модуля |
| GET | `/api/ftp/logs/stats` | `ftp:read` | Обзор аномалий журнала модуля |
| GET | `/api/ftp/logs/debug` | `ftp:read` | Просмотр состояния временной отладки журналов модуля |
| POST | `/api/ftp/logs/debug` | `ftp:write` | Временно включить уровень отладки журналов модуля |
| DELETE | `/api/ftp/logs/debug` | `ftp:write` | Завершить временную отладку журналов модуля |
| DELETE | `/api/ftp/logs` | `ftp:write` | Очистить журнал работы модуля |
| GET | `/api/ftp/settings` | `ftp:read` | Чтение настроек FTP |
| GET | `/api/ftp/settings/secrets` | `ftp:write` | Показать пароли локальных пользователей открытым текстом |
| GET | `/api/ftp/shared-users` | `ftp:read` | Получить общих пользователей файловых служб (старый метод) |
| PUT | `/api/ftp/shared-users` | `webdav:write,ftp:write,smb:write` | Сохранить общих пользователей файловых служб (старый метод) |
| PUT | `/api/ftp/settings` | `ftp:write` | Сохранить настройки FTP |

## Служба SMB

| Метод | Путь | Необходимое право | Описание |
| --- | --- | --- | --- |
| GET | `/api/smb/logs` | `smb:read` | Просмотр журнала работы модуля |
| GET | `/api/smb/logs/sources` | `smb:read` | Список всех источников журналов модуля |
| GET | `/api/smb/logs/export` | `smb:read` | Экспорт журналов модуля |
| GET | `/api/smb/logs/context` | `smb:read` | Просмотр контекста записи журнала модуля |
| GET | `/api/smb/logs/stats` | `smb:read` | Обзор аномалий журнала модуля |
| GET | `/api/smb/logs/debug` | `smb:read` | Просмотр состояния временной отладки журналов модуля |
| POST | `/api/smb/logs/debug` | `smb:write` | Временно включить уровень отладки журналов модуля |
| DELETE | `/api/smb/logs/debug` | `smb:write` | Завершить временную отладку журналов модуля |
| DELETE | `/api/smb/logs` | `smb:write` | Очистить журнал работы модуля |
| GET | `/api/smb/settings` | `smb:read` | Получить настройки SMB |
| GET | `/api/smb/settings/secrets` | `smb:write` | Показать пароли локальных пользователей открытым текстом |
| GET | `/api/smb/shared-users` | `smb:read` | Получить общих пользователей файловых служб (старый метод) |
| PUT | `/api/smb/shared-users` | `webdav:write,ftp:write,smb:write` | Сохранить общих пользователей файловых служб (старый метод) |
| PUT | `/api/smb/settings` | `smb:write` | Сохранить настройки SMB |

## File Browser

| Метод | Путь | Необходимое право | Описание |
| --- | --- | --- | --- |
| GET | `/api/filebrowser/logs` | `filebrowser:read` | Просмотр журнала работы модуля |
| GET | `/api/filebrowser/logs/sources` | `filebrowser:read` | Список всех источников журналов модуля |
| GET | `/api/filebrowser/logs/export` | `filebrowser:read` | Экспорт журналов модуля |
| GET | `/api/filebrowser/logs/context` | `filebrowser:read` | Просмотр контекста записи журнала модуля |
| GET | `/api/filebrowser/logs/stats` | `filebrowser:read` | Обзор аномалий журнала модуля |
| GET | `/api/filebrowser/logs/debug` | `filebrowser:read` | Просмотр состояния временной отладки журналов модуля |
| POST | `/api/filebrowser/logs/debug` | `filebrowser:write` | Временно включить уровень отладки журналов модуля |
| DELETE | `/api/filebrowser/logs/debug` | `filebrowser:write` | Завершить временную отладку журналов модуля |
| DELETE | `/api/filebrowser/logs` | `filebrowser:write` | Очистить журнал работы модуля |
| GET | `/api/filebrowser/instances` | `filebrowser:read` | Список: Экземпляр File Browser |
| POST | `/api/filebrowser/instances` | `filebrowser:write` | Добавить: Экземпляр File Browser |
| POST | `/api/filebrowser/instances/{key}/copy` | `filebrowser:write` | Дублировать: Экземпляр File Browser |
| PUT | `/api/filebrowser/instances/{key}` | `filebrowser:write` | Изменить: Экземпляр File Browser |
| DELETE | `/api/filebrowser/instances/{key}` | `filebrowser:write` | Удалить: Экземпляр File Browser |
| PUT | `/api/filebrowser/instances/{key}/enable` | `filebrowser:write` | Включить или отключить: Экземпляр File Browser |
| PUT | `/api/filebrowser/instances-order` | `filebrowser:write` | Изменить порядок: Экземпляр File Browser |
| PUT | `/api/filebrowser/instances-enable` | `filebrowser:write` | Пакетно включить или отключить: Экземпляр File Browser |
| POST | `/api/filebrowser/instances-delete` | `filebrowser:write` | Пакетно удалить: Экземпляр File Browser |
| PUT | `/api/filebrowser/instances-group` | `filebrowser:write` | Задать группу сразу для нескольких: Экземпляр File Browser |
| GET | `/api/filebrowser/instances/{key}/secrets` | `filebrowser:write` | Показать секреты открытым текстом |
| POST | `/api/filebrowser/instances/{key}/restart` | `filebrowser:write` | Перезапустить экземпляр File Browser |
| GET | `/api/filebrowser/settings` | `filebrowser:read` | Получить настройки программы File Browser |
| PUT | `/api/filebrowser/settings` | `filebrowser:write` | Сохранить настройки программы File Browser |
| GET | `/api/filebrowser/install` | `filebrowser:read` | Просмотр сведений об установке и хода установки управляемой программы |
| POST | `/api/filebrowser/install` | `filebrowser:write` | Установить или обновить управляемую программу онлайн |
| POST | `/api/filebrowser/install/check` | `filebrowser:write` | Проверить обновления управляемой программы |
| POST | `/api/filebrowser/install/rollback` | `filebrowser:write` | Переключиться на сохранённую предыдущую версию |
| DELETE | `/api/filebrowser/install` | `filebrowser:write` | Удалить управляемую программу |
| DELETE | `/api/filebrowser/install/backups/{id}` | `filebrowser:write` | Удалить сохранённую предыдущую версию |
| POST | `/api/filebrowser/reset` | `filebrowser:write` | Сбросить настройки модуля по умолчанию |

## Монтирование хранилищ

| Метод | Путь | Необходимое право | Описание |
| --- | --- | --- | --- |
| GET | `/api/storage/logs` | `storage:read` | Просмотр журнала работы модуля |
| GET | `/api/storage/logs/sources` | `storage:read` | Список всех источников журналов модуля |
| GET | `/api/storage/logs/export` | `storage:read` | Экспорт журналов модуля |
| GET | `/api/storage/logs/context` | `storage:read` | Просмотр контекста записи журнала модуля |
| GET | `/api/storage/logs/stats` | `storage:read` | Обзор аномалий журнала модуля |
| GET | `/api/storage/logs/debug` | `storage:read` | Просмотр состояния временной отладки журналов модуля |
| POST | `/api/storage/logs/debug` | `storage:write` | Временно включить уровень отладки журналов модуля |
| DELETE | `/api/storage/logs/debug` | `storage:write` | Завершить временную отладку журналов модуля |
| DELETE | `/api/storage/logs` | `storage:write` | Очистить журнал работы модуля |
| GET | `/api/storage/mounts` | `storage:read` | Список: Монтирование хранилищ |
| POST | `/api/storage/mounts` | `storage:write` | Добавить: Монтирование хранилищ |
| POST | `/api/storage/mounts/{key}/copy` | `storage:write` | Дублировать: Монтирование хранилищ |
| PUT | `/api/storage/mounts/{key}` | `storage:write` | Изменить: Монтирование хранилищ |
| DELETE | `/api/storage/mounts/{key}` | `storage:write` | Удалить: Монтирование хранилищ |
| PUT | `/api/storage/mounts/{key}/enable` | `storage:write` | Включить или отключить: Монтирование хранилищ |
| PUT | `/api/storage/mounts-order` | `storage:write` | Изменить порядок: Монтирование хранилищ |
| PUT | `/api/storage/mounts-enable` | `storage:write` | Пакетно включить или отключить: Монтирование хранилищ |
| POST | `/api/storage/mounts-delete` | `storage:write` | Пакетно удалить: Монтирование хранилищ |
| PUT | `/api/storage/mounts-group` | `storage:write` | Задать группу сразу для нескольких: Монтирование хранилищ |
| GET | `/api/storage/mounts/{key}/secrets` | `storage:write` | Показать секреты открытым текстом |
| GET | `/api/storage/files/{key}/list` | `storage:write` | Список каталогов хранилища |
| GET | `/api/storage/files/{key}/download` | `storage:write` | Скачать файл из хранилища |
| POST | `/api/storage/files/{key}/upload` | `storage:write` | Загрузить файл в хранилище |
| POST | `/api/storage/files/{key}/mkdir` | `storage:write` | Создать каталог хранилища |
| POST | `/api/storage/files/{key}/rename` | `storage:write` | Переименовать или переместить файл хранилища |
| DELETE | `/api/storage/files/{key}` | `storage:write` | Удалить файл хранилища |

## Монтирование rclone

| Метод | Путь | Необходимое право | Описание |
| --- | --- | --- | --- |
| GET | `/api/rclone/logs` | `rclone:read` | Просмотр журнала работы модуля |
| GET | `/api/rclone/logs/sources` | `rclone:read` | Список всех источников журналов модуля |
| GET | `/api/rclone/logs/export` | `rclone:read` | Экспорт журналов модуля |
| GET | `/api/rclone/logs/context` | `rclone:read` | Просмотр контекста записи журнала модуля |
| GET | `/api/rclone/logs/stats` | `rclone:read` | Обзор аномалий журнала модуля |
| GET | `/api/rclone/logs/debug` | `rclone:read` | Просмотр состояния временной отладки журналов модуля |
| POST | `/api/rclone/logs/debug` | `rclone:write` | Временно включить уровень отладки журналов модуля |
| DELETE | `/api/rclone/logs/debug` | `rclone:write` | Завершить временную отладку журналов модуля |
| DELETE | `/api/rclone/logs` | `rclone:write` | Очистить журнал работы модуля |
| GET | `/api/rclone/mounts` | `rclone:read` | Список: Элемент |
| POST | `/api/rclone/mounts` | `rclone:write` | Добавить: Элемент |
| POST | `/api/rclone/mounts/{key}/copy` | `rclone:write` | Дублировать: Элемент |
| PUT | `/api/rclone/mounts/{key}` | `rclone:write` | Изменить: Элемент |
| DELETE | `/api/rclone/mounts/{key}` | `rclone:write` | Удалить: Элемент |
| PUT | `/api/rclone/mounts/{key}/enable` | `rclone:write` | Включить или отключить: Элемент |
| PUT | `/api/rclone/mounts-order` | `rclone:write` | Изменить порядок: Элемент |
| PUT | `/api/rclone/mounts-enable` | `rclone:write` | Пакетно включить или отключить: Элемент |
| POST | `/api/rclone/mounts-delete` | `rclone:write` | Пакетно удалить: Элемент |
| PUT | `/api/rclone/mounts-group` | `rclone:write` | Задать группу сразу для нескольких: Элемент |
| GET | `/api/rclone/mounts/{key}/secrets` | `rclone:write` | Показать секреты открытым текстом |
| POST | `/api/rclone/mounts/{key}/restart` | `rclone:write` | Перезапустить точку монтирования rclone |
| GET | `/api/rclone/settings` | `rclone:read` | Чтение настроек программы rclone |
| PUT | `/api/rclone/settings` | `rclone:write` | Сохранить настройки программы rclone |
| GET | `/api/rclone/install` | `rclone:read` | Просмотр сведений об установке и хода установки управляемой программы |
| POST | `/api/rclone/install` | `rclone:write` | Установить или обновить управляемую программу онлайн |
| POST | `/api/rclone/install/check` | `rclone:write` | Проверить обновления управляемой программы |
| POST | `/api/rclone/install/rollback` | `rclone:write` | Переключиться на сохранённую предыдущую версию |
| DELETE | `/api/rclone/install` | `rclone:write` | Удалить управляемую программу |
| DELETE | `/api/rclone/install/backups/{id}` | `rclone:write` | Удалить сохранённую предыдущую версию |
| POST | `/api/rclone/reset` | `rclone:write` | Сбросить настройки модуля по умолчанию |

## Центр уведомлений

| Метод | Путь | Необходимое право | Описание |
| --- | --- | --- | --- |
| GET | `/api/notify/logs` | `notify:read` | Просмотр журнала работы модуля |
| GET | `/api/notify/logs/sources` | `notify:read` | Список всех источников журналов модуля |
| GET | `/api/notify/logs/export` | `notify:read` | Экспорт журналов модуля |
| GET | `/api/notify/logs/context` | `notify:read` | Просмотр контекста записи журнала модуля |
| GET | `/api/notify/logs/stats` | `notify:read` | Обзор аномалий журнала модуля |
| GET | `/api/notify/logs/debug` | `notify:read` | Просмотр состояния временной отладки журналов модуля |
| POST | `/api/notify/logs/debug` | `notify:write` | Временно включить уровень отладки журналов модуля |
| DELETE | `/api/notify/logs/debug` | `notify:write` | Завершить временную отладку журналов модуля |
| DELETE | `/api/notify/logs` | `notify:write` | Очистить журнал работы модуля |
| GET | `/api/notify/channels` | `notify:read` | Список: Каналы уведомлений |
| POST | `/api/notify/channels` | `notify:write` | Добавить: Каналы уведомлений |
| POST | `/api/notify/channels/{key}/copy` | `notify:write` | Дублировать: Каналы уведомлений |
| PUT | `/api/notify/channels/{key}` | `notify:write` | Изменить: Каналы уведомлений |
| DELETE | `/api/notify/channels/{key}` | `notify:write` | Удалить: Каналы уведомлений |
| PUT | `/api/notify/channels/{key}/enable` | `notify:write` | Включить или отключить: Каналы уведомлений |
| PUT | `/api/notify/channels-order` | `notify:write` | Изменить порядок: Каналы уведомлений |
| PUT | `/api/notify/channels-enable` | `notify:write` | Пакетно включить или отключить: Каналы уведомлений |
| POST | `/api/notify/channels-delete` | `notify:write` | Пакетно удалить: Каналы уведомлений |
| PUT | `/api/notify/channels-group` | `notify:write` | Задать группу сразу для нескольких: Каналы уведомлений |
| GET | `/api/notify/channels/{key}/secrets` | `notify:write` | Показать секреты открытым текстом |
| GET | `/api/notify/rules` | `notify:read` | Список: Правила уведомлений |
| POST | `/api/notify/rules` | `notify:write` | Добавить: Правила уведомлений |
| POST | `/api/notify/rules/{key}/copy` | `notify:write` | Дублировать: Правила уведомлений |
| PUT | `/api/notify/rules/{key}` | `notify:write` | Изменить: Правила уведомлений |
| DELETE | `/api/notify/rules/{key}` | `notify:write` | Удалить: Правила уведомлений |
| PUT | `/api/notify/rules/{key}/enable` | `notify:write` | Включить или отключить: Правила уведомлений |
| PUT | `/api/notify/rules-order` | `notify:write` | Изменить порядок: Правила уведомлений |
| PUT | `/api/notify/rules-enable` | `notify:write` | Пакетно включить или отключить: Правила уведомлений |
| POST | `/api/notify/rules-delete` | `notify:write` | Пакетно удалить: Правила уведомлений |
| PUT | `/api/notify/rules-group` | `notify:write` | Задать группу сразу для нескольких: Правила уведомлений |
| GET | `/api/notify/settings` | `notify:read` | Получить настройки уведомлений |
| PUT | `/api/notify/settings` | `notify:write` | Сохранить настройки уведомлений |
| GET | `/api/notify/event-types` | `notify:read` | Типы событий, на которые можно подписаться |
| GET | `/api/notify/history` | `notify:read` | Последние записи доставки |
| POST | `/api/notify/channels/{key}/test` | Только сессия входа | Отправить тестовое уведомление в канал |
| POST | `/api/notify/channels/test-webhook` | Только сессия входа | Отправляет тестовое уведомление по (возможно, ещё не сохранённой) настройке канала Webhook; возвращает значения переменных, сформированный запрос и ответ |
| GET | `/api/notify/pending` | `notify:read` | Ожидающие уведомления |
| DELETE | `/api/notify/pending` | `notify:write` | Очистить ожидающие уведомления |

## ntfy

| Метод | Путь | Необходимое право | Описание |
| --- | --- | --- | --- |
| GET | `/api/ntfy/logs` | `ntfy:read` | Просмотр журнала работы модуля |
| GET | `/api/ntfy/logs/sources` | `ntfy:read` | Список всех источников журналов модуля |
| GET | `/api/ntfy/logs/export` | `ntfy:read` | Экспорт журналов модуля |
| GET | `/api/ntfy/logs/context` | `ntfy:read` | Просмотр контекста записи журнала модуля |
| GET | `/api/ntfy/logs/stats` | `ntfy:read` | Обзор аномалий журнала модуля |
| GET | `/api/ntfy/logs/debug` | `ntfy:read` | Просмотр состояния временной отладки журналов модуля |
| POST | `/api/ntfy/logs/debug` | `ntfy:write` | Временно включить уровень отладки журналов модуля |
| DELETE | `/api/ntfy/logs/debug` | `ntfy:write` | Завершить временную отладку журналов модуля |
| DELETE | `/api/ntfy/logs` | `ntfy:write` | Очистить журнал работы модуля |
| GET | `/api/ntfy/server` | `ntfy:read` | Прочитать настройки и состояние сервера ntfy |
| PUT | `/api/ntfy/server` | `ntfy:write` | Сохранить настройки сервера ntfy и при необходимости запустить или остановить его |
| GET | `/api/ntfy/server/secrets` | `ntfy:write` | Показать пароль администратора и токен доступа открытым текстом |
| POST | `/api/ntfy/restart` | `ntfy:write` | Перезапустить сервер ntfy |
| GET | `/api/ntfy/settings` | `ntfy:read` | Прочитать настройки программы ntfy |
| PUT | `/api/ntfy/settings` | `ntfy:write` | Сохранить настройки программы ntfy |
| GET | `/api/ntfy/install` | `ntfy:read` | Просмотр сведений об установке и хода установки управляемой программы |
| POST | `/api/ntfy/install` | `ntfy:write` | Установить или обновить управляемую программу онлайн |
| POST | `/api/ntfy/install/check` | `ntfy:write` | Проверить обновления управляемой программы |
| POST | `/api/ntfy/install/rollback` | `ntfy:write` | Переключиться на сохранённую предыдущую версию |
| DELETE | `/api/ntfy/install` | `ntfy:write` | Удалить управляемую программу |
| DELETE | `/api/ntfy/install/backups/{id}` | `ntfy:write` | Удалить сохранённую предыдущую версию |
| POST | `/api/ntfy/reset` | `ntfy:write` | Сбросить настройки модуля по умолчанию |

## Производительность

| Метод | Путь | Необходимое право | Описание |
| --- | --- | --- | --- |
| GET | `/api/perf/logs` | `perf:read` | Просмотр журнала работы модуля |
| GET | `/api/perf/logs/sources` | `perf:read` | Список всех источников журналов модуля |
| GET | `/api/perf/logs/export` | `perf:read` | Экспорт журналов модуля |
| GET | `/api/perf/logs/context` | `perf:read` | Просмотр контекста записи журнала модуля |
| GET | `/api/perf/logs/stats` | `perf:read` | Обзор аномалий журнала модуля |
| GET | `/api/perf/logs/debug` | `perf:read` | Просмотр состояния временной отладки журналов модуля |
| POST | `/api/perf/logs/debug` | `perf:write` | Временно включить уровень отладки журналов модуля |
| DELETE | `/api/perf/logs/debug` | `perf:write` | Завершить временную отладку журналов модуля |
| DELETE | `/api/perf/logs` | `perf:write` | Очистить журнал работы модуля |
| GET | `/api/perf/rules` | `perf:read` | Список: Правила оповещений о производительности |
| POST | `/api/perf/rules` | `perf:write` | Добавить: Правила оповещений о производительности |
| POST | `/api/perf/rules/{key}/copy` | `perf:write` | Дублировать: Правила оповещений о производительности |
| PUT | `/api/perf/rules/{key}` | `perf:write` | Изменить: Правила оповещений о производительности |
| DELETE | `/api/perf/rules/{key}` | `perf:write` | Удалить: Правила оповещений о производительности |
| PUT | `/api/perf/rules/{key}/enable` | `perf:write` | Включить или отключить: Правила оповещений о производительности |
| PUT | `/api/perf/rules-order` | `perf:write` | Изменить порядок: Правила оповещений о производительности |
| PUT | `/api/perf/rules-enable` | `perf:write` | Пакетно включить или отключить: Правила оповещений о производительности |
| POST | `/api/perf/rules-delete` | `perf:write` | Пакетно удалить: Правила оповещений о производительности |
| PUT | `/api/perf/rules-group` | `perf:write` | Задать группу сразу для нескольких: Правила оповещений о производительности |
| GET | `/api/perf/metrics` | `perf:read` | Метрики, доступные для оповещений |
| GET | `/api/perf/overview` | `perf:read` | История хоста и процесса (?range=60s|1h|24h) |
| GET | `/api/perf/sites` | `perf:read` | Метрики каждого сайта примерно за последние 60 секунд |
| GET | `/api/perf/alerts` | `perf:read` | Текущие оповещения (ожидание и сработавшие) |
| GET | `/api/perf/processes` | `perf:read` | Управляемые процессы (frpc, tailscaled и др.): текущее потребление ресурсов и за последние примерно 60 секунд |

## Мониторинг доступности

| Метод | Путь | Необходимое право | Описание |
| --- | --- | --- | --- |
| GET | `/api/uptime/logs` | `uptime:read` | Просмотр журнала работы модуля |
| GET | `/api/uptime/logs/sources` | `uptime:read` | Список всех источников журналов модуля |
| GET | `/api/uptime/logs/export` | `uptime:read` | Экспорт журналов модуля |
| GET | `/api/uptime/logs/context` | `uptime:read` | Просмотр контекста записи журнала модуля |
| GET | `/api/uptime/logs/stats` | `uptime:read` | Обзор аномалий журнала модуля |
| GET | `/api/uptime/logs/debug` | `uptime:read` | Просмотр состояния временной отладки журналов модуля |
| POST | `/api/uptime/logs/debug` | `uptime:write` | Временно включить уровень отладки журналов модуля |
| DELETE | `/api/uptime/logs/debug` | `uptime:write` | Завершить временную отладку журналов модуля |
| DELETE | `/api/uptime/logs` | `uptime:write` | Очистить журнал работы модуля |
| GET | `/api/uptime/monitors` | `uptime:read` | Список: Цели мониторинга доступности |
| POST | `/api/uptime/monitors` | Только сессия входа | Добавить: Цели мониторинга доступности |
| POST | `/api/uptime/monitors/{key}/copy` | Только сессия входа | Дублировать: Цели мониторинга доступности |
| PUT | `/api/uptime/monitors/{key}` | `uptime:write` | Изменить: Цели мониторинга доступности |
| DELETE | `/api/uptime/monitors/{key}` | `uptime:write` | Удалить: Цели мониторинга доступности |
| PUT | `/api/uptime/monitors/{key}/enable` | `uptime:write` | Включить или отключить: Цели мониторинга доступности |
| PUT | `/api/uptime/monitors-order` | `uptime:write` | Изменить порядок: Цели мониторинга доступности |
| PUT | `/api/uptime/monitors-enable` | `uptime:write` | Пакетно включить или отключить: Цели мониторинга доступности |
| POST | `/api/uptime/monitors-delete` | `uptime:write` | Пакетно удалить: Цели мониторинга доступности |
| PUT | `/api/uptime/monitors-group` | `uptime:write` | Задать группу сразу для нескольких: Цели мониторинга доступности |
| GET | `/api/uptime/windows` | `uptime:read` | Список: Окно обслуживания |
| POST | `/api/uptime/windows` | `uptime:write` | Добавить: Окно обслуживания |
| POST | `/api/uptime/windows/{key}/copy` | `uptime:write` | Дублировать: Окно обслуживания |
| PUT | `/api/uptime/windows/{key}` | `uptime:write` | Изменить: Окно обслуживания |
| DELETE | `/api/uptime/windows/{key}` | `uptime:write` | Удалить: Окно обслуживания |
| PUT | `/api/uptime/windows/{key}/enable` | `uptime:write` | Включить или отключить: Окно обслуживания |
| PUT | `/api/uptime/windows-order` | `uptime:write` | Изменить порядок: Окно обслуживания |
| PUT | `/api/uptime/windows-enable` | `uptime:write` | Пакетно включить или отключить: Окно обслуживания |
| POST | `/api/uptime/windows-delete` | `uptime:write` | Пакетно удалить: Окно обслуживания |
| GET | `/api/uptime/settings` | `uptime:read` | Прочитать настройки мониторинга доступности |
| PUT | `/api/uptime/settings` | `uptime:write` | Сохранить настройки мониторинга доступности |
| GET | `/api/uptime/status` | `uptime:read` | Общее состояние мониторинга доступности |
| GET | `/api/uptime/monitors/{key}/samples` | `uptime:read` | Записи выборок мониторинга |
| POST | `/api/uptime/monitors/{key}/check` | `uptime:write` | Проверить сейчас |
| GET | `/api/uptime/incidents` | `uptime:read` | Последние записи о сбоях и восстановлении |
| POST | `/api/uptime/test` | `uptime:write` | Проверить один раз по несохранённой конфигурации |

## Диагностика сети

| Метод | Путь | Необходимое право | Описание |
| --- | --- | --- | --- |
| GET | `/api/nettools/logs` | `nettools:read` | Просмотр журнала работы модуля |
| GET | `/api/nettools/logs/sources` | `nettools:read` | Список всех источников журналов модуля |
| GET | `/api/nettools/logs/export` | `nettools:read` | Экспорт журналов модуля |
| GET | `/api/nettools/logs/context` | `nettools:read` | Просмотр контекста записи журнала модуля |
| GET | `/api/nettools/logs/stats` | `nettools:read` | Обзор аномалий журнала модуля |
| GET | `/api/nettools/logs/debug` | `nettools:read` | Просмотр состояния временной отладки журналов модуля |
| POST | `/api/nettools/logs/debug` | `nettools:write` | Временно включить уровень отладки журналов модуля |
| DELETE | `/api/nettools/logs/debug` | `nettools:write` | Завершить временную отладку журналов модуля |
| DELETE | `/api/nettools/logs` | `nettools:write` | Очистить журнал работы модуля |
| POST | `/api/nettools/run` | `nettools:write` | Запустить инструмент диагностики, возвращает задачу (tool: ping / traceroute / tcp / dns / speed / scan) |
| GET | `/api/nettools/tasks` | `nettools:read` | Последние задачи диагностики |
| GET | `/api/nettools/tasks/{id}` | `nettools:read` | Сведения о задаче и вывод |
| DELETE | `/api/nettools/tasks/{id}` | `nettools:write` | Отменить выполняемую задачу или удалить завершённую |
| GET | `/api/nettools/settings` | `nettools:read` | Настройки диагностики |
| PUT | `/api/nettools/settings` | `nettools:write` | Изменить список запрещённых для сканирования адресов |
| GET | `/api/nettools/networks` | `nettools:read` | Подсети этой машины, доступные для сканирования локальной сети |

## Резервная копия конфигурации

| Метод | Путь | Необходимое право | Описание |
| --- | --- | --- | --- |
| GET | `/api/backup/logs` | `backup:read` | Просмотр журнала работы модуля |
| GET | `/api/backup/logs/sources` | `backup:read` | Список всех источников журналов модуля |
| GET | `/api/backup/logs/export` | `backup:read` | Экспорт журналов модуля |
| GET | `/api/backup/logs/context` | `backup:read` | Просмотр контекста записи журнала модуля |
| GET | `/api/backup/logs/stats` | `backup:read` | Обзор аномалий журнала модуля |
| GET | `/api/backup/logs/debug` | `backup:read` | Просмотр состояния временной отладки журналов модуля |
| POST | `/api/backup/logs/debug` | `backup:write` | Временно включить уровень отладки журналов модуля |
| DELETE | `/api/backup/logs/debug` | `backup:write` | Завершить временную отладку журналов модуля |
| DELETE | `/api/backup/logs` | `backup:write` | Очистить журнал работы модуля |
| GET | `/api/backup/targets` | `backup:read` | Список: Назначение резервных копий |
| POST | `/api/backup/targets` | `backup:write` | Добавить: Назначение резервных копий |
| POST | `/api/backup/targets/{key}/copy` | `backup:write` | Дублировать: Назначение резервных копий |
| PUT | `/api/backup/targets/{key}` | `backup:write` | Изменить: Назначение резервных копий |
| DELETE | `/api/backup/targets/{key}` | `backup:write` | Удалить: Назначение резервных копий |
| PUT | `/api/backup/targets/{key}/enable` | `backup:write` | Включить или отключить: Назначение резервных копий |
| PUT | `/api/backup/targets-order` | `backup:write` | Изменить порядок: Назначение резервных копий |
| PUT | `/api/backup/targets-enable` | `backup:write` | Пакетно включить или отключить: Назначение резервных копий |
| POST | `/api/backup/targets-delete` | `backup:write` | Пакетно удалить: Назначение резервных копий |
| GET | `/api/backup/settings` | `backup:read` | Настройки резервного копирования |
| PUT | `/api/backup/settings` | `backup:write` | Изменить настройки резервного копирования (передайте заполнитель вместо пароля, чтобы оставить его без изменений) |
| GET | `/api/backup/secrets` | Только сессия входа | Показать секреты открытым текстом |
| POST | `/api/backup/run` | `backup:write` | Выполнить резервное копирование сейчас |
| GET | `/api/backup/status` | `backup:read` | Результат последней резервной копии и время следующего запуска |
| GET | `/api/backup/mounts` | `backup:read` | Точки монтирования хранилищ, доступные как назначение резервных копий |
| GET | `/api/backup/mail-channels` | `backup:read` | Почтовые каналы, пригодные как места назначения копий (из центра уведомлений) |
| GET | `/api/backup/local` | Только сессия входа | Список локальных файлов резервных копий |
| GET | `/api/backup/local/{name}` | Только сессия входа | Скачать локальный файл резервной копии |

## Учётные данные DNS-провайдеров

| Метод | Путь | Необходимое право | Описание |
| --- | --- | --- | --- |
| GET | `/api/dnscreds/credentials` | `dnscreds:read` | Получить список учётных данных DNS-провайдеров |
| POST | `/api/dnscreds/credentials` | `dnscreds:write` | Добавить: Учётные данные DNS-провайдеров |
| POST | `/api/dnscreds/credentials/{key}/copy` | `dnscreds:write` | Дублировать: Учётные данные DNS-провайдеров |
| PUT | `/api/dnscreds/credentials/{key}` | `dnscreds:write` | Изменить учётные данные DNS-провайдера |
| DELETE | `/api/dnscreds/credentials/{key}` | `dnscreds:write` | Удалить учётные данные DNS-провайдера |
| PUT | `/api/dnscreds/credentials/{key}/enable` | `dnscreds:write` | Включить или отключить: Учётные данные DNS-провайдеров |
| PUT | `/api/dnscreds/credentials-order` | `dnscreds:write` | Изменить порядок: Учётные данные DNS-провайдеров |
| PUT | `/api/dnscreds/credentials-enable` | `dnscreds:write` | Пакетно включить или отключить: Учётные данные DNS-провайдеров |
| POST | `/api/dnscreds/credentials-delete` | `dnscreds:write` | Пакетно удалить: Учётные данные DNS-провайдеров |
| GET | `/api/dnscreds/credentials/{key}/secrets` | `dnscreds:write` | Показать секреты открытым текстом |
| GET | `/api/dnscreds/providers` | `dnscreds:read` | Получить список DNS-провайдеров |

## Общие пользователи файловых служб

| Метод | Путь | Необходимое право | Описание |
| --- | --- | --- | --- |
| GET | `/api/fileusers` | `fileusers:read` | Получить общих пользователей файловых служб |
| PUT | `/api/fileusers` | `fileusers:write` | Сохранить общих пользователей файловых служб |
| GET | `/api/fileusers/secrets` | `fileusers:write` | Показать пароли общих пользователей открытым текстом |

## Система

| Метод | Путь | Необходимое право | Описание |
| --- | --- | --- | --- |
| GET | `/api/health` | Без входа | Проверка состояния |
| GET | `/api/session` | Любой действующий токен | Просмотр текущего удостоверения аутентификации |
| GET | `/api/status` | `status:read` | Просмотр состояния системы и модулей |
| PUT | `/api/system/server-name` | Только сессия входа | Задать имя сервера |
| GET | `/api/system/security` | `system:read` | Просмотреть оценку безопасности консоли управления |
| PUT | `/api/system/security/ack` | Только сессия входа | Игнорировать или вернуть напоминания об усилении защиты |
| GET | `/api/logs` | `logs:read` | Просмотр системного журнала |
| GET | `/api/logs/sources` | `logs:read` | Список всех источников системных журналов |
| GET | `/api/logs/export` | `logs:read` | Экспорт системных журналов |
| GET | `/api/logs/context` | `logs:read` | Просмотр контекста записи системного журнала |
| GET | `/api/logs/multi` | `logs:read` | Запрос журналов работы по нескольким модулям |
| GET | `/api/logs/multi/export` | `logs:read` | Экспорт журналов выполнения по нескольким модулям |
| GET | `/api/logs/stats` | `logs:read` | Обзор аномалий системного журнала |
| GET | `/api/logs/storage` | `logs:read` | Просмотр состояния хранения журналов выполнения |
| GET | `/api/logs/debug` | `logs:read` | Просмотр состояния временной отладки системных журналов |
| POST | `/api/logs/debug` | `logs:write` | Временно включить уровень отладки системных журналов |
| DELETE | `/api/logs/debug` | `logs:write` | Завершить временную отладку системных журналов |
| POST | `/api/logs/redact` | `logs:read` | Скрытие данных во фрагментах журнала |
| GET | `/api/logs/timeline` | `logs:read` | Запрос временной шкалы сбоев |
| GET | `/api/logs/timeline/objects` | `logs:read` | Список объектов, доступных для выбора на временной шкале сбоев |
| GET | `/api/instances` | `instances:read` | Прочитать избранные экземпляры |
| PUT | `/api/instances` | `instances:write` | Сохранить избранные экземпляры |
| GET | `/api/instances/status` | `instances:read` | Сводка состояния привязанных экземпляров |
| PUT | `/api/instances/{key}/binding` | Только сессия входа | Привязать экземпляр с токеном только для чтения |
| DELETE | `/api/instances/{key}/binding` | Только сессия входа | Отвязать экземпляр |
| GET | `/api/system/settings` | Только сессия входа | Чтение глобальных настроек |
| PUT | `/api/system/settings` | Только сессия входа | Сохранить глобальные настройки |
| GET | `/api/system/settings/secrets` | Только сессия входа | Показать Client Secret стороннего входа открытым текстом |
| POST | `/api/system/settings/syslog-test` | Только сессия входа | Отправить тестовую запись syslog |
| GET | `/api/system/info` | `status:read` | Просмотр информации о системе |
| GET | `/api/system/storage` | `system:read` | Просмотр занятого места |
| GET | `/api/system/nettraffic` | `status:read` | Запросить статистику трафика интерфейсов |
| DELETE | `/api/system/nettraffic` | Только сессия входа | Очистить статистику трафика интерфейсов |
| GET | `/api/system/update` | `status:read` | Проверить новые версии и бюллетени безопасности |
| GET | `/api/system/update/state` | `status:read` | Результат последней проверки обновлений |
| POST | `/api/system/upgrade` | Только сессия входа | Обновить онлайн до последней версии |
| GET | `/api/system/upgrade/status` | Только сессия входа | Показать ход онлайн-обновления |
| POST | `/api/system/upgrade/cancel` | Только сессия входа | Отменить онлайн-обновление |
| POST | `/api/system/upgrade/upload` | Только сессия входа | Обновить из загруженного пакета |
| GET | `/api/system/backup` | Только сессия входа | Скачать резервную копию конфигурации |
| GET | `/api/system/diagnostics` | Только сессия входа | Экспорт обезличенного диагностического пакета |
| GET | `/api/audit` | Только сессия входа | Запросить журнал аудита |
| GET | `/api/metrics` | `metrics:read` | Глобальные метрики Prometheus |
| GET | `/api/history` | Только сессия входа | Список версий истории конфигурации |
| GET | `/api/history/{name}/{id}/diff` | Только сессия входа | Сравнить версию из истории с текущей конфигурацией |
| GET | `/api/history/{name}/{id}/changes` | Только сессия входа | Изменения на уровне объектов при откате к прежней версии |
| POST | `/api/history/{name}/{id}/restore` | Только сессия входа | Откатить конфигурацию к версии из истории |
| POST | `/api/system/restore` | Только сессия входа | Восстановить конфигурацию из резервной копии |
| POST | `/api/system/restore/check` | Только сессия входа | Предварительная проверка восстановления |
| POST | `/api/system/restart` | Только сессия входа | Перезапустить Gately |
| GET | `/api/system/confirm` | Только сессия входа | Просмотр ожидающего подтверждения изменения конфигурации |
| GET | `/api/system/confirm/connect` | Только сессия входа | Подтвердить изменение конфигурации |
| POST | `/api/system/confirm/rollback` | Только сессия входа | Немедленно откатить ожидающее изменение конфигурации |
| POST | `/api/system/changeset/begin` | Только сессия входа | Начать пакетные изменения |
| POST | `/api/system/changeset/check` | Только сессия входа | Проверить, можно ли применить пакетные изменения |
| POST | `/api/system/changeset/apply` | Только сессия входа | Применить пакетные изменения |
| POST | `/api/system/changeset/discard` | Только сессия входа | Отменить пакетные изменения |
| GET | `/api/system/access-path` | Только сессия входа | Просмотр текущего пути доступа |
| GET | `/api/system/refs/{kind}/{key}` | Только сессия входа | Просмотр ссылок на объект и влияния изменений |
| POST | `/api/system/access-path/check` | Только сессия входа | Проверить, затрагивает ли изменение текущий путь доступа |
| POST | `/api/system/selfcheck` | Только сессия входа | Самопроверка сети и конфигурации |
| PUT | `/api/system/selfcheck/ignore` | Только сессия входа | Игнорировать или восстановить пункт самопроверки |
| GET | `/api/system/public-ip` | `status:read` | Просмотр публичных IP-адресов |
| POST | `/api/system/public-ip` | Только сессия входа | Запрос публичных IP-адресов |
| GET | `/api/system/onboarding` | Только сессия входа | Состояние знакомства при первом запуске |
| POST | `/api/system/onboarding/dismiss` | Только сессия входа | Завершить или закрыть знакомство при первом запуске |
| POST | `/api/system/onboarding/scenes` | Только сессия входа | Сохранить выбранные сценарии использования |
| POST | `/api/system/onboarding/done` | Только сессия входа | Отметить пункт «С чего начать» выполненным |
| POST | `/api/system/probe` | Только сессия входа | Проверить доступность адреса бэкенда |
| GET | `/api/geoip/lookup` | Любой действующий токен | Определить местоположение IP-адресов |
| GET | `/api/openapi.json` | Любой действующий токен | Получить описание OpenAPI этого API |

## Импорт конфигурации

| Метод | Путь | Необходимое право | Описание |
| --- | --- | --- | --- |
| POST | `/api/import/lucky` | `import:write` | Импорт конфигурации Lucky |

## API-токен

| Метод | Путь | Необходимое право | Описание |
| --- | --- | --- | --- |
| GET | `/api/tokens` | Только сессия входа | Список API-токенов |
| GET | `/api/tokens/scopes` | Только сессия входа | Список областей прав, доступных для назначения |
| POST | `/api/tokens` | Только сессия входа | Создать API-токен |
| PUT | `/api/tokens/order` | Только сессия входа | Изменить порядок API-токенов |
| PUT | `/api/tokens/group` | Только сессия входа | Задать группу нескольким API-токенам |
| PUT | `/api/tokens/{id}` | Только сессия входа | Изменить имя, группу, права, срок действия и состояние API-токена |
| POST | `/api/tokens/{id}/regenerate` | Только сессия входа | Перегенерировать токен в открытом виде |
| DELETE | `/api/tokens/{id}` | Только сессия входа | Удалить API-токен |

## Учётная запись

| Метод | Путь | Необходимое право | Описание |
| --- | --- | --- | --- |
| PUT | `/api/account` | Только сессия входа | Изменить имя пользователя и пароль администратора |
| POST | `/api/account/sessions/revoke` | Только сессия входа | Выйти на всех устройствах |
| PUT | `/api/account/ui-language` | Только сессия входа | Сохранить язык панели управления |
| GET | `/api/account/ui-theme` | Только сессия входа | Получить настройки темы интерфейса управления |
| PUT | `/api/account/ui-theme` | Только сессия входа | Сохранить настройки темы интерфейса управления |
| POST | `/api/account/password-check` | Только сессия входа | Предварительная проверка надёжности пароля |
| GET | `/api/account/password-login` | Только сессия входа | Проверить, отключён ли вход по паролю |
| PUT | `/api/account/password-login` | Только сессия входа | Отключить или включить вход администратора по паролю |
| GET | `/api/account/passkeys` | Только сессия входа | Список зарегистрированных Passkey |
| POST | `/api/account/passkeys/begin` | Только сессия входа | Начать регистрацию Passkey |
| POST | `/api/account/passkeys` | Только сессия входа | Завершить регистрацию Passkey |
| DELETE | `/api/account/passkeys/{id}` | Только сессия входа | Удалить Passkey |
| GET | `/api/account/users` | Только сессия входа | Список учётных записей только для чтения |
| POST | `/api/account/users` | Только сессия входа | Создать учётную запись только для чтения |
| PUT | `/api/account/users/{name}` | Только сессия входа | Сбросить пароль учётной записи только для чтения |
| DELETE | `/api/account/users/{name}` | Только сессия входа | Удалить учётную запись только для чтения |
| GET | `/api/account/totp` | Только сессия входа | Просмотр состояния двухфакторной аутентификации |
| POST | `/api/account/totp/setup` | Только сессия входа | Сгенерировать ключ двухфакторной аутентификации |
| POST | `/api/account/totp/enable` | Только сессия входа | Включить двухфакторную аутентификацию |
| POST | `/api/account/totp/disable` | Только сессия входа | Отключить двухфакторную аутентификацию |

## Структуры данных

### app.healthResp

| Поле | Тип |
| --- | --- |
| `status` | string |

### backup.LocalFile

| Поле | Тип |
| --- | --- |
| `modTime` | Время (RFC 3339) |
| `name` | string |
| `size` | integer |

### backup.Result

| Поле | Тип |
| --- | --- |
| `error` | string |
| `file` | string |
| `ok` | boolean |
| `pruned` | integer |
| `target` | string |

### backup.Settings

| Поле | Тип |
| --- | --- |
| `enable` | boolean |
| `keep` | integer |
| `localEnable` | boolean |
| `password` | string |
| `schedule` | string |

### backup.Status

| Поле | Тип |
| --- | --- |
| `lastRun` | Время (RFC 3339) |
| `manual` | boolean |
| `nextRun` | Время (RFC 3339) |
| `results` | Массив из `backup.Result` |
| `running` | boolean |

### backup.Target

| Поле | Тип |
| --- | --- |
| `channel` | string |
| `dir` | string |
| `enable` | boolean |
| `key` | string |
| `kind` | string |
| `mount` | string |
| `name` | string |

### backup.settingsView

| Поле | Тип |
| --- | --- |
| `effectiveName` | string |
| `enable` | boolean |
| `hasPassword` | boolean |
| `keep` | integer |
| `localEnable` | boolean |
| `password` | string |
| `schedule` | string |

### banlist.Entry

| Поле | Тип |
| --- | --- |
| `count` | integer |
| `created` | Время (RFC 3339) |
| `key` | string |
| `reason` | string |
| `source` | string |
| `until` | Время (RFC 3339) |

### cloudflared.Tunnel

| Поле | Тип |
| --- | --- |
| `apiToken` | string |
| `edgeIpVersion` | string |
| `enable` | boolean |
| `extraArgs` | string |
| `group` | string |
| `key` | string |
| `mode` | string |
| `name` | string |
| `protocol` | string |
| `remark` | string |
| `service` | string |
| `token` | string |

### cron.Task

| Поле | Тип |
| --- | --- |
| `command` | string |
| `enable` | boolean |
| `group` | string |
| `http` | `webhook.Config` |
| `key` | string |
| `logOutput` | string |
| `muteFail` | boolean |
| `name` | string |
| `remark` | string |
| `retries` | integer |
| `retryInterval` | integer |
| `spec` | string |
| `type` | string |

### crud.batchDeleteRequest

| Поле | Тип |
| --- | --- |
| `keys` | Массив из string |

### crud.batchEnableRequest

| Поле | Тип |
| --- | --- |
| `enable` | boolean |
| `keys` | Массив из string |

### crud.enableRequest

| Поле | Тип |
| --- | --- |
| `enable` | boolean |

### crud.groupRequest

| Поле | Тип |
| --- | --- |
| `group` | string |
| `keys` | Массив из string |

### crud.orderRequest

| Поле | Тип |
| --- | --- |
| `keys` | Массив из string |

### ddns.Record

| Поле | Тип |
| --- | --- |
| `enable` | boolean |
| `group` | string |
| `key` | string |
| `line` | string |
| `proxied` | boolean |
| `remark` | string |
| `sub` | string |
| `ttl` | integer |
| `type` | string |
| `value` | string |
| `zone` | string |

### ddns.RemoteDeleteResult

| Поле | Тип |
| --- | --- |
| `deleted` | integer |
| `domain` | string |
| `error` | string |
| `key` | string |
| `type` | string |

### ddns.Task

| Поле | Тип |
| --- | --- |
| `credentialKey` | string |
| `credentials` | `dnsprovider.Credentials` |
| `enable` | boolean |
| `forceInterval` | integer |
| `group` | string |
| `httpTimeout` | integer |
| `interval` | integer |
| `ipv4` | `ipsource.Source` |
| `ipv6` | `ipsource.Source` |
| `key` | string |
| `name` | string |
| `provider` | string |
| `records` | Массив из `ddns.Record` |
| `remark` | string |
| `webhook` | `webhook.Config` |

### ddns.recordLayout

| Поле | Тип |
| --- | --- |
| `group` | string |
| `key` | string |

### ddns.recordsLayoutRequest

| Поле | Тип |
| --- | --- |
| `records` | Массив из `ddns.recordLayout` |

### ddns.remoteDeleteRequest

| Поле | Тип |
| --- | --- |
| `records` | Массив из string |
| `task` | `ddns.Task` |

### dnscreds.Credential

| Поле | Тип |
| --- | --- |
| `credentials` | `dnsprovider.Credentials` |
| `enable` | boolean |
| `key` | string |
| `name` | string |
| `provider` | string |
| `remark` | string |

### dnsprovider.Credentials

| Поле | Тип |
| --- | --- |
| `extra` | Словарь из string |
| `id` | string |
| `secret` | string |

### dnsprovider.Field

| Поле | Тип |
| --- | --- |
| `key` | string |
| `label` | string |
| `multiline` | boolean |
| `options` | Массив из `dnsprovider.Option` |
| `placeholder` | string |
| `required` | boolean |

### dnsprovider.Meta

| Поле | Тип |
| --- | --- |
| `docUrl` | string |
| `extra` | Массив из `dnsprovider.Field` |
| `idLabel` | string |
| `name` | string |
| `secretLabel` | string |
| `supportsAcme` | boolean |
| `supportsDelete` | boolean |
| `supportsLine` | boolean |
| `supportsProxied` | boolean |
| `supportsRemark` | boolean |
| `title` | string |

### dnsprovider.Option

| Поле | Тип |
| --- | --- |
| `label` | string |
| `value` | string |

### easytier.Instance

| Поле | Тип |
| --- | --- |
| `autoFirewall` | boolean |
| `devName` | string |
| `dhcp` | boolean |
| `enable` | boolean |
| `enableExitNode` | boolean |
| `env` | string |
| `exitNodes` | string |
| `extraArgs` | string |
| `group` | string |
| `hostname` | string |
| `ipv4` | string |
| `kcpProxy` | boolean |
| `key` | string |
| `latencyFirst` | boolean |
| `listeners` | string |
| `name` | string |
| `networkName` | string |
| `networkSecret` | string |
| `noTun` | boolean |
| `peers` | string |
| `portForwards` | string |
| `proxyNetworks` | string |
| `quicProxy` | boolean |
| `remark` | string |

### easytier.PeerView

| Поле | Тип |
| --- | --- |
| `cost` | string |
| `direct` | boolean |
| `ip` | string |
| `latencyMs` | number |
| `loss` | string |
| `name` | string |
| `nat` | string |
| `rx` | string |
| `tunnel` | string |
| `tx` | string |
| `version` | string |

### easytier.SelfView

| Поле | Тип |
| --- | --- |
| `ip` | string |
| `listeners` | Массив из string |
| `name` | string |
| `nat` | string |
| `publicIps` | Массив из string |

### easytier.Settings

| Поле | Тип |
| --- | --- |
| `corePath` | string |
| `installProxy` | string |

### easytier.SettingsView

| Поле | Тип |
| --- | --- |
| `core` | string |
| `settings` | `easytier.Settings` |

### easytier.StatusView

| Поле | Тип |
| --- | --- |
| `cli` | string |
| `core` | string |
| `daemon` | `proc.State` |
| `enable` | boolean |
| `error` | string |
| `key` | string |
| `name` | string |
| `peers` | Массив из `easytier.PeerView` |
| `peersDirect` | integer |
| `self` | `easytier.SelfView` |
| `status` | string |
| `version` | string |

### events.TypeInfo

| Поле | Тип |
| --- | --- |
| `level` | string |
| `name` | string |
| `type` | string |

### filebrowser.Instance

| Поле | Тип |
| --- | --- |
| `accessUrls` | Массив из string |
| `adminPassword` | string |
| `adminUser` | string |
| `authMethod` | string |
| `baseUrl` | string |
| `disableWebDav` | boolean |
| `enable` | boolean |
| `extraConfig` | string |
| `group` | string |
| `key` | string |
| `listenIp` | string |
| `locale` | string |
| `name` | string |
| `port` | integer |
| `proxyHeader` | string |
| `remark` | string |
| `sources` | Массив из `filebrowser.Source` |
| `tokenHours` | integer |
| `trustProxyHeaders` | boolean |

### filebrowser.Source

| Поле | Тип |
| --- | --- |
| `name` | string |
| `path` | string |
| `readOnly` | boolean |

### frp.BinaryView

| Поле | Тип |
| --- | --- |
| `binary` | string |
| `error` | string |
| `version` | string |

### frp.Client

| Поле | Тип |
| --- | --- |
| `access` | `frp.ClientAccess` |
| `enable` | boolean |
| `extraConfig` | string |
| `group` | string |
| `key` | string |
| `name` | string |
| `protocol` | string |
| `quicKeepalivePeriod` | integer |
| `quicMaxIdleTimeout` | integer |
| `quicMaxIncomingStreams` | integer |
| `remark` | string |
| `serverAddr` | string |
| `serverPort` | integer |
| `token` | string |
| `user` | string |

### frp.ClientAccess

| Поле | Тип |
| --- | --- |
| `httpPort` | integer |
| `httpScheme` | string |
| `httpsPort` | integer |
| `subdomainHost` | string |

### frp.ClientProxyStatus

| Поле | Тип |
| --- | --- |
| `err` | string |
| `localAddr` | string |
| `name` | string |
| `plugin` | string |
| `remoteAddr` | string |
| `status` | string |
| `type` | string |

### frp.ClientSettings

| Поле | Тип |
| --- | --- |
| `extraConfig` | string |
| `protocol` | string |
| `quicKeepalivePeriod` | integer |
| `quicMaxIdleTimeout` | integer |
| `quicMaxIncomingStreams` | integer |
| `serverAddr` | string |
| `serverPort` | integer |
| `token` | string |
| `user` | string |

### frp.ClientStatus

| Поле | Тип |
| --- | --- |
| `error` | string |
| `proxies` | Массив из `frp.ClientProxyStatus` |
| `running` | boolean |

### frp.ConnSource

| Поле | Тип |
| --- | --- |
| `count` | integer |
| `first` | Время (RFC 3339) |
| `ip` | string |
| `last` | Время (RFC 3339) |

### frp.ImportRequest

| Поле | Тип |
| --- | --- |
| `apply` | boolean |
| `content` | string |
| `name` | string |
| `proxyMode` | string |
| `role` | string |
| `target` | string |

### frp.ImportResponse

| Поле | Тип |
| --- | --- |
| `added` | integer |
| `applied` | boolean |
| `client` | `frp.ClientSettings` |
| `key` | string |
| `proxies` | Массив из `frp.Proxy` |
| `role` | string |
| `server` | `frp.ServerSettings` |
| `warnings` | Массив из string |

### frp.Proxy

| Поле | Тип |
| --- | --- |
| `client` | string |
| `customDomains` | Массив из string |
| `enable` | boolean |
| `group` | string |
| `key` | string |
| `localIp` | string |
| `localPort` | integer |
| `name` | string |
| `remark` | string |
| `remotePort` | integer |
| `secretKey` | string |
| `subdomain` | string |
| `type` | string |
| `useCompression` | boolean |
| `useEncryption` | boolean |

### frp.ProxyConnStats

| Поле | Тип |
| --- | --- |
| `last` | Время (RFC 3339) |
| `lastMinute` | integer |
| `minutes` | Массив из integer |
| `recent` | integer |
| `sources` | Массив из `frp.ConnSource` |
| `total` | integer |

### frp.Server

| Поле | Тип |
| --- | --- |
| `allowPorts` | string |
| `autoFirewall` | boolean |
| `bindAddr` | string |
| `bindPort` | integer |
| `dashboardAddr` | string |
| `dashboardPort` | integer |
| `dashboardPwd` | string |
| `dashboardUser` | string |
| `enable` | boolean |
| `extraConfig` | string |
| `group` | string |
| `ipDenyList` | Массив из string |
| `ipDenySets` | Массив из string |
| `ipList` | Массив из string |
| `ipMode` | string |
| `ipSets` | Массив из string |
| `kcpBindPort` | integer |
| `key` | string |
| `name` | string |
| `proxyBindAddr` | string |
| `quicBindPort` | integer |
| `quicKeepalivePeriod` | integer |
| `quicMaxIdleTimeout` | integer |
| `quicMaxIncomingStreams` | integer |
| `remark` | string |
| `subdomainHost` | string |
| `token` | string |
| `vhostHttpPort` | integer |
| `vhostHttpsPort` | integer |

### frp.ServerClientStatus

| Поле | Тип |
| --- | --- |
| `clientId` | string |
| `clientIp` | string |
| `disconnectedAt` | integer |
| `firstConnectedAt` | integer |
| `hostname` | string |
| `lastConnectedAt` | integer |
| `online` | boolean |
| `runId` | string |
| `user` | string |
| `version` | string |

### frp.ServerProxyStatus

| Поле | Тип |
| --- | --- |
| `clientVersion` | string |
| `conns` | `frp.ProxyConnStats` |
| `curConns` | integer |
| `domains` | Массив из string |
| `lastCloseTime` | string |
| `lastStartTime` | string |
| `name` | string |
| `remotePort` | integer |
| `status` | string |
| `todayTrafficIn` | integer |
| `todayTrafficOut` | integer |
| `type` | string |
| `user` | string |

### frp.ServerSettings

| Поле | Тип |
| --- | --- |
| `allowPorts` | string |
| `autoFirewall` | boolean |
| `bindAddr` | string |
| `bindPort` | integer |
| `dashboardAddr` | string |
| `dashboardPort` | integer |
| `dashboardPwd` | string |
| `dashboardUser` | string |
| `extraConfig` | string |
| `ipDenyList` | Массив из string |
| `ipDenySets` | Массив из string |
| `ipList` | Массив из string |
| `ipMode` | string |
| `ipSets` | Массив из string |
| `kcpBindPort` | integer |
| `proxyBindAddr` | string |
| `quicBindPort` | integer |
| `quicKeepalivePeriod` | integer |
| `quicMaxIdleTimeout` | integer |
| `quicMaxIncomingStreams` | integer |
| `subdomainHost` | string |
| `token` | string |
| `vhostHttpPort` | integer |
| `vhostHttpsPort` | integer |

### frp.ServerStatus

| Поле | Тип |
| --- | --- |
| `clientList` | Массив из `frp.ServerClientStatus` |
| `clients` | integer |
| `clientsSupported` | boolean |
| `curConns` | integer |
| `error` | string |
| `proxies` | integer |
| `proxyList` | Массив из `frp.ServerProxyStatus` |
| `running` | boolean |
| `timelineStart` | integer |
| `totalTrafficIn` | integer |
| `totalTrafficOut` | integer |
| `version` | string |

### frp.ServerSummary

| Поле | Тип |
| --- | --- |
| `clients` | integer |
| `curConns` | integer |
| `error` | string |
| `proxies` | integer |
| `running` | boolean |
| `totalTrafficIn` | integer |
| `totalTrafficOut` | integer |
| `version` | string |

### frp.Settings

| Поле | Тип |
| --- | --- |
| `frpcPath` | string |
| `frpsPath` | string |

### frp.SettingsView

| Поле | Тип |
| --- | --- |
| `frpc` | `frp.BinaryView` |
| `frps` | `frp.BinaryView` |
| `settings` | `frp.Settings` |

### frp.StatusView

| Поле | Тип |
| --- | --- |
| `clients` | Словарь из `frp.ClientStatus` |
| `servers` | Словарь из `frp.ServerSummary` |

### geoip.ASNResult

| Поле | Тип |
| --- | --- |
| `number` | integer |
| `org` | string |

### geoip.Info

| Поле | Тип |
| --- | --- |
| `buildTime` | Время (RFC 3339) |
| `city` | boolean |
| `loaded` | boolean |
| `size` | integer |
| `type` | string |

### guard.AllowHostStatus

| Поле | Тип |
| --- | --- |
| `addresses` | Массив из string |
| `error` | string |
| `host` | string |
| `updatedAt` | Время (RFC 3339) |

### guard.BanView

| Поле | Тип |
| --- | --- |
| `count` | integer |
| `created` | Время (RFC 3339) |
| `jail` | string |
| `key` | string |
| `reason` | string |
| `source` | string |
| `until` | Время (RFC 3339) |

### guard.FirewallStatus

| Поле | Тип |
| --- | --- |
| `active` | boolean |
| `backend` | string |
| `checkedAt` | Время (RFC 3339) |
| `dropped` | Словарь из integer |
| `enabled` | boolean |
| `error` | string |
| `hits` | Словарь из integer |
| `openPorts` | integer |
| `reason` | string |
| `redirect` | boolean |
| `trapPorts` | string |
| `trapSkipped` | Массив из integer |
| `version` | string |

### guard.Jail

| Поле | Тип |
| --- | --- |
| `anyStatus` | boolean |
| `banTime` | integer |
| `enable` | boolean |
| `filter` | string |
| `findTime` | integer |
| `group` | string |
| `ignore` | string |
| `key` | string |
| `maxRetry` | integer |
| `name` | string |
| `observe` | boolean |
| `preset` | string |
| `remark` | string |
| `source` | string |
| `target` | string |
| `unknownHost` | boolean |

### guard.Platform

| Поле | Тип |
| --- | --- |
| `docker` | boolean |
| `inDocker` | boolean |
| `journal` | boolean |
| `os` | string |

### guard.ScanSettings

| Поле | Тип |
| --- | --- |
| `banSeconds` | integer |
| `enable` | boolean |
| `excludePorts` | string |
| `ipv6Strict` | boolean |
| `threshold` | integer |

### guard.Settings

| Поле | Тип |
| --- | --- |
| `banSeconds` | integer |
| `firewall` | boolean |
| `ignoreList` | Массив из string |
| `ignorePrivate` | boolean |
| `increment` | boolean |
| `maxBanSeconds` | integer |
| `scan` | `guard.ScanSettings` |
| `trap` | `guard.TrapSettings` |

### guard.Status

| Поле | Тип |
| --- | --- |
| `allowHosts` | Массив из `guard.AllowHostStatus` |
| `bans` | integer |
| `firewall` | `guard.FirewallStatus` |
| `platform` | `guard.Platform` |
| `userTrapPorts` | Массив из integer |

### guard.TestResult

| Поле | Тип |
| --- | --- |
| `host` | string |
| `ignored` | boolean |
| `kind` | string |
| `line` | string |
| `matched` | boolean |

### guard.TrapSettings

| Поле | Тип |
| --- | --- |
| `banSeconds` | integer |
| `enable` | boolean |
| `ports` | string |

### guard.banRequest

| Поле | Тип |
| --- | --- |
| `key` | string |
| `reason` | string |
| `seconds` | integer |

### guard.testRequest

| Поле | Тип |
| --- | --- |
| `filter` | string |
| `ignore` | string |
| `lines` | string |
| `source` | string |
| `target` | string |

### hooktest.Result

| Поле | Тип |
| --- | --- |
| `missingStunRules` | Массив из string |
| `script` | `script.Trial` |
| `vars` | Массив из `hooktest.Var` |
| `webhook` | `webhook.Trial` |

### hooktest.Var

| Поле | Тип |
| --- | --- |
| `name` | string |
| `sample` | boolean |
| `value` | string |

### ipsource.DHCPv6Device

| Поле | Тип |
| --- | --- |
| `address` | string |
| `addrs` | Массив из string |
| `duid` | string |
| `hostname` | string |
| `interface` | string |

### ipsource.Source

| Поле | Тип |
| --- | --- |
| `command` | string |
| `duid` | string |
| `enable` | boolean |
| `interface` | string |
| `regex` | string |
| `type` | string |
| `urls` | Массив из string |

### knock.Counters

| Поле | Тип |
| --- | --- |
| `accepted` | integer |
| `ignored` | integer |
| `rejected` | integer |

### knock.FirewallStatus

| Поле | Тип |
| --- | --- |
| `active` | boolean |
| `allowed` | integer |
| `backend` | string |
| `checkedAt` | Время (RFC 3339) |
| `dropped` | integer |
| `error` | string |
| `needed` | boolean |
| `noIPv6` | boolean |
| `ports` | Массив из string |
| `reason` | string |
| `version` | string |

### knock.GrantView

| Поле | Тип |
| --- | --- |
| `addr` | string |
| `identity` | string |
| `ports` | Массив из string |
| `rule` | string |
| `ruleName` | string |
| `site` | string |
| `siteName` | string |
| `source` | string |
| `until` | Время (RFC 3339) |
| `user` | string |

### knock.Identity

| Поле | Тип |
| --- | --- |
| `enable` | boolean |
| `encKey` | string |
| `hmacKey` | string |
| `id` | string |
| `name` | string |
| `remark` | string |

### knock.Rule

| Поле | Тип |
| --- | --- |
| `enable` | boolean |
| `encKey` | string |
| `firewall` | boolean |
| `group` | string |
| `hmacKey` | string |
| `hmacType` | string |
| `identities` | Массив из `knock.Identity` |
| `key` | string |
| `maxTimeout` | integer |
| `name` | string |
| `ports` | Массив из string |
| `remark` | string |
| `requireAddr` | boolean |
| `sharedKeyOff` | boolean |
| `singleAddr` | boolean |
| `timeout` | integer |
| `user` | string |

### knock.Settings

| Поле | Тип |
| --- | --- |
| `allowLan` | boolean |
| `allowList` | Массив из string |
| `autoFirewall` | boolean |
| `maxAge` | integer |
| `port` | integer |

### knock.Status

| Поле | Тип |
| --- | --- |
| `counters` | `knock.Counters` |
| `firewall` | `knock.FirewallStatus` |
| `grants` | Массив из `knock.GrantView` |
| `listenError` | string |
| `listening` | boolean |
| `now` | Время (RFC 3339) |
| `openStatus` | string |
| `os` | string |
| `port` | integer |

### knock.revokeRequest

| Поле | Тип |
| --- | --- |
| `addr` | string |
| `rule` | string |

### mailer.Channel

| Поле | Тип |
| --- | --- |
| `key` | string |
| `name` | string |
| `to` | string |

### netbird.ConnView

| Поле | Тип |
| --- | --- |
| `connected` | boolean |
| `error` | string |
| `url` | string |

### netbird.Instance

| Поле | Тип |
| --- | --- |
| `acceptDns` | boolean |
| `acceptRoutes` | boolean |
| `blockInbound` | boolean |
| `daemonAddr` | string |
| `daemonEnv` | string |
| `daemonExtraArgs` | string |
| `enable` | boolean |
| `extraUpArgs` | string |
| `group` | string |
| `hostname` | string |
| `key` | string |
| `legacyStateDir` | boolean |
| `localForwarding` | boolean |
| `manageDaemon` | boolean |
| `managementUrl` | string |
| `name` | string |
| `port` | integer |
| `remark` | string |
| `serverRoutes` | boolean |
| `setupKey` | string |
| `socks5` | string |
| `stateDir` | string |
| `userspace` | boolean |

### netbird.PeerView

| Поле | Тип |
| --- | --- |
| `connType` | string |
| `fqdn` | string |
| `ips` | Массив из string |
| `lastSeen` | Время (RFC 3339) |
| `latencyMs` | number |
| `name` | string |
| `online` | boolean |
| `relay` | string |
| `routes` | Массив из string |
| `rxBytes` | integer |
| `status` | string |
| `txBytes` | integer |

### netbird.SelfView

| Поле | Тип |
| --- | --- |
| `fqdn` | string |
| `ips` | Массив из string |
| `kernel` | boolean |
| `name` | string |
| `wgPort` | integer |

### netbird.Settings

| Поле | Тип |
| --- | --- |
| `installProxy` | string |
| `netbirdPath` | string |

### netbird.SettingsView

| Поле | Тип |
| --- | --- |
| `cli` | string |
| `defaultManagementUrl` | string |
| `settings` | `netbird.Settings` |

### netbird.StatusView

| Поле | Тип |
| --- | --- |
| `authCode` | string |
| `authUrl` | string |
| `cli` | string |
| `daemon` | `proc.State` |
| `daemonStatus` | string |
| `enable` | boolean |
| `error` | string |
| `key` | string |
| `management` | `netbird.ConnView` |
| `name` | string |
| `peers` | Массив из `netbird.PeerView` |
| `peersConnected` | integer |
| `relaysTotal` | integer |
| `relaysUp` | integer |
| `self` | `netbird.SelfView` |
| `signal` | `netbird.ConnView` |
| `version` | string |

### nettools.Request

| Поле | Тип |
| --- | --- |
| `cidr` | string |
| `count` | integer |
| `ports` | string |
| `seconds` | integer |
| `server` | string |
| `target` | string |
| `tool` | string |
| `type` | string |
| `url` | string |

### nettools.Settings

| Поле | Тип |
| --- | --- |
| `deny` | Массив из string |

### nettools.Task

| Поле | Тип |
| --- | --- |
| `error` | string |
| `finished` | Время (RFC 3339) |
| `id` | string |
| `lines` | Массив из string |
| `result` | Любое |
| `started` | Время (RFC 3339) |
| `status` | string |
| `title` | string |
| `tool` | string |

### notify.Channel

| Поле | Тип |
| --- | --- |
| `cipherKey` | string |
| `cipherMode` | string |
| `enable` | boolean |
| `from` | string |
| `fromName` | string |
| `group` | string |
| `host` | string |
| `insecureSkipVerify` | boolean |
| `key` | string |
| `kind` | string |
| `name` | string |
| `port` | integer |
| `proxy` | string |
| `remark` | string |
| `secret` | string |
| `security` | string |
| `target` | string |
| `url` | string |
| `user` | string |
| `webhook` | `webhook.Config` |

### notify.Record

| Поле | Тип |
| --- | --- |
| `attempts` | integer |
| `backfill` | boolean |
| `channel` | string |
| `error` | string |
| `ok` | boolean |
| `queued` | boolean |
| `rid` | string |
| `rule` | string |
| `time` | Время (RFC 3339) |
| `title` | string |
| `type` | string |

### notify.Rule

| Поле | Тип |
| --- | --- |
| `channels` | Массив из string |
| `enable` | boolean |
| `events` | Массив из string |
| `group` | string |
| `key` | string |
| `minLevel` | string |
| `name` | string |
| `silence` | integer |

### notify.Settings

| Поле | Тип |
| --- | --- |
| `backfillHours` | integer |
| `proxy` | string |
| `retries` | integer |

### notify.pendingView

| Поле | Тип |
| --- | --- |
| `attempts` | integer |
| `channel` | string |
| `error` | string |
| `id` | string |
| `nextTry` | Время (RFC 3339) |
| `queued` | Время (RFC 3339) |
| `rule` | string |
| `title` | string |
| `type` | string |

### notify.testWebhookReq

| Поле | Тип |
| --- | --- |
| `proxy` | string |
| `webhook` | `webhook.Config` |

### ntfy.Server

| Поле | Тип |
| --- | --- |
| `adminPassword` | string |
| `adminUser` | string |
| `baseUrl` | string |
| `behindProxy` | boolean |
| `enable` | boolean |
| `extraConfig` | string |
| `listenIp` | string |
| `port` | integer |
| `remark` | string |
| `token` | string |

### perf.AlertState

| Поле | Тип |
| --- | --- |
| `firedAt` | integer |
| `level` | string |
| `name` | string |
| `rule` | string |
| `since` | integer |
| `state` | string |
| `subject` | string |
| `target` | string |
| `value` | number |

### perf.MetricDef

| Поле | Тип |
| --- | --- |
| `id` | string |
| `label` | string |
| `max` | number |
| `scope` | string |
| `unit` | string |
| `window` | boolean |

### perf.Overview

| Поле | Тип |
| --- | --- |
| `latest` | `perf.Point` |
| `range` | string |
| `series` | Массив из `perf.Point` |
| `step` | integer |

### perf.Point

| Поле | Тип |
| --- | --- |
| `childCpu` | number |
| `childCpuMax` | number |
| `childRss` | number |
| `cpu` | number |
| `cpuMax` | number |
| `disk` | number |
| `goroutines` | number |
| `load1` | number |
| `mem` | number |
| `procCpu` | number |
| `procCpuMax` | number |
| `procFds` | number |
| `procRss` | number |
| `t` | integer |

### perf.ProcSample

| Поле | Тип |
| --- | --- |
| `cpu` | number |
| `rss` | number |
| `t` | integer |

### perf.ProcessView

| Поле | Тип |
| --- | --- |
| `cpu` | number |
| `module` | string |
| `name` | string |
| `pid` | integer |
| `program` | string |
| `restarts` | integer |
| `rss` | integer |
| `samples` | Массив из `perf.ProcSample` |
| `since` | Время (RFC 3339) |
| `threads` | integer |

### perf.Rule

| Поле | Тип |
| --- | --- |
| `duration` | integer |
| `enable` | boolean |
| `group` | string |
| `key` | string |
| `level` | string |
| `metric` | string |
| `minRequests` | integer |
| `name` | string |
| `op` | string |
| `remark` | string |
| `sites` | Массив из string |
| `threshold` | number |

### perf.SiteView

| Поле | Тип |
| --- | --- |
| `active` | integer |
| `err5xx` | number |
| `key` | string |
| `latencies` | integer |
| `name` | string |
| `p95` | number |
| `qps` | number |
| `requests` | integer |
| `upstreams` | Массив из `perf.UpstreamView` |

### perf.UpstreamView

| Поле | Тип |
| --- | --- |
| `conns` | integer |
| `healthy` | boolean |
| `key` | string |
| `route` | string |
| `url` | string |

### portforward.Rule

| Поле | Тип |
| --- | --- |
| `autoFirewall` | boolean |
| `enable` | boolean |
| `group` | string |
| `ipDenyList` | Массив из string |
| `ipDenySets` | Массив из string |
| `ipList` | Массив из string |
| `ipMode` | string |
| `ipSets` | Массив из string |
| `key` | string |
| `knock` | string |
| `listenAddress` | string |
| `listenPorts` | string |
| `maxConnections` | integer |
| `maxConnsPerSource` | integer |
| `mode` | string |
| `name` | string |
| `protocols` | Массив из string |
| `proxyProtocol` | string |
| `remark` | string |
| `targetAddresses` | Массив из string |
| `targetPorts` | string |
| `udpSessionTimeout` | integer |
| `upstreamProxy` | string |

### proc.State

| Поле | Тип |
| --- | --- |
| `error` | string |
| `lastExit` | string |
| `pid` | integer |
| `restarts` | integer |
| `running` | boolean |
| `since` | Время (RFC 3339) |

### protoroute.HeaderMatch

| Поле | Тип |
| --- | --- |
| `name` | string |
| `value` | string |

### protoroute.Route

| Поле | Тип |
| --- | --- |
| `alpn` | Массив из string |
| `disabled` | boolean |
| `domains` | Массив из string |
| `headers` | Массив из `protoroute.HeaderMatch` |
| `knock` | string |
| `name` | string |
| `protocol` | string |
| `proxyProtocol` | string |
| `targetAddresses` | Массив из string |
| `targetPort` | integer |
| `targetWeb` | string |

### protoroute.Rule

| Поле | Тип |
| --- | --- |
| `autoFirewall` | boolean |
| `enable` | boolean |
| `group` | string |
| `ipDenyList` | Массив из string |
| `ipDenySets` | Массив из string |
| `ipList` | Массив из string |
| `ipMode` | string |
| `ipSets` | Массив из string |
| `key` | string |
| `knock` | string |
| `listenAddress` | string |
| `listenPorts` | string |
| `maxConnections` | integer |
| `maxConnsPerSource` | integer |
| `name` | string |
| `protocols` | Массив из string |
| `proxyProtocol` | string |
| `remark` | string |
| `routes` | Массив из `protoroute.Route` |
| `sniffTimeout` | number |
| `targetAddresses` | Массив из string |
| `targetPorts` | string |
| `targetWeb` | string |
| `upstreamProxy` | string |

### rclone.Mount

| Поле | Тип |
| --- | --- |
| `enable` | boolean |
| `extraArgs` | string |
| `group` | string |
| `key` | string |
| `mountMode` | string |
| `mountPoint` | string |
| `name` | string |
| `options` | `rclone.Options` |
| `password` | string |
| `preset` | string |
| `readOnly` | boolean |
| `remark` | string |
| `rootPath` | string |
| `skipVerify` | boolean |
| `type` | string |
| `url` | string |
| `username` | string |
| `vendor` | string |

### rclone.Options

| Поле | Тип |
| --- | --- |
| `allowNonEmpty` | boolean |
| `allowOther` | boolean |
| `attrTimeout` | string |
| `bufferSize` | string |
| `dirCacheTime` | string |
| `gid` | string |
| `networkMode` | boolean |
| `noModTime` | boolean |
| `readAhead` | string |
| `readChunkSize` | string |
| `uid` | string |
| `umask` | string |
| `vfsCacheMaxAge` | string |
| `vfsCacheMaxSize` | string |
| `vfsCacheMode` | string |
| `volName` | string |

### script.Trial

| Поле | Тип |
| --- | --- |
| `durationMs` | integer |
| `error` | string |
| `exitCode` | integer |
| `ok` | boolean |
| `output` | string |
| `timedOut` | boolean |
| `truncated` | boolean |

### sitediag.Check

| Поле | Тип |
| --- | --- |
| `at` | Время (RFC 3339) |
| `durationMs` | integer |
| `evidence` | Массив из `sitediag.Evidence` |
| `id` | string |
| `links` | Массив из `sitediag.Link` |
| `status` | string |

### sitediag.Evidence

| Поле | Тип |
| --- | --- |
| `code` | string |
| `params` | Словарь из string |
| `status` | string |

### sitediag.External

| Поле | Тип |
| --- | --- |
| `configured` | boolean |
| `evidence` | Массив из `sitediag.Evidence` |

### sitediag.Link

| Поле | Тип |
| --- | --- |
| `kind` | string |
| `query` | string |

### sitediag.Report

| Поле | Тип |
| --- | --- |
| `checks` | Массив из `sitediag.Check` |
| `domain` | string |
| `domains` | Массив из string |
| `external` | `sitediag.External` |
| `finishedAt` | Время (RFC 3339) |
| `listener` | string |
| `site` | string |
| `startedAt` | Время (RFC 3339) |
| `status` | string |
| `trust` | Массив из string |
| `vantage` | string |

### ssl.ACMEConfig

| Поле | Тип |
| --- | --- |
| `ca` | string |
| `challenge` | string |
| `credentialKey` | string |
| `credentials` | `dnsprovider.Credentials` |
| `directoryUrl` | string |
| `disableAuthoritativeCheck` | boolean |
| `disableCname` | boolean |
| `domains` | Массив из string |
| `eabHmac` | string |
| `eabKid` | string |
| `email` | string |
| `httpPort` | integer |
| `keyType` | string |
| `network` | string |
| `profile` | string |
| `propagationTimeout` | integer |
| `provider` | string |
| `resolvers` | Массив из string |
| `skipPropagationCheck` | boolean |
| `zone` | string |

### ssl.Cert

| Поле | Тип |
| --- | --- |
| `acme` | `ssl.ACMEConfig` |
| `certFile` | string |
| `certPem` | string |
| `certUrl` | string |
| `deploys` | Массив из `ssl.Deploy` |
| `enable` | boolean |
| `fnosDomain` | string |
| `group` | string |
| `issuedProfile` | string |
| `issuerPem` | string |
| `key` | string |
| `keyFile` | string |
| `keyPem` | string |
| `keyUrl` | string |
| `mapping` | `ssl.Mapping` |
| `name` | string |
| `remark` | string |
| `source` | string |
| `updatedAt` | Время (RFC 3339) |
| `urlHeaders` | string |
| `urlProxy` | string |

### ssl.CertMatch

| Поле | Тип |
| --- | --- |
| `key` | string |
| `name` | string |

### ssl.Deploy

| Поле | Тип |
| --- | --- |
| `certName` | string |
| `command` | string |
| `connection` | string |
| `containers` | Массив из string |
| `deployedAt` | Время (RFC 3339) |
| `deployedHash` | string |
| `dir` | string |
| `enable` | boolean |
| `keyName` | string |
| `remark` | string |
| `type` | string |

### ssl.Mapping

| Поле | Тип |
| --- | --- |
| `dir` | string |
| `enable` | boolean |
| `script` | string |

### ssl.testScriptReq

| Поле | Тип |
| --- | --- |
| `mapping` | `ssl.Mapping` |
| `remark` | string |

### storage.Mount

| Поле | Тип |
| --- | --- |
| `domain` | string |
| `enable` | boolean |
| `group` | string |
| `key` | string |
| `name` | string |
| `password` | string |
| `path` | string |
| `readOnly` | boolean |
| `remark` | string |
| `skipVerify` | boolean |
| `type` | string |
| `url` | string |
| `username` | string |

### storage.MountInfo

| Поле | Тип |
| --- | --- |
| `enable` | boolean |
| `key` | string |
| `name` | string |
| `readOnly` | boolean |
| `type` | string |

### stun.Bind

| Поле | Тип |
| --- | --- |
| `interface` | string |
| `ip` | string |
| `mode` | string |
| `regex` | string |

### stun.Rule

| Поле | Тип |
| --- | --- |
| `autoFirewall` | boolean |
| `autoRetry` | boolean |
| `bind` | `stun.Bind` |
| `disableCheck` | boolean |
| `disableForward` | boolean |
| `enable` | boolean |
| `group` | string |
| `heartbeatInterval` | integer |
| `ipDenyList` | Массив из string |
| `ipDenySets` | Массив из string |
| `ipList` | Массив из string |
| `ipMode` | string |
| `ipSets` | Массив из string |
| `keepAliveServers` | Массив из string |
| `key` | string |
| `knock` | string |
| `localPort` | integer |
| `maxConnections` | integer |
| `name` | string |
| `natpmp` | boolean |
| `natpmpGateway` | string |
| `protocol` | string |
| `remark` | string |
| `retryInterval` | integer |
| `script` | string |
| `scriptEnable` | boolean |
| `stunServers` | Массив из string |
| `stunTimeout` | integer |
| `targetAddresses` | Массив из string |
| `targetPort` | integer |
| `udpSessionTimeout` | integer |
| `upnp` | boolean |
| `upnpControlUrl` | string |
| `upnpGateway` | string |
| `upnpInternalPort` | integer |
| `upnpLocalHost` | string |
| `useGlobalServers` | boolean |
| `useGlobalWebhook` | boolean |
| `webhook` | `webhook.Config` |
| `webhookOnlyOnChange` | boolean |

### stun.testHookReq

| Поле | Тип |
| --- | --- |
| `key` | string |
| `name` | string |
| `script` | string |
| `target` | string |
| `webhook` | `webhook.Config` |

### tailscale.Instance

| Поле | Тип |
| --- | --- |
| `acceptDns` | boolean |
| `acceptRoutes` | boolean |
| `advertiseExitNode` | boolean |
| `advertiseRoutes` | Массив из string |
| `advertiseTags` | Массив из string |
| `apiClientId` | string |
| `apiClientSecret` | string |
| `authKey` | string |
| `autoFirewall` | boolean |
| `daemonEnv` | string |
| `daemonExtraArgs` | string |
| `deletedServices` | Массив из string |
| `enable` | boolean |
| `extraUpArgs` | string |
| `group` | string |
| `hostname` | string |
| `key` | string |
| `legacyStateDir` | boolean |
| `loginServer` | string |
| `manageDaemon` | boolean |
| `managedDefinitions` | Словарь из `tailscale.managedDefinition` |
| `name` | string |
| `port` | integer |
| `remark` | string |
| `retiredServices` | Массив из string |
| `serves` | Массив из `tailscale.ServeRule` |
| `services` | Массив из `tailscale.Service` |
| `socket` | string |
| `socks5` | string |
| `stateDir` | string |
| `userspace` | boolean |

### tailscale.PeerView

| Поле | Тип |
| --- | --- |
| `active` | boolean |
| `curAddr` | string |
| `dnsName` | string |
| `exitNode` | boolean |
| `exitNodeOption` | boolean |
| `ips` | Массив из string |
| `lastSeen` | Время (RFC 3339) |
| `name` | string |
| `online` | boolean |
| `os` | string |
| `relay` | string |
| `routes` | Массив из string |
| `rxBytes` | integer |
| `tags` | Массив из string |
| `txBytes` | integer |

### tailscale.PendingDefinition

| Поле | Тип |
| --- | --- |
| `error` | string |
| `name` | string |

### tailscale.ServeApplied

| Поле | Тип |
| --- | --- |
| `funnel` | boolean |
| `host` | string |
| `path` | string |
| `port` | integer |
| `proto` | string |
| `target` | string |

### tailscale.ServeRule

| Поле | Тип |
| --- | --- |
| `enable` | boolean |
| `funnel` | boolean |
| `id` | string |
| `path` | string |
| `port` | integer |
| `proto` | string |
| `remark` | string |
| `target` | string |

### tailscale.ServeRuleView

| Поле | Тип |
| --- | --- |
| `active` | boolean |
| `enable` | boolean |
| `error` | string |
| `funnel` | boolean |
| `id` | string |
| `path` | string |
| `port` | integer |
| `proto` | string |
| `remark` | string |
| `target` | string |
| `url` | string |

### tailscale.ServeView

| Поле | Тип |
| --- | --- |
| `applied` | Массив из `tailscale.ServeApplied` |
| `busy` | boolean |
| `dnsName` | string |
| `error` | string |
| `rules` | Массив из `tailscale.ServeRuleView` |
| `running` | boolean |

### tailscale.Service

| Поле | Тип |
| --- | --- |
| `enable` | boolean |
| `endpoints` | Массив из `tailscale.ServiceEndpoint` |
| `id` | string |
| `name` | string |
| `remark` | string |
| `tags` | Массив из string |

### tailscale.ServiceEndpoint

| Поле | Тип |
| --- | --- |
| `port` | integer |
| `proto` | string |
| `proxyProtocol` | integer |
| `target` | string |

### tailscale.ServiceEndpointView

| Поле | Тип |
| --- | --- |
| `active` | boolean |
| `port` | integer |
| `proto` | string |
| `proxyProtocol` | integer |
| `target` | string |
| `url` | string |

### tailscale.ServiceView

| Поле | Тип |
| --- | --- |
| `definition` | string |
| `definitionError` | string |
| `definitionMismatch` | boolean |
| `enable` | boolean |
| `endpoints` | Массив из `tailscale.ServiceEndpointView` |
| `error` | string |
| `externalTags` | Массив из string |
| `id` | string |
| `ips` | Массив из string |
| `name` | string |
| `remark` | string |
| `state` | string |
| `tags` | Массив из string |

### tailscale.ServicesView

| Поле | Тип |
| --- | --- |
| `autoDefine` | boolean |
| `busy` | boolean |
| `definitionError` | string |
| `error` | string |
| `foreign` | Массив из string |
| `httpsReady` | boolean |
| `pendingDefinitions` | Массив из `tailscale.PendingDefinition` |
| `running` | boolean |
| `services` | Массив из `tailscale.ServiceView` |
| `tagSuggestions` | Массив из string |
| `tagged` | boolean |

### tailscale.Settings

| Поле | Тип |
| --- | --- |
| `installProxy` | string |
| `tailscalePath` | string |
| `tailscaledPath` | string |

### tailscale.SettingsView

| Поле | Тип |
| --- | --- |
| `cli` | string |
| `settings` | `tailscale.Settings` |

### tailscale.StatusView

| Поле | Тип |
| --- | --- |
| `authUrl` | string |
| `backendState` | string |
| `cli` | string |
| `daemon` | `proc.State` |
| `enable` | boolean |
| `error` | string |
| `health` | Массив из string |
| `key` | string |
| `magicDnsSuffix` | string |
| `name` | string |
| `peers` | Массив из `tailscale.PeerView` |
| `self` | `tailscale.PeerView` |
| `tailnet` | string |
| `version` | string |

### tailscale.managedDefinition

| Поле | Тип |
| --- | --- |
| `id` | string |
| `tags` | Массив из string |

### thirdauth.Provider

| Поле | Тип |
| --- | --- |
| `clientId` | string |
| `clientSecret` | string |
| `identityClaim` | string |
| `issuer` | string |
| `key` | string |
| `name` | string |
| `proxy` | string |
| `type` | string |

### uptime.Incident

| Поле | Тип |
| --- | --- |
| `afterMaintenance` | boolean |
| `monitor` | string |
| `name` | string |
| `notified` | boolean |
| `reason` | string |
| `state` | string |
| `suppressed` | boolean |
| `time` | Время (RFC 3339) |

### uptime.Monitor

| Поле | Тип |
| --- | --- |
| `enable` | boolean |
| `expectStatus` | string |
| `group` | string |
| `ignoreTLS` | boolean |
| `interval` | integer |
| `key` | string |
| `keyword` | string |
| `method` | string |
| `name` | string |
| `notify` | boolean |
| `remark` | string |
| `retries` | integer |
| `target` | string |
| `timeout` | integer |
| `type` | string |

### uptime.Result

| Поле | Тип |
| --- | --- |
| `code` | integer |
| `err` | string |
| `ms` | integer |
| `ok` | boolean |

### uptime.Sample

| Поле | Тип |
| --- | --- |
| `code` | integer |
| `err` | string |
| `k` | string |
| `m` | boolean |
| `ms` | integer |
| `ok` | boolean |
| `t` | Время (RFC 3339) |

### uptime.SamplesResp

| Поле | Тип |
| --- | --- |
| `samples` | Массив из `uptime.Sample` |
| `truncated` | boolean |

### uptime.Settings

| Поле | Тип |
| --- | --- |
| `concurrency` | integer |
| `enable` | boolean |
| `maxStorageMB` | integer |
| `retentionDays` | integer |

### uptime.StatusSummary

| Поле | Тип |
| --- | --- |
| `activeWindows` | Массив из string |
| `down` | integer |
| `enable` | boolean |
| `offset` | string |
| `paused` | integer |
| `running` | boolean |
| `storageBytes` | integer |
| `timezone` | string |
| `total` | integer |
| `up` | integer |

### uptime.Window

| Поле | Тип |
| --- | --- |
| `days` | Массив из integer |
| `duration` | integer |
| `enable` | boolean |
| `end` | string |
| `key` | string |
| `kind` | string |
| `monitors` | Массив из string |
| `name` | string |
| `remark` | string |
| `start` | string |

### waf.Instance

| Поле | Тип |
| --- | --- |
| `bodyLimitAction` | string |
| `bodyLimitMB` | integer |
| `enable` | boolean |
| `group` | string |
| `inboundThreshold` | integer |
| `key` | string |
| `mode` | string |
| `name` | string |
| `outboundThreshold` | integer |
| `paranoia` | integer |
| `regexPrefilter` | boolean |
| `remark` | string |
| `ruleSets` | Массив из `waf.RuleSet` |
| `safeline` | `waf.SafeLine` |
| `skipBodyPaths` | string |
| `webdav` | boolean |

### waf.RuleSet

| Поле | Тип |
| --- | --- |
| `enable` | boolean |
| `exclude` | boolean |
| `param` | string |
| `remark` | string |
| `type` | string |

### waf.SafeLine

| Поле | Тип |
| --- | --- |
| `addr` | string |
| `bodyLimitKB` | integer |
| `enable` | boolean |
| `failClosed` | boolean |
| `timeoutMs` | integer |

### webauthn.Credential

| Поле | Тип |
| --- | --- |
| `createdAt` | Время (RFC 3339) |
| `id` | string |
| `lastUsed` | Время (RFC 3339) |
| `name` | string |
| `rpId` | string |
| `signCount` | integer |
| `x` | string |
| `y` | string |

### webhook.Config

| Поле | Тип |
| --- | --- |
| `body` | string |
| `enable` | boolean |
| `headers` | Массив из string |
| `insecureSkipVerify` | boolean |
| `method` | string |
| `proxy` | string |
| `successContent` | Массив из string |
| `timeout` | integer |
| `url` | string |

### webhook.Trial

| Поле | Тип |
| --- | --- |
| `body` | string |
| `durationMs` | integer |
| `error` | string |
| `headers` | Массив из string |
| `method` | string |
| `ok` | boolean |
| `response` | string |
| `status` | integer |
| `url` | string |

### webpage.CheckReport

| Поле | Тип |
| --- | --- |
| `pageTitle` | string |
| `placeholders` | Массив из string |
| `removed` | Массив из string |
| `size` | integer |
| `warnings` | Массив из string |

### webservice.AuthUser

| Поле | Тип |
| --- | --- |
| `displayName` | string |
| `email` | string |
| `groups` | Массив из string |
| `id` | string |
| `name` | string |
| `passkeys` | Массив из `webauthn.Credential` |
| `password` | string |
| `remark` | string |
| `totpSecret` | string |

### webservice.BackendTimeouts

| Поле | Тип |
| --- | --- |
| `connect` | integer |
| `responseHeader` | integer |
| `tlsHandshake` | integer |

### webservice.BanInfo

| Поле | Тип |
| --- | --- |
| `key` | string |
| `manual` | boolean |
| `permanent` | boolean |
| `reason` | string |
| `source` | string |
| `until` | Время (RFC 3339) |

### webservice.CacheConfig

| Поле | Тип |
| --- | --- |
| `enable` | boolean |
| `maxMb` | integer |
| `rules` | Массив из `webservice.CacheRule` |
| `ttl` | integer |

### webservice.CacheRule

| Поле | Тип |
| --- | --- |
| `noCache` | boolean |
| `override` | boolean |
| `path` | string |
| `ttl` | integer |

### webservice.CacheStatsView

| Поле | Тип |
| --- | --- |
| `bytes` | integer |
| `enabled` | boolean |
| `entries` | integer |
| `maxBytes` | integer |

### webservice.CertImpact

| Поле | Тип |
| --- | --- |
| `cert` | string |
| `revision` | string |
| `sites` | Массив из `webservice.CertImpactSite` |

### webservice.CertImpactSite

| Поле | Тип |
| --- | --- |
| `alternative` | `ssl.CertMatch` |
| `default` | boolean |
| `domain` | string |
| `enabled` | boolean |
| `listener` | string |
| `listenerName` | string |
| `site` | string |
| `siteName` | string |

### webservice.ClientTimeouts

| Поле | Тип |
| --- | --- |
| `readIdle` | integer |
| `writeIdle` | integer |

### webservice.ConnView

| Поле | Тип |
| --- | --- |
| `down` | integer |
| `durationMs` | integer |
| `end` | Время (RFC 3339) |
| `host` | string |
| `id` | string |
| `ip` | string |
| `method` | string |
| `path` | string |
| `peer` | string |
| `port` | integer |
| `proto` | string |
| `result` | string |
| `start` | Время (RFC 3339) |
| `up` | integer |
| `websocket` | boolean |

### webservice.ConnsView

| Поле | Тип |
| --- | --- |
| `active` | Массив из `webservice.ConnView` |
| `closed` | integer |
| `history` | Массив из `webservice.ConnView` |
| `matched` | integer |
| `total` | integer |

### webservice.ECHKey

| Поле | Тип |
| --- | --- |
| `config` | string |
| `created` | string |
| `id` | integer |
| `privateKey` | string |
| `publicName` | string |

### webservice.ECHSettings

| Поле | Тип |
| --- | --- |
| `configList` | string |
| `enable` | boolean |
| `keys` | Массив из `webservice.ECHKey` |
| `publicName` | string |

### webservice.ErrorPage

| Поле | Тип |
| --- | --- |
| `file` | string |
| `html` | string |
| `key` | string |
| `name` | string |
| `remark` | string |
| `source` | string |
| `updatedAt` | Время (RFC 3339) |

### webservice.ErrorPageCheckRequest

| Поле | Тип |
| --- | --- |
| `code` | integer |
| `file` | string |
| `html` | string |
| `source` | string |

### webservice.ErrorPageCheckResult

| Поле | Тип |
| --- | --- |
| `preview` | string |
| `report` | `webpage.CheckReport` |

### webservice.ErrorPageOptions

| Поле | Тип |
| --- | --- |
| `codes` | string |
| `intercept` | boolean |
| `page` | string |
| `style` | string |

### webservice.ErrorPageSaved

| Поле | Тип |
| --- | --- |
| `page` | `webservice.ErrorPageView` |
| `report` | `webpage.CheckReport` |

### webservice.ErrorPageStyle

| Поле | Тип |
| --- | --- |
| `page` | string |
| `style` | string |

### webservice.ErrorPageView

| Поле | Тип |
| --- | --- |
| `error` | string |
| `file` | string |
| `key` | string |
| `name` | string |
| `remark` | string |
| `size` | integer |
| `source` | string |
| `updatedAt` | Время (RFC 3339) |
| `usedBy` | Массив из string |

### webservice.ErrorStylePreview

| Поле | Тип |
| --- | --- |
| `html` | string |
| `id` | string |

### webservice.ForwardAuth

| Поле | Тип |
| --- | --- |
| `copyHeaders` | Массив из string |
| `loginFromLocation` | boolean |
| `loginUrl` | string |
| `url` | string |

### webservice.HeaderCheckRule

| Поле | Тип |
| --- | --- |
| `exemptMethods` | Массив из string |
| `exemptPaths` | Массив из string |
| `methods` | Массив из string |
| `path` | string |
| `requiredHeaders` | Массив из string |

### webservice.HealthCheck

| Поле | Тип |
| --- | --- |
| `enable` | boolean |
| `fails` | integer |
| `interval` | integer |
| `mode` | string |
| `passes` | integer |
| `path` | string |
| `timeout` | integer |

### webservice.IPList

| Поле | Тип |
| --- | --- |
| `count` | integer |
| `enable` | boolean |
| `key` | string |
| `name` | string |
| `proxy` | string |
| `refreshHours` | integer |
| `remark` | string |
| `updatedAt` | Время (RFC 3339) |
| `url` | string |

### webservice.IdentityHeader

| Поле | Тип |
| --- | --- |
| `field` | string |
| `header` | string |

### webservice.KnockGrant

| Поле | Тип |
| --- | --- |
| `minutes` | integer |
| `probeV4` | string |
| `probeV6` | string |
| `rule` | string |
| `v6Prefix` | integer |

### webservice.Listener

| Поле | Тип |
| --- | --- |
| `acceptProxyProtocol` | boolean |
| `accessPort` | integer |
| `accessScheme` | string |
| `autoFirewall` | boolean |
| `countries` | Массив из string |
| `countryMode` | string |
| `default` | `webservice.Site` |
| `ech` | `webservice.ECHSettings` |
| `enable` | boolean |
| `http3` | boolean |
| `httpPort` | integer |
| `httpPortMode` | string |
| `key` | string |
| `listenIp` | string |
| `minTls` | string |
| `name` | string |
| `network` | string |
| `plainHttp` | string |
| `port` | integer |
| `remark` | string |
| `sites` | Массив из `webservice.Site` |
| `tls` | boolean |

### webservice.ListenerView

| Поле | Тип |
| --- | --- |
| `acceptProxyProtocol` | boolean |
| `accessPort` | integer |
| `accessScheme` | string |
| `autoFirewall` | boolean |
| `countries` | Массив из string |
| `countryMode` | string |
| `default` | `webservice.Site` |
| `ech` | `webservice.ECHSettings` |
| `enable` | boolean |
| `error` | string |
| `firewall` | string |
| `firewallFailed` | boolean |
| `http3` | boolean |
| `httpPort` | integer |
| `httpPortMode` | string |
| `key` | string |
| `listenIp` | string |
| `minTls` | string |
| `name` | string |
| `network` | string |
| `plainHttp` | string |
| `port` | integer |
| `remark` | string |
| `running` | boolean |
| `siteCerts` | Словарь из Массив из `webservice.SiteCert` |
| `sites` | Массив из `webservice.Site` |
| `stats` | Словарь из Словарь из integer |
| `tls` | boolean |
| `upstreams` | Словарь из Массив из `webservice.UpstreamStatus` |

### webservice.Location

| Поле | Тип |
| --- | --- |
| `action` | string |
| `cleanUrls` | boolean |
| `contentType` | string |
| `deny` | string |
| `keepPath` | boolean |
| `listDir` | boolean |
| `notFoundPage` | string |
| `panel` | string |
| `prefix` | string |
| `redirectCode` | integer |
| `redirectTo` | string |
| `requestHeaders` | Массив из string |
| `root` | string |
| `spaFallback` | boolean |
| `statusCode` | integer |
| `stripPrefix` | boolean |
| `targets` | Массив из string |
| `text` | string |
| `upstreamH2c` | boolean |

### webservice.LoginPage

| Поле | Тип |
| --- | --- |
| `background` | string |
| `bgDim` | integer |
| `color` | string |
| `css` | string |
| `hideBrand` | boolean |
| `logo` | string |
| `style` | string |
| `subtitle` | string |
| `title` | string |

### webservice.LoginPageView

| Поле | Тип |
| --- | --- |
| `loginPage` | `webservice.LoginPage` |
| `siteStyles` | Словарь из integer |
| `styles` | Массив из string |

### webservice.LoginPreviewRequest

| Поле | Тип |
| --- | --- |
| `loginPage` | `webservice.LoginPage` |
| `state` | string |
| `styles` | Массив из string |

### webservice.LoginStylePreview

| Поле | Тип |
| --- | --- |
| `html` | string |
| `id` | string |

### webservice.Maintenance

| Поле | Тип |
| --- | --- |
| `backends` | Массив из string |
| `days` | Массив из integer |
| `duration` | integer |
| `enable` | boolean |
| `end` | string |
| `force` | boolean |
| `key` | string |
| `kind` | string |
| `name` | string |
| `remark` | string |
| `sites` | Массив из string |
| `start` | string |

### webservice.OIDCClient

| Поле | Тип |
| --- | --- |
| `allow` | Массив из string |
| `id` | string |
| `name` | string |
| `public` | boolean |
| `redirectUris` | Массив из string |
| `remark` | string |
| `secret` | string |

### webservice.OIDCSettings

| Поле | Тип |
| --- | --- |
| `clients` | Массив из `webservice.OIDCClient` |
| `enable` | boolean |
| `issuer` | string |
| `signingKey` | string |

### webservice.Panel

| Поле | Тип |
| --- | --- |
| `altBadge` | boolean |
| `altClick` | string |
| `authGroups` | Массив из string |
| `background` | string |
| `bgBlur` | integer |
| `bgDim` | integer |
| `cardStyle` | string |
| `columns` | integer |
| `defaultEngine` | integer |
| `description` | string |
| `enable` | boolean |
| `engines` | Массив из `webservice.PanelEngine` |
| `favicon` | string |
| `foldNet` | boolean |
| `footer` | string |
| `footerUrl` | string |
| `gap` | integer |
| `group` | string |
| `groupCount` | boolean |
| `hideAppName` | boolean |
| `hideBrand` | boolean |
| `hideFooter` | boolean |
| `hideGo` | boolean |
| `hideLock` | boolean |
| `hideSkin` | boolean |
| `homeIcon` | string |
| `icon` | string |
| `iconSize` | integer |
| `key` | string |
| `lanCidrs` | Массив из string |
| `links` | Массив из `webservice.PanelLink` |
| `maxWidth` | integer |
| `mobileColumns` | integer |
| `name` | string |
| `remark` | string |
| `showLang` | boolean |
| `skin` | string |
| `subtitle` | string |
| `tabTitle` | string |
| `theme` | string |
| `title` | string |

### webservice.PanelAlt

| Поле | Тип |
| --- | --- |
| `name` | string |
| `url` | string |

### webservice.PanelEngine

| Поле | Тип |
| --- | --- |
| `authOnly` | boolean |
| `name` | string |
| `url` | string |

### webservice.PanelFaviconRequest

| Поле | Тип |
| --- | --- |
| `urls` | Массив из string |

### webservice.PanelFaviconResult

| Поле | Тип |
| --- | --- |
| `from` | string |
| `icon` | string |
| `source` | string |

### webservice.PanelIconView

| Поле | Тип |
| --- | --- |
| `cat` | string |
| `color` | string |
| `id` | string |
| `name` | string |
| `src` | string |
| `srcDark` | string |

### webservice.PanelLink

| Поле | Тип |
| --- | --- |
| `alts` | Массив из `webservice.PanelAlt` |
| `authOnly` | boolean |
| `color` | string |
| `description` | string |
| `group` | string |
| `hide` | boolean |
| `hideDesc` | boolean |
| `hideName` | boolean |
| `icon` | string |
| `lanUrl` | string |
| `mdns` | boolean |
| `name` | string |
| `sameTab` | boolean |
| `size` | string |
| `url` | string |

### webservice.PanelPreview

| Поле | Тип |
| --- | --- |
| `html` | string |

### webservice.PanelPreviewRequest

| Поле | Тип |
| --- | --- |
| `lan` | boolean |
| `panel` | `webservice.Panel` |

### webservice.PathRule

| Поле | Тип |
| --- | --- |
| `auth` | string |
| `ipList` | Массив из string |
| `ipMode` | string |
| `ipSets` | Массив из string |
| `prefix` | string |

### webservice.Point

| Поле | Тип |
| --- | --- |
| `bytes` | integer |
| `p50` | number |
| `p95` | number |
| `requests` | integer |
| `s4xx` | integer |
| `s5xx` | integer |
| `t` | integer |

### webservice.PreFilter

| Поле | Тип |
| --- | --- |
| `action` | string |
| `denyPaths` | Массив из string |
| `denySubstrings` | Массив из string |
| `denyUserAgents` | Массив из string |
| `enable` | boolean |
| `headerRules` | Массив из `webservice.HeaderCheckRule` |

### webservice.Rate

| Поле | Тип |
| --- | --- |
| `bps` | number |
| `qps` | number |
| `qps60` | number |
| `upBps` | number |

### webservice.RateLimit

| Поле | Тип |
| --- | --- |
| `burst` | integer |
| `enable` | boolean |
| `maxConns` | integer |
| `rate` | number |
| `rules` | Массив из `webservice.RateLimitRule` |
| `rulesOff` | boolean |
| `siteOff` | boolean |

### webservice.RateLimitRule

| Поле | Тип |
| --- | --- |
| `burst` | integer |
| `keyBy` | string |
| `maxConns` | integer |
| `methods` | Массив из string |
| `path` | string |
| `rate` | number |

### webservice.RatePoint

| Поле | Тип |
| --- | --- |
| `bytes` | integer |
| `requests` | integer |
| `t` | integer |
| `up` | integer |

### webservice.ReplayBucket

| Поле | Тип |
| --- | --- |
| `active` | integer |
| `bps` | number |
| `ips` | integer |
| `issue` | boolean |
| `qps` | number |
| `t` | integer |

### webservice.ReplayIndex

| Поле | Тип |
| --- | --- |
| `bucket` | integer |
| `buckets` | Массив из `webservice.ReplayBucket` |
| `end` | integer |
| `frames` | integer |
| `from` | integer |
| `limit` | integer |
| `samples` | integer |
| `settings` | `webservice.ReplaySettings` |
| `start` | integer |
| `step` | integer |
| `to` | integer |
| `used` | integer |

### webservice.ReplayMeta

| Поле | Тип |
| --- | --- |
| `end` | integer |
| `frameEnd` | integer |
| `frameStart` | integer |
| `next` | integer |
| `prev` | integer |
| `start` | integer |
| `step` | integer |

### webservice.ReplaySettings

| Поле | Тип |
| --- | --- |
| `enable` | boolean |
| `sizeMB` | integer |

### webservice.Rewrite

| Поле | Тип |
| --- | --- |
| `code` | integer |
| `pattern` | string |
| `redirect` | boolean |
| `to` | string |

### webservice.RouteMatchListener

| Поле | Тип |
| --- | --- |
| `cert` | `webservice.SiteCert` |
| `entry` | string |
| `error` | string |
| `listener` | string |
| `listenerName` | string |
| `location` | string |
| `outcome` | string |
| `port` | integer |
| `redirectTo` | string |
| `rule` | string |
| `running` | boolean |
| `site` | `webservice.RouteMatchSite` |
| `status` | integer |
| `steps` | Массив из `webservice.RouteMatchStep` |

### webservice.RouteMatchResult

| Поле | Тип |
| --- | --- |
| `candidates` | Массив из `webservice.RouteMatchListener` |
| `clientIp` | string |
| `host` | string |
| `method` | string |
| `path` | string |
| `port` | integer |
| `revision` | string |
| `scheme` | string |
| `url` | string |

### webservice.RouteMatchSite

| Поле | Тип |
| --- | --- |
| `default` | boolean |
| `domain` | string |
| `key` | string |
| `matchKind` | string |
| `name` | string |
| `type` | string |

### webservice.RouteMatchStep

| Поле | Тип |
| --- | --- |
| `code` | string |
| `params` | Словарь из string |
| `runtime` | boolean |
| `verdict` | string |

### webservice.Settings

| Поле | Тип |
| --- | --- |
| `authMarkerKey` | string |
| `authSecret` | string |
| `authUsers` | Массив из `webservice.AuthUser` |
| `autoBanSeconds` | integer |
| `enable` | boolean |
| `lanCidrs` | Массив из string |
| `logRequestHeaders` | Массив из string |
| `oauthCallbackBase` | string |
| `oauthProviders` | Массив из `thirdauth.Provider` |
| `oidc` | `webservice.OIDCSettings` |
| `passkeyLogin` | boolean |
| `passkeyOnly` | boolean |
| `realIPFrom` | Массив из string |
| `realIPHeaders` | Массив из string |
| `realPortHeader` | string |
| `selfServicePassword` | boolean |
| `ssoDomain` | string |
| `ssoDomains` | Массив из string |
| `trustedProxies` | Массив из string |

### webservice.ShareLink

| Поле | Тип |
| --- | --- |
| `expiresAt` | Время (RFC 3339) |
| `key` | string |
| `maxUses` | integer |
| `name` | string |
| `pathPrefix` | string |
| `token` | string |

### webservice.Site

| Поле | Тип |
| --- | --- |
| `accessLog` | boolean |
| `adminPass` | boolean |
| `asnMode` | string |
| `asns` | Массив из integer |
| `authOptional` | boolean |
| `basicAuth` | boolean |
| `cache` | `webservice.CacheConfig` |
| `cleanUrls` | boolean |
| `clientTimeouts` | `webservice.ClientTimeouts` |
| `compress` | boolean |
| `contentType` | string |
| `cors` | boolean |
| `countries` | Массив из string |
| `countryMode` | string |
| `denyClose` | boolean |
| `disableKeepAlives` | boolean |
| `domains` | Массив из string |
| `enable` | boolean |
| `errorPage` | `webservice.ErrorPageOptions` |
| `favicon` | string |
| `forwardAdminCookies` | boolean |
| `forwardAuth` | `webservice.ForwardAuth` |
| `forwardedHeaders` | boolean |
| `group` | string |
| `health` | `webservice.HealthCheck` |
| `identityHeaders` | Массив из `webservice.IdentityHeader` |
| `insecureSkipVerify` | boolean |
| `ipDenyList` | Массив из string |
| `ipDenySets` | Массив из string |
| `ipList` | Массив из string |
| `ipMode` | string |
| `ipSets` | Массив из string |
| `keepPath` | boolean |
| `key` | string |
| `knock` | string |
| `knockGrant` | `webservice.KnockGrant` |
| `knockLan` | boolean |
| `knockLanCidrs` | Массив из string |
| `lbPolicy` | string |
| `listDir` | boolean |
| `locations` | Массив из `webservice.Location` |
| `loginStyle` | string |
| `name` | string |
| `notFoundPage` | string |
| `oauthUsers` | Массив из string |
| `panel` | string |
| `passAuthCookies` | boolean |
| `preFilter` | `webservice.PreFilter` |
| `rateLimit` | `webservice.RateLimit` |
| `redirectCode` | integer |
| `redirectTo` | string |
| `remark` | string |
| `requestHeaders` | Массив из string |
| `responseHeaders` | Массив из string |
| `rewrites` | Массив из `webservice.Rewrite` |
| `robots` | string |
| `robotsText` | string |
| `root` | string |
| `rules` | Массив из `webservice.PathRule` |
| `sendProxyProtocol` | boolean |
| `shareLinks` | Массив из `webservice.ShareLink` |
| `sharedUsers` | boolean |
| `spaFallback` | boolean |
| `statusCode` | integer |
| `targets` | Массив из string |
| `text` | string |
| `timeouts` | `webservice.BackendTimeouts` |
| `trustAuthUsers` | boolean |
| `trustBackendAuth` | boolean |
| `type` | string |
| `upstreamH2c` | boolean |
| `upstreamProxy` | string |
| `upstreamSniFromHost` | boolean |
| `useTargetHost` | boolean |
| `userHeader` | string |
| `userRoutes` | Массив из `webservice.UserRoute` |
| `users` | Массив из string |
| `waf` | string |
| `webAuth` | boolean |

### webservice.SiteBatchCountry

| Поле | Тип |
| --- | --- |
| `countries` | Массив из string |
| `mode` | string |

### webservice.SiteBatchOptions

| Поле | Тип |
| --- | --- |
| `accessLog` | boolean |
| `compress` | boolean |
| `cors` | boolean |
| `country` | `webservice.SiteBatchCountry` |
| `denyClose` | boolean |
| `errorPage` | `webservice.ErrorPageStyle` |
| `forwardedHeaders` | boolean |
| `waf` | string |

### webservice.SiteBatchRequest

| Поле | Тип |
| --- | --- |
| `action` | string |
| `domains` | Массив из string |
| `from` | string |
| `move` | `webservice.SiteMoveTarget` |
| `options` | `webservice.SiteBatchOptions` |
| `sites` | Массив из `webservice.SiteRef` |
| `to` | string |

### webservice.SiteBatchResult

| Поле | Тип |
| --- | --- |
| `changed` | integer |
| `moved` | Массив из `webservice.SiteMoved` |
| `unchanged` | integer |

### webservice.SiteCert

| Поле | Тип |
| --- | --- |
| `domain` | string |
| `name` | string |
| `notAfter` | Время (RFC 3339) |

### webservice.SiteMoveTarget

| Поле | Тип |
| --- | --- |
| `after` | string |
| `before` | string |
| `group` | string |
| `listener` | string |

### webservice.SiteMoved

| Поле | Тип |
| --- | --- |
| `from` | `webservice.SiteRef` |
| `to` | `webservice.SiteRef` |

### webservice.SiteRef

| Поле | Тип |
| --- | --- |
| `listener` | string |
| `site` | string |

### webservice.SiteSharedUsers

| Поле | Тип |
| --- | --- |
| `disableAuth` | boolean |
| `listener` | string |
| `sharedUsers` | boolean |
| `site` | string |

### webservice.SiteStatsView

| Поле | Тип |
| --- | --- |
| `blocked` | Словарь из integer |
| `bytesOut` | integer |
| `series` | Массив из `webservice.Point` |
| `status` | Словарь из integer |
| `topCountries` | Массив из `webservice.TopItem` |
| `topIps` | Массив из `webservice.TopItem` |
| `upstreams` | Массив из `webservice.UpstreamStatus` |

### webservice.SiteTemplateView

| Поле | Тип |
| --- | --- |
| `key` | string |
| `listener` | string |
| `listenerName` | string |
| `name` | string |
| `omitted` | Массив из string |
| `site` | Словарь из Любое |

### webservice.SunPanelIconStats

| Поле | Тип |
| --- | --- |
| `builtin` | integer |
| `fallback` | integer |
| `iconify` | integer |
| `inline` | integer |
| `remote` | integer |
| `text` | integer |

### webservice.SunPanelImportResult

| Поле | Тип |
| --- | --- |
| `appVersion` | string |
| `format` | string |
| `groups` | integer |
| `icons` | `webservice.SunPanelIconStats` |
| `links` | Массив из `webservice.PanelLink` |
| `notes` | Массив из `webservice.SunPanelNote` |
| `total` | integer |

### webservice.SunPanelNote

| Поле | Тип |
| --- | --- |
| `group` | string |
| `kind` | string |
| `name` | string |
| `value` | string |

### webservice.TopItem

| Поле | Тип |
| --- | --- |
| `count` | integer |
| `key` | string |

### webservice.TopoAction

| Поле | Тип |
| --- | --- |
| `id` | string |
| `kind` | string |
| `rate` | `webservice.Rate` |
| `requests` | integer |

### webservice.TopoIP

| Поле | Тип |
| --- | --- |
| `active` | integer |
| `activeAt` | Словарь из integer |
| `ip` | string |
| `last` | integer |
| `nodes` | Массив из string |

### webservice.TopoListener

| Поле | Тип |
| --- | --- |
| `actions` | Массив из `webservice.TopoAction` |
| `active` | integer |
| `enable` | boolean |
| `error` | string |
| `http3` | boolean |
| `httpPort` | integer |
| `httpPortMode` | string |
| `id` | string |
| `key` | string |
| `listenIp` | string |
| `name` | string |
| `network` | string |
| `plainHttp` | string |
| `port` | integer |
| `proxyProtocol` | boolean |
| `rate` | `webservice.Rate` |
| `requests` | integer |
| `running` | boolean |
| `sites` | Массив из `webservice.TopoSite` |
| `tls` | boolean |

### webservice.TopoPath

| Поле | Тип |
| --- | --- |
| `active` | integer |
| `bytes` | integer |
| `id` | string |
| `kind` | string |
| `prefix` | string |
| `rate` | `webservice.Rate` |
| `requests` | integer |
| `target` | string |

### webservice.TopoSite

| Поле | Тип |
| --- | --- |
| `accessLog` | boolean |
| `active` | integer |
| `blocked` | Словарь из integer |
| `closed` | integer |
| `default` | boolean |
| `domains` | Массив из string |
| `enable` | boolean |
| `errors` | integer |
| `group` | string |
| `guards` | Массив из string |
| `id` | string |
| `key` | string |
| `name` | string |
| `paths` | Массив из `webservice.TopoPath` |
| `rate` | `webservice.Rate` |
| `requests` | integer |
| `running` | boolean |
| `status` | Словарь из integer |
| `target` | string |
| `type` | string |
| `upstreams` | Массив из `webservice.TopoUpstream` |

### webservice.TopoUpstream

| Поле | Тип |
| --- | --- |
| `backup` | boolean |
| `bytes` | integer |
| `conns` | integer |
| `healthy` | boolean |
| `id` | string |
| `match` | string |
| `rate` | `webservice.Rate` |
| `requests` | integer |
| `scope` | string |
| `url` | string |
| `weight` | integer |

### webservice.TopologyView

| Поле | Тип |
| --- | --- |
| `active` | integer |
| `enabled` | boolean |
| `focus` | string |
| `ipTotal` | integer |
| `ipTruncated` | boolean |
| `ips` | Массив из `webservice.TopoIP` |
| `listeners` | Массив из `webservice.TopoListener` |
| `rate` | `webservice.Rate` |
| `replay` | `webservice.ReplayMeta` |
| `requests` | integer |
| `series` | Массив из `webservice.RatePoint` |
| `seriesStep` | integer |
| `time` | integer |
| `window` | integer |

### webservice.UpstreamStatus

| Поле | Тип |
| --- | --- |
| `backup` | boolean |
| `bytes` | integer |
| `conns` | integer |
| `healthy` | boolean |
| `match` | string |
| `requests` | integer |
| `scope` | string |
| `url` | string |
| `weight` | integer |

### webservice.UserRoute

| Поле | Тип |
| --- | --- |
| `targets` | Массив из string |
| `users` | Массив из string |

### webservice.UserSite

| Поле | Тип |
| --- | --- |
| `basicAuth` | boolean |
| `default` | boolean |
| `domains` | Массив из string |
| `enable` | boolean |
| `forwardAuth` | boolean |
| `group` | string |
| `listener` | string |
| `listenerEnable` | boolean |
| `listenerName` | string |
| `name` | string |
| `otherAuth` | boolean |
| `port` | integer |
| `sharedUsers` | boolean |
| `site` | string |
| `tls` | boolean |
| `type` | string |
| `webAuth` | boolean |

### webservice.UsersRequest

| Поле | Тип |
| --- | --- |
| `authUsers` | Массив из `webservice.AuthUser` |
| `oidc` | `webservice.OIDCSettings` |
| `passkeyLogin` | boolean |
| `passkeyOnly` | boolean |
| `selfServicePassword` | boolean |
| `sites` | Массив из `webservice.SiteSharedUsers` |
| `ssoDomain` | string |
| `ssoDomains` | Массив из string |

### webservice.UsersView

| Поле | Тип |
| --- | --- |
| `authUsers` | Массив из `webservice.AuthUser` |
| `oidc` | `webservice.OIDCSettings` |
| `passkeyLogin` | boolean |
| `passkeyOnly` | boolean |
| `selfServicePassword` | boolean |
| `sites` | Массив из `webservice.UserSite` |
| `ssoDomains` | Массив из string |

### webservice.asnSearchResult

| Поле | Тип |
| --- | --- |
| `items` | Массив из `geoip.ASNResult` |
| `loaded` | boolean |
| `total` | integer |

### webservice.banRequest

| Поле | Тип |
| --- | --- |
| `key` | string |
| `seconds` | integer |

### webservice.cachePurgeRequest

| Поле | Тип |
| --- | --- |
| `listener` | string |
| `path` | string |
| `site` | string |

### webservice.cachePurgeResult

| Поле | Тип |
| --- | --- |
| `bytes` | integer |
| `enabled` | boolean |
| `entries` | integer |
| `maxBytes` | integer |
| `removed` | integer |

### webservice.closeConnRequest

| Поле | Тип |
| --- | --- |
| `banSeconds` | integer |
| `id` | string |
| `listener` | string |
| `site` | string |

### webservice.closeConnResult

| Поле | Тип |
| --- | --- |
| `banKey` | string |
| `closed` | integer |

### webservice.diagnoseRequest

| Поле | Тип |
| --- | --- |
| `domain` | string |
| `listener` | string |
| `publicIps` | Массив из string |
| `site` | string |

### webservice.geoipDownload

| Поле | Тип |
| --- | --- |
| `proxy` | string |
| `url` | string |

### webservice.totpRequest

| Поле | Тип |
| --- | --- |
| `name` | string |

### webservice.totpResponse

| Поле | Тип |
| --- | --- |
| `secret` | string |
| `url` | string |

### webterminal.Connection

| Поле | Тип |
| --- | --- |
| `enable` | boolean |
| `group` | string |
| `key` | string |
| `local` | `webterminal.LocalConfig` |
| `name` | string |
| `quickAccessDirs` | Массив из string |
| `remark` | string |
| `ssh` | `webterminal.SSHConfig` |
| `telnet` | `webterminal.TelnetConfig` |
| `type` | string |

### webterminal.Credential

| Поле | Тип |
| --- | --- |
| `authType` | string |
| `enable` | boolean |
| `key` | string |
| `keyFile` | string |
| `name` | string |
| `passphrase` | string |
| `password` | string |
| `privateKey` | string |
| `remark` | string |
| `username` | string |

### webterminal.LocalConfig

| Поле | Тип |
| --- | --- |
| `env` | Словарь из string |
| `shell` | string |
| `workDir` | string |

### webterminal.Proxy

| Поле | Тип |
| --- | --- |
| `enabled` | boolean |
| `host` | string |
| `password` | string |
| `port` | integer |
| `type` | string |
| `username` | string |

### webterminal.SSHConfig

| Поле | Тип |
| --- | --- |
| `authType` | string |
| `credentialKey` | string |
| `host` | string |
| `hostKey` | string |
| `hostKeyType` | string |
| `keepAlive` | integer |
| `keyFile` | string |
| `passphrase` | string |
| `password` | string |
| `port` | integer |
| `privateKey` | string |
| `proxy` | `webterminal.Proxy` |
| `timeout` | integer |
| `username` | string |
| `workDir` | string |

### webterminal.TelnetConfig

| Поле | Тип |
| --- | --- |
| `host` | string |
| `password` | string |
| `port` | integer |
| `proxy` | `webterminal.Proxy` |
| `timeout` | integer |
| `username` | string |

### wireguard.Instance

| Поле | Тип |
| --- | --- |
| `addresses` | string |
| `autoFirewall` | boolean |
| `driver` | string |
| `enable` | boolean |
| `forward` | boolean |
| `group` | string |
| `ifName` | string |
| `key` | string |
| `listenPort` | integer |
| `masquerade` | boolean |
| `mtu` | integer |
| `name` | string |
| `peers` | Массив из `wireguard.Peer` |
| `privateKey` | string |
| `publicEndpoint` | string |
| `remark` | string |

### wireguard.KeyPair

| Поле | Тип |
| --- | --- |
| `privateKey` | string |
| `publicKey` | string |

### wireguard.Peer

| Поле | Тип |
| --- | --- |
| `allowedIPs` | string |
| `clientAllowedIPs` | string |
| `clientDNS` | string |
| `enable` | boolean |
| `endpoint` | string |
| `keepalive` | integer |
| `name` | string |
| `presharedKey` | string |
| `privateKey` | string |
| `publicKey` | string |
| `remark` | string |

### wireguard.PeerConfigView

| Поле | Тип |
| --- | --- |
| `config` | string |
| `name` | string |

### wireguard.PeerStatus

| Поле | Тип |
| --- | --- |
| `endpoint` | string |
| `lastHandshake` | Время (RFC 3339) |
| `name` | string |
| `online` | boolean |
| `publicKey` | string |
| `rx` | integer |
| `tx` | integer |

### wireguard.StatusView

| Поле | Тип |
| --- | --- |
| `enable` | boolean |
| `error` | string |
| `iface` | string |
| `key` | string |
| `kind` | string |
| `listenPort` | integer |
| `name` | string |
| `notes` | Массив из string |
| `online` | integer |
| `peers` | Массив из `wireguard.PeerStatus` |
| `publicKey` | string |
| `status` | string |

### wol.AgentInfo

| Поле | Тип |
| --- | --- |
| `addr` | string |
| `host` | string |
| `lastSeen` | integer |
| `online` | boolean |
| `os` | string |
| `since` | integer |
| `version` | string |

### wol.BemfaSettings

| Поле | Тип |
| --- | --- |
| `enable` | boolean |
| `uid` | string |

### wol.BemfaStatus

| Поле | Тип |
| --- | --- |
| `connected` | boolean |
| `error` | string |
| `since` | integer |
| `topics` | integer |

### wol.Device

| Поле | Тип |
| --- | --- |
| `agentToken` | string |
| `bemfaTopic` | string |
| `broadcastIps` | Массив из string |
| `checkAddr` | string |
| `checkMode` | string |
| `enable` | boolean |
| `group` | string |
| `key` | string |
| `macs` | Массив из string |
| `name` | string |
| `port` | integer |
| `remark` | string |
| `repeat` | integer |
| `shutdownCommand` | string |
| `shutdownConn` | string |
| `shutdownHttp` | `wol.HTTPAction` |
| `shutdownMode` | string |

### wol.HTTPAction

| Поле | Тип |
| --- | --- |
| `body` | string |
| `headers` | Массив из string |
| `insecure` | boolean |
| `method` | string |
| `url` | string |

### wol.SSHTarget

| Поле | Тип |
| --- | --- |
| `host` | string |
| `key` | string |
| `name` | string |
| `trusted` | boolean |

### wol.bemfaView

| Поле | Тип |
| --- | --- |
| `settings` | `wol.BemfaSettings` |
| `status` | `wol.BemfaStatus` |

### wol.powerRequest

| Поле | Тип |
| --- | --- |
| `action` | string |

### wol.shutdownResult

| Поле | Тип |
| --- | --- |
| `output` | string |

