# AgentKit

Portable starter kit untuk workflow AI coding lintas project, OS, dan provider. CLI ditulis dengan Go dan tidak memakai dependency eksternal. Binary hasil build dapat dibawa ke device lain tanpa memasang Python atau Node.

Fokus awal: Codex, Claude Code, dan Google Antigravity. AgentKit menyiapkan aturan project dan skills; ia tidak memasang provider, tool eksternal, atau MCP secara diam-diam.

## Build dan pakai

Butuh Go 1.22+ hanya untuk build. Setelah binary dibuat, device pemakai tidak perlu Go.

Linux/macOS:

```bash
go build -trimpath -ldflags="-s -w" -o agentkit .
./agentkit init --provider all --profile standard
./agentkit doctor
```

Windows PowerShell:

```powershell
go build -trimpath -ldflags="-s -w" -o agentkit.exe .
./agentkit.exe init --provider all --profile standard
./agentkit.exe doctor
```

Atau gunakan `scripts/build.sh` / `scripts/build.ps1` untuk menghasilkan binary beberapa OS/arsitektur. Copy binary yang sesuai ke project/device tujuan. `init` punya `--dry-run`, tidak memerlukan hak admin, dan tidak menimpa file yang sudah ada.

## Commands

```text
agentkit init [--provider all|codex,claude,antigravity] [--profile minimal|standard] [--target DIR] [--dry-run]
agentkit doctor
agentkit status
agentkit list
agentkit version
```

Contoh:

```bash
./agentkit init --provider codex,claude --profile minimal --target ../service-a --dry-run
./agentkit init --provider antigravity --profile standard
```

## Layout yang dipasang

- `AGENTS.md`: aturan project bersama, untuk Codex dan provider lain yang mendukung format ini.
- `CLAUDE.md`: entry point Claude Code.
- `.agents/rules/agentkit.md`: aturan Antigravity.
- `.agents/skills/agentkit-*/SKILL.md`: skills bersama Codex/Antigravity.
- `.claude/skills/agentkit-*/SKILL.md`: salinan native Claude Code.
- `agentkit.json`: pilihan provider/profile dan kebijakan project.

Profil `minimal` memasang baseline singkat. `standard` menambahkan spec-first, review, memory governance, dan panduan parallel worktree. Versi tool opsional dicatat manual di `agentkit.lock.json`.

## Workflow

1. Definisikan perubahan dan acceptance criteria. Gunakan OpenSpec untuk spesifikasi durable jika project sudah mengadopsinya.
2. Agent eksplorasi dahulu, lalu membagi pekerjaan berdasarkan ownership file.
3. Pekerjaan paralel memakai worktree terpisah jika host mendukung dispatch worker. Worktree mengisolasi working tree, tetapi tidak menghapus kemungkinan konflik merge.
4. Implementasi dan review dipisah; laporkan hanya pemeriksaan yang benar-benar dijalankan.
5. Simpan fakta lintas sesi yang sudah diverifikasi ke Memora. Jangan simpan secret.

## Struktur repo

```text
main.go / go.mod           # CLI Go, standard library only
profiles/                  # profil setup
templates/                 # instruksi provider
skills/                    # workflow portable AgentKit
docs/                      # integrasi, keamanan, kompatibilitas
scripts/                   # build native / multi-platform
```

Skills upstream seperti Superpowers, Addy Agent Skills, Graphify, RTK, Context Mode, Ponytail, Anti-Slop, OpenSpec, dan Memora tidak disalin ke repo ini. Lihat `docs/integrations.md` untuk batas peran dan setup.
