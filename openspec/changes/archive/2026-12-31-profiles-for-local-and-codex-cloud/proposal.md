# Proposal

## Why

Pengguna pemula membutuhkan cara yang jelas untuk menyiapkan agent coding di mesin lokal dan cloud tanpa harus memahami format konfigurasi tiap provider terlebih dahulu. AgentKit saat ini terutama memasang aturan proyek; pemilihan profil lingkungan, kesiapan komponen, dan verifikasi keamanan belum membentuk satu alur yang mudah dipahami.

## What Changes

- Tambahkan profil lingkungan yang dipilih eksplisit sebagai `local` atau `cloud`; dukungan cloud tahap pertama ditujukan untuk Codex Cloud.
- Untuk Codex Cloud, hasilkan setup script dan panduan yang pengguna tinjau, pasang melalui UI Codex, uji, lalu publikasikan; AgentKit tidak mengklaim telah mengubah environment cloud.
- Pertahankan satu aturan inti proyek, dengan provider dan komponen opsional yang dapat berbeda untuk setiap lingkungan.
- Sediakan preset pemula terkurasi yang mencakup workflow spesifikasi dan eksplorasi repo, tool pendukung CLI, verifikasi browser; scanner keamanan tersedia secara opt-in. Komponen yang tumpang tindih tetap opt-in; Memora tetap terpisah dan tidak meminta atau menyimpan credential.
- Tampilkan rencana dan hasil per komponen, catat versi yang terpasang, serta laporkan kesiapan dan dukungan lingkungan melalui `status` dan `doctor`.
- Jalankan pemeriksaan keamanan setelah perubahan kode hanya bila dipilih pada profil aktif, blok penyelesaian untuk temuan secret yang terkonfirmasi, dan laporkan temuan lainnya beserta severity.
- Jaga setup berulang tetap aman: konfigurasi yang ada tidak ditimpa diam-diam dan pilihan default tanpa preset tetap core-only.

## Capabilities

### New Capabilities

- `environment-profiles`: profil local dan Codex Cloud yang memakai aturan inti bersama dan dapat dipilih secara eksplisit.
- `optional-component-setup`: katalog preset/komponen, setup yang mempertimbangkan provider dan OS, pencatatan versi, serta pelaporan status tanpa mengelola secret.
- `security-verification`: aturan kapan scan berjalan dan bagaimana hasil scan memengaruhi penyelesaian task agent.

### Modified Capabilities

Tidak ada. Repo belum memiliki spec capability yang sudah ada.

## Impact

- CLI Go: `init`, validasi konfigurasi, lockfile, `status`, dan `doctor`.
- Manifest proyek dan instruksi agent bersama untuk provider lokal serta Codex Cloud.
- Dokumentasi quick start, compatibility, integrasi, dan keamanan.
- Pemasangan atau pemanggilan tool upstream yang dipilih pengguna; dukungan tiap tool perlu dibatasi menurut OS, provider, dan prasyaratnya.
- Tidak ada credential yang ditulis ke repo. Konfigurasi Memora tetap berada di luar manifest proyek.
