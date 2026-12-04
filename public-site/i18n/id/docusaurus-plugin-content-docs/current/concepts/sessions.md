---
id: sessions
title: Session dan token
description: Arti single sign-on dalam praktik dan kegunaan setiap token.
sidebar_position: 3
---

# Session dan token {#sessions-and-tokens}

Single sign-on dapat dijelaskan dalam satu kalimat: login sekali, lalu akses semua aplikasi
yang terdaftar. Mekanisme ini dibangun di atas beberapa bagian yang perlu dipahami secara
terpisah karena masing-masing dapat mengalami kegagalan sendiri.

## Session {#the-session}

Saat pengguna login, Zed Auth membuat **session**: catatan tentang siapa yang melakukan
autentikasi, kapan, dan seberapa kuat autentikasinya. "Seberapa kuat" memiliki arti konkret:
session mencatat metode yang benar-benar digunakan, seperti password, kode dari aplikasi
autentikator, atau passkey. ID token membawa metode tersebut sebagai `amr`, dan waktunya sebagai
`auth_time`. Aplikasi yang memerlukan login terbaru atau autentikasi multi-faktor untuk suatu
tindakan dapat memeriksa keduanya dan meminta login baru jika syaratnya belum terpenuhi. Lihat
[minta login yang lebih kuat](/docs/guides/step-up-with-amr). Untuk mengonfigurasi dan mendaftarkan
faktor kedua, lihat [wajibkan verifikasi dua langkah](/docs/guides/require-mfa) dan
[verifikasi dua langkah](/docs/guides/two-step-verification). Session berada di Zed Auth, bukan
di aplikasi tujuan pengguna.

Itulah yang membuat login ke aplikasi kedua tidak terlihat oleh pengguna. Aplikasi tersebut
mengarahkan pengguna ke Zed Auth, Zed Auth mengenali session yang sudah ada, lalu pengguna
kembali dalam keadaan terautentikasi tanpa melihat formulir login. Tidak ada informasi yang
dibagikan antara kedua aplikasi. Keduanya hanya meminta autentikasi kepada otoritas yang sama.

Session disimpan di PostgreSQL, dengan Redis di depannya sebagai cache. Perbedaan ini penting
saat terjadi masalah: jika cache hilang, session tetap ada. Pencabutan session menulis ke
database, sehingga session yang sudah dicabut tidak dapat muncul kembali dari cache yang belum
mengetahui pencabutan tersebut.

## Token {#the-tokens}

Aplikasi menerima hingga tiga token. Mencampuradukkan kegunaannya adalah kesalahan integrasi
yang paling umum.

**ID token** menyatakan identitas pengguna. Token ini dibaca oleh aplikasi Anda: subject, email,
dan waktu autentikasi. Verifikasi signature, issuer, audience, dan waktu kedaluwarsanya, lalu
gunakan claim-nya. Jangan pernah mengirimnya ke API sebagai kredensial. Token ini diterbitkan
untuk Anda, berisi informasi tentang pengguna, dan bukan bukti bagi pihak ketiga.

**Access token** dikirim ke API. Token ini mewakili izin yang diberikan kepada aplikasi Anda
untuk bertindak atas nama pengguna. Masa berlakunya sengaja singkat: token yang bocor cepat
berhenti berfungsi, dan itulah satu-satunya mitigasi yang tidak bergantung pada deteksi kebocoran.

**Refresh token** digunakan untuk memperoleh access token baru ketika token lama kedaluwarsa,
tanpa meminta pengguna login lagi. Masa berlakunya panjang, sehingga refresh token menjadi
hal paling berharga yang dapat dicuri penyerang. Karena itu, token ini dirotasi setiap kali
digunakan. Refresh token yang dikirim dua kali dianggap sebagai bukti pencurian dan seluruh
rangkaian token dicabut. Satu-satunya pengecualian adalah percobaan ulang dalam 30 detik ketika
token penggantinya belum pernah digunakan, seperti yang terjadi jika respons hilang. Client
yang menjalankan refresh dari dua tempat sekaligus dapat memicu kondisi ini, jadi baca
[rotasi refresh token](/docs/guides/refresh-token-rotation) sebelum membuatnya.

## Penandatanganan dan verifikasi {#signing-and-verification}

Token ditandatangani dengan key asimetris. Zed Auth menyimpan private key; public key diterbitkan
di endpoint JWKS yang diambil aplikasi Anda.

Dampak yang perlu diketahui: **verifikasi tidak memerlukan pemanggilan ke Zed Auth.** API Anda
memvalidasi token secara lokal menggunakan public key yang tersimpan di cache. Jadi, pemeriksaan
otorisasi tidak bergantung pada keterjangkauan Zed Auth saat itu.

Key dirotasi sesuai jadwal, dengan jendela tumpang tindih saat key lama dan baru sama-sama
diterbitkan. Tanpa jendela ini, setiap token yang ditandatangani dengan key sebelumnya akan
langsung tidak valid saat key berubah, sehingga semua pengguna keluar sekaligus.

## Logout {#logging-out}

Mengakhiri session aplikasi dan mengakhiri session Zed Auth adalah dua tindakan berbeda.
Mencampuradukkannya dapat mengejutkan pengguna dalam kedua arah.

Menghapus cookie aplikasi Anda akan mengeluarkan pengguna dari aplikasi tersebut. Session
Zed Auth mereka tidak berubah, sehingga saat kembali mereka langsung login lagi.

Mengakhiri session Zed Auth berarti aplikasi berikutnya yang meminta autentikasi akan
mengharuskan login baru. Lihat [Akhiri session](/docs/api-reference/logout) untuk RP-Initiated
Logout. Access token yang sudah ada di tempat lain tetap berlaku sampai kedaluwarsa. Itulah
alasan masa berlakunya singkat, dan alasan "logout dari semua tempat" yang benar memerlukan
pencabutan session, bukan sekadar menghapus cookie.

Pencabutan session tersedia dan dapat dilakukan sendiri. Pengguna dapat melihat semua tempat
mereka login di bagian **Akun Anda** pada [console](/docs/console), beserta perangkat dan, jika
diketahui, perkiraan lokasinya. Mereka dapat mencabut salah satu session atau semua session
kecuali yang sedang digunakan. Administrator juga dapat melakukannya untuk seorang anggota.
Pencabutan session turut mencabut refresh token yang diterbitkan melalui session tersebut,
sehingga aplikasi yang menyimpan salah satunya akan mengetahuinya saat melakukan refresh
berikutnya. Mengubah password juga mengeluarkan pengguna dari semua session lainnya dengan cara
yang sama.
