# API Contract — LaporRT v2

Spesifikasi resmi REST API antara **Backend (`PKL-LaporRT-API`)** dan **Frontend (`PKL-LaporRT-Web`)**.

---

## 1. Informasi Umum

- **Base URL:** `http://localhost:8080/api/v1`
- **Content-Type:** `application/json`
- **Timestamp:** ISO-8601 UTC (`2026-12-03T08:30:00Z`), tanggal statistik (`2026-12-03`).
- **Autentikasi:** `Authorization: Bearer <jwt_token>` (masa berlaku token **24 jam**).
- **Empty Array:** List kosong wajib dikembalikan sebagai `[]`, bukan `null`.

### Format Standar Response

```jsonc
// Sukses (Single / Action)
{ "data": { ... } }

// Sukses (List + Pagination)
{
  "data": [ ... ],
  "meta": { "page": 1, "per_page": 10, "total": 42 }
}

// Error (Semua status 4xx / 5xx)
{ "error": "Pesan kesalahan untuk pengguna" }
```

---

## 2. Peta Fitur Frontend → Endpoint Backend

Panduan untuk Frontend (`PKL-LaporRT-Web`) dalam memetakan halaman/fitur ke endpoint API:

| Halaman / Fitur FE | Role | Aksi Pengguna | Method & Endpoint |
| :--- | :--- | :--- | :--- |
| **Daftar (`/register`)** | Publik | Registrasi akun warga baru | `POST /api/v1/auth/register` |
| **Masuk (`/login`)** | Publik | Login & simpan token ke httpOnly cookie | `POST /api/v1/auth/login` |
| **Profil (`/profile`)** | Warga, Admin | Ambil data profil user login | `GET /api/v1/me` |
| **Profil (`/profile`)** | Warga, Admin | Ganti password | `PUT /api/v1/me/password` |
| **Aduan Saya** | Warga | List aduan milik sendiri + filter/search/page | `GET /api/v1/complaints` |
| **Buat Aduan** | Warga | Ambil pilihan kategori aktif | `GET /api/v1/categories` |
| **Buat Aduan** | Warga | Submit pengaduan baru | `POST /api/v1/complaints` |
| **Ubah Aduan** | Warga | Ambil data awal & edit aduan (`pending` only) | `GET /api/v1/complaints/{id}`<br>`PATCH /api/v1/complaints/{id}` |
| **Detail Aduan** | Warga, Admin | Lihat detail + riwayat status | `GET /api/v1/complaints/{id}` |
| **Detail Aduan** | Warga, Admin | Lihat & kirim balasan tanggapan | `GET /api/v1/complaints/{id}/responses`<br>`POST /api/v1/complaints/{id}/responses` |
| **Detail / Semua Aduan** | Admin | Ubah status (`pending` → `in_progress` → `done`) | `PATCH /api/v1/complaints/{id}/status` |
| **Semua Aduan** | Admin | List seluruh aduan warga + filter/search/page | `GET /api/v1/complaints` |
| **Kategori** | Admin | List semua kategori, tambah, edit/nonaktifkan | `GET /api/v1/categories`<br>`POST /api/v1/categories`<br>`PATCH /api/v1/categories/{id}` |
| **Statistik** | Admin | Ringkasan per status, kategori, & 7 hari terakhir | `GET /api/v1/admin/stats` |

---

## 3. Status Code & Aturan Bisnis

| Kode | Arti | Penggunaan |
| :--- | :--- | :--- |
| `200` | OK | Berhasil mengambil (`GET`) atau mengubah (`PUT`, `PATCH`) data. |
| `201` | Created | Berhasil membuat data baru (`POST`). |
| `400` | Bad Request | Input kosong/tidak valid, format JSON salah, query param invalid, atau kategori nonaktif. |
| `401` | Unauthorized | Token tidak ada, tidak valid/kedaluwarsa, atau username/password salah saat login. |
| `403` | Forbidden | Token valid, tetapi role tidak punya hak akses ke endpoint tersebut. |
| `404` | Not Found | Endpoint/ID tidak ditemukan, atau **warga mengakses data milik warga lain**. |
| `409` | Conflict | Duplikat (`username`/`category`), urutan transisi status salah, atau edit/balas aduan yang terkunci. |
| `500` | Server Error | Kesalahan internal server (`{"error": "Terjadi kesalahan pada server"}`). |

**Aturan Penting:**
- **Urutan Status:** `pending` → `in_progress` → `done` (satu arah, tidak bisa loncat/mundur; `done` bersifat final).
- **Privasi Data:** Jika `resident` mengakses ID pengaduan milik warga lain, server mengembalikan `404 Not Found` (bukan `403`) agar ID tidak bocor.

---

## 4. Spesifikasi Endpoint

### A. Auth (`/auth`)

#### 1. Register Warga
- **Endpoint:** `POST /api/v1/auth/register`
- **Akses:** Publik

**Request Body:**
```json
{
  "name": "Budi Santoso",
  "house_number": "A-12",
  "username": "budi.santoso",
  "password": "password123"
}
```
*Validasi:* Semua field wajib diisi, `username` unik (min 3 karakter, tanpa spasi), `password` min 6 karakter.

**Response Sukses (`201 Created`):**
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

**Response Error:**
- `400 Bad Request`: `{"error": "Nama, nomor rumah, username, dan password wajib diisi"}`
- `409 Conflict`: `{"error": "Username sudah digunakan"}`

---

#### 2. Login
- **Endpoint:** `POST /api/v1/auth/login`
- **Akses:** Publik (`resident` & `admin`)

**Request Body:**
```json
{
  "username": "budi.santoso",
  "password": "password123"
}
```

**Response Sukses (`200 OK`):**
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

**Response Error:**
- `400 Bad Request`: `{"error": "Username dan password wajib diisi"}`
- `401 Unauthorized`: `{"error": "Username atau password salah"}`

---

### B. Profil (`/me`)

#### 3. Ambil Profil Login
- **Endpoint:** `GET /api/v1/me`
- **Akses:** Wajib login (`resident`, `admin`)

**Response Sukses (`200 OK`):**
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

**Response Error:**
- `401 Unauthorized`: `{"error": "Token tidak valid atau telah kedaluwarsa"}`
- `404 Not Found`: `{"error": "Pengguna tidak ditemukan"}`

---

#### 4. Ganti Password
- **Endpoint:** `PUT /api/v1/me/password`
- **Akses:** Wajib login (`resident`, `admin`)

**Request Body:**
```json
{
  "old_password": "password123",
  "new_password": "passwordBaru456"
}
```
*Validasi:* `old_password` harus cocok, `new_password` minimal 6 karakter.

**Response Sukses (`200 OK`):**
```json
{
  "data": {
    "message": "Password berhasil diperbarui"
  }
}
```

**Response Error:**
- `400 Bad Request`: `{"error": "Password lama salah atau password baru minimal 6 karakter"}`
- `401 Unauthorized`: `{"error": "Token tidak valid atau telah kedaluwarsa"}`

---

### C. Kategori (`/categories`)

#### 5. Daftar Kategori
- **Endpoint:** `GET /api/v1/categories`
- **Akses:** Wajib login (`resident` hanya menerima `is_active: true`; `admin` menerima semua).

**Response Sukses (`200 OK`):**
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

**Response Error:**
- `401 Unauthorized`: `{"error": "Token tidak valid atau telah kedaluwarsa"}`

---

#### 6. Tambah Kategori
- **Endpoint:** `POST /api/v1/categories`
- **Akses:** Admin

**Request Body:**
```json
{
  "name": "Keamanan & Ronda"
}
```

**Response Sukses (`201 Created`):**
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

**Response Error:**
- `400 Bad Request`: `{"error": "Nama kategori wajib diisi"}`
- `401 Unauthorized`: `{"error": "Token tidak valid atau telah kedaluwarsa"}`
- `403 Forbidden`: `{"error": "Hanya admin yang dapat mengelola kategori"}`
- `409 Conflict`: `{"error": "Nama kategori sudah digunakan"}`

---

#### 7. Ubah / Nonaktifkan Kategori
- **Endpoint:** `PATCH /api/v1/categories/{id}`
- **Akses:** Admin

**Request Body** *(kirim salah satu atau keduanya)*:
```json
{
  "name": "Keamanan Lingkungan",
  "is_active": false
}
```

**Response Sukses (`200 OK`):**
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

**Response Error:**
- `400 Bad Request`: `{"error": "ID atau data pembaruan kategori tidak valid"}`
- `401 Unauthorized`: `{"error": "Token tidak valid atau telah kedaluwarsa"}`
- `403 Forbidden`: `{"error": "Hanya admin yang dapat mengelola kategori"}`
- `404 Not Found`: `{"error": "Kategori tidak ditemukan"}`
- `409 Conflict`: `{"error": "Nama kategori sudah digunakan"}`

---

### D. Pengaduan (`/complaints`)

#### 8. Daftar Pengaduan
- **Endpoint:** `GET /api/v1/complaints`
- **Akses:** Wajib login (`resident` hanya melihat miliknya; `admin` melihat semua).
- **Query Params:**
  - `page` (int, default `1`, min `1`)
  - `per_page` (int, default `10`, min `1`, **max `50`**)
  - `status` (string, opsional: `pending` | `in_progress` | `done`)
  - `category_id` (int, opsional)
  - `q` (string, opsional — pencarian berdasarkan `title`)

**Response Sukses (`200 OK`):**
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

**Response Error:**
- `400 Bad Request`: `{"error": "Parameter query tidak valid (per_page maksimal 50)"}`
- `401 Unauthorized`: `{"error": "Token tidak valid atau telah kedaluwarsa"}`

---

#### 9. Buat Pengaduan Baru
- **Endpoint:** `POST /api/v1/complaints`
- **Akses:** Warga (`resident` saja)

**Request Body:**
```json
{
  "category_id": 1,
  "title": "Lampu jalan mati di depan Blok A",
  "body": "Lampu PJU di depan rumah A-10 mati sejak 3 hari lalu."
}
```
*Validasi:* Semua field wajib diisi, `category_id` harus ada dan `is_active: true`.

**Response Sukses (`201 Created`):**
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

**Response Error:**
- `400 Bad Request`: `{"error": "Input tidak valid atau kategori tidak aktif"}`
- `401 Unauthorized`: `{"error": "Token tidak valid atau telah kedaluwarsa"}`
- `403 Forbidden`: `{"error": "Hanya warga yang dapat membuat pengaduan"}`

---

#### 10. Detail Pengaduan (+ Riwayat Status)
- **Endpoint:** `GET /api/v1/complaints/{id}`
- **Akses:** Pemilik pengaduan (`resident`) atau `admin`.

**Response Sukses (`200 OK`):**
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

**Response Error:**
- `400 Bad Request`: `{"error": "ID pengaduan tidak valid"}`
- `401 Unauthorized`: `{"error": "Token tidak valid atau telah kedaluwarsa"}`
- `404 Not Found`: `{"error": "Pengaduan tidak ditemukan"}` *(termasuk jika milik warga lain)*

---

#### 11. Ubah Pengaduan
- **Endpoint:** `PATCH /api/v1/complaints/{id}`
- **Akses:** Pemilik pengaduan (`resident`), **hanya saat status `pending`**.

**Request Body** *(kirim salah satu atau semua)*:
```json
{
  "category_id": 1,
  "title": "Lampu PJU mati di depan rumah A-10",
  "body": "Lampu jalan mati total sejak malam Selasa."
}
```

**Response Sukses (`200 OK`):**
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

**Response Error:**
- `400 Bad Request`: `{"error": "Data pembaruan tidak valid atau kategori tidak aktif"}`
- `401 Unauthorized`: `{"error": "Token tidak valid atau telah kedaluwarsa"}`
- `403 Forbidden`: `{"error": "Hanya warga pemilik pengaduan yang dapat mengubah aduan"}`
- `404 Not Found`: `{"error": "Pengaduan tidak ditemukan"}`
- `409 Conflict`: `{"error": "Pengaduan yang sudah diproses atau selesai tidak dapat diubah"}`

---

#### 12. Ubah Status Pengaduan
- **Endpoint:** `PATCH /api/v1/complaints/{id}/status`
- **Akses:** Admin (`pending` → `in_progress` → `done`).

**Request Body:**
```json
{
  "status": "in_progress"
}
```

**Response Sukses (`200 OK`):**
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

**Response Error:**
- `400 Bad Request`: `{"error": "Nilai status tidak valid"}`
- `401 Unauthorized`: `{"error": "Token tidak valid atau telah kedaluwarsa"}`
- `403 Forbidden`: `{"error": "Hanya admin yang dapat mengubah status pengaduan"}`
- `404 Not Found`: `{"error": "Pengaduan tidak ditemukan"}`
- `409 Conflict`: `{"error": "Transisi status tidak sesuai urutan atau pengaduan sudah selesai"}`

---

### E. Percakapan Tanggapan (`/complaints/{id}/responses`)

#### 13. Daftar Tanggapan
- **Endpoint:** `GET /api/v1/complaints/{id}/responses`
- **Akses:** Pemilik pengaduan (`resident`) atau `admin`.

**Response Sukses (`200 OK`):**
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

**Response Error:**
- `400 Bad Request`: `{"error": "ID pengaduan tidak valid"}`
- `401 Unauthorized`: `{"error": "Token tidak valid atau telah kedaluwarsa"}`
- `404 Not Found`: `{"error": "Pengaduan tidak ditemukan"}`

---

#### 14. Kirim Tanggapan Baru
- **Endpoint:** `POST /api/v1/complaints/{id}/responses`
- **Akses:** Pemilik pengaduan (`resident`) atau `admin` (ditolak jika status `done`).

**Request Body:**
```json
{
  "message": "Terima kasih laporannya Pak Budi, besok pagi petugas cek ke lokasi."
}
```

**Response Sukses (`201 Created`):**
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

**Response Error:**
- `400 Bad Request`: `{"error": "Isi tanggapan wajib diisi"}`
- `401 Unauthorized`: `{"error": "Token tidak valid atau telah kedaluwarsa"}`
- `404 Not Found`: `{"error": "Pengaduan tidak ditemukan"}`
- `409 Conflict`: `{"error": "Pengaduan yang sudah selesai tidak dapat diberi tanggapan"}`

---

### F. Statistik Admin (`/admin/stats`)

#### 15. Statistik Pengaduan
- **Endpoint:** `GET /api/v1/admin/stats`
- **Akses:** Admin

**Response Sukses (`200 OK`):**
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

**Response Error:**
- `401 Unauthorized`: `{"error": "Token tidak valid atau telah kedaluwarsa"}`
- `403 Forbidden`: `{"error": "Hanya admin yang dapat melihat statistik"}`