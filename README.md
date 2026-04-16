# example-dkotakfs-client

Aplikasi contoh untuk menguji dan mendemonstrasikan penggunaan
[dkotakfs Go SDK](../dkotakfs-sdks/sdk-go) terhadap server KotakFS.

---

## Prasyarat

| Kebutuhan | Versi minimum |
|-----------|---------------|
| Go        | 1.23          |
| Server KotakFS (filer) berjalan | — |
| Akun user sudah terdaftar | — |

Pastikan server filer sudah berjalan sebelum menjalankan contoh ini.
Lihat `go-dkotakfs/` untuk cara menjalankan server.

---

## Struktur direktori

```
example-dkotakfs-client/
├── go.mod      # module + replace directive ke SDK lokal
├── README.md
└── main.go     # demo lengkap semua operasi SDK
```

Dependensi SDK di-resolve ke path lokal via `replace` directive di `go.mod`:

```
replace github.com/narkosu/dkotakfs => ../dkotakfs-sdks/sdk-go
```

Tidak perlu `go get` — cukup `go run .` dari dalam direktori ini.

---

## Konfigurasi

Program membaca konfigurasi dari environment variable:

| Variabel         | Wajib | Keterangan |
|------------------|-------|------------|
| `KOTAKFS_URL`    | Ya    | Base URL server filer, default `http://localhost:8888` |
| `KOTAKFS_USER`   | *     | Username untuk login |
| `KOTAKFS_PASS`   | *     | Password untuk login |
| `KOTAKFS_APIKEY` | *     | API key `ksk_live_…` (alternatif login) |

\* Salah satu dari dua pilihan di bawah harus dipenuhi:
- **Mode A** — set `KOTAKFS_USER` + `KOTAKFS_PASS`: program login otomatis, buat API key baru, lalu gunakan API key tersebut untuk semua operasi berikutnya.
- **Mode B** — set `KOTAKFS_APIKEY`: program langsung menggunakan API key yang diberikan, bagian manajemen API key di-skip.

---

## Cara menjalankan

### Mode A — Login dengan username/password

```bash
export KOTAKFS_URL=http://localhost:8888
export KOTAKFS_USER=myuser
export KOTAKFS_PASS=mypassword

go run .
```

Ini akan:
1. Login → mendapat JWT
2. Membuat API key baru dari JWT
3. Menjalankan semua demo menggunakan API key tersebut
4. Menampilkan manajemen API key (list, revoke)

### Mode B — Langsung pakai API key

```bash
export KOTAKFS_URL=http://localhost:8888
export KOTAKFS_APIKEY=ksk_live_a1b2c3d4e5f6...

go run .
```

Bagian manajemen API key (yang butuh JWT) akan di-skip secara otomatis.

### Build terlebih dahulu (opsional)

```bash
go build -o kotakfs-demo .
./kotakfs-demo
```

---

## Alur demo (`main.go`)

Program menjalankan langkah-langkah berikut secara berurutan:

| # | Langkah | Metode SDK | Endpoint |
|---|---------|-----------|----------|
| 1 | Login (Mode A) | `dkotakfs.Login()` | `POST /api/v1/auth/login` |
| 2 | Buat API key (Mode A) | `client.CreateAPIKey()` | `POST /api/v1/keys` |
| 3 | Cek quota storage | `client.Quota()` | `GET /api/v1/quota` |
| 4 | Buat folder `reports/` | `client.CreateFolder()` | `POST /api/v1/folders` |
| 5 | Upload 3 file | `client.Upload()` | `POST /api/v1/objects` |
| 6 | List file di bucket | `client.List()` | `GET /api/v1/objects/list` |
| 7 | Autocomplete prefix `rep` | `client.Autocomplete()` | `GET /api/v1/autocomplete` |
| 8 | Download + verifikasi checksum | `client.Download()` | `GET /api/v1/objects` |
| 9 | Rename file | `client.Rename()` | `PUT /api/v1/objects/rename` |
| 10 | Delete 2 file | `client.Delete()` | `DELETE /api/v1/objects` |
| 11 | Delete folder + isinya | `client.DeleteFolder()` | `DELETE /api/v1/folders` |
| 12 | List API keys | `client.ListAPIKeys()` | `GET /api/v1/keys` |
| 13 | Buat & revoke key sementara | `client.RevokeAPIKey()` | `DELETE /api/v1/keys/:id` |
| 14 | Konfirmasi key yang di-revoke ditolak | `client.Quota()` | `GET /api/v1/quota` |

---

## Contoh output

```
── LOGIN ──────────────────────────────────────────────────────
  ✓ Logged in as myuser (token expires in 86400s)

── CREATE API KEY ─────────────────────────────────────────────
  ✓ Created key  name=demo-key-1713235200
    prefix       ksk_live_3a8…
    token        ksk_live_3a8b9c1d2e3f4a5b6c7d8e9f0a1b2c3d4e5f6a7b8c9d0e1f2a3b4
    ⚠ Save the token — it will not be shown again!

── QUOTA ──────────────────────────────────────────────────────
    Total     10 GB
    Used      2.3 MB
    Remaining 9.9 GB

── CREATE FOLDER ──────────────────────────────────────────────
  ✓ Created folder 'reports/' in bucket 'demo-bucket'

── UPLOAD ─────────────────────────────────────────────────────
  ✓ Uploaded hello.txt                    size=43   chunks=1  checksum=a1b2c3d4e5f6…
  ✓ Uploaded reports/summary.txt          size=38   chunks=1  checksum=b2c3d4e5f6a7…
  ✓ Uploaded data.json                    size=72   chunks=1  checksum=c3d4e5f6a7b8…

── LIST ───────────────────────────────────────────────────────
    Bucket: demo-bucket  Count: 3
    hello.txt                           43 B  text/plain
    reports/summary.txt                 38 B  text/plain
    data.json                           72 B  application/json

── AUTOCOMPLETE (prefix: 'rep') ───────────────────────────────
    → reports/summary.txt

── DOWNLOAD ───────────────────────────────────────────────────
  ✓ Downloaded hello.txt
    Content-Type    text/plain
    Content-Length  43
    Checksum header a1b2c3d4e5f6…
    Body            "Hello, KotakFS! This is a plain-text file."

── RENAME ─────────────────────────────────────────────────────
  ✓ Renamed hello.txt → hello-renamed.txt
  ✓ Confirmed new name in listing: hello-renamed.txt

── DELETE FILE ────────────────────────────────────────────────
  ✓ Deleted hello-renamed.txt
  ✓ Deleted data.json

── DELETE FOLDER ──────────────────────────────────────────────
  ✓ Deleted folder 'reports/' and its contents
    Bucket count after cleanup: 0

── API KEY MANAGEMENT ─────────────────────────────────────────
    Active keys: 1
    demo-key-1713235200             ksk_live_3a8…  last used: just now  created: just now
  ✓ Created temp key: temp-key-to-revoke
  ✓ Revoked temp key: temp-key-to-revoke (id=uuid-...)
  ✓ Confirmed: revoked key correctly rejected (kotakfs [401]: invalid or revoked API key)

── DONE ───────────────────────────────────────────────────────
  All SDK operations completed successfully.
```

---

## Cara menggunakan SDK di proyek sendiri

### 1. Tambahkan dependensi

Jika SDK sudah dipublikasikan di GitHub:

```bash
go get github.com/narkosu/dkotakfs
```

Jika menggunakan path lokal (seperti repo ini), tambahkan `replace` di `go.mod`:

```go
require github.com/narkosu/dkotakfs v0.0.0

replace github.com/narkosu/dkotakfs => /path/ke/sdk-go
```

### 2. Autentikasi

**Menggunakan API key** (direkomendasikan untuk aplikasi/script):

```go
import "github.com/narkosu/dkotakfs"

client := dkotakfs.New("http://localhost:8888", "ksk_live_...")
```

**Login dengan username/password** (untuk mendapatkan JWT atau membuat API key baru):

```go
client, loginResp, err := dkotakfs.Login(ctx, "http://localhost:8888", "user", "pass")
if err != nil {
    log.Fatal(err)
}
fmt.Println("Expires in:", loginResp.ExpiresIn, "seconds")
```

**Buat API key dari JWT, lalu gunakan API key-nya:**

```go
// jwtClient hanya bisa membuat/merevoke API key
jwtClient, _, _ := dkotakfs.Login(ctx, baseURL, user, pass)

created, err := jwtClient.CreateAPIKey(ctx, "my-script")
// Simpan created.Token — tidak akan ditampilkan lagi!

// Gunakan API key untuk operasi file
apiClient := dkotakfs.New(baseURL, created.Token)
```

### 3. Operasi file

```go
ctx := context.Background()

// Upload
resp, err := client.Upload(ctx, "my-bucket", "report.pdf", file)

// Download (kembalikan io.ReadCloser — jangan lupa Close)
rc, httpResp, err := client.Download(ctx, "my-bucket", "report.pdf")
defer rc.Close()
data, _ := io.ReadAll(rc)

// List
list, err := client.List(ctx, "my-bucket")
for _, f := range list.Files {
    fmt.Println(f.Name, f.Size, f.ContentType)
}

// Rename
err = client.Rename(ctx, "my-bucket", "lama.txt", "baru.txt")

// Delete
err = client.Delete(ctx, "my-bucket", "baru.txt")

// Quota
quota, err := client.Quota(ctx)
fmt.Printf("Sisa: %d bytes\n", quota.RemainingQuota)
```

### 4. Manajemen folder

```go
// Buat folder (path virtual — diakhiri "/" di dalam storage)
err = client.CreateFolder(ctx, "my-bucket", "arsip/2025")

// Hapus folder beserta seluruh isinya
err = client.DeleteFolder(ctx, "my-bucket", "arsip/2025")
```

### 5. Manajemen API key (perlu JWT)

```go
// List semua key aktif (tanpa plaintext token)
keys, err := jwtClient.ListAPIKeys(ctx)

// Revoke key berdasarkan ID
err = jwtClient.RevokeAPIKey(ctx, keys.Keys[0].ID)
```

### 6. Error handling

Server mengembalikan error terstruktur. Error dari SDK bertipe `*dkotakfs.APIError`:

```go
resp, err := client.Upload(ctx, bucket, filename, content)
if err != nil {
    var apiErr *dkotakfs.APIError
    if errors.As(err, &apiErr) {
        fmt.Println("HTTP status:", apiErr.StatusCode)
        fmt.Println("Pesan:", apiErr.Message)
        fmt.Println("Detail:", apiErr.Detail)
    }
}
```

---

## Catatan penting

- **API key** (`ksk_live_…`) tidak bisa digunakan untuk membuat atau merevoke API key lain — harus pakai JWT.
- **Token plaintext** hanya dikembalikan sekali saat `CreateAPIKey` — simpan segera.
- **Default bucket**: jika `bucket` dikosongkan, server menggunakan `user_id` sebagai nama bucket.
- **Download** mengembalikan `io.ReadCloser` yang harus di-`Close()` setelah selesai dibaca.
- **Context**: semua metode SDK menerima `context.Context` sebagai parameter pertama — gunakan untuk timeout dan cancellation.

```go
// Contoh timeout per-request
ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
defer cancel()
resp, err := client.Upload(ctx, bucket, filename, file)
```
