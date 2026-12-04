---
slug: phase-1-sso-and-the-management-api
title: "Phase 1: single sign-on dan Management API"
authors: [zed]
tags: [release]
date: 2026-09-11
---

Kini Anda dapat login. Pengguna sign in sekali, lalu aplikasi kedua dengan `client_id`,
hostname, dan session yang berbeda terbuka tanpa meminta login lagi. Itulah inti
Phase 1, dan ada dua aplikasi di repository yang membuktikannya, bukan sekadar
mengklaimnya.

[Quickstart](/docs/quickstart) benar-benar dapat digunakan. Setiap perintah di
dalamnya sudah dijalankan sesuai urutan terhadap deploy yang berjalan.

<!-- truncate -->

### Ditambahkan {#added}

- **Single sign-on melalui OIDC dan OAuth 2.1.** Authorization Code dengan PKCE,
  hanya `S256`; halaman login hosted; logout yang dimulai RP dan mengakhiri session di
  provider, bukan hanya di satu aplikasi. Authorization code hanya dapat digunakan
  sekali, ditukar secara atomik, dan setiap kegagalan penukaran menghasilkan
  `invalid_grant` yang sama. Error yang membedakan "kode tidak dikenal" dari "redirect
  URI salah" akan memberi tahu pemegang kode bahwa kode itu benar-benar ada.
- **Penandatanganan token dengan rotasi.** Key disimpan di database dengan siklus
  hidup empat status. Key yang akan dihentikan tetap dipublikasikan selama periode
  tumpang tindih, dan kumpulan key disajikan dengan masa cache singkat. Konsumen yang
  menyimpan kumpulan key di cache dan mengambil ulang saat `kid` tidak dikenal tidak
  akan menyadari rotasi yang sedang berlangsung.
- **Management API**, yang mencakup organisasi, project, aplikasi, pengguna, dan
  audit log, dengan paginasi keyset dan satu format error untuk setiap respons
  non-2xx. Tidak ada endpoint khusus console. Ini adalah batasan yang diterapkan
  proyek, bukan keterangan tentang sejauh mana pengerjaan kebetulan sudah berjalan.
- **Password pengguna tidak dikirim melalui jaringan.** Password tidak muncul dalam
  request atau respons mana pun, ke arah mana pun. Akun dibuat melalui undangan, lalu
  pemilik akun menetapkan password melalui tautan yang dikirim ke alamatnya sendiri.
  Tautan itu juga menjadi satu-satunya bukti bahwa alamat tersebut memang miliknya.
- **Console manajemen**, yang menyediakan sign-in, ringkasan organisasi, project,
  aplikasi, pengguna, dan audit log. API mengulangi setiap keputusan otorisasi yang
  tampak dilakukan console; menyembunyikan tombol tidak pernah menjadi kontrol
  keamanan.
- **Audit log append-only yang dapat dibaca.** Urutan terbaru lebih dahulu, dapat
  difilter berdasarkan jenis event, aktor, dan rentang waktu, serta menggunakan
  paginasi cursor yang memuat timestamp dan ID. Enam event yang ditulis pada saat
  bersamaan tetap ditampilkan dengan benar.
- **Dua aplikasi demo**, satu confidential dan satu SPA publik, di
  [`demo/`](https://github.com/zed378/zed-auth/tree/main/demo). Aplikasi tersebut
  membuktikan SSO sekaligus menjadi implementasi acuan: sekitar 200 baris untuk
  verifikasi token, hanya menggunakan standard library, dan sengaja dibuat ketat.
  Silakan salin.

### Diubah {#changed}

- **Situs ini menyatakan Phase 1 sudah dibangun**, dan kartu kemampuan yang sebelumnya
  bertuliskan "Phase 1" kini bertuliskan "Shipped". Pemeriksaan yang menjaga keakuratan
  situs sebelumnya hanya berjalan satu arah: pemeriksaan itu mendeteksi klaim
  kemampuan sebelum kemampuannya tersedia. Kini pemeriksaan juga mendeteksi kemampuan
  yang masih disebut sebagai rencana setelah dirilis. Kedua keadaan sama-sama tidak
  akurat, tetapi yang kedua lebih mudah terlewat.

### Batasan yang diketahui {#known-limits}

Kami menjelaskannya secara langsung karena catatan rilis yang hanya mencantumkan
penambahan akan terdengar seperti materi penjualan:

- **Belum ada sign-up hosted.** Anda menjalankan layanan ini sendiri dari kode
  sumber. Menyiapkan deploy *baru* masih memerlukan akses database untuk membuat
  organisasi dan administrator pertama. Jalur API untuk hal itu belum tersedia.
- **Role belum ada di token.** Namespace klaim sudah disiapkan, tetapi masih kosong;
  Phase 2 akan mengisinya. Project Grants dan kebijakan berbasis atribut direncanakan
  untuk Phase 4.
- **Refresh token belum dirotasi.** Token yang dicuri dapat digunakan ulang selama
  masa berlakunya. Karena itu, masa berlakunya lebih singkat daripada nanti setelah
  Phase 3 menambahkan deteksi penggunaan ulang.
- **Satu virtual machine.** Ini belum memenuhi persyaratan ketersediaan untuk
  production dalam rencana deploy proyek sendiri. Kondisi ini dicatat sebagai
  keadaan sementara yang diterima, bukan dibiarkan begitu saja tanpa keterangan.
