---
id: model
title: "Model objek: delegasi Fase 4"
description: "Instance, organisasi, proyek, aplikasi, dan pengguna: bagaimana Zed Auth disusun dan alasannya."
sidebar_position: 1
---

# Model objek, termasuk delegasi Fase 4 {#the-object-model--including-phase-4-delegation}

Semua hal di Zed Auth bertumpu pada enam objek. Halaman ini menjelaskan apa saja objek
tersebut dan, yang lebih penting, alasan batasannya dibuat seperti itu. Bentuknya baru
masuk akal setelah Anda memahami masalah yang diselesaikan oleh tiap pembagian.

Keenam objek, yaitu organisasi, proyek, aplikasi, pengguna, peran, dan grant, dapat dibuat
serta dikelola melalui API dan [console](/docs/console) saat ini. [Quickstart](/docs/quickstart)
menjelaskan dua di antaranya. Project Grant memperluas model grant lintas organisasi;
bagian di bawah dan [konsep delegasi](/docs/concepts/delegation) menjelaskan batas tersebut.
Lihat [Session dan token](/docs/concepts/sessions) untuk memahami cara kerja session login
dan token yang diterbitkan untuk berbagai aplikasi.

## Hierarki {#the-hierarchy}

```
Instance
└── Organization
    ├── Project
    │   ├── Application
    │   └── Role
    └── User
```

## Instance {#instance}

Deployment. Satu instance adalah satu instalasi Zed Auth, yang memiliki hal-hal yang
sebaiknya tidak berbeda antar-tenant: signing key, URL issuer, dan daftar organisasi.

Kebanyakan orang tidak perlu memikirkan instance. Instance hanya penting dalam satu
situasi: pemilik instance adalah satu-satunya role yang dapat membuat organisasi, dan
hanya operasi itu yang melintasi batas tenant.

## Organisasi {#organization}

**Batas tenant, dan garis pemisah terpenting dalam sistem.**

Organisasi dapat berupa perusahaan, departemen, atau kelompok apa pun yang mengelola
pengguna dan aksesnya sendiri. Dua organisasi dalam instance yang sama tidak dapat
melihat pengguna, proyek, atau riwayat audit milik satu sama lain.

Isolasi ini ditegakkan oleh database, bukan oleh kode yang menjalankan kueri. Setiap tabel
dalam cakupan tenant memiliki kebijakan row-level security, dan aplikasi terhubung dengan
role yang tidak dapat melewatinya. Dampak praktisnya, kueri yang lupa memfilter berdasarkan
organisasi tidak mengembalikan apa pun, alih-alih mengembalikan baris tenant lain. Jadi,
kegagalannya terlihat sebagai bug, bukan kebocoran data yang tidak disadari.

## Proyek {#project}

Unit kontrol akses, yang biasanya mewakili satu produk atau sistem.

Proyek memiliki dua hal: **aplikasi** yang melakukan autentikasi terhadapnya dan **peran**
yang memiliki arti di dalamnya. Pemisahan keduanya dari organisasi memungkinkan satu
organisasi menjalankan beberapa produk dengan izin yang benar-benar terpisah. Menjadi
administrator di satu proyek tidak memberi hak apa pun di proyek lain.

## Aplikasi {#application}

Client yang melakukan autentikasi terhadap pengguna. Aplikasi web, single-page application,
aplikasi mobile, atau layanan machine-to-machine.

Jenis aplikasi penting karena menentukan OAuth flow yang diizinkan dan perlindungan yang
wajib digunakan. Single-page application tidak dapat menyimpan secret, jadi aplikasi ini
menggunakan Authorization Code dengan PKCE tanpa client secret. Layanan backend dapat
menyimpan secret dan mungkin menggunakan Client Credentials.

Pendaftaran aplikasi juga menetapkan redirect URI-nya. URI tersebut dicocokkan secara
persis, tidak pernah berdasarkan prefix atau pola. Pencocokan redirect URI yang longgar
dapat membuat authorization code terkirim ke server milik pihak lain.

## Pengguna {#user}

Satu orang yang tergabung tepat dalam satu organisasi.

Satu orang, satu organisasi. Batasan ini disengaja dan perlu dinyatakan dengan jelas,
karena alternatifnya terlihat praktis: membiarkan pengguna tergabung dalam beberapa
organisasi lalu berpindah di antaranya. Namun, hal itu menimbulkan pertanyaan tanpa
jawaban yang baik: kebijakan password, persyaratan MFA, dan masa berlaku session organisasi
mana yang berlaku saat sebuah session mencakup dua organisasi? Pengguna di dua organisasi
sebenarnya adalah dua pengguna yang kebetulan memakai alamat email yang sama. Untuk
endpoint onboarding dan siklus hidup pengguna, lihat
[Undang pengguna dan kelola akses akun](/docs/guides/manage-users).

## Peran {#role}

Sekumpulan izin bernama yang didefinisikan dalam sebuah proyek.

Peran memiliki cakupan proyek, bukan global, sehingga `admin` di proyek penagihan dan
`admin` di proyek dukungan adalah dua peran berbeda dengan makna berbeda. Tidak ada
"administrator" umum yang dapat melakukan semuanya di mana saja, kecuali pemilik instance
yang haknya memang dibatasi.

Sudah dibangun. Peran pengguna di suatu proyek muncul di access token dalam claim yang
dinamai berdasarkan proyek tersebut. Lihat [validasi claim peran](/docs/guides/validate-role-claims)
untuk format persisnya.

## Grant pada Fase 4 {#grant--phase-4}

Tautan yang memberikan sebuah peran kepada pengguna.

**Grant langsung** memberikan pengguna sebuah peran di proyek milik organisasinya sendiri.

**Project Grant** mendelegasikan proyek ke *organisasi lain*, disertai daftar peran tertentu
yang boleh diberikan organisasi tersebut kepada penggunanya sendiri. Dengan cara ini,
organisasi mitra dapat mengelola akses timnya tanpa Anda mengelola pengguna mereka, dan
mereka tidak dapat memberikan peran yang tidak Anda delegasikan.

Batasan ini diperiksa pada setiap request, bukan hanya saat grant dibuat. Hal ini lebih
penting daripada kelihatannya: jika daftar peran yang didelegasikan dipersempit kemudian,
grant yang sudah ada harus langsung dibatasi juga. Jika tidak, pencabutan hanya berlaku di
atas kertas.

Kedua jenis grant dijelaskan lebih lanjut di [otorisasi](/docs/concepts/authorization).

Grant langsung dan Project Grant sudah dibangun. Lihat [delegasi antarorganisasi](/docs/concepts/delegation)
untuk batas kepercayaan dan [Buat Project Grant](/docs/guides/create-project-grant)
untuk alur kerja API.

## Mengapa tidak dibuat lebih sederhana {#why-not-something-simpler}

Model datar berupa "pengguna dan izin" lebih mudah dijelaskan, tetapi tidak lagi memadai
saat menghadapi kebutuhan nyata pertama: satu perusahaan, dua produk, dan administrator
yang berbeda. Hierarki ini adalah bentuk paling sederhana yang memenuhi kebutuhan itu,
ditambah kasus delegasi, tanpa perlu ditulis ulang di tengah jalan.
