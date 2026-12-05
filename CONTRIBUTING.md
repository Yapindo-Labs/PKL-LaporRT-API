# Panduan Kontribusi Tim (LaporRT)

Dokumen ini mengatur alur kerja Git, standar commit, dan proses review pada repository `PKL-LaporRT-API` dan `PKL-LaporRT-Web`.

## 1. Alur Branch & Format Penamaan (Git Workflow)

Branch utama `main` (production) dan `staging` dilindungi. Perubahan hanya boleh masuk melalui Pull Request (PR) dengan minimal 1 approval dari pasangan.

### Format Penamaan Branch

Gunakan format **`<tipe>/<kode-tiket>-<ringkas>`** (huruf kecil dengan tanda hubung `-`), contoh:
- `feat/ui-1-layout-dasar`
- `feat/be-2-auth-login`
- `fix/issue-6-config-dan-dokumentasi`
- `docs/setup-5-api-contract`

### Alur Pengerjaan

- **Pengembangan Fitur / Perbaikan Tiket:**
  1. Pastikan branch `staging` lokal sudah paling baru (`git pull origin staging`).
  2. Buat branch baru dari `staging` dengan format `<tipe>/<kode-tiket>-<ringkas>` (misal `feat/ui-1-layout-dasar`).
  3. Buka PR dari branch tersebut menuju **`staging`**.

- **Perbaikan Bug di Production:**
  1. Buat branch baru dari `main` dengan format `hotfix/<kode-tiket>-<ringkas>`.
  2. Buka PR dari branch tersebut menuju **`main`**.
  3. Setelah PR masuk ke `main`, segera buka PR dari **`main` ke `staging`** agar kedua branch tetap sinkron.

- **Rilis ke Production:**
  1. Pastikan seluruh fitur di `staging` sudah diuji dan berjalan normal.
  2. Buka PR dari **`staging`** menuju **`main`**.

## 2. Standar Pesan Commit

Gunakan format **Conventional Commits** dengan satu commit untuk satu langkah perubahan kecil:

- `feat:` penambahan fitur baru (contoh: `feat: add user login endpoint`)
- `fix:` perbaikan bug (contoh: `fix: validate complaint status transition`)
- `chore:` perubahan konfigurasi, dependency, atau tugas rutin (contoh: `chore: update .env.example`)
- `docs:` penambahan atau pembaruan dokumentasi (contoh: `docs: add API contract`)
- `test:` penambahan atau perbaikan unit/integration test (contoh: `test: add status transition unit tests`)

## 3. Aturan Review Wajib Pasangan

- Setiap PR pada **`PKL-LaporRT-API`** wajib diperiksa dan di-approve oleh **Rifqi** (serta Lead sebagai reviewer kedua).
- Setiap PR pada **`PKL-LaporRT-Web`** wajib diperiksa dan di-approve oleh **Habibi** (serta Lead sebagai reviewer kedua).
- Reviewer wajib mencoba menjalankan perubahan secara lokal dan mampu menjelaskan setiap baris kode pada PR yang telah disetujuinya.