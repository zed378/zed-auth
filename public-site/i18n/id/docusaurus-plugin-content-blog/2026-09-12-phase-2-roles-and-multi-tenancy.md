---
slug: phase-2-roles-and-multi-tenancy
title: "Phase 2: role, grant, dan beberapa organisasi"
authors: [zed]
tags: [release]
date: 2026-09-12
---

Akses kini memiliki arti yang jelas. Anda dapat menentukan izin yang dimiliki suatu
role, memberikannya kepada seseorang, membaca role dari token mereka, dan memeriksa
saat suatu tindakan dilakukan apakah akses itu masih berlaku. Pertanyaan terakhir
berbeda dari yang lain, dan dokumentasi menjelaskan perbedaannya.

[Panduan otorisasi](/docs/guides) baru tersedia dan sebaiknya dibaca sebelum
integrasi. Salah satu panduannya terutama menjelaskan mengapa Anda tidak sebaiknya
memercayai klaim token untuk tindakan yang tidak dapat dibatalkan.

<!-- truncate -->

### Ditambahkan {#added}

- **Role dan permission key.** Role adalah kumpulan bernama berisi permission
  `resource:action` yang menjadi milik tepat satu project. `admin` di satu project
  tidak berkaitan dengan `admin` di project lain, sesuai rancangan. Key role tidak
  dapat diubah karena grant merujuknya dengan nama; mengganti nama akan diam-diam
  menghapus akses semua pemegangnya. Role yang masih dirujuk oleh grant mana pun tidak
  dapat dihapus; penolakan menyebutkan jumlahnya, alih-alih menghapusnya secara
  berantai tanpa diminta.
- **Grant**, yaitu role seorang pengguna di satu project. Semua role diganti sebagai
  satu kumpulan, bukan diperbarui sebagian, karena pembaruan sebagian pada array tidak
  jelas dan event audit memerlukan data lengkap sebelum dan sesudah perubahan.
  Pengguna tanpa grant tidak memiliki akses: tidak ada role implisit dan tidak ada
  role yang diwariskan.
- **Klaim role di access token**, di bawah klaim yang dinamai menurut project. Nilai
  setiap role mencantumkan organisasi asalnya. `org_id` itu sebenarnya belum
  diperlukan saat ini, tetapi tetap diterbitkan. Delegasi Phase 4 memungkinkan nama
  role yang sama dijangkau dari dua konteks; menambahkan field ke klaim yang sudah
  dibaca konsumen akan menjadi perubahan yang merusak integrasi mereka.
- **`POST /v1/authz/check`**, yaitu keputusan terkini yang dibaca dari data grant,
  bukan dari token pemanggil. Pencabutan berlaku pada pemanggilan berikutnya. Jika
  keputusan tidak dapat diperoleh, jawabannya `503`, bukan `200` dengan
  `allowed: false`: keduanya adalah kejadian berbeda, dan menyamakan keduanya membuat
  gangguan layanan tampak seperti perubahan kebijakan.
- **Cache keputusan dengan jangka waktu yang jelas.** Grant dan definisi role
  di-cache selama 30 detik dan cache dihapus saat salah satunya berubah, sehingga
  biasanya tidak ada penundaan. Batas 30 detik menjadi batas maksimum jika cache tidak
  dapat diakses atau perubahan dibuat di luar API. Batas ini didokumentasikan sebagai
  waktu tunggu yang Anda terima untuk tindakan yang tidak dapat dibatalkan, bukan
  disebut "real-time" tanpa penjelasan lebih lanjut.
- **Lebih dari satu organisasi.** Isolasi tenant ditegakkan di database melalui
  row-level security, dan organisasi tempat request bertindak berasal dari client OIDC
  yang digunakan untuk autentikasi. Pemanggil tidak perlu mengirim organisasi, jadi
  tidak ada nilai yang dapat dipalsukan.
- **Kebijakan per organisasi yang ditegakkan, bukan sekadar disimpan.** Masa berlaku
  session dan metode sign-in yang diizinkan kini benar-benar mengatur login. Sebelumnya
  nilai tersebut diterima, divalidasi, dikembalikan oleh API, tetapi tidak pernah
  dibaca.
- **Console: Roles, Authorizations, pemilih organisasi, dan layar Access policies.**
  Pemilih hanya menawarkan organisasi yang Anda kelola, berdasarkan
  `GET /v1/me/organizations` yang baru, bukan token Anda. Layanan menolak pemaksaan
  organisasi lain melalui URL; penolakan ini bukan sekadar akibat tidak adanya menu.

### Diperbaiki {#fixed}

- **Pembaruan pengaturan yang menyebutkan satu aturan password membuang dua aturan
  lainnya.** API menjanjikan penggabungan "per key"; implementasinya hanya
  menggabungkan satu tingkat. Akibatnya, menaikkan panjang minimum password diam-diam
  mereset aturan "uppercase tidak wajib" yang sudah dipilih dan menghapus aturan
  "tidak pernah kedaluwarsa" yang sudah dipilih. Tidak ada yang melaporkannya. Kini
  penggabungan dilakukan secara rekursif, sementara array tetap diganti, bukan
  digabungkan; jika tidak, metode sign-in tidak akan pernah bisa dihapus.

### Tidak termasuk dalam rilis ini {#not-in-this-release}

Project Grants, yaitu mendelegasikan project ke organisasi lain agar mereka dapat
mengelola akses anggotanya sendiri, direncanakan untuk Phase 4. Kebijakan berbasis
atribut direncanakan untuk Phase 4b, hanya jika muncul kebutuhan nyata yang tidak
dapat dipenuhi role. Keduanya belum diterapkan sebagian: database saat ini menolak
grant terdelegasi alih-alih menerimanya tanpa penegakan.
