---
title: Tentang
description: Alasan Zed Auth dibuat dan prinsip yang menjadi landasannya.
---

# Tentang Zed Auth {#about-zed-auth}

Zed Auth dibuat karena infrastruktur identitas seharusnya bukan bagian tersulit saat
membangun layanan baru. Zed Auth dirancang dengan pendekatan API-first dan berdasarkan
standar, serta dapat berkembang dari satu alat internal menjadi platform multi-tenant
tanpa perlu ditulis ulang.

## Alasan proyek ini dibuat {#why-this-exists}

Tim yang membangun lebih dari satu layanan akan menghadapi masalah yang sama tiga kali:
form login untuk setiap aplikasi, tabel pengguna untuk setiap aplikasi, dan logika
permission yang terus berbeda sampai tidak ada yang dapat menjawab "siapa bisa
melakukan apa" tanpa membaca kode.

Pilihan yang biasanya ada adalah membeli produk yang mengasumsikan organisasi Anda
memiliki struktur tertentu, atau membangun sendiri lalu menyadari bahwa bagian
tersulitnya, seperti rotasi token, pencabutan session, dan mendelegasikan akses ke
organisasi partner tanpa menyerahkan kendali, adalah bagian yang terus ditunda.

## Prinsip desain {#design-principles}

Prinsip berikut benar-benar menjadi acuan implementasi, bukan sekadar aspirasi.

**Standar, bukan menciptakan protokol sendiri.** OIDC dan OAuth 2.1, bukan protokol
proprietary. Aplikasi konsumen seharusnya dapat terintegrasi menggunakan library yang
kompatibel dengan standar, bukan hanya library yang kami terbitkan.

**API-first tanpa pengecualian.** Setiap kemampuan di console manajemen tersedia
melalui REST API publik yang sama. Jika console dapat melakukan sesuatu yang tidak
dapat dilakukan API, itu adalah cacat, bukan keunggulan console.

**Server selalu menegakkan otorisasi.** API memeriksa setiap request. Menyembunyikan
kontrol di console bukan pemeriksaan otorisasi. Database juga menegakkan isolasi
lintas-tenant.

**Keputusan dicatat, termasuk keputusan yang keliru.** Rencana engineering, threat
model, dan catatan keputusan arsitektur untuk setiap pilihan penting tersedia di
repository. Beberapa catatan mendokumentasikan hal yang sudah dibangun, diketahui
keliru, lalu diubah.

## Status {#status}

Zed Auth sedang aktif dikembangkan. Kemampuan yang sudah dikirim mencakup single
sign-on dengan OIDC dan OAuth 2.1, Management API, role dan beberapa organisasi,
verifikasi dua langkah, passkey, manajemen session, rotasi refresh token, delegasi
project, serta sign-in melalui identity provider SAML. Pengguna dari organisasi
partner belum dapat sign in ke aplikasi Anda, jadi role terdelegasi belum muncul di
token. [Changelog](/changelog) mencatat rilis, dan [dokumentasi konsep](/docs/concepts/model)
menjelaskan bagian model yang sudah dibangun.

Kode sumber, rencana, dan catatan keputusan: [github.com/zed378/zed-auth](https://github.com/zed378/zed-auth).

## Hubungi kami {#get-in-touch}

Untuk pertanyaan atau rencana integrasi, lihat [kontak](/contact). Laporkan masalah
keamanan melalui kanal responsible disclosure yang tercantum di sana.
