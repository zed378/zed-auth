---
id: setup-saml
title: Menyiapkan SAML untuk aplikasi lama, Fase 4
description: Daftarkan service provider, tukar metadata, dan rotasi sertifikat dengan aman.
sidebar_position: 11
---

# Menyiapkan SAML untuk aplikasi lama, Fase 4 {#set-up-saml-for-a-legacy-application--phase-4}

Gunakan panduan ini jika aplikasi mendukung SAML 2.0 tetapi tidak dapat menggunakan OIDC. Zed Auth bertindak
sebagai identity provider (IdP); aplikasi Anda adalah service provider (SP).

## Mendaftarkan service provider pada Fase 4 {#register-the-service-provider-in-phase-4}

Di konsol, buka tab **Applications** pada project dan buat aplikasi SAML.
Anda dapat mengunggah dokumen metadata SP atau memasukkan entity ID, URL Assertion Consumer
Service (ACS), dan sertifikat penandatanganan secara manual. Anda juga memilih atribut
yang akan dirilis dan apakah request dari SP harus ditandatangani. Atribut yang dapat dirilis hanya
`email`, `username`, `display_name`, dan `role_keys`. Layanan memvalidasi XML yang diunggah sebelum menyimpan pendaftaran.
Simpan metadata SP dan detail pendaftaran agar tersedia bagi administrator yang mengonfigurasi sisi lainnya.

Jangan menebak URL ACS dari request login. Zed Auth hanya mengirim assertion ke alamat ACS
yang terdaftar dan mencocokkannya secara persis. ACS harus menggunakan HTTPS dan
binding HTTP-POST; dukungan HTTP-Redirect berlaku untuk pesan `AuthnRequest` yang masuk,
bukan untuk pengiriman assertion.

Rilis hanya atribut yang dibutuhkan SP. Nama atribut yang didukung adalah `email`,
`username`, `display_name`, dan `role_keys`; nama sembarang yang disalin dari identity provider lain akan ditolak. Jika Anda mewajibkan request bertanda tangan, daftarkan juga sertifikat
PEM X.509 milik SP: persyaratan itu akan ditolak jika diaktifkan tanpa sertifikat.

## Mengonfigurasi SP dari metadata IdP Fase 4 {#configure-the-sp-from-phase-4-idp-metadata}

Berikan URL metadata IdP instance Anda kepada administrator SP:

```text
https://auth.example.com/saml/metadata
```

Dokumen tersebut menyediakan entity ID IdP, endpoint SSO, dan sertifikat penandatanganan. Dokumen ini
mempublikasikan sertifikat yang sedang digunakan untuk menandatangani assertion dan, selama rotasi,
sertifikat berikutnya juga; sertifikat sebelumnya yang sudah dipensiunkan tidak dipublikasikan. Konfigurasikan SP agar memercayai metadata itu dan gunakan alur sign-in normal yang dimulai oleh SP, yang mengirim
`AuthnRequest` ke Zed Auth.

Sign-in yang dimulai oleh identity provider dinonaktifkan secara default. Jika SP menerima assertion tanpa permintaan, aktifkan opsi itu untuk pendaftaran ini dan mulai di
`/saml/init?entity_id=...`, setelah meninjau trade-off-nya: assertion tanpa permintaan tidak memiliki request untuk dicocokkan, sehingga service provider yang menerimanya bisa lebih rentan terhadap login CSRF.

## Menguji integrasi Fase 4 sebelum rollout {#test-the-phase-4-integration-before-rollout}

1. Mulai sign-in dari SP dan pastikan browser kembali ke URL ACS yang terdaftar.
2. Pastikan SP memvalidasi signature assertion, issuer, audience, recipient, dan
   masa berlakunya.
3. Pastikan subject menggunakan NameID persisten, bukan email. Email dapat berubah
   dan kemudian dapat diberikan kepada orang lain.
4. Uji binding HTTP-POST jika pendaftaran mewajibkan AuthnRequests bertanda tangan.
   AuthnRequests bertanda tangan melalui HTTP-Redirect akan ditolak; jika tidak, uji Redirect dan
   POST sesuai dukungan SP.
5. Pastikan rancangan logout Anda tidak bergantung pada SAML Single Logout. Zed Auth tidak
   mengiklankan atau mengimplementasikan SAML SLO; akhiri session browser Zed Auth melalui alur logout yang di-host.

## Merotasi sertifikat Fase 4 {#rotate-phase-4-certificates}

Ada dua sertifikat berbeda yang perlu direncanakan:

- **Sertifikat SP** merupakan bagian dari pendaftaran SP dan dapat digunakan untuk memverifikasi request bertanda tangan. Konsol memberi peringatan 30 hari sebelum masa berlakunya habis. Minta sertifikat pengganti kepada administrator SP sebelum itu, perbarui pendaftaran aplikasi SAML, lalu uji sign-in sebelum menghapus sertifikat lama dari sisi SP.
- **Sertifikat penandatanganan IdP** dipublikasikan di `/saml/metadata`. Selama rotasi signing key, metadata mengiklankan sertifikat penandatanganan saat ini dan berikutnya. Muat ulang metadata di SP dan verifikasi bahwa SP memercayai kedua sertifikat selama masa tumpang tindih sebelum key baru menandatangani assertion. Ikuti runbook rotasi key operator untuk prosedur pengelolaan key; jangan mengganti sertifikat dengan mengedit pendaftaran aplikasi.

Lihat [metadata SAML yang dihasilkan](/docs/api-reference/saml-metadata) dan
[referensi API lengkap](/docs/api-reference) untuk endpoint protokol,
[Menggunakan konsol](/docs/console) untuk pendaftaran aplikasi dan pengaturan SAML,
[Session dan token](/docs/concepts/sessions) untuk logout session yang di-host, dan
[konsep delegasi](/docs/concepts/delegation) untuk model Project Grant yang terpisah.
