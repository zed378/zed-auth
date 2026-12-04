---
id: delegation
title: Delegasi antarorganisasi pada Fase 4
description: Cara akses lintas organisasi memungkinkan mitra mengelola penggunanya sendiri dengan peran yang Anda pilih.
sidebar_position: 3
---

# Delegasi antarorganisasi pada Fase 4 {#delegation-between-organizations--phase-4}

Project Grant memungkinkan satu organisasi memberikan akses terbatas ke proyeknya kepada
organisasi lain. Fitur ini menyelesaikan masalah umum dalam pengadaan: Portal Pengadaan pembeli
digunakan oleh stafnya sendiri dan staf pemasok, tetapi pembeli tidak seharusnya perlu mengelola
pengguna milik pemasok.

Pembeli memberikan proyek dan subset peran yang eksplisit kepada organisasi pemasok. `ORG_ADMIN`
milik pemasok, atau `PROJECT_GRANT_OWNER` untuk grant aktif ini, dapat memberikan peran tersebut
kepada orang-orang di organisasi pemasok sendiri. Pembeli tetap mengendalikan peran yang tersedia;
pemasok tetap mengendalikan keanggotaan dan penetapan peran di organisasinya.

## Batas Fase 4 {#the-phase-4-boundary}

Grant ini sengaja dibatasi:

- Grant menetapkan satu organisasi penerima dan sekumpulan peran tetap dalam satu proyek.
- Administrator penerima hanya dapat memberikan peran tersebut. Service memeriksa subset ini pada
  setiap penetapan dan pembaruan.
- Grant tidak dapat diteruskan ke organisasi ketiga.
- Penerima tidak dapat mengubah grant atau mengelola proyek, peran, maupun aplikasi milik pembeli.
- Pencabutan grant mengakhiri akses yang didelegasikan. API membatalkan cache otorisasi yang
  terdampak sehingga pemeriksaan berikutnya biasanya mencerminkan pencabutan tersebut. Jika cache
  tidak dapat dijangkau saat invalidasi, izin yang tersimpan di cache mungkin masih dapat digunakan
  hingga 30 detik.

Sebagai contoh, pembeli dapat mengizinkan pemasoknya memberikan `purchase-order-reader` dan
`shipment-updater`, tetapi menyimpan `finance-approver` untuk karyawannya sendiri. Pemasok dapat
mengelola staf mana yang menerima dua peran pertama tanpa memperoleh kemampuan untuk menyetujui
invoice atau memperluas grant.

## Yang dilihat pengguna pada Fase 4 {#what-users-see-in-phase-4}

Administrator penerima melihat proyek, organisasi pemberi, dan hanya kumpulan peran yang
didelegasikan. Baris penetapan menunjukkan grant sumbernya agar akses langsung dapat dibedakan
dari akses hasil delegasi. Peran yang didelegasikan tidak diteruskan ke mitra lain.

Endpoint otorisasi langsung mengevaluasi peran hasil delegasi saat ini. Sign-in lintas organisasi
belum tersedia, jadi access token yang diterbitkan tidak membawa peran hasil delegasi. Membuat
grant atau memberikan peran saja tidak mengaktifkan sign-in pengguna mitra ke aplikasi organisasi
pemberi.

Jika aplikasi memerlukan keputusan akses terbaru untuk tindakan sensitif, gunakan endpoint
otorisasi, bukan hanya mengandalkan snapshot token. Lihat [pemeriksaan otorisasi](/docs/guides/authorization-checks)
untuk perilaku pencabutan, [panduan membuat Project Grant](/docs/guides/create-project-grant)
untuk alur administrator pemberi, dan [tetapkan peran yang didelegasikan](/docs/guides/assign-delegated-roles)
untuk alur kerja organisasi penerima.

Kebijakan berbasis atribut bukan bagian dari fitur ini. Kebijakan tersebut tetap merupakan
kemampuan terpisah di Fase 4b yang memiliki syarat tersendiri.
