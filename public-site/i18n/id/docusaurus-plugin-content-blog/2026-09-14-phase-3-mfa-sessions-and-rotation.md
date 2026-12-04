---
slug: phase-3-mfa-sessions-and-rotation
title: "Phase 3: verifikasi dua langkah, session yang dapat Anda lihat, dan refresh token yang dirotasi"
authors: [zed]
tags: [release]
date: 2026-09-14
---

Password yang dicuri tidak lagi cukup untuk masuk, refresh token yang dicuri berhenti
berfungsi begitu digunakan dua kali, dan siapa pun dapat melihat tempat mereka sedang
sign in lalu mengakhirinya.

Empat panduan baru menyertai rilis ini. Dua panduan ditujukan bagi integrator dan
membahas dua hal yang dapat membuat integrasi bermasalah seolah-olah layananlah
penyebabnya:
[rotasi refresh token](/docs/guides/refresh-token-rotation) dan
[step-up dengan `amr`](/docs/guides/step-up-with-amr).

<!-- truncate -->

### Ditambahkan {#added}

- **Verifikasi dua langkah dengan aplikasi autentikator.** Kode TOTP standar enam
  digit. Faktor baru diaktifkan setelah kode membuktikan bahwa aplikasi dan layanan
  memiliki konfigurasi yang sama. Tebakan yang salah memperlambat proses, bukan
  mengunci akun: lima kali per challenge dan sepuluh kali per pengguna dalam lima
  belas menit.
- **Passkey dan security key** (WebAuthn), sebagai langkah kedua setelah password.
  Pendaftaran dilakukan di halaman Zed Auth karena passkey terikat pada situs tempat
  passkey itu dibuat.
- **Recovery code.** Ada sepuluh kode yang hanya ditampilkan sekali, masing-masing
  hanya dapat digunakan sekali, dan tetap diterima dengan variasi cara pengetikan.
  Sign-in dengan salah satunya dicatat sebagai multi-factor, tetapi bukan sebagai
  `otp`. Pengguna kehilangan perangkatnya, jadi pemeriksaan yang meminta `otp`
  seharusnya tidak terpenuhi.
- **`amr` yang menyatakan keadaan sebenarnya.** ID token mencantumkan metode yang
  benar-benar digunakan saat sign-in (`pwd`, `otp`, `hwk`, dan `mfa` jika lebih dari
  satu jenis digunakan), bukan metode yang sekadar terdaftar. Bersama `auth_time` dan
  `prompt=login`, informasi ini cukup bagi aplikasi untuk meminta sign-in terbaru
  yang lebih kuat sebelum tindakan sensitif.
- **Rotasi refresh token dengan deteksi penggunaan ulang.** Setiap refresh
  mengembalikan token baru. Jika token yang sudah tidak berlaku diajukan lagi, seluruh
  keluarganya dicabut, kejadian itu diaudit, dan peringatan dibuat. Pengecualiannya
  adalah retry dalam 30 detik ketika token penggantinya belum pernah digunakan, yang
  sesuai dengan kondisi ketika respons hilang. Masa berlaku keluarga token berakhir
  90 hari setelah sign-in, seberapa sering pun token di-refresh.
- **Organisasi dapat mewajibkan faktor kedua.** Anggota yang belum memilikinya mendapat
  waktu 14 hari, lalu diminta menyiapkan faktor tersebut saat sign-in sebelum session
  dibuat. Administrator dapat melihat jumlah anggota terdampak sebelum
  mengaktifkannya. Layanan mencatat kapan kewajiban itu diaktifkan agar tenggat tidak
  dapat dimundurkan.
- **Session yang dapat Anda lihat dan akhiri.** Anda dapat melihat semua tempat Anda
  sedang sign in, beserta perangkat dan aktivitas terakhir. Cabut satu session atau
  semua session kecuali yang ini. Administrator dapat melakukan hal yang sama untuk
  anggota. Pencabutan session juga mencabut refresh token-nya.
- **Akun Anda**, satu-satunya layar console yang dirancang untuk ponsel: perubahan
  password, faktor kedua, recovery code, dan session, tersedia bagi setiap pengguna,
  bukan hanya administrator. Mengubah password akan mengeluarkan Anda dari session
  lainnya.
- **Deteksi anomali sign-in.** Sign-in dari perangkat baru atau lokasi yang jaraknya
  tidak masuk akal dicatat dan dihitung. Deploy dapat mengirim pemberitahuan email
  dengan tautan **Ini bukan saya** yang mengeluarkan akun dari semua session dan
  memulai reset password.

### Diperbaiki {#fixed}

- **Pemeriksaan password yang pernah bocor tidak memeriksa apa pun.** Pencarian dalam
  kumpulan data tersedia, tetapi tidak pernah dipanggil pada alur mana pun yang
  menetapkan password. Kini semua alur tersebut menggunakan satu validator, dan test
  akan gagal jika ada alur baru yang tidak menggunakannya.
- **Passkey tidak pernah diminta saat sign-in.** Pengguna yang hanya memiliki passkey
  sebagai faktor dapat sign in hanya dengan password. Kini kedua jenis faktor
  menjalani challenge, dan test melakukan sign-in dengan masing-masing jenis.
- **Faktor kedua yang diwajibkan dapat terus-menerus tidak ditegakkan.** Organisasi
  yang dibuat dengan kewajiban aktif, atau mengaktifkannya selama Phase 2 saat console
  menyebutnya "belum ditegakkan", tidak memiliki tanggal mulai masa tenggang. Tanggal
  mulai yang tidak ada dianggap berarti masa tenggang masih berlangsung, selamanya.
  Kini tanggal dicatat saat pembuatan, dan migrasi mencatatnya untuk organisasi yang
  sudah ada dengan memulai hitungan 14 hari saat upgrade.
- **Console menyatakan bahwa kewajiban itu tidak melakukan apa pun.** Layar Policies
  masih memakai label Phase 2, "Pengaturan ini tidak mengubah apa pun saat ini",
  setelah penegakan dirilis. Administrator yang diberi tahu bahwa sebuah toggle tidak
  berfungsi tidak punya alasan untuk memperingatkan siapa pun sebelum
  mengaktifkannya. Sekarang layar menjelaskan fungsi pengaturan dan jumlah anggota
  yang terdampak. Navigasi juga berhenti menandai empat layar yang berfungsi sebagai
  "hadir di phase 1".
- **Anggota dalam masa tenggang tidak pernah diberi tahu.** Peringatan sudah ada,
  tetapi tidak pernah ditampilkan. Kini **Akun Anda** menunjukkan tenggatnya.

### Tidak termasuk dalam rilis ini {#not-in-this-release}

Sign-in dengan Google, Microsoft, atau provider sosial lain direncanakan untuk Phase 4,
bersama SAML dan Project Grants. Passkey adalah langkah kedua, bukan pengganti
password, dan tidak dapat disiapkan melalui langkah pendaftaran wajib. Anda tidak
dapat meminta faktor tertentu dengan `acr_values`: pengguna memilih faktornya, lalu
aplikasi Anda memeriksa `amr`.

*Diperbarui 2026-09-15:* Phase 3 sudah berjalan di deploy live, dan pemeriksaan
penerimaannya, yaitu mendaftarkan faktor, sign-in dengan faktor tersebut, memulihkan
akses setelah perangkat hilang, menggunakan ulang refresh token yang sudah dirotasi,
serta mencabut session, telah dijalankan terhadap deploy itu. Pengujian tersebut juga
menemukan satu hal lain yang perlu dijelaskan: **deploy tanpa faktor kedua yang
dikonfigurasi tidak dapat membuat siapa pun sign in**, sejak build Phase 3 pertama
yang meminta faktor hingga perbaikan dalam rilis ini. Setiap lingkungan test memiliki
key faktor yang dikonfigurasi, jadi masalah ini tidak terdeteksi.
