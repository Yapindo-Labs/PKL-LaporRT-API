# API Contract - LaporRT v2

Dokumen kontrak API buat acuan bareng antara Backend (`PKL-LaporRT-API`) dan Frontend (`PKL-LaporRT-Web`).
Selama endpoint BE belum siap, FE bisa bikin mock data ngikutin bentuk request & response di bawah ini. Kalau nanti ada perubahan field atau status code, update dulu file ini lewat PR dan pastiin sama-sama approve.

---

## 1. Aturan Umum

- **Base URL:** `http://localhost:8080/api/v1`
- **Format Data:** JSON (`Content-Type: application/json`)
- **Auth:** Pakai header `Authorization: Bearer <token>` (JWT berlaku 24 jam).
- **Format Waktu:** Timestamp disimpan dan dikirim dalam ISO-8601 UTC (`2026-12-03T08:30:00Z`). Khusus pengelompokan tanggal harian pada statistik admin menggunakan zona waktu **WIB (`Asia/Jakarta`, UTC+7)** dengan format `YYYY-MM-DD`.
- **List Kosong:** Kalau data list kosong, BE wajib balikin array kosong `[]`, jangan `null` (biar FE aman pas render/map).

### Format Dasar Response

```json
// Sukses (data satuan / aksi)
{
  "data": { ... }
}

// Sukses (list pakai pagination)
{
  "data": [ ... ],
  "meta": {
    "page": 1,
    "per_page": 10,
    "total": 42
  }
}

// Error (semua 4xx & 5xx)
{
  "error": "Pesan error buat ditampilin ke user"
}
```
*Catatan: Detail error teknis/SQL cukup di-log di terminal server, jangan dikirim ke field `error`.*

---

## 2. Mapping Fitur FE ke Endpoint

Gambaran buat FE nembak endpoint sesuai halaman & role user:

| Halaman / Fitur di Web | Role | Kebutuhan / Aksi | Endpoint |
| :--- | :--- | :--- | :--- |
| **Daftar (`/register`)** | Publik | Buat akun warga baru | `POST /api/v1/auth/register` |
| **Masuk (`/login`)** | Publik | Login & simpan token ke cookie httpOnly | `POST /api/v1/auth/login` |
| **Profil** | Warga, Admin | Ambil data user yang lagi login | `GET /api/v1/me` |
| **Profil** | Warga, Admin | Ganti password | `PUT /api/v1/me/password` |
| **Aduan Saya** | Warga | List aduan milik sendiri + filter/search/page | `GET /api/v1/complaints` |
| **Buat Aduan** | Warga | Ambil pilihan kategori yang aktif | `GET /api/v1/categories` |
| **Buat Aduan** | Warga | Kirim pengaduan baru | `POST /api/v1/complaints` |
| **Ubah Aduan** | Warga | Ambil detail awal & edit aduan (selama `pending`) | `GET /api/v1/complaints/{id}`<br>`PATCH /api/v1/complaints/{id}` |
| **Detail Aduan** | Warga, Admin | Lihat isi aduan + riwayat perubahan status | `GET /api/v1/complaints/{id}` |
| **Detail Aduan** | Warga, Admin | Lihat & kirim balasan tanggapan | `GET /api/v1/complaints/{id}/responses`<br>`POST /api/v1/complaints/{id}/responses` |
| **Detail / Semua Aduan** | Admin | Update status (`pending` -> `in_progress` -> `done`) | `PATCH /api/v1/complaints/{id}/status` |
| **Semua Aduan** | Admin | List semua aduan warga + filter/search/page | `GET /api/v1/complaints` |
| **Kategori** | Admin | List semua kategori, tambah, edit/nonaktifkan | `GET /api/v1/categories`<br>`POST /api/v1/categories`<br>`PATCH /api/v1/categories/{id}` |
| **Statistik** | Admin | Data rekap per status, kategori, & 7 hari terakhir | `GET /api/v1/admin/stats` |

---

## 3. HTTP Status Code & Aturan Alur

| Code | Kapan Dipakai |
| :--- | :--- |
| `200` | Sukses ambil data (`GET`) atau update data (`PUT`, `PATCH`). |
| `201` | Sukses bikin data baru (`POST`). |
| `400` | Input gak valid, field wajib kosong, JSON rusak, query param salah, atau kategori nonaktif. |
| `401` | Belum login, token gak ada, token invalid/expired, atau username/password salah. |
| `403` | Token valid, tapi role-nya gak punya akses (misal warga akses `/admin/stats` atau admin akses `PATCH /complaints/{id}`). |
| `404` | Data gak ketemu, atau **warga coba akses/ubah/balas aduan milik warga lain**. |
| `409` | Bentrok aturan: username/kategori udah ada, transisi status gak urut, atau edit/balas aduan yang udah terkunci. |
| `500` | Error internal server (`{"error": "Terjadi kesalahan pada server"}`). |

**Catatan Penting:**
- **Alur Status:** Cuma boleh maju satu arah: `pending` -> `in_progress` -> `done`. Gak bisa loncat (misal `pending` langsung `done`) atau mundur. Kalau udah `done`, status gak bisa diubah dan gak bisa dibalas lagi (`409`).
- **Kepemilikan Data (`404` vs `403`):** Kalau warga akses atau ubah aduan punya warga lain, balikin `404` (bukan `403`) supaya ID aduan orang lain gak ketebak. Status `403` dipakai kalau role-nya memang dilarang akses endpoint tersebut.
- **Kategori Nonaktif:** Warga gak bakal dapet kategori `is_active: false` di `GET /categories`, tapi aduan lama yang pakai kategori itu tetep nampilin nama kategorinya.

---

## 4. Detail Endpoint

### A. Auth (`/auth`)

#### 1. Register Warga
- **Endpoint:** `POST /api/v1/auth/register`
- **Akses:** Publik

Request:
```json
{
  "name": "Budi Santoso",
  "house_number": "A-12",
  "username": "budi.santoso",
  "password": "password123"
}
```
*Validasi: Semua field wajib diisi, `username` unik (minimal 3 karakter, tanpa spasi), `password` minimal 6 karakter dan maksimal 72 byte.*

Sukses (`201 Created`):
```json
{
  "data": {
    "id": 2,
    "name": "Budi Santoso",
    "house_number": "A-12",
    "username": "budi.santoso",
    "role": "resident",
    "created_at": "2026-12-03T08:00:00Z",
    "updated_at": "2026-12-03T08:00:00Z"
  }
}
```

Error:
- `400` (field wajib kosong): `{"error": "Nama, nomor rumah, username, dan password wajib diisi"}`
- `400` (username kurang dari 3 karakter): `{"error": "Username minimal 3 karakter"}`
- `400` (username mengandung spasi): `{"error": "Username tidak boleh mengandung spasi"}`
- `400` (password kurang dari 6 karakter): `{"error": "Password minimal 6 karakter"}`
- `400` (password lebih dari 72 byte): `{"error": "Password maksimal 72 byte"}`
- `409` (username sudah terdaftar): `{"error": "Username sudah digunakan"}`

---

#### 2. Login
- **Endpoint:** `POST /api/v1/auth/login`
- **Akses:** Publik (bisa buat `resident` maupun `admin`)

Request:
```json
{
  "username": "budi.santoso",
  "password": "password123"
}
```

Sukses (`200 OK`):
```json
{
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "user": {
      "id": 2,
      "name": "Budi Santoso",
      "house_number": "A-12",
      "username": "budi.santoso",
      "role": "resident",
      "created_at": "2026-12-03T08:00:00Z",
      "updated_at": "2026-12-03T08:00:00Z"
    }
  }
}
```

Error:
- `400`: `{"error": "Username dan password wajib diisi"}`
- `401`: `{"error": "Username atau password salah"}`

---

### B. Profil (`/me`)

#### 3. Ambil Profil User Login
- **Endpoint:** `GET /api/v1/me`
- **Akses:** Wajib login (`resident`, `admin`)

Sukses (`200 OK`):
```json
{
  "data": {
    "id": 2,
    "name": "Budi Santoso",
    "house_number": "A-12",
    "username": "budi.santoso",
    "role": "resident",
    "created_at": "2026-12-03T08:00:00Z",
    "updated_at": "2026-12-03T08:00:00Z"
  }
}
```

Error:
- `401`: `{"error": "Token tidak valid atau telah kedaluwarsa"}`
- `404`: `{"error": "Pengguna tidak ditemukan"}`

---

#### 4. Ganti Password
- **Endpoint:** `PUT /api/v1/me/password`
- **Akses:** Wajib login (`resident`, `admin`)

Request:
```json
{
  "old_password": "password123",
  "new_password": "passwordBaru456"
}
```
*Validasi: `old_password` harus cocok dengan password sekarang, `new_password` minimal 6 karakter dan maksimal 72 byte.*

Sukses (`200 OK`):
```json
{
  "data": {
    "message": "Password berhasil diperbarui"
  }
}
```

Error:
- `400` (field kosong): `{"error": "Password lama dan password baru wajib diisi"}`
- `400` (password lama tidak cocok): `{"error": "Password lama salah"}`
- `400` (password baru kurang dari 6 karakter): `{"error": "Password baru minimal 6 karakter"}`
- `400` (password baru lebih dari 72 byte): `{"error": "Password baru maksimal 72 byte"}`
- `401`: `{"error": "Token tidak valid atau telah kedaluwarsa"}`

---

### C. Kategori (`/categories`)

#### 5. List Kategori
- **Endpoint:** `GET /api/v1/categories`
- **Akses:** Wajib login (`resident` cuma dapet yang `is_active: true`, `admin` dapet semua).

Sukses (`200 OK`):
```json
{
  "data": [
    {
      "id": 1,
      "name": "Infrastruktur & Jalan",
      "is_active": true,
      "created_at": "2026-12-02T07:00:00Z",
      "updated_at": "2026-12-02T07:00:00Z"
    },
    {
      "id": 2,
      "name": "Kebersihan & Sampah",
      "is_active": false,
      "created_at": "2026-12-02T07:05:00Z",
      "updated_at": "2026-12-03T06:00:00Z"
    }
  ]
}
```

Error:
- `401`: `{"error": "Token tidak valid atau telah kedaluwarsa"}`

---

#### 6. Tambah Kategori
- **Endpoint:** `POST /api/v1/categories`
- **Akses:** Admin

Request:
```json
{
  "name": "Keamanan & Ronda"
}
```

Sukses (`201 Created`):
```json
{
  "data": {
    "id": 3,
    "name": "Keamanan & Ronda",
    "is_active": true,
    "created_at": "2026-12-03T09:00:00Z",
    "updated_at": "2026-12-03T09:00:00Z"
  }
}
```

Error:
- `400`: `{"error": "Nama kategori wajib diisi"}`
- `401`: `{"error": "Token tidak valid atau telah kedaluwarsa"}`
- `403`: `{"error": "Hanya admin yang dapat mengelola kategori"}`
- `409`: `{"error": "Nama kategori sudah digunakan"}`

---

#### 7. Edit / Nonaktifkan Kategori
- **Endpoint:** `PATCH /api/v1/categories/{id}`
- **Akses:** Admin

Request (bisa kirim salah satu atau dua-duanya):
```json
{
  "name": "Keamanan Lingkungan",
  "is_active": false
}
```

Sukses (`200 OK`):
```json
{
  "data": {
    "id": 3,
    "name": "Keamanan Lingkungan",
    "is_active": false,
    "created_at": "2026-12-03T09:00:00Z",
    "updated_at": "2026-12-03T09:15:00Z"
  }
}
```

Error:
- `400`: `{"error": "ID atau data pembaruan kategori tidak valid"}`
- `401`: `{"error": "Token tidak valid atau telah kedaluwarsa"}`
- `403`: `{"error": "Hanya admin yang dapat mengelola kategori"}`
- `404`: `{"error": "Kategori tidak ditemukan"}`
- `409`: `{"error": "Nama kategori sudah digunakan"}`

---

### D. Pengaduan (`/complaints`)

#### 8. List Pengaduan
- **Endpoint:** `GET /api/v1/complaints`
- **Akses:** Wajib login (`resident` cuma lihat aduannya sendiri, `admin` lihat semua).
- **Urutan Data:** Diurutkan dari aduan terbaru (`created_at DESC`).
- **Query Params:**
  - `page` (int, default `1`, min `1`)
  - `per_page` (int, default `10`, min `1`, **max `50`**)
  - `status` (opsional: `pending` | `in_progress` | `done`)
  - `category_id` (int, opsional)
  - `q` (string, opsional — cari berdasarkan judul)

Contoh: `GET /api/v1/complaints?page=1&per_page=10&status=pending&category_id=1&q=lampu`

Sukses (`200 OK`):
```json
{
  "data": [
    {
      "id": 10,
      "user_id": 2,
      "category_id": 1,
      "title": "Lampu jalan mati di depan Blok A",
      "body": "Lampu PJU di depan rumah A-10 mati sejak 3 hari lalu.",
      "status": "pending",
      "category": {
        "id": 1,
        "name": "Infrastruktur & Jalan"
      },
      "user": {
        "id": 2,
        "name": "Budi Santoso",
        "house_number": "A-12"
      },
      "created_at": "2026-12-03T10:00:00Z",
      "updated_at": "2026-12-03T10:00:00Z"
    }
  ],
  "meta": {
    "page": 1,
    "per_page": 10,
    "total": 1
  }
}
```

Error:
- `400`: `{"error": "Parameter query tidak valid (per_page maksimal 50)"}`
- `401`: `{"error": "Token tidak valid atau telah kedaluwarsa"}`

---

#### 9. Buat Pengaduan Baru
- **Endpoint:** `POST /api/v1/complaints`
- **Akses:** Warga (`resident` saja)

Request:
```json
{
  "category_id": 1,
  "title": "Lampu jalan mati di depan Blok A",
  "body": "Lampu PJU di depan rumah A-10 mati sejak 3 hari lalu."
}
```
*Validasi: Semua field wajib diisi, `category_id` harus ada dan `is_active: true`.*

Sukses (`201 Created`):
```json
{
  "data": {
    "id": 10,
    "user_id": 2,
    "category_id": 1,
    "title": "Lampu jalan mati di depan Blok A",
    "body": "Lampu PJU di depan rumah A-10 mati sejak 3 hari lalu.",
    "status": "pending",
    "category": {
      "id": 1,
      "name": "Infrastruktur & Jalan"
    },
    "user": {
      "id": 2,
      "name": "Budi Santoso",
      "house_number": "A-12"
    },
    "created_at": "2026-12-03T10:00:00Z",
    "updated_at": "2026-12-03T10:00:00Z"
  }
}
```

Error:
- `400`: `{"error": "Input tidak valid atau kategori tidak aktif"}`
- `401`: `{"error": "Token tidak valid atau telah kedaluwarsa"}`
- `403`: `{"error": "Hanya warga yang dapat membuat pengaduan"}`

---

#### 10. Detail Pengaduan (+ Riwayat Status)
- **Endpoint:** `GET /api/v1/complaints/{id}`
- **Akses:** Pemilik pengaduan (`resident`) atau `admin`.

Sukses (`200 OK`):
```json
{
  "data": {
    "id": 10,
    "user_id": 2,
    "category_id": 1,
    "title": "Lampu jalan mati di depan Blok A",
    "body": "Lampu PJU di depan rumah A-10 mati sejak 3 hari lalu.",
    "status": "in_progress",
    "category": {
      "id": 1,
      "name": "Infrastruktur & Jalan"
    },
    "user": {
      "id": 2,
      "name": "Budi Santoso",
      "house_number": "A-12"
    },
    "status_histories": [
      {
        "id": 1,
        "complaint_id": 10,
        "from_status": null,
        "to_status": "pending",
        "changed_by": {
          "id": 2,
          "name": "Budi Santoso",
          "role": "resident"
        },
        "created_at": "2026-12-03T10:00:00Z"
      },
      {
        "id": 2,
        "complaint_id": 10,
        "from_status": "pending",
        "to_status": "in_progress",
        "changed_by": {
          "id": 1,
          "name": "Pak RT",
          "role": "admin"
        },
        "created_at": "2026-12-03T11:15:00Z"
      }
    ],
    "created_at": "2026-12-03T10:00:00Z",
    "updated_at": "2026-12-03T11:15:00Z"
  }
}
```

Error:
- `400`: `{"error": "ID pengaduan tidak valid"}`
- `401`: `{"error": "Token tidak valid atau telah kedaluwarsa"}`
- `404`: `{"error": "Pengaduan tidak ditemukan"}` *(termasuk kalau milik warga lain)*

---

#### 11. Edit Pengaduan
- **Endpoint:** `PATCH /api/v1/complaints/{id}`
- **Akses:** Pemilik pengaduan (`resident`), **cuma bisa pas status masih `pending`**.

Request (bisa kirim salah satu atau semua):
```json
{
  "category_id": 1,
  "title": "Lampu PJU mati di depan rumah A-10",
  "body": "Lampu jalan mati total sejak malam Selasa."
}
```

Sukses (`200 OK`):
```json
{
  "data": {
    "id": 10,
    "user_id": 2,
    "category_id": 1,
    "title": "Lampu PJU mati di depan rumah A-10",
    "body": "Lampu jalan mati total sejak malam Selasa.",
    "status": "pending",
    "category": {
      "id": 1,
      "name": "Infrastruktur & Jalan"
    },
    "user": {
      "id": 2,
      "name": "Budi Santoso",
      "house_number": "A-12"
    },
    "created_at": "2026-12-03T10:00:00Z",
    "updated_at": "2026-12-03T10:25:00Z"
  }
}
```

Error:
- `400`: `{"error": "Data pembaruan tidak valid atau kategori tidak aktif"}`
- `401`: `{"error": "Token tidak valid atau telah kedaluwarsa"}`
- `403` (diakses oleh `admin`): `{"error": "Admin tidak dapat mengubah isi pengaduan warga"}`
- `404` (ID tidak ditemukan atau milik warga lain): `{"error": "Pengaduan tidak ditemukan"}`
- `409` (status aduan sudah `in_progress` atau `done`): `{"error": "Pengaduan yang sudah diproses atau selesai tidak dapat diubah"}`

---

#### 12. Ubah Status Pengaduan
- **Endpoint:** `PATCH /api/v1/complaints/{id}/status`
- **Akses:** Admin (`pending` -> `in_progress` -> `done`)

Request:
```json
{
  "status": "in_progress"
}
```

Sukses (`200 OK`):
```json
{
  "data": {
    "id": 10,
    "user_id": 2,
    "category_id": 1,
    "title": "Lampu PJU mati di depan rumah A-10",
    "body": "Lampu jalan mati total sejak malam Selasa.",
    "status": "in_progress",
    "category": {
      "id": 1,
      "name": "Infrastruktur & Jalan"
    },
    "user": {
      "id": 2,
      "name": "Budi Santoso",
      "house_number": "A-12"
    },
    "created_at": "2026-12-03T10:00:00Z",
    "updated_at": "2026-12-03T11:15:00Z"
  }
}
```

Error:
- `400`: `{"error": "Nilai status tidak valid"}`
- `401`: `{"error": "Token tidak valid atau telah kedaluwarsa"}`
- `403`: `{"error": "Hanya admin yang dapat mengubah status pengaduan"}`
- `404`: `{"error": "Pengaduan tidak ditemukan"}`
- `409`: `{"error": "Transisi status tidak sesuai urutan atau pengaduan sudah selesai"}`

---

### E. Percakapan Tanggapan (`/complaints/{id}/responses`)

#### 13. List Tanggapan
- **Endpoint:** `GET /api/v1/complaints/{id}/responses`
- **Akses:** Pemilik pengaduan (`resident`) atau `admin`.
- **Urutan Data:** Diurutkan dari respons terlama ke terbaru (`created_at ASC`).

Sukses (`200 OK`):
```json
{
  "data": [
    {
      "id": 1,
      "complaint_id": 10,
      "user_id": 1,
      "message": "Terima kasih laporannya Pak Budi, besok pagi petugas cek ke lokasi.",
      "user": {
        "id": 1,
        "name": "Pak RT",
        "role": "admin"
      },
      "created_at": "2026-12-03T11:16:00Z"
    }
  ]
}
```

Error:
- `400`: `{"error": "ID pengaduan tidak valid"}`
- `401`: `{"error": "Token tidak valid atau telah kedaluwarsa"}`
- `404`: `{"error": "Pengaduan tidak ditemukan"}` *(termasuk kalau milik warga lain)*

---

#### 14. Kirim Tanggapan Baru
- **Endpoint:** `POST /api/v1/complaints/{id}/responses`
- **Akses:** Pemilik pengaduan (`resident`) atau `admin` (ditolak kalau status aduan udah `done`).

Request:
```json
{
  "message": "Terima kasih laporannya Pak Budi, besok pagi petugas cek ke lokasi."
}
```

Sukses (`201 Created`):
```json
{
  "data": {
    "id": 1,
    "complaint_id": 10,
    "user_id": 1,
    "message": "Terima kasih laporannya Pak Budi, besok pagi petugas cek ke lokasi.",
    "user": {
      "id": 1,
      "name": "Pak RT",
      "role": "admin"
    },
    "created_at": "2026-12-03T11:16:00Z"
  }
}
```

Error:
- `400`: `{"error": "Isi tanggapan wajib diisi"}`
- `401`: `{"error": "Token tidak valid atau telah kedaluwarsa"}`
- `404`: `{"error": "Pengaduan tidak ditemukan"}` *(termasuk kalau milik warga lain)*
- `409`: `{"error": "Pengaduan yang sudah selesai tidak dapat diberi tanggapan"}`

---

### F. Statistik Admin (`/admin/stats`)

#### 15. Statistik Pengaduan
- **Endpoint:** `GET /api/v1/admin/stats`
- **Akses:** Admin
- **Zona Waktu:** Pengelompokan tanggal harian pada `last_7_days` menggunakan zona waktu **WIB (`Asia/Jakarta`, UTC+7)** agar aduan yang masuk pada dini hari/pagi (misal pukul `06:00 WIB`) tetap tercatat pada tanggal hari berjalan di Indonesia, bukan tanggal sebelumnya di UTC.

Sukses (`200 OK`):
```json
{
  "data": {
    "by_status": {
      "pending": 12,
      "in_progress": 5,
      "done": 25
    },
    "by_category": [
      {
        "category_id": 1,
        "category_name": "Infrastruktur & Jalan",
        "total": 18
      },
      {
        "category_id": 2,
        "category_name": "Kebersihan & Sampah",
        "total": 14
      }
    ],
    "last_7_days": [
      { "date": "2026-11-27", "total": 4 },
      { "date": "2026-11-28", "total": 6 },
      { "date": "2026-11-29", "total": 0 },
      { "date": "2026-11-30", "total": 8 },
      { "date": "2026-12-01", "total": 7 },
      { "date": "2026-12-02", "total": 9 },
      { "date": "2026-12-03", "total": 8 }
    ]
  }
}
```

Error:
- `401`: `{"error": "Token tidak valid atau telah kedaluwarsa"}`
- `403`: `{"error": "Hanya admin yang dapat melihat statistik"}`