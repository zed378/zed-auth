---
id: manage-users
title: Mengundang pengguna dan mengelola akses akun
description: Undang anggota, periksa pengiriman email, perbarui profilnya, serta nonaktifkan atau aktifkan kembali akun melalui Management API yang sudah tersedia.
sidebar_position: 8
---

# Mengundang pengguna dan mengelola akses akun {#invite-users-and-manage-account-access}

Panduan ini menggunakan API pengguna yang sudah tersedia dan dibatasi per
organisasi. Anda memerlukan access token dengan akses `ORG_ADMIN` ke organisasi
tersebut. [Quickstart](/docs/quickstart) menjelaskan cara memperoleh token
administrator.

```bash
API=https://auth.example.com
ORG=your-organization-id
TOKEN=your-administrator-access-token
```

Gunakan issuer dan ID organisasi Anda sendiri. Jangan masukkan token ke source
control atau keluaran terminal yang dibagikan. [Referensi API yang dihasilkan](/docs/api-reference)
menjelaskan skema lengkap dan batasan untuk operasi ini, sedangkan
[Menggunakan console](/docs/console#invite-and-manage-a-user) membahas tindakan
yang sama melalui browser. Untuk reset faktor kedua dengan bantuan administrator,
lihat [Mewajibkan verifikasi dua langkah](/docs/guides/require-mfa).

## 1. Mengundang seseorang {#1-invite-a-person}

Orang tersebut membuat password pertamanya melalui tautan yang dikirim lewat email.
Kirim alamat emailnya beserta kolom profil opsional:

```bash
curl -sS -i -X POST "$API/v1/organizations/$ORG/users" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
        "email": "alex@example.com",
        "display_name": "Alex",
        "send_invite_email": true
      }'
```

Harapkan `201 Created`. Simpan `id` dari respons sebagai `USER` untuk perintah di
bawah. Akun baru berstatus `status: "invited"` dan belum memiliki password. Tautan
undangan hanya dapat digunakan sekali dan kedaluwarsa setelah tiga hari. Setelah
membuat password, orang tersebut harus login secara terpisah; menerima tautan
tidak membuat session.

Periksa **`invite_email_sent`**, meskipun respons HTTP berhasil:

| Respons | Tindakan |
|---|---|
| `201` dan `invite_email_sent: true` | Minta orang tersebut memeriksa kotak masuk dan folder spam. |
| `201` dan `invite_email_sent: false` | Akun sudah ada, tetapi undangan belum terkirim. Atasi masalah pengiriman email, lalu minta email reset password seperti dijelaskan di bawah. |
| `409` | Akun dengan email tersebut sudah ada di organisasi ini. Cari akun itu, jangan membuat akun baru. |

Respons tidak menyertakan tautan undangan maupun tokennya. Tidak ada endpoint untuk
mengirim ulang undangan. Mengulangi pembuatan akun bukan cara untuk mengirim ulang
undangan. Untuk onboarding biasa, biarkan `send_invite_email: true`; jika nilainya
`false`, akun berstatus diundang dibuat tanpa mengirimkan tautan kepada pemiliknya.

Membuat pengguna tidak menetapkan role project. Setelah memperoleh ID pengguna,
ikuti [Menentukan role dan menetapkannya](/docs/guides/define-roles) untuk memberikan
akses aplikasi.

## 2. Menemukan dan memperbarui akun {#2-find-and-update-the-account}

Pencarian mencocokkan sebagian email, username, atau nama tampilan:

```bash
curl -sS --get "$API/v1/organizations/$ORG/users" \
  -H "Authorization: Bearer $TOKEN" \
  --data-urlencode "search=alex@example.com" \
  --data-urlencode "page_size=100"
```

Baca array `users`. Jika `page_info.next_page_token` ada, minta halaman berikutnya
menggunakan `page_token` dan pencarian yang sama. Pencarian mencocokkan substring,
jadi cocokkan email dan ID hasilnya sebelum memilih akun.

```bash
USER=the-id-returned-by-the-api

curl -sS "$API/v1/organizations/$ORG/users/$USER" \
  -H "Authorization: Bearer $TOKEN"

curl -sS -X PATCH "$API/v1/organizations/$ORG/users/$USER" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"display_name":"Alex Rivera"}'
```

Pembaruan mengembalikan `200` beserta profil terkini. `email`, `username`, dan
`display_name` adalah kolom profil; `status`, `email_verified`, `id`, dan `org_id`
tidak dapat diubah melalui operasi ini. Perubahan alamat email menghapus status
verifikasinya. Administrator tidak dapat memilih atau membaca password pengguna.

## 3. Mengirim email reset password {#3-send-a-password-reset-email}

Gunakan ini jika seseorang lupa password atau tidak menerima undangan awal dan
pengiriman email kini sudah berfungsi:

```bash
curl -sS -i -X POST \
  "$API/v1/organizations/$ORG/users/$USER/password-reset" \
  -H "Authorization: Bearer $TOKEN"
```

Harapkan `202 Accepted` dan boolean `email_sent`. Nilai `true` berarti pengiriman
email oleh layanan berhasil; bukan bukti bahwa orang tersebut membaca pesannya.
Nilai `false` berarti pengiriman gagal. Atasi masalah pengiriman sebelum mencoba
lagi. Tautan reset hanya dapat digunakan sekali, kedaluwarsa setelah satu jam, dan
hanya dikirim ke alamat akun. Tautan itu tidak pernah dikembalikan kepada
administrator.

Permintaan reset baru membatalkan tautan reset lama yang belum digunakan pada akun
tersebut, sekalipun email baru gagal dikirim. Setelah pengiriman berhasil, minta
orang tersebut menggunakan email reset terbaru; permintaan reset berulang dapat
membatalkan tautan yang akan segera dibukanya.

Reset dapat digunakan untuk membuat password pertama akun berstatus diundang, tetapi
tidak memverifikasi email seperti yang terjadi saat undangan awal diterima. Periksa
nilai `email_verified` akun sebenarnya, jangan menganggap semua tautan untuk membuat
password memiliki dampak yang sama.

Akun yang dinonaktifkan menolak permintaan ini dengan `409`; tinjau apakah akun perlu
diaktifkan kembali sebelum meminta reset. Untuk pemulihan mandiri, arahkan orang
tersebut ke opsi **Lupa password** di halaman login yang di-host.

## 4. Menonaktifkan akun {#4-deactivate-an-account}

Pastikan organisasi dan ID pengguna sebelum melakukan tindakan ini. Penonaktifan
mengakhiri session dan refresh token orang tersebut serta membatalkan tautan undangan
dan reset password yang masih berlaku. Catatan akun dan riwayat audit tetap disimpan.

```bash
curl -sS -i -X POST \
  "$API/v1/organizations/$ORG/users/$USER/deactivate" \
  -H "Authorization: Bearer $TOKEN"
```

Harapkan `204 No Content`. Baca kembali pengguna untuk memastikan `status:
"deactivated"`. API ini tidak menyediakan operasi penghapusan pengguna.

Mengulangi penonaktifan aman: layanan mengulangi pencabutan dan mengembalikan `204`
untuk akun yang sudah dinonaktifkan. Jika respons hilang atau melaporkan kesalahan
server, baca akun sebelum memutuskan apa yang terjadi. Perubahan status saja tidak
membuktikan seluruh permintaan berhasil; ulangi penonaktifan untuk menyelesaikan
pencabutannya dan eskalasikan kesalahan yang terus terjadi.

## 5. Aktifkan kembali hanya setelah meninjau akses {#5-reactivate-only-after-reviewing-access}

Tinjau penetapan role project orang tersebut dan alasan penonaktifan sebelum
mengizinkannya kembali. Penonaktifan tidak menghapus penetapan role, dan aktivasi
kembali tidak menggantikan peninjauan akses tersebut:

```bash
curl -sS -i -X POST \
  "$API/v1/organizations/$ORG/users/$USER/reactivate" \
  -H "Authorization: Bearer $TOKEN"
```

Harapkan `204 No Content`. Orang yang sudah membuat password akan kembali ke status
`active`. Orang yang belum membuat password akan kembali ke status `invited`; minta
email reset password agar ia dapat membuat password. Session lama dan tautan yang
kedaluwarsa atau dibatalkan tidak dipulihkan. Orang tersebut harus login lagi.
Mengaktifkan kembali akun yang tidak dinonaktifkan mengembalikan `409`.

## Jika permintaan gagal {#if-a-request-fails}

| Status | Pemulihan |
|---|---|
| `400` | Periksa detail kolom dan skema permintaan. Gunakan operasi status khusus, jangan sertakan `status` dalam pembaruan profil. |
| `401` | Dapatkan access token yang masih berlaku, lalu coba lagi. |
| `403` | Pastikan pemanggil memiliki akses administratif yang diperlukan untuk organisasi ini. |
| `404` | Periksa kedua ID dan scope pemanggil; pengguna di luar organisasi yang terlihat tidak akan ditampilkan. |
| `409` | Baca kembali akun dan atasi konflik seperti dijelaskan di atas. |
| `429` | Patuhi header `Retry-After` pada respons sebelum mencoba lagi. |

Untuk dukungan, simpan header `X-Request-Id` dari respons. Jangan sertakan access
token, password, atau tautan dari email dalam laporan dukungan.
