---
id: create-project-grant
title: Buat Project Grant - Phase 4
description: Delegasikan project kepada organisasi partner dengan kumpulan role yang dapat ditetapkan dan bersifat tetap.
sidebar_position: 9
---

# Buat Project Grant - Phase 4 {#create-a-project-grant--phase-4}

Gunakan Project Grant jika partner perlu mengelola penggunanya sendiri di salah satu
project Anda. Anda memilih organisasi penerima dan role yang boleh ditetapkannya. Grant
tidak memindahkan kepemilikan project.

## Sebelum memulai (Phase 4) {#before-you-begin-phase-4}

Anda memerlukan token yang diizinkan untuk membuat grant bagi organisasi pemilik project
(`PROJECT_OWNER` pada project atau role dengan cakupan organisasi), ID organisasi, ID
project, dan ID organisasi penerima. Pilih role key dengan cermat: grant tidak dapat
diubah setelah dibuat. Untuk mengganti kumpulannya, cabut grant lalu buat penggantinya.

Atur nilai untuk environment Anda:

```bash
export API="https://auth.example.com"
export TOKEN="<administrator-access-token>"
export ORG_ID="<granting-organization-uuid>"
export PROJECT_ID="<project-uuid>"
export PARTNER_ORG_ID="<receiving-organization-uuid>"
```

## Buat grant Phase 4 {#create-the-phase-4-grant}

Kirim hanya role yang dibutuhkan partner. Setiap key harus sudah ada di project ini.

```bash
curl --fail-with-body --request POST \
  "$API/v1/organizations/$ORG_ID/projects/$PROJECT_ID/grants" \
  --header "Authorization: Bearer $TOKEN" \
  --header "Content-Type: application/json" \
  --header "Idempotency-Key: procurement-partner-2026-01" \
  --data '{
    "granted_org_id": "'"$PARTNER_ORG_ID"'",
    "role_keys": ["purchase-order-reader", "shipment-updater"]
  }'
```

Respons berisi ID grant baru. Simpan ID tersebut bersama detail project dan partner agar
Anda dapat meninjau atau mencabut grant yang sama nanti. Jika terjadi timeout,
mengulangi permintaan dengan idempotency key yang sama aman. Gunakan key baru untuk
operasi grant baru.

Organisasi penerima kini dapat menemukan grant itu dalam daftar **Granted Projects**
miliknya. Administratornya hanya dapat menetapkan role key yang ada dalam
`granted_role_keys`, dan server memeriksa ulang subset tersebut di setiap permintaan.

## Tinjau dan cabut grant Phase 4 {#review-and-revoke-a-phase-4-grant}

Tampilkan daftar grant untuk project guna meninjau statusnya:

```bash
curl --fail-with-body \
  "$API/v1/organizations/$ORG_ID/projects/$PROJECT_ID/grants" \
  --header "Authorization: Bearer $TOKEN"
```

Respons menggunakan pagination dan mencakup grant aktif maupun yang dicabut. Jika
`page_info.next_page_token` tersedia, minta halaman berikutnya dengan `page_token`. Di
console, jika orang memiliki role melalui grant yang akan dicabut, Anda akan diminta
mengetik nama organisasi penerima terlebih dahulu.
Pencabutan mengubah status, sehingga riwayat audit tetap tersedia:

```bash
curl --fail-with-body --request DELETE \
  "$API/v1/organizations/$ORG_ID/projects/$PROJECT_ID/grants/$GRANT_ID" \
  --header "Authorization: Bearer $TOKEN" \
  --header "Idempotency-Key: revoke-partner-2026-01"
```

Pencabutan menghapus akses delegasian. API membatalkan cache otorisasi yang terdampak,
sehingga pemeriksaan otorisasi berikutnya biasanya melihat pencabutan tersebut. Jika
cache tidak dapat dijangkau saat invalidasi, permission yang tersimpan di cache mungkin
tetap berlaku hingga 30 detik. Untuk operasi berisiko tinggi, gunakan endpoint otorisasi
dan perhitungkan jendela fallback yang didokumentasikan, seperti dijelaskan dalam
[pemeriksaan otorisasi](/docs/guides/authorization-checks).

Saat ini, role delegasian dievaluasi oleh endpoint tersebut. Login lintas organisasi
belum tersedia, jadi pembuatan grant tidak mengaktifkan login partner atau menambahkan
role delegasian ke access token yang diterbitkan.

Jika partner memerlukan kumpulan role yang berbeda, cabut grant ini dan buat grant baru
dengan kumpulan pengganti. Grant tidak dapat diedit atau diaktifkan kembali setelah
dicabut.

Lihat [delegasi antarorganisasi](/docs/concepts/delegation) untuk memahami batas
kepercayaan, [tetapkan role delegasian](/docs/guides/assign-delegated-roles) untuk alur di
sisi penerima, [Menggunakan console](/docs/console) untuk layar **Project Grants** dan
**Granted Projects**, serta [referensi API Project Grants](/docs/api-reference/create-project-grant)
untuk skema lengkap.
