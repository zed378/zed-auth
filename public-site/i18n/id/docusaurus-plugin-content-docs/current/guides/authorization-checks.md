---
id: authorization-checks
title: Gunakan /v1/authz/check untuk keputusan real-time
description: "Tanyakan kepada layanan saat tindakan dilakukan: data yang dibaca, kecepatan pencabutan berlaku, dan alasan kegagalan bukan penolakan."
sidebar_position: 4
---

# Gunakan `/v1/authz/check` untuk keputusan real-time {#use-v1authzcheck-for-real-time-decisions}

Role dalam token adalah snapshot. Endpoint ini memberi jawaban terkini, dengan membaca
data grant pada saat Anda bertanya.

Gunakan endpoint ini jika kondisi yang sedikit kedaluwarsa tidak dapat diterima: untuk
semua tindakan destruktif, tindakan yang melibatkan uang, atau tindakan yang perlu Anda
pertanggungjawabkan kepada auditor. Untuk hal lainnya, gunakan klaim dalam token. Setiap
permintaan ke layanan memerlukan round trip dan itu ada biayanya; untuk kebanyakan
permintaan, biaya tersebut tidak sepadan.

## Panggilan {#the-call}

```bash
curl -sX POST "$API/v1/authz/check" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
        "subject":  { "user_id": "11111111-1111-4111-8111-111111111111" },
        "action":   "approve",
        "resource": { "type": "purchase_request", "id": "pr_9931" }
      }'
```

```json
{
  "allowed": true,
  "matched_policy": "finance_approver",
  "reasons": [
    "subject holds role \"finance_approver\"",
    "role \"finance_approver\" carries permission \"purchase_request:approve\""
  ]
}
```

**Permission yang ditanyakan adalah `resource.type` + `:` + `action`.** Jadi, panggilan
di atas menanyakan apakah subject memiliki role yang membawa permission
`purchase_request:approve`. Tidak ada field permission terpisah: kedua bagian yang sudah
Anda miliki itulah permission-nya.

## Data yang tidak ada dalam permintaan {#what-is-not-in-the-request}

Organisasi dan project berasal dari **access token Anda**, dan keduanya tidak dapat
disebutkan di body. Pemanggil tidak dapat menanyakan tenant yang bukan miliknya karena
tidak ada tempat untuk mencantumkannya dalam permintaan.

`resource.id`, `resource.attributes`, dan `context` diterima tetapi **tidak dibaca** oleh
keputusan berbasis role: sebuah role berlaku untuk jenis resource, bukan satu instance
tertentu. Data tersebut akan dibaca oleh kebijakan berbasis atribut di Phase 4b. Dengan
menerimanya sekarang, kode konsumen yang mengirimkannya hari ini tidak perlu diubah
nantinya.

Ketiganya tidak pernah dicatat di log. Khususnya, `resource.attributes` adalah data
bisnis Anda, dan layanan ini tidak perlu menyimpannya.

## Seberapa cepat pencabutan berlaku {#how-fast-a-revocation-lands}

Bagian ini perlu dijelaskan dengan tepat, karena istilah "real-time" sering digunakan
secara berlebihan dalam dokumentasi.

Grant dan definisi role disimpan di cache selama **30 detik**, dan **cache dihapus saat
grant atau definisi role berubah**. Dalam kondisi normal, yaitu pencabutan melalui API,
pemeriksaan berikutnya langsung memberikan hasil yang benar. Tidak ada jendela tunggu.

Durasi 30 detik menjadi batas pengaman untuk dua kondisi yang tidak dapat ditangani oleh
pembersihan cache:

- cache tidak dapat dijangkau saat perubahan terjadi;
- seseorang mengubah grant langsung di database, di luar API.

**Jika salah satu kondisi ini terjadi, permission yang dicabut mungkin tetap berlaku
hingga 30 detik.**

Itulah batas sebenarnya. Jika Anda membuat langkah yang tidak dapat dibatalkan, berarti
Anda menerima jendela tersebut. Sebaiknya Anda mengetahui bahwa jendela itu ada daripada
baru menemukannya saat insiden terjadi.

Bandingkan dengan alternatifnya: jika Anda memercayai klaim token, jendelanya dapat
mencapai seluruh masa berlaku access token, yaitu sepuluh menit.

## Role yang didelegasikan oleh organisasi lain - Phase 4 {#roles-delegated-by-another-organization--phase-4}

**Project Grant** memungkinkan satu organisasi meminjamkan role project kepada
organisasi lain, yang kemudian menetapkannya kepada penggunanya sendiri. Grant,
penetapan partner, role pemilik grant, dan layar **Granted Projects** untuk partner sudah
dibangun. Ikuti [Buat Project Grant](/docs/guides/create-project-grant) untuk sisi
pemberi dan [Tetapkan role delegasian](/docs/guides/assign-delegated-roles) untuk alur API
dan console di sisi penerima. Login pengguna partner ke aplikasi Anda belum tersedia.

Artinya untuk endpoint ini: **tanyakan tentang pengguna partner sama seperti Anda
menanyakan tentang pengguna sendiri.** Pemeriksaan berjalan di organisasi dan project
Anda, lalu menjawab dengan role yang secara efektif dimiliki pengguna tersebut. Untuk
role delegasian, hasilnya adalah irisan antara role yang Anda delegasikan dan role yang
ditetapkan partner.

```json
{ "subject": { "user_id": "<the partner's user>" },
  "action": "approve",
  "resource": { "type": "purchase_request" } }
```

Ada dua hal yang perlu disampaikan dengan jelas karena mudah disalahpahami:

- **Role dihitung ulang dari grant pada setiap pemeriksaan.** Sistem tidak memercayai baris
  penetapan itu sendiri. Jika Anda mencabut grant atau memberikannya kembali dengan role
  yang lebih sedikit, pemeriksaan berikutnya akan mencerminkan perubahan tersebut.
- **Pencabutan berlaku secepat pencabutan pada grant Anda sendiri.** Pencabutan melalui
  API langsung menghapus cache keputusan yang terdampak, siapa pun pemegang role dan
  berapa pun jumlahnya. Batas pengaman **30 detik** yang sama berlaku untuk dua kondisi
  yang tidak dapat ditangani oleh pembersihan: cache tidak dapat dijangkau atau grant
  diubah langsung di database.

Role delegasian belum muncul di access token karena pengguna partner belum dapat login
ke aplikasi Anda. Sebelum itu tersedia, endpoint pemeriksaan adalah satu-satunya tempat
role delegasian terlihat, dan juga tempat yang datanya paling mutakhir.

## Perlakukan respons selain 200 sebagai penolakan {#treat-anything-that-is-not-a-200-as-denied}

Jika keputusan tidak dapat diperoleh, misalnya karena dependency tidak tersedia,
responsnya adalah **`503`, bukan `200` dengan `allowed: false`**.

Perbedaan ini merupakan inti dari rancangan mode kegagalan endpoint:

- `allowed: false` berarti *kami sudah memeriksa dan jawabannya tidak*. Pemanggil dapat
  menyimpannya di cache, mencatatnya sebagai keputusan kebijakan, atau menampilkan pesan
  izin kepada pengguna.
- `503` berarti *tidak ada keputusan yang diperoleh*. Tidak ada yang diperiksa. Jika
  respons ini disimpan di cache, gangguan singkat dapat berubah menjadi penolakan
  permanen. Jika dilaporkan sebagai keputusan kebijakan, gangguan akan tampak seperti
  akses seseorang dicabut.

Di layanan Anda:

```go
decision, err := authz.Check(ctx, req)
switch {
case err != nil:
    // Not a denial — a failure to decide. Refuse the action, and say so in
    // those terms: "we could not verify your permissions", never "you do not
    // have permission".
    return errServiceUnavailable
case !decision.Allowed:
    return errForbidden
}
```

Keduanya menolak tindakan, tetapi tetap merupakan kejadian yang berbeda. Jika keduanya
dicampur dalam log, gangguan dan masalah izin akan tampak sama saat Anda berusaha
membedakannya pada pukul 3 pagi.

## Latensi dan cara menanganinya {#latency-and-what-to-do-about-it}

Setiap permintaan terlindungi di aplikasi Anda membayar biaya panggilan ini. Itulah
alasan cache tersedia dan model permission menggunakan lookup, bukan evaluasi kebijakan.

Dua hal yang menjaga biayanya tetap rendah:

**Lakukan pemeriksaan sekali per tindakan, bukan sekali per elemen yang ditampilkan.**
Halaman yang menampilkan dua puluh tombol tidak seharusnya menjalankan dua puluh
pemeriksaan. Tentukan apa yang boleh dilakukan pengguna saat halaman dimuat, berdasarkan
klaim token, lalu periksa lagi saat tindakan dilakukan.

**Jangan gunakan endpoint ini untuk mencari role.** Endpoint ini menjawab satu pertanyaan
tentang satu tindakan. Klaim dalam token memberi tahu seluruh kumpulan role untuk sebuah
project dengan cepat, dan itulah cara yang tepat untuk menentukan apa yang ditampilkan.

## `matched_policy` {#matched_policy}

Pada kontrol akses berbasis role, role **adalah** kebijakan yang cocok, jadi
`matched_policy` berisi role key. Nilainya kosong saat akses ditolak karena tidak ada yang
cocok.

Jangan mengurai nilainya untuk menyusun ulang model permission. Nilai ini berguna untuk
menjawab "mengapa akses ini diizinkan" dalam log. Saat kebijakan berbasis atribut hadir,
nilai ini akan berisi nama kebijakan.

## Fungsi yang tidak dicakup endpoint ini {#what-this-endpoint-is-not}

Endpoint ini tidak memberi tahu apa yang *dapat* dilakukan pengguna, hanya apakah satu
tindakan tertentu diizinkan. Endpoint ini bukan pengganti [membaca klaim role](/docs/guides/validate-role-claims)
saat Anda memerlukan seluruh kumpulan role, dan bukan kueri audit: [log audit](/docs/api-reference/list-events)
mencatat apa yang terjadi, sedangkan endpoint ini menjawab apa yang diizinkan. Lihat
[Konsep otorisasi](/docs/concepts/authorization) dan [referensi API pemeriksaan otorisasi](/docs/api-reference/check-authorization)
untuk skema request dan response lengkap.
