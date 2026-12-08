---
id: quickstart
title: Panduan Singkat
description: Daftarkan aplikasi, jalankan alur Authorization Code dengan PKCE, lalu verifikasi token pada Zed Auth yang sedang berjalan.
sidebar_position: 2
---

# Panduan Singkat {#quickstart}

Setelah membaca halaman ini, Anda sudah mendaftarkan aplikasi, mengarahkan pengguna
untuk login, menukar kode dengan token, dan memverifikasi ID token **secara lokal**
tanpa meminta Zed Auth melakukannya.

Semua perintah di bawah ini dijalankan secara berurutan pada deployment aktif pada
2026-09-11. Jika ada perintah yang tidak berfungsi untuk Anda, berarti halaman ini
perlu diperbaiki.

:::note[Yang dicakup dan yang tidak]

Ini adalah jalur untuk **integrator**: Anda memiliki Zed Auth yang dapat dituju dan
menghubungkan aplikasi ke layanan tersebut. Single sign-on, Management API, pengguna,
dan log audit sudah dibangun dan berfungsi.

Role, rotasi refresh token, verifikasi dua langkah, Project Grants Fase 4, dan SAML
juga sudah dibangun dan memiliki [panduan](/docs/guides) masing-masing. Social login,
penautan akun, webhooks, dan kebijakan berbasis atribut Fase 4b belum tersedia. Halaman
ini tidak bergantung pada satu pun fitur tersebut.

:::

## Sebelum memulai {#before-you-start}

Anda memerlukan empat hal berikut dari pengelola Zed Auth:

| | Contoh | Sumber |
|---|---|---|
| URL **issuer** | `https://auth.example.com` | Deployment. Semua hal lainnya bergantung padanya. |
| ID **organisasi** | UUID | Dibuat oleh pemilik instance. |
| ID **proyek** | UUID | Proyek menampung aplikasi dan nantinya role. |
| **Access token** untuk Management API | JWT | Login ke console, atau selesaikan alur ini sekali dengan aplikasi yang sudah ada. |

:::warning[Menyiapkan yang pertama belum bisa dilakukan sendiri]

Pembuatan organisasi pertama dan administrator pertama saat ini memerlukan akses
database. Pendaftaran *aplikasi pertama* melalui API juga memerlukan token yang hanya
bisa didapatkan oleh aplikasi yang sudah terdaftar. Jika Anda sedang menyiapkan
deployment baru, bukan bergabung dengan deployment yang sudah ada, pekerjaan itu saat
ini harus dilakukan operator. Pekerjaan ini tercatat sebagai **PG-26** di backlog
proyek.

Setelah ada satu aplikasi, semua langkah di bawah hanya menggunakan API.

:::

Tetapkan nilainya sekali:

```bash
export ISSUER="https://auth.example.com"
export ORG="<your organization id>"
export PROJECT="<your project id>"
export TOKEN="<your management access token>"
```

Periksa apakah layanan dapat dijangkau dan apakah issuer-nya sesuai dengan yang Anda
harapkan:

```bash
curl -sS "$ISSUER/.well-known/openid-configuration" | jq '{issuer, authorization_endpoint, token_endpoint, jwks_uri}'
```

```json
{
  "issuer": "https://auth.example.com",
  "authorization_endpoint": "https://auth.example.com/oauth/authorize",
  "token_endpoint": "https://auth.example.com/oauth/token",
  "jwks_uri": "https://auth.example.com/.well-known/jwks.json"
}
```

Nilai `issuer` di dokumen itu harus sama persis dengan `$ISSUER`, termasuk garis
miring di akhir. Ketidakcocokan di sini adalah penyebab kegagalan integrasi yang paling
sering terjadi. Dampaknya baru terlihat jauh kemudian sebagai "invalid token" tanpa
petunjuk penyebabnya.

## 1. Daftarkan aplikasi Anda {#1-register-your-application}

Pilih jenis aplikasi terlebih dahulu. Pilihan ini menentukan apakah aplikasi dapat
menyimpan secret dan **tidak dapat diubah setelahnya**:

| Jenis | Gunakan jika | Secret |
|---|---|---|
| `web` | Server Anda menukar kode, misalnya backend Rails, Django, Go, atau Node | Ya |
| `spa` | Aplikasi browser menukar kodenya sendiri | **Tidak.** Ditolak pada tingkat database |
| `native` | Aplikasi desktop atau mobile | **Tidak** |
| `api` | Layanan tanpa pengguna yang menggunakan `client_credentials` | Ya |

Browser tidak dapat menyimpan secret dengan aman. Permintaan secret untuk `spa` dan
`native` ditolak, bukan dipenuhi dengan secret yang akan terekspos begitu seseorang
membuka tab jaringan. PKCE menggantikan fungsi secret tersebut.

```bash
curl -sS -X POST "$ISSUER/v1/organizations/$ORG/projects/$PROJECT/applications" \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{
    "name": "My Web Application",
    "type": "web",
    "redirect_uris": ["https://app.example.com/callback"],
    "post_logout_redirect_uris": ["https://app.example.com/"],
    "grant_types": ["authorization_code", "refresh_token"]
  }'
```

```json
{
  "id": "3eeb8bb7-025f-45d4-aa92-c7a37908ada7",
  "project_id": "65a30a19-9bc8-4773-b105-97840ac83590",
  "name": "My Web Application",
  "type": "web",
  "redirect_uris": ["https://app.example.com/callback"],
  "post_logout_redirect_uris": ["https://app.example.com/"],
  "allowed_origins": [],
  "grant_types": ["authorization_code", "refresh_token"],
  "has_secret": true,
  "client_secret": "…",
  "created_at": "2026-09-11T09:00:00Z",
  "updated_at": "2026-09-11T09:00:00Z"
}
```

**`id` adalah `client_id`.** Tidak ada field terpisah. Dua identifier untuk satu hal
akan membuat antarmuka menampilkan identifier yang keliru.

**`client_secret` hanya muncul sekali, di sini.** Nilainya disimpan dalam bentuk hash
dan tidak pernah dikembalikan lagi oleh endpoint mana pun. Jika Anda kehilangan
secret, lakukan rotasi karena secret tersebut tidak dapat diambil kembali.

```bash
export CLIENT_ID="3eeb8bb7-025f-45d4-aa92-c7a37908ada7"
export CLIENT_SECRET="…"
```

:::danger[Redirect URI dicocokkan dengan membandingkan string secara persis]

Bukan berdasarkan awalan, pola, atau dengan mengabaikan garis miring di akhir.
`https://app.example.com/callback` dan `https://app.example.com/callback/` adalah dua
URI yang berbeda. Mendaftarkan salah satunya tidak mendaftarkan yang lain.

Aturan ini disengaja. Pencocokan awalan dapat menimbulkan kerentanan open redirect:
daftarkan `https://app.example.com`, lalu penyerang mengirimkan kode ke
`https://app.example.com.evil.test`.

:::

Hal yang sama dapat dilakukan melalui [console](/docs/console): **Projects → buka proyek Anda → Register application**.
Saat Anda membuka proyek, halaman aplikasi langsung ditampilkan tanpa klik kedua.
Console memanggil endpoint yang sama persis. Console tidak memiliki endpoint khusus.

## 2. Arahkan pengguna untuk memberi otorisasi {#2-send-the-user-to-authorize}

Buat verifier PKCE, challenge-nya, `state`, dan `nonce`. Keempatnya dibuat untuk satu
proses login dan hanya dapat digunakan sekali:

```bash
VERIFIER=$(head -c 40 /dev/urandom | base64 | tr '+/' '-_' | tr -d '=')
CHALLENGE=$(printf '%s' "$VERIFIER" | openssl dgst -sha256 -binary | base64 | tr '+/' '-_' | tr -d '=')
STATE=$(head -c 16 /dev/urandom | base64 | tr '+/' '-_' | tr -d '=')
NONCE=$(head -c 16 /dev/urandom | base64 | tr '+/' '-_' | tr -d '=')
```

Lalu arahkan **browser** pengguna, bukan `curl`, ke:

```
$ISSUER/oauth/authorize
  ?response_type=code
  &client_id=$CLIENT_ID
  &redirect_uri=https%3A%2F%2Fapp.example.com%2Fcallback
  &scope=openid
  &state=$STATE
  &nonce=$NONCE
  &code_challenge=$CHALLENGE
  &code_challenge_method=S256
```

Empat parameter tersebut menjalankan fungsi keamanan, dan masalahnya dapat terjadi
tanpa terlihat jika Anda melewatkannya:

- **`code_challenge_method=S256`**, jangan gunakan `plain`. Challenge `plain` sama
  dengan verifier. Siapa pun yang dapat melihat permintaan otorisasi bisa menyelesaikan
  penukaran kode.
- **`state`** dibandingkan saat pengguna kembali, dengan nilai yang disimpan aplikasi
  Anda. Tanpanya, penyerang dapat menyelesaikan login di browser korban menggunakan
  kodenya sendiri. Semua tindakan korban setelah itu akan dilakukan di akun penyerang.
- **`nonce`** dibandingkan dengan klaim `nonce` pada ID token di langkah 4. `state`
  melindungi callback, sedangkan `nonce` melindungi token.
- **`redirect_uri`** harus sama persis, hingga byte terakhir, dengan URI yang Anda
  daftarkan.

Setelah login, pengguna kembali ke callback Anda:

```
https://app.example.com/callback?code=<code>&state=<state>
```

**Bandingkan `state` sebelum melakukan hal lain**, lalu hapus nilai yang tersimpan agar
callback yang sama tidak dapat diselesaikan dua kali.

## 3. Tukar kode {#3-exchange-the-code}

Kode otorisasi hanya dapat digunakan sekali dan kedaluwarsa dalam waktu kurang dari
satu menit.

Client **confidential** (`web`, `api`) melakukan autentikasi dengan secret. Kirimkan
secret melalui header `Authorization`, bukan body form, agar secret tidak muncul di
lebih banyak log:

```bash
curl -sS -X POST "$ISSUER/oauth/token" \
  -u "$CLIENT_ID:$CLIENT_SECRET" \
  -d grant_type=authorization_code \
  -d "code=$CODE" \
  --data-urlencode "redirect_uri=https://app.example.com/callback" \
  -d "code_verifier=$VERIFIER"
```

Client **public** (`spa`, `native`) mengirimkan `client_id` tanpa secret. PKCE
membuktikan bahwa client ini sama dengan client yang memulai alur:

```bash
curl -sS -X POST "$ISSUER/oauth/token" \
  -d grant_type=authorization_code \
  -d "code=$CODE" \
  -d "client_id=$CLIENT_ID" \
  --data-urlencode "redirect_uri=https://app.example.com/callback" \
  -d "code_verifier=$VERIFIER"
```

`code_verifier` wajib digunakan oleh **keduanya**. PKCE bukan pengganti secret yang
bisa dihilangkan oleh client confidential.

```json
{
  "access_token": "eyJhbGciOiJSUzI1NiIsImtpZCI6…",
  "id_token": "eyJhbGciOiJSUzI1NiIsImtpZCI6…",
  "token_type": "Bearer",
  "expires_in": 600,
  "scope": "openid"
}
```

**Tidak ada `refresh_token`, dan itu memang benar.** Access token berlaku selama
sepuluh menit. Jika Anda memerlukan token yang berlaku lebih lama daripada session
browser, minta secara eksplisit dengan menambahkan `offline_access` ke `scope` pada
**langkah 2**. Mendaftarkan grant type `refresh_token` berarti penggunaannya diizinkan,
bukan otomatis diberikan. Dengan memintanya, persetujuan pengguna juga mencakup
kredensial yang tetap berfungsi setelah tab ditutup.

:::info[Dua token, dua fungsi. Jangan tertukar]

| | `id_token` | `access_token` |
|---|---|---|
| Fungsinya | Pernyataan **tentang pengguna** yang ditujukan kepada Anda | Kapabilitas **di server resource** |
| `aud` | `client_id` Anda | Resource. Untuk Management API, issuer |
| Header `typ` | `JWT` | `at+jwt` (RFC 9068) |
| Digunakan untuk | Membuat session aplikasi Anda sendiri | Memanggil API |

**Autentikasi pengguna Anda menggunakan `id_token`.** Nilai `aud`-nya adalah
`client_id` Anda, sehingga Anda bisa memeriksa apakah token itu memang ditujukan
kepada Anda. Audience access token sama untuk semua aplikasi yang dilayani issuer ini.
Jika digunakan untuk login, token dari aplikasi mana pun akan diterima seolah-olah
token aplikasi Anda sendiri.

:::

Jika penukaran gagal, responsnya menggunakan format error OAuth, bukan envelope API
ini:

```json
{ "error": "invalid_grant", "error_description": "the authorization code is not valid" }
```

`invalid_grant` sengaja memberikan jawaban yang sama untuk kode yang tidak dikenal,
sudah digunakan, kedaluwarsa, atau memiliki `redirect_uri` yang tidak cocok. Error
yang membedakan kasus-kasus tersebut akan memberi tahu pemegang kode bahwa kodenya
valid.

## 4. Verifikasi ID token secara lokal {#4-verify-the-id-token--locally}

Langkah ini sering dilewatkan, padahal inilah langkah yang penting. **Jangan meminta
Zed Auth memvalidasi token.** Ambil kumpulan key satu kali, simpan dalam cache, lalu
periksa token sendiri. Dengan begitu, permintaan terautentikasi hanya memerlukan
verifikasi tanda tangan, bukan satu perjalanan pulang-pergi jaringan.

```bash
curl -sS "$ISSUER/.well-known/jwks.json"
```

Ada enam pemeriksaan dan semuanya wajib:

1. **Bandingkan `alg` dengan algoritma yang Anda terima, jangan gunakan nilainya untuk
   memilih algoritma.** Tolak apa pun selain `RS256`. Verifier yang memercayai header
   akan menerima `none`. Verifier yang menerima `HS256` dari issuer RSA memungkinkan
   penyerang menandatangani token menggunakan key publik yang tersedia.
2. **`typ` harus `JWT`.** Access token menggunakan `at+jwt`. Menolak tipe yang keliru
   mencegah token digunakan pada tempat yang seharusnya untuk token lain.
3. **`iss` harus sama persis dengan issuer Anda.**
4. **`aud` harus memuat `client_id` Anda.** Pemeriksaan ini mencegah token aplikasi
   lain digunakan di aplikasi Anda.
5. **`exp` harus ada dan nilainya harus di masa depan.** `exp` yang tidak ada bukan
   berarti token "tidak pernah kedaluwarsa". Artinya, masa berlaku token tidak dapat
   dipastikan.
6. **Tanda tangan harus valid atas dua segmen pertama, persis seperti saat diterima.**
   Jangan gunakan payload yang sudah Anda decode lalu encode ulang. Proses encode
   ulang dapat mengubah urutan key dan spasi, sehingga Anda memeriksa tanda tangan
   atas string yang tidak pernah ditandatangani issuer.

Setelah itu, bandingkan klaim `nonce` dengan nilai yang Anda buat pada langkah 2.

Implementasi lengkap tanpa dependency tersedia di repository pada
[`demo/internal/verify`](https://github.com/zed378/zed-auth/tree/main/demo/internal/verify).
Implementasi ini sekitar 200 baris Go dan hanya menggunakan standard library. Ini
bagian intinya:

```go
parts := strings.Split(token, ".")
if len(parts) != 3 {
    return fmt.Errorf("not three segments")
}

var header struct{ Alg, Kid, Typ string }
decodeSegment(parts[0], &header)

// Compared, not obeyed.
if header.Alg != "RS256" || header.Typ != "JWT" {
    return fmt.Errorf("not an RS256 ID token")
}

key := keySet[header.Kid] // fetched once, cached

// The bytes AS THEY ARRIVED. Never re-encoded.
digest := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
signature, _ := base64.RawURLEncoding.DecodeString(parts[2])
if err := rsa.VerifyPKCS1v15(key, crypto.SHA256, digest[:], signature); err != nil {
    return fmt.Errorf("the signature does not check out")
}

var claims Claims
decodeSegment(parts[1], &claims)

switch {
case claims.Issuer != expectedIssuer:
    return fmt.Errorf("wrong issuer")
case !claims.Audience.contains(myClientID):
    return fmt.Errorf("this token was not minted for me")
case claims.ExpiresAt == 0 || time.Now().Unix() >= claims.ExpiresAt:
    return fmt.Errorf("expired or has no expiry")
}
```

Simpan kumpulan key dengan TTL singkat dan ambil ulang jika token datang dengan `kid`
yang belum Anda miliki. Hanya itu yang perlu dilakukan konsumen untuk mengikuti
rotasi key: key yang akan dihentikan tetap dipublikasikan selama masa tumpang tindih
yang dihitung dalam hari, sehingga rotasi tidak terasa bagi Anda.

Dua aplikasi lengkap yang menggunakan kode ini, satu client confidential dan satu
SPA public, tersedia di [`demo/`](https://github.com/zed378/zed-auth/tree/main/demo).
Keduanya dipertahankan di repository agar halaman ini merujuk ke contoh yang nyata.

## 5. Panggil API dengan access token {#5-call-the-api-with-the-access-token}

```bash
curl -sS "$ISSUER/v1/organizations/$ORG/users" \
  -H "Authorization: Bearer $ACCESS_TOKEN"
```

```json
{
  "users": [
    { "id": "…", "email": "someone@example.com", "status": "active", "email_verified": false }
  ]
}
```

Semua yang dapat dilakukan melalui console tersedia di sini. Tidak ada endpoint khusus
console. Ini adalah batasan yang berlaku, bukan gambaran kondisi sementara.

Error menggunakan envelope API ini, bukan format OAuth:

```json
{
  "error": {
    "code": "PERMISSION_DENIED",
    "message": "You do not have permission to perform this action."
  }
}
```

Correlation ID **tidak ada** di body. Nilainya tersedia pada header respons
`X-Request-Id` di setiap respons, termasuk respons yang berhasil:

```
x-request-id: 3cb4d30132cbe2b22003a8e87c909d34
```

Sertakan ID tersebut saat melaporkan masalah. ID itu tercatat di log layanan untuk
request yang sama.

## Langkah berikutnya {#where-to-go-next}

- **[Konsep](/docs/concepts/model)** menjelaskan organisasi, proyek, aplikasi,
  pengguna, dan alasan batas-batasnya dibuat seperti itu.
- **[Panduan](/docs/guides)** berisi panduan berbasis tugas untuk role, pemeriksaan
  otorisasi, MFA, rotasi refresh token, Project Grants Fase 4, dan SAML.
- **[Menggunakan console](/docs/console)** menjelaskan cara mengelola organisasi,
  proyek, aplikasi, pengguna, role, grant, dan kebijakan melalui browser.
- **[Referensi API](/docs/api-reference)** dibuat dari spesifikasi OpenAPI, sehingga
  endpoint yang didokumentasikan di sana memang tersedia.
- **[`demo/`](https://github.com/zed378/zed-auth/tree/main/demo)** berisi dua aplikasi
  yang berfungsi dan dapat Anda salin.

## Fitur yang belum dibangun {#what-is-not-built-yet}

Informasi ini membantu Anda agar tidak mencari fitur yang belum tersedia:

| | Status |
|---|---|
| Sign-in dengan Google, Microsoft, dan GitHub (social login) serta penautan akun | Fase 4 (dalam pengembangan) |
| Webhooks | Fase 4 (dalam pengembangan) |
| Kebijakan berbasis atribut | Fase 4b (direncanakan, bersyarat) |

Role di dalam token, rotasi refresh token, verifikasi dua langkah, Project Grants
Fase 4 ([konsep delegasi](/docs/concepts/delegation), [buat Project
Grant](/docs/guides/create-project-grant)), dan [SAML](/docs/guides/setup-saml) sudah
dibangun. Baca [panduan](/docs/guides) untuk masing-masing fitur. Jika Anda meminta
`offline_access`, baca [rotasi refresh token](/docs/guides/refresh-token-rotation)
sebelum menulis kode untuk menyimpan refresh token.

[Roadmap](https://github.com/zed378/zed-auth/blob/main/TASKS/PROGRESS.md) adalah papan
kerja yang digunakan proyek, bukan ringkasan pemasaran.
