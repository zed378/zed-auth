---
slug: phase-4-delegation-and-saml
title: "Phase 4 sejauh ini: delegasi dan interoperabilitas SAML"
authors: [zed]
tags: [release]
date: 2026-11-27
---

Organisasi kini dapat mendelegasikan project kepada partner tanpa menyerahkan
organisasi atau anggotanya. Project Grant menetapkan organisasi penerima dan subset
role project yang tidak dapat diubah; partner mengelola penetapan role untuk
anggotanya sendiri, dan layanan memeriksa subset itu pada setiap request. Organisasi
pemberi dapat mencabut grant, dan perubahan tersebut dicatat dalam riwayat audit.

Organisasi penerima dapat menemukan grant yang diberikan kepadanya, menetapkan hanya
role yang diizinkan kepada penggunanya sendiri, dan melihat saat grant berakhir.
Operasi sensitif dapat menggunakan endpoint otorisasi yang langsung mencerminkan
pencabutan; pembacaan role yang di-cache memiliki batas maksimum 30 detik.

<!-- truncate -->

### Ditambahkan {#added}

- Manajemen Project Grant di console dan API, dengan alur terpisah untuk organisasi
  pemberi dan penerima.
- Penetapan role terdelegasi, owner grant dengan cakupan terbatas, dan indikator
  sumber role di console.
- Alur identity provider SAML 2.0 untuk aplikasi lama, termasuk sign-in yang dimulai
  SP melalui binding HTTP-Redirect dan HTTP-POST.
- Pendaftaran aplikasi SAML melalui metadata yang diunggah atau konfigurasi manual,
  serta metadata IdP yang dipublikasikan dan peringatan sebelum sertifikat SP
  kedaluwarsa.
- Sertifikat penandatangan SAML yang tumpang tindih di metadata selama rotasi key,
  agar service provider dapat memercayai kedua key selama perubahan berlangsung.

Kemampuan ini lulus uji penerimaan staging masing-masing. Tinjau [panduan Project
Grant](/docs/guides/create-project-grant), [panduan sisi
penerima](/docs/guides/assign-delegated-roles), dan [panduan penyiapan
SAML](/docs/guides/setup-saml) sebelum mengonfigurasi integrasi production.

### Tidak termasuk dalam rilis ini {#not-in-this-release}

Social login masih dalam pengembangan. Callback provider hanya menerima identitas yang
sudah terhubung ke pengguna lokal, dan alur untuk menghubungkan akun yang sudah
terautentikasi belum tersedia. Pengiriman webhook juga belum tersedia. Kebijakan
berbasis atribut masih menjadi pekerjaan bersyarat Phase 4b.
