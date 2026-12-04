---
id: docs-home
title: Dokumentasi
description: Integrasikan Zed Auth, mulai dari alur login pertama hingga mendelegasikan akses lintas organisasi.
sidebar_position: 1
slug: /
---

# Dokumentasi {#documentation}

Semua yang Anda perlukan untuk melakukan integrasi, mulai dari alur login pertama
hingga mendelegasikan akses lintas organisasi.

:::info[Status proyek]

Fase 1 dan 2 sudah dibangun: single sign-on melalui OIDC dan OAuth 2.1, Management
API, halaman login dan kata sandi yang di-host, log audit, role dan grant per proyek,
pemeriksaan otorisasi langsung, lebih dari satu organisasi, dan lainnya. [Panduan
Singkat](/docs/quickstart) sudah dijalankan dari awal hingga akhir pada deployment
yang aktif. Setiap perintah di dalamnya benar-benar sudah dijalankan.

Fase 3 juga sudah dibangun: verifikasi dua langkah dengan aplikasi autentikator dan
passkey, kode pemulihan, rotasi refresh token, pengelolaan session, serta deteksi
anomali saat login. Pemeriksaan penerimaannya sudah dijalankan pada deployment yang
aktif, dan panduannya menjelaskan perilaku kode saat ini.

Project Grants Fase 4 dan SAML sudah dibangun, dan pemeriksaan penerimaannya lulus di
staging. Social sign-in masih dalam pengembangan: sign-in melalui provider sudah
diimplementasikan tetapi belum diterima, dan penautan akun yang terautentikasi belum
tersedia. Karena itu, panduannya hanya berisi rencana rollout. Webhooks masih dalam
pengembangan, sedangkan kebijakan berbasis atribut merupakan pekerjaan Fase 4b yang
bersyarat. [Papan roadmap](https://github.com/zed378/zed-auth/blob/main/TASKS/PROGRESS.md)
menunjukkan pekerjaan yang benar-benar sedang dilakukan proyek.

:::

## Mulai di sini, termasuk delegasi Fase 4 {#start-here--including-phase-4-delegation}

**[Konsep](/docs/concepts/model)** menjelaskan model dasar Zed Auth: instance,
organisasi, proyek, aplikasi, pengguna, role, dan grant. Baca sebelum Panduan Singkat
jika Anda ingin memahami alasannya, atau baca setelahnya jika ingin langsung mencoba
agar sesuatu berfungsi.

Untuk akses lintas organisasi, baca [konsep delegasi](/docs/concepts/delegation)
sebelum membuat grant.

**[Panduan Singkat](/docs/quickstart)** adalah cara tercepat untuk menjalankan alur
login: daftarkan aplikasi, jalankan Authorization Code dengan PKCE, lalu verifikasi
token secara lokal tanpa memanggil layanan ini kembali.

**[Referensi API](/docs/api-reference)** dibuat dari spesifikasi OpenAPI, jadi tidak
mungkin mendokumentasikan endpoint yang tidak disediakan oleh layanan.

## Susunan dokumentasi ini {#how-this-documentation-is-organized}

| Bagian | Pertanyaan yang dijawab |
|---|---|
| [Konsep](/docs/concepts/model) | Apa saja komponennya dan bagaimana keterkaitannya? |
| [Panduan](/docs/guides) | Bagaimana Anda menyelesaikan tugas tertentu? |
| [Referensi API](/docs/api-reference) | Data apa yang diterima dan dikembalikan endpoint ini? |
| [Console](/docs/console) | Bagaimana Anda melakukannya melalui antarmuka pengelolaan? |

Pencarian mencakup semua bagian tersebut. Jika Anda belum tahu istilah yang digunakan
proyek ini untuk sesuatu, cari dengan istilah yang biasa Anda gunakan. Indeks mencakup
isi halaman, bukan hanya judul.
