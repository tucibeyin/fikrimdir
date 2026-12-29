# fikrimdir

[English](../README.md) · [Türkçe](README.tr.md) · [Deutsch](README.de.md) · **Русский** · [العربية](README.ar.md) · [中文](README.zh.md)

Блокчейн для идей. Открытый UTXO-реестр на базе proof-of-work: идеи (текст, изображения, аудио и короткие видео) записываются публично или в зашифрованном виде, хранятся под ключами владельца и могут передаваться напрямую.

- Сайт и обозреватель цепочки: <https://fikrimdir.com/ru/>
- Сеть: **fikir**, основная монета: **telif** (`TELIF`), вторая монета: **patent** (`PATENT`). Это лишь названия единиц протокола; они не дают юридической регистрации авторских прав или патентов и не являются инвестиционной рекомендацией.
- Whitepaper (математическое описание): [`docs/`](.) и <https://fikrimdir.com/ru/whitepaper.html>
- Загрузка и запуск майнинга: <https://fikrimdir.com/ru/indir.html> (контрольные суммы подписаны `ed25519`)

## Структура репозитория

| Каталог | Содержимое |
|---|---|
| `chain/` | Библиотека цепочки на Go: консенсус, UTXO и состояние идей, узел (`fkmd`), кошелёк и CLI (`fkm`), браузерный кошелёк (`WASM`) |
| `backend/` | FastAPI: публичный `/api/v1`, RPC-прокси кошелька, якорение в Bitcoin (`OpenTimestamps`) |
| `frontend/` | Статический сайт, обозреватель и браузерный кошелёк |
| `docs/` | Исходники whitepaper (Markdown + KaTeX) и инструменты сборки сайта |
| `deploy/` | Эталонные конфигурации развёртывания, nginx, systemd и мониторинга |

## Сборка и тестирование

```bash
cd chain
go test ./... -race
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o fkmd ./cmd/fkmd
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o fkm  ./cmd/fkm
```

Запуск узла / майнера:

```bash
./fkmd -net mainnet -data ./data \
  -seeds 31.56.7.48:7717,62.105.221.41:7717,5.249.165.10:7717,45.146.252.165:7717 \
  -checkpoints ./data/checkpoints.txt \
  -checkpoints-url https://fikrimdir.com/api/v1/anchors/checkpoints \
  -mine -miner <адрес fkm1…>
```

Правила консенсуса описаны в [`docs/whitepaper.ru.md`](whitepaper.ru.md) (основной оригинал на турецком: [`docs/whitepaper.tr.md`](whitepaper.tr.md)). Любое изменение кода консенсуса требует тестовых векторов и проводится через хардфорк.

## Безопасность

О найденных уязвимостях сообщайте приватно через [security.txt](https://fikrimdir.com/.well-known/security.txt) или на `iletisim@fikrimdir.com`.

## Лицензия

MIT — см. [LICENSE](../LICENSE).
