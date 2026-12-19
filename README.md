# fikrimdir

fikrimdir.com: fikirlerin (metin + görsel) fikrimdir zincirine yazıldığı, sahibinin cüzdanında durduğu platform.

| Dizin | İçerik |
|---|---|
| `frontend/` | Statik web arayüzü (nginx kökü) |
| `backend/` | FastAPI: zincir düğümünün (`fkmd`) salt okunur/aktarım API'si, `/api/v1` |
| `chain/` | Go: fikrimdir zinciri (`fkmd` düğümü, `fkm` cüzdanı) |
| `deploy/scale/V1.0/` | Mimari (`01_architecture.md`), kılavuz (`CLAUDE.md`), node yapılandırması ve scriptler |

Geliştirme lokalde yapılır, GitHub'a push edilir, node'larda `git pull` ile çekilir. Ayrıntı: `deploy/scale/V1.0/CLAUDE.md`.
