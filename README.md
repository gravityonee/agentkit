# AgentKit

> Portable starter kit untuk menstandarkan aturan, skills, dan workflow AI coding lintas project, OS, dan provider.

![Go 1.22+](https://img.shields.io/badge/Go-1.22%2B-00ADD8?logo=go&logoColor=white)
![Zero Dependencies](https://img.shields.io/badge/dependencies-none-2ea44f)
![Platforms](https://img.shields.io/badge/platform-Windows%20%7C%20macOS%20%7C%20Linux-555555)
![License: MIT](https://img.shields.io/badge/license-MIT-blue)

AgentKit adalah CLI standalone berbasis Go (standard library saja) yang menyiapkan konfigurasi project dan skills portabel untuk **Codex**, **Claude Code**, dan **Google Antigravity**. Binary hasil build dapat dipindahkan ke mesin mana pun tanpa Python, Node.js, maupun hak administrator.

> **Prinsip utama:** AgentKit hanya menulis file teks biasa di dalam direktori project. Ia tidak menimpa file yang sudah ada, tidak memasang tool/MCP secara diam-diam, dan tidak pernah meminta atau menyimpan kredensial.

---

## Daftar Isi

- [Fitur Utama](#fitur-utama)
- [Quick Start](#quick-start)
- [Referensi Command](#referensi-command)
- [Exit Codes](#exit-codes)
- [Provider & Profil](#provider--profil)
- [Layout File yang Dipasang](#layout-file-yang-dipasang)
- [Workflow yang Direkomendasikan](#workflow-yang-direkomendasikan)
- [Struktur Repositori](#struktur-repositori)
- [Pengembangan & Pengujian](#pengembangan--pengujian)
- [Dokumentasi](#dokumentasi)
- [Lisensi](#lisensi)

---

## Fitur Utama

- **Portabel & tanpa dependency:** Satu binary Go tanpa runtime eksternal.
- **Aman secara default:** `init` mendukung `--dry-run`, memakai `O_EXCL` agar tidak menimpa file existing, dan tidak mencetak nilai environment/secret pada `doctor`.
- **Portable core konsisten:** `AGENTS.md` selalu dipasang sebagai sumber kebijakan bersama agar referensi dari `CLAUDE.md` dan `.agents/rules/agentkit.md` selalu valid.
- **Deteksi drift:** Perintah `diff` membandingkan file project terhadap template bawaan dengan normalisasi line ending (`CRLF`/`LF`).
- **Ramah CI:** Flag `--strict` pada `status`, `diff`, dan `doctor` mengembalikan exit code non-zero ketika ditemukan file hilang, drift, manifest/lockfile tidak valid, atau env Memora parsial.

---

## Quick Start

Kebutuhan build: **Go 1.22+**. Setelah binary selesai dibangun, mesin tujuan tidak memerlukan Go.

### Linux / macOS

```bash
go build -trimpath -ldflags="-s -w" -o agentkit .
./agentkit init --provider all --profile standard
./agentkit doctor
```

### Windows PowerShell

```powershell
go build -trimpath -ldflags="-s -w" -o agentkit.exe .
.\agentkit.exe init --provider all --profile standard
.\agentkit.exe doctor
```

### Build Multi-Platform & Checksum

Gunakan skrip bawaan untuk menghasilkan binary `windows`, `linux`, dan `darwin` (`amd64` & `arm64`) beserta `checksums.txt` (SHA-256):

```bash
# Linux / macOS: ./scripts/build.sh [output_dir] [version]
./scripts/build.sh dist 0.0.1
```

```powershell
# Windows PowerShell
.\scripts\build.ps1 -Output dist -Version 0.0.1
```

---

## Referensi Command

```text
agentkit init [--provider all|codex,claude,antigravity] [--profile minimal|standard] [--target DIR] [--dry-run] [--lock]
agentkit diff [--target DIR] [--strict]
agentkit doctor [--target DIR] [--strict]
agentkit status [--target DIR] [--strict]
agentkit list
agentkit version
```

| Command | Fungsi |
|---|---|
| `init` | Memasang `AGENTS.md`, entry point provider, skills sesuai profil, dan `agentkit.json`. Tidak menimpa file yang sudah ada. |
| `diff` | Membandingkan file terkelola di project terhadap template/skills bawaan (`OK`, `MODIFIED`, `MISSING`). |
| `doctor` | Memeriksa runtime, ketersediaan `git` dan CLI provider (opsional), status env Memora tanpa membocorkan nilai, serta validitas `agentkit.json` dan `agentkit.lock.json`. |
| `status` | Menampilkan status kelengkapan file AgentKit berdasarkan `agentkit.json` (atau semua path default bila manifest belum ada). |
| `list` | Menampilkan daftar profil, provider, dan skills per profil. |
| `version` | Menampilkan versi binary AgentKit. |

### Contoh Penggunaan

```bash
# Pratinjau instalasi profil minimal untuk Codex dan Claude di project lain
./agentkit init --provider codex,claude --profile minimal --target ../service-a --dry-run

# Pasang profil standard + stub agentkit.lock.json untuk Antigravity
./agentkit init --provider antigravity --profile standard --lock

# Cek drift dan kelengkapan di CI (exit 1 bila ada masalah)
./agentkit status --target . --strict
./agentkit diff --target . --strict
./agentkit doctor --target . --strict
```

### Exit Codes

| Kode | Arti |
|---|---|
| `0` | Berhasil (atau tidak ada kegagalan pada mode `--strict`). |
| `1` | Error runtime, atau ditemukan masalah/drift saat menggunakan `--strict`. |
| `2` | Argumen, flag, profil, provider, atau direktori `--target` tidak valid. |

---

## Provider & Profil

### Perbandingan Profil

| Profil | Template `AGENTS.md` | Skills yang Dipasang | Cocok Untuk |
|---|---|---|---|
| `minimal` | `templates/AGENTS.minimal.md` | `agentkit-project-bootstrap` | Repository kecil atau adopsi bertahap |
| `standard` | `templates/AGENTS.md` | Seluruh 5 skills (`spec-first`, `parallel-work`, `memory`, `quality-gate`, `project-bootstrap`) | Project tim dengan spec, review terpisah, worktree paralel, dan Memora |

### Provider yang Didukung

- `codex` — menggunakan `AGENTS.md` dan `.agents/skills/`
- `claude` — menggunakan `CLAUDE.md` dan `.claude/skills/` (serta `AGENTS.md` sebagai core)
- `antigravity` — menggunakan `.agents/rules/agentkit.md` dan `.agents/skills/` (serta `AGENTS.md` sebagai core)
- `all` — memasang seluruh provider di atas

Input provider bersifat case-insensitive dan menghapus duplikat secara otomatis (mis. `--provider Claude,codex`).

---

## Layout File yang Dipasang

| Path | Peran |
|---|---|
| `AGENTS.md` | Kebijakan project bersama (portable core). |
| `CLAUDE.md` | Entry point instruksi Claude Code. |
| `.agents/rules/agentkit.md` | Aturan project untuk Google Antigravity. |
| `.agents/skills/agentkit-*/SKILL.md` | Skills bersama untuk Codex dan Antigravity. |
| `.claude/skills/agentkit-*/SKILL.md` | Salinan skills native untuk Claude Code. |
| `agentkit.json` | Manifest project (profil, provider, rules, konfigurasi env Memora, kebijakan worktree). |
| `agentkit.lock.json` | Opsional (dibuat dengan `init --lock`), untuk mencatat pin versi tool upstream secara manual. |

> Metadata starter kit di root repository ini disimpan di `catalog.json` agar tidak bentrok dengan `agentkit.json` yang dihasilkan oleh `agentkit init`.

---

## Workflow yang Direkomendasikan

1. **Definisikan scope & acceptance criteria.** Gunakan OpenSpec untuk spesifikasi durable bila project sudah mengadopsinya.
2. **Eksplorasi lebih dulu.** Peta kode, konvensi, dan command verifikasi harus berasal dari isi repo, bukan asumsi.
3. **Isolasi pekerjaan paralel.** Gunakan branch/`git worktree` terpisah dengan ownership file yang jelas bila host mendukung dispatch worker.
4. **Pisahkan implementasi dan review.** Laporkan hanya pemeriksaan dan test yang benar-benar dijalankan.
5. **Jaga kebersihan memori & keamanan.** Simpan hanya fakta lintas sesi yang sudah diverifikasi ke Memora; jangan pernah menyimpan secret, token, atau dump log sensitif.

---

## Struktur Repositori

```text
.github/workflows/ci.yml   # CI lintas OS (go vet, go test, go build)
docs/                      # Integrasi, keamanan, dan kompatibilitas
profiles/                  # Definisi profil minimal & standard
scripts/                   # Build multi-platform + checksum SHA-256
skills/                    # 5 skills portable AgentKit
templates/                 # Template AGENTS.md, AGENTS.minimal.md, CLAUDE.md, rule Antigravity
catalog.json               # Metadata starter kit AgentKit
agentkit.lock.json         # Contoh lockfile tool upstream opsional
main.go / go.mod           # CLI Go (standard library only)
main_test.go               # Unit test CLI
LICENSE                    # Lisensi MIT
```

---

## Pengembangan & Pengujian

```bash
go vet ./...
go test -v ./...
```

---

## Dokumentasi

Skills upstream seperti Superpowers, Addy Agent Skills, Graphify, RTK, Context Mode, Ponytail, Anti-Slop, OpenSpec, dan Memora **tidak disalin** ke repository ini. Lihat dokumentasi berikut untuk batas peran dan praktik terbaik:

- [docs/integrations.md](docs/integrations.md) — peta tanggung jawab & urutan setup integrasi opsional
- [docs/security.md](docs/security.md) — penanganan kredensial, memori, dan isolasi agen paralel
- [docs/compatibility.md](docs/compatibility.md) — kompatibilitas OS dan konvensi tiap provider

---

## Lisensi

Dirilis di bawah lisensi [MIT](LICENSE).
