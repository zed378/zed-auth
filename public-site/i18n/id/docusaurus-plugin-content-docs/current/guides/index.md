---
id: guides-index
title: Panduan
description: Panduan praktis berbasis tugas untuk Zed Auth.
sidebar_position: 1
---

# Panduan {#guides}

Panduan praktis berbasis tugas: "menyiapkan SSO untuk aplikasi Anda", "mewajibkan
login yang lebih kuat untuk tindakan sensitif", "mewajibkan verifikasi dua langkah
untuk semua orang".

:::note[Mulai dari quickstart]

Menyiapkan SSO untuk aplikasi, yaitu panduan pertama yang biasanya dicari, dibahas
secara menyeluruh di [quickstart](/docs/quickstart), termasuk penjelasan parameter
terkait keamanan pada bagian tempat parameter itu digunakan.

Panduan menjelaskan rangkaian pemanggilan API yang nyata. Kemampuan yang masih
dalam pengembangan dicantumkan pada halamannya agar administrator tidak mengira
rencana peluncuran sebagai alur kerja yang sudah didukung.

:::

## Tersedia - termasuk panduan delegasi dan SAML Fase 4 {#available--phase-4-delegation-and-saml-guides-included}

Panduan Project Grant menjelaskan perilaku Fase 4 dan diberi label demikian pada
judulnya.

### Mengintegrasikan aplikasi {#integrating-an-application}

| Panduan | Lokasi |
|---|---|
| Menyiapkan SSO untuk aplikasi Anda | [Quickstart](/docs/quickstart) |
| Memvalidasi klaim role di layanan Anda | [Validasi klaim role](/docs/guides/validate-role-claims) |
| Menggunakan `/v1/authz/check` untuk keputusan real-time | [Pemeriksaan otorisasi](/docs/guides/authorization-checks) |
| Mewajibkan login yang lebih kuat untuk tindakan sensitif | [Step-up dengan `amr`](/docs/guides/step-up-with-amr) |
| Menangani rotasi refresh token dengan benar | [Rotasi refresh token](/docs/guides/refresh-token-rotation) |

### Mengelola organisasi - delegasi Fase 4 {#administering-an-organization--phase-4-delegation}

| Panduan | Lokasi |
|---|---|
| Menentukan role dan menetapkannya | [Menentukan role](/docs/guides/define-roles) |
| Mengundang pengguna, memeriksa pengiriman email, serta menonaktifkan atau mengaktifkan kembali akun | [Mengelola pengguna](/docs/guides/manage-users) |
| Mewajibkan verifikasi dua langkah | [Mewajibkan MFA](/docs/guides/require-mfa) |
| Membuat Project Grant | [Membuat Project Grant](/docs/guides/create-project-grant) |
| Menetapkan role yang didelegasikan sebagai organisasi penerima | [Menetapkan role yang didelegasikan](/docs/guides/assign-delegated-roles) |
| Menyiapkan SAML untuk aplikasi lama | [Menyiapkan SAML](/docs/guides/setup-saml) |

### Untuk orang yang login {#for-the-people-signing-in}

| Panduan | Lokasi |
|---|---|
| Menyiapkan verifikasi dua langkah dan memulihkan akses jika perangkat hilang | [Verifikasi dua langkah](/docs/guides/two-step-verification) |

## Dalam pengembangan - login sosial dan webhook Fase 4 {#in-development--phase-4-social-sign-in-and-webhooks}

| Panduan | Status |
|---|---|
| Mengaktifkan login sosial | [Mengaktifkan login sosial](/docs/guides/enable-social-login) - login melalui penyedia sudah tersedia, tetapi penautan akun yang sudah terautentikasi masih dalam pengembangan; jangan aktifkan untuk pengguna dahulu. |
| Mengonsumsi webhook | [Mengonsumsi webhook](/docs/guides/consume-webhooks) - pengiriman dan kontrak verifikasinya belum tersedia. |

## Direncanakan {#planned}

| Panduan | Tersedia pada |
|---|---|
| Menyediakan organisasi dari CI | Memerlukan jalur bootstrap di `PG-26` |
| Merotasi signing key tanpa downtime | Rotasi saat ini dapat dilakukan melalui operator tool; prosedurnya ada di [`deploy/SECRETS.md`](https://github.com/zed378/zed-auth/blob/main/deploy/SECRETS.md#rotation-runbooks). Panduan publik belum ditulis |
| Menambahkan kebijakan berbasis atribut | Fase 4b |
