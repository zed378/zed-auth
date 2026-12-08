---
id: assign-delegated-roles
title: Tetapkan role delegasian sebagai organisasi penerima - Phase 4
description: Tetapkan role partner yang disetujui kepada anggota organisasi Anda.
sidebar_position: 10
---

# Tetapkan role delegasian sebagai organisasi penerima - Phase 4 {#assign-delegated-roles-as-a-receiving-organization--phase-4}

Panduan ini ditujukan bagi administrator di organisasi yang menerima Project Grant. Anda
hanya dapat menetapkan role yang dicantumkan pemilik project dalam grant tersebut, dan
hanya kepada pengguna di organisasi Anda.

Gunakan token `ORG_ADMIN` untuk organisasi penerima. `PROJECT_GRANT_OWNER` juga dapat
mengelola penetapan untuk grant aktif tertentu yang dimilikinya. Atur `API` ke issuer
Anda, `ORG_ID` ke UUID organisasi penerima, dan `TOKEN` ke access token tersebut; gunakan
UUID grant sebagai `GRANT_ID` dan UUID anggota sebagai `USER_ID` di bawah ini.

Penelusuran di seluruh organisasi memerlukan token `ORG_ADMIN`. Jika Anda hanya bertindak
sebagai `PROJECT_GRANT_OWNER`, minta UUID grant dari administrator organisasi, beserta
role key yang diizinkan dan UUID anggota yang dimaksud. Role Anda tidak memberikan akses
ke direktori pengguna organisasi atau daftar grant yang diterima; gunakan endpoint
penetapan khusus grant di bawah ini.

## Temukan project dan grant Phase 4 {#find-the-phase-4-project-and-grant}

Di console, buka **Granted Projects** lalu pilih project yang dibagikan dengan organisasi
Anda. Pastikan organisasi pemberi grant dan daftar role yang tersedia sebelum menetapkan
akses.

Dengan Management API, tampilkan daftar grant yang diberikan kepada organisasi Anda:

```bash
curl --fail-with-body "$API/v1/organizations/$ORG_ID/project-grants" \
  --header "Authorization: Bearer $TOKEN"
```

Respons mencakup setiap ID grant, nama project, organisasi pemberi grant, dan role key
yang diizinkan. Simpan ID tersebut untuk permintaan penetapan dan pastikan `status`-nya
adalah `active`: grant yang dicabut tetap tercantum untuk riwayat dan pembersihan. Jika
`page_info.next_page_token` tersedia, minta halaman berikutnya dengan `page_token`
sebelum menyimpulkan bahwa grant tidak ada.

## Tetapkan role Phase 4 kepada salah satu pengguna Anda {#assign-phase-4-roles-to-one-of-your-users}

Pilih pengguna yang sudah ada di organisasi Anda dan pilih hanya dari role key yang
diizinkan oleh grant. Contoh:

```bash
curl --fail-with-body --request POST \
  "$API/v1/organizations/$ORG_ID/project-grants/$GRANT_ID/user-grants" \
  --header "Authorization: Bearer $TOKEN" \
  --header "Content-Type: application/json" \
  --header "Idempotency-Key: grant-user-2026-01" \
  --data '{
    "user_id": "<user-uuid-in-your-organization>",
    "role_keys": ["purchase-order-reader"]
  }'
```

Layanan memverifikasi organisasi pengguna dan memvalidasi setiap role terhadap grant
sebagaimana keadaannya saat itu. Role di luar kumpulan yang diizinkan akan ditolak,
meskipun Anda mengubah permintaannya secara manual. Anda tidak dapat menetapkan role
delegasian kepada diri sendiri.

## Ubah penetapan yang sudah ada {#change-an-existing-assignment}

Pertama, baca penetapan untuk grant ini dengan `GET` pada URL `/user-grants` yang sama.
Array `grants` pada respons menampilkan `role_keys` setiap pengguna saat ini; ikuti
`page_info.next_page_token` jika masih ada halaman berikutnya.

Gunakan `PATCH` jika pengguna tersebut sudah memiliki penetapan melalui grant ini:

```bash
curl --fail-with-body --request PATCH \
  "$API/v1/organizations/$ORG_ID/project-grants/$GRANT_ID/user-grants/$USER_ID" \
  --header "Authorization: Bearer $TOKEN" \
  --header "Content-Type: application/json" \
  --data '{"role_keys": ["purchase-order-reader", "shipment-updater"]}'
```

Ini adalah **penggantian lengkap**, bukan penambahan: sertakan setiap role delegasian
yang ingin dipertahankan pengguna tersebut. Key yang tidak disertakan dalam permintaan
ini akan dihapus. Untuk menghapus semua role, gunakan `DELETE` di bawah, bukan mengirim
daftar role kosong.

| Penolakan | Pemulihan |
|---|---|
| `400` menyebut role yang tidak ada dalam grant | Baca ulang kumpulan role yang diizinkan lalu kirim hanya subset tersebut; permintaan ini tidak memperluas grant. |
| `409` menyatakan pengguna sudah memiliki role melalui grant ini | Baca penetapan saat ini, lalu gunakan `PATCH` dengan kumpulan lengkap yang diinginkan. |
| `409` menyatakan grant telah dicabut | Hentikan penetapan atau penggantian role. Tanyakan kepada pemilik project tentang grant pengganti; gunakan administrator organisasi untuk pembersihan riwayat. |

Mengulangi `POST` dengan lebih banyak role key tidak akan menggabungkannya ke penetapan
yang sudah ada. Jika grant pengganti dibuat setelah pencabutan, penetapan baru melalui
grant tersebut dapat menggantikan penetapan pengguna yang sudah usang dari grant yang
dicabut.

## Hapus penetapan Phase 4 {#remove-a-phase-4-assignment}

Di console, hapus role delegasian pengguna dari panel anggota grant. Dengan API, hapus
penetapan menggunakan ID pengguna:

```bash
curl --fail-with-body --request DELETE \
  "$API/v1/organizations/$ORG_ID/project-grants/$GRANT_ID/user-grants/$USER_ID" \
  --header "Authorization: Bearer $TOKEN" \
  --header "Idempotency-Key: remove-user-2026-01"
```

Jika pemilik project mencabut grant, penetapan tetap terlihat sebagai riwayat tetapi
tidak lagi memberikan akses. Administrator organisasi di sisi penerima dapat menghapus
penetapan historis; kewenangan `PROJECT_GRANT_OWNER` berakhir saat grant dicabut.

Lihat [delegasi antarorganisasi](/docs/concepts/delegation) untuk memahami batasnya,
[Buat Project Grant](/docs/guides/create-project-grant) untuk penyiapan di sisi pemberi,
[pemeriksaan otorisasi](/docs/guides/authorization-checks) untuk cara `/v1/authz/check`
mengevaluasi role delegasian saat login lintas organisasi belum tersedia,
[Menggunakan console](/docs/console) untuk **Granted Projects**, dan
[referensi API Project Grants](/docs/api-reference/assign-delegated-roles) untuk skema
lengkap.
