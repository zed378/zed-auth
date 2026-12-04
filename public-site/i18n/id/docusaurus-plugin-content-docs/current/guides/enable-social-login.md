---
id: enable-social-login
title: Aktifkan social login - Phase 4 (sedang dikembangkan)
description: Siapkan login Google, Microsoft, atau GitHub sambil mempertahankan identitas akun yang sudah ada.
sidebar_position: 12
---

# Aktifkan social login - Phase 4 (sedang dikembangkan) {#enable-social-login--phase-4-in-development}

Integrasi provider untuk Google (OIDC), Microsoft (OIDC), dan GitHub (OAuth) sudah
diimplementasikan tetapi belum menyelesaikan acceptance. Konfigurasi provider dilakukan
di sisi server; setiap organisasi mengatur secara terpisah provider mana yang boleh
digunakan anggotanya.

:::caution[Penautan akun belum tersedia]

Login sosial mencari identitas provider yang sudah ditautkan ke pengguna lokal. Acceptance
provider dan alur autentikasi untuk menautkan atau melepas tautan masih dalam
pengembangan. Jangan aktifkan login provider untuk pengguna atau membuat tautan identitas
secara manual di database. Halaman ini mencatat pemeriksaan rollout setelah kedua tahap
persetujuan selesai.

:::

## Siapkan kredensial provider Phase 4 {#prepare-phase-4-provider-credentials}

Daftarkan layanan ke setiap provider dan allowlist URL callback persis seperti yang
ditampilkan oleh deploy Anda. Konfigurasikan client ID dan referensi secret menggunakan
runbook deploy. Simpan secret provider di secret manager, bukan di source control, log
environment, atau bundel browser.

Konfigurasikan hanya provider yang ingin Anda tawarkan. ID token Google dan Microsoft
diverifikasi menggunakan signing key, issuer, audience, masa berlaku, dan nonce provider.
Subject akun GitHub yang stabil digunakan untuk pencarian identitas; alamat emailnya
tidak digunakan.

## Wajibkan email terverifikasi di Phase 4 {#require-a-verified-email-in-phase-4}

Provider harus menyatakan bahwa alamat email yang dikembalikan sudah terverifikasi
sebelum alamat itu dianggap terverifikasi dalam alur login. Orang lain dapat mengklaim
alamat yang belum terverifikasi di provider. Menerimanya sebagai bukti identitas dapat
membuat orang tersebut menyamar sebagai pengguna lokal.

Email terverifikasi bukan key untuk menautkan akun. Penautan mengharuskan pengguna login
ke akun Zed Auth yang sudah ada lalu menghubungkan provider secara eksplisit. Login
selanjutnya mencocokkan identifier subject provider yang stabil, meskipun provider
mengubah alamat emailnya di kemudian hari.

## Batasi provider Phase 4 per organisasi {#restrict-phase-4-providers-by-organization}

Administrator sebaiknya hanya mengaktifkan metode yang sudah ditinjau oleh organisasi
dalam kebijakan metode login. Halaman login yang di-host menampilkan tombol provider
yang diizinkan dan telah dikonfigurasi. Callback memeriksa kebijakan sekali lagi,
sehingga URL callback langsung tidak dapat melewati provider yang dinonaktifkan.

## Verifikasi rollout Phase 4 {#verify-the-phase-4-rollout}

Setelah alur penautan tersedia, lakukan pengujian dengan organisasi nonproduksi dan akun
uji yang sudah ada:

1. Tautkan provider saat login ke akun yang sudah ada.
2. Keluar, lalu mulai login dari halaman login yang di-host.
3. Pastikan session menjadi milik pengguna lokal yang ditautkan dan mencatat provider
   sebagai metode autentikasi.
4. Nonaktifkan provider dalam kebijakan organisasi dan pastikan login ditolak, termasuk
   saat callback dibuka secara langsung.
5. Uji email yang belum terverifikasi, email provider yang berubah, callback yang
   digunakan kembali, dan gangguan provider. Kegagalan tidak boleh membuat atau menautkan
   akun lokal.

Identitas provider yang belum ditautkan akan ditolak dengan error umum yang dapat dicoba
kembali. Zed Auth tidak membuat pengguna secara otomatis atau menautkan akun hanya karena
alamat emailnya cocok. Lihat [referensi API login yang di-host](/docs/api-reference) yang
dibuat otomatis untuk route start dan callback.
