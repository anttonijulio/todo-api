# Todo API

REST API untuk manajemen todo list, dibangun dengan **Go** dan **MySQL**.

---

## Requirements

- Go 1.18+
- MySQL 5.7+ / 8.0+

---

## Database Setup

Jalankan migration berikut untuk membuat tabel `todos`:

```sql
CREATE TABLE todos (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    task VARCHAR(255) NOT NULL,
    is_done TINYINT(1) NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,

    PRIMARY KEY (id)
);
```

---

## Todo Object

Berikut adalah struktur objek `Todo` yang dikembalikan oleh API:

```json
{
  "id": 1,
  "task": "Belajar Golang",
  "is_done": false,
  "created_at": "2026-04-02T10:00:00Z",
  "updated_at": "2026-04-02T10:00:00Z"
}
```

| Field        | Type      | Description                          |
| ------------ | --------- | ------------------------------------ |
| `id`         | `integer` | ID unik todo                         |
| `task`       | `string`  | Deskripsi tugas                      |
| `is_done`    | `boolean` | Status penyelesaian tugas            |
| `created_at` | `string`  | Waktu pembuatan (ISO 8601)           |
| `updated_at` | `string`  | Waktu terakhir diperbarui (ISO 8601) |

---

## Base URL

```
http://localhost:8080
```

---

## Endpoints

### 1. Get All Todos

Mengambil seluruh daftar todo. Mendukung filtering berdasarkan status penyelesaian.

```
GET /todos
GET /todos?is_done=true
GET /todos?is_done=false
```

**Query Parameter**

| Parameter | Type      | Required | Nilai yang diterima       | Description                                 |
| --------- | --------- | -------- | ------------------------- | ------------------------------------------- |
| `is_done` | `boolean` | ❌ Tidak | `true`, `false`, `1`, `0` | Filter todo berdasarkan status penyelesaian |

> Jika `is_done` tidak disertakan, semua todo akan dikembalikan tanpa filter.

**Contoh Request**

```
# Semua todo
GET /todos

# Hanya todo yang sudah selesai
GET /todos?is_done=true
GET /todos?is_done=1

# Hanya todo yang belum selesai
GET /todos?is_done=false
GET /todos?is_done=0
```

**Response `200 OK`** — Tanpa filter

```json
[
  {
    "id": 1,
    "task": "Belajar Golang",
    "is_done": false,
    "created_at": "2026-04-02T10:00:00Z",
    "updated_at": "2026-04-02T10:00:00Z"
  },
  {
    "id": 2,
    "task": "Buat REST API",
    "is_done": true,
    "created_at": "2026-04-02T11:00:00Z",
    "updated_at": "2026-04-02T12:00:00Z"
  }
]
```

**Response `200 OK`** — Dengan filter `?is_done=true`

```json
[
  {
    "id": 2,
    "task": "Buat REST API",
    "is_done": true,
    "created_at": "2026-04-02T11:00:00Z",
    "updated_at": "2026-04-02T12:00:00Z"
  }
]
```

**Response `400 Bad Request`** — Nilai `is_done` tidak valid

```json
{
  "error": "invalid value for is_done, accepted values: true, false, 1, 0"
}
```

---

### 2. Get Todo by ID

Mengambil satu todo berdasarkan ID.

```
GET /todos/:id
```

**Path Parameter**

| Parameter | Type      | Description  |
| --------- | --------- | ------------ |
| `id`      | `integer` | ID dari todo |

**Response `200 OK`**

```json
{
  "id": 1,
  "task": "Belajar Golang",
  "is_done": false,
  "created_at": "2026-04-02T10:00:00Z",
  "updated_at": "2026-04-02T10:00:00Z"
}
```

**Response `404 Not Found`**

```json
{
  "error": "todo not found"
}
```

---

### 3. Create Todo

Membuat todo baru.

```
POST /todos
```

**Request Body** `application/json`

| Field  | Type     | Required | Description     |
| ------ | -------- | -------- | --------------- |
| `task` | `string` | ✅ Ya    | Deskripsi tugas |

**Contoh Request**

```json
{
  "task": "Belajar Golang"
}
```

**Response `201 Created`**

```json
{
  "id": 1,
  "task": "Belajar Golang",
  "is_done": false,
  "created_at": "2026-04-02T10:00:00Z",
  "updated_at": "2026-04-02T10:00:00Z"
}
```

**Response `400 Bad Request`** (jika `task` kosong)

```json
{
  "error": "task is required"
}
```

---

### 4. Update Todo

Memperbarui todo yang sudah ada berdasarkan ID.

```
PUT /todos/:id
```

**Path Parameter**

| Parameter | Type      | Description  |
| --------- | --------- | ------------ |
| `id`      | `integer` | ID dari todo |

**Request Body** `application/json`

| Field     | Type      | Required | Description              |
| --------- | --------- | -------- | ------------------------ |
| `task`    | `string`  | ❌ Tidak | Deskripsi tugas baru     |
| `is_done` | `boolean` | ❌ Tidak | Status penyelesaian baru |

> Minimal salah satu field harus diisi.

**Contoh Request**

```json
{
  "task": "Belajar Golang lebih dalam",
  "is_done": true
}
```

**Response `200 OK`**

```json
{
  "id": 1,
  "task": "Belajar Golang lebih dalam",
  "is_done": true,
  "created_at": "2026-04-02T10:00:00Z",
  "updated_at": "2026-04-02T13:00:00Z"
}
```

**Response `404 Not Found`**

```json
{
  "error": "todo not found"
}
```

---

### 5. Delete Todo

Menghapus todo berdasarkan ID.

```
DELETE /todos/:id
```

**Path Parameter**

| Parameter | Type      | Description  |
| --------- | --------- | ------------ |
| `id`      | `integer` | ID dari todo |

**Response `200 OK`**

```json
{
  "message": "todo deleted successfully"
}
```

**Response `404 Not Found`**

```json
{
  "error": "todo not found"
}
```

---

## HTTP Status Summary

| Status Code | Keterangan                        |
| ----------- | --------------------------------- |
| `200`       | Request berhasil                  |
| `201`       | Resource berhasil dibuat          |
| `400`       | Request tidak valid (bad request) |
| `404`       | Resource tidak ditemukan          |
| `500`       | Terjadi kesalahan pada server     |
