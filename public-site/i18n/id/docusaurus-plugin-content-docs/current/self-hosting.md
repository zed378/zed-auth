---
id: self-hosting
slug: self-hosting
title: Hosting sendiri
---

# Panduan hosting sendiri {#self-hosting}

Panduan ini menjelaskan stack Docker Compose lokal di repositori ini. Stack ini berguna untuk pengembangan dan evaluasi. Ini bukan panduan deployment produksi.

## Layanan yang berjalan {#what-runs}

Stack ditentukan di deploy/docker-compose.yml:

| Layanan | Image atau build | Port yang dipublikasikan |
|---|---|---|
| postgres | postgres:17.2-alpine | 5432:5432 |
| redis | redis:7.4-alpine | 6379:6379 |
| mailpit | axllent/mailpit:v1.21 | 1025:1025 untuk SMTP; 8025:8025 untuk antarmuka web |
| authservice | Dibangun dari backend/Dockerfile dengan VERSION=local | 8080:8080 |

Postgres menyimpan data aplikasi di volume bernama postgres_data. Redis menggunakan redis_data. File signing key milik service menggunakan volume bernama auth_secrets. File Compose memublikasikan port database ke host dan mengirim email ke Mailpit, yaitu server email untuk pengujian.

Admin listener terpisah milik service secara default menggunakan 127.0.0.1:9090 dan tidak dipublikasikan oleh file Compose ini. Listener tersebut bukan listener HTTP publik.

## Persyaratan {#requirements}

Anda memerlukan Docker Engine dengan plugin Docker Compose dan GNU Make untuk menggunakan perintah di bawah. Target migrasi menjalankan Go dari modul backend, yang menetapkan Go 1.26.11. Docker perlu dapat mengambil image yang dipatok versinya dan modul Go pada penggunaan pertama. Repositori ini tidak menentukan memori minimum, penyimpanan minimum, atau sistem operasi host yang didukung.

## Menjalankan stack lokal {#start}

Jalankan Postgres, Redis, dan Mailpit terlebih dahulu. Terapkan migrasi database sebagai langkah terpisah menggunakan kredensial schema-owner lokal dari file Compose, lalu bangun dan jalankan auth service.

~~~sh
make up
AUTH_MIGRATE_DSN='postgres://auth_owner:local_dev_only@localhost:5432/auth?sslmode=disable' make migrate-up
make up-all
docker compose -f deploy/docker-compose.yml ps
~~~

Password local_dev_only dan issuer HTTP di file Compose adalah placeholder untuk pengembangan. Jangan gunakan kembali nilainya atau paparkan stack ini ke internet publik. Perintah migrasi memerlukan Go dan terhubung ke port Postgres yang dipublikasikan pada host.

Untuk menghentikan container sambil mempertahankan volume bernamanya, jalankan make down. Target clean di Makefile juga menghapus volume bernama selain menghentikan container, sehingga menghapus data database lokal dan volume secret.

## Administrator pertama {#first-administrator}

Repositori ini tidak menyediakan prosedur operator yang didukung untuk membuat organisasi dan administrator pertama. Menjalankan stack Compose tidak membuatnya. Program passwordhash adalah alat pengembang dan CI yang mencetak hash password; program ini tidak disertakan dalam runtime image dan tidak membuat akun atau organisasi. Jangan paparkan instance baru seolah-olah siap digunakan sebelum prosedur bootstrap operator tersedia dan didokumentasikan.

## Konfigurasi dan secret {#configuration-and-secrets}

File Compose menetapkan AUTH_ENV ke local, AUTH_ISSUER ke URL HTTP localhost, AUTH_HTTP_ADDR ke :8080, mengarahkan service ke container Postgres dan Redis, serta mengarahkan SMTP ke Mailpit. File tersebut juga mengaktifkan debug logging. Nilai ini hanya untuk pengembangan lokal.

Service memerlukan AUTH_ISSUER, AUTH_POSTGRES_DSN, dan AUTH_REDIS_ADDR saat runtime. Perintah migrasi menggunakan AUTH_MIGRATE_DSN terpisah untuk koneksi schema-owner. Pisahkan kredensial migrasi dari role database aplikasi.

Resolver secret mendukung referensi file: dan env:. Resolver menolak nilai secret yang kosong dan, saat pemeriksaan izin ketat aktif, menolak file secret yang dapat dibaca oleh grup atau pengguna lain. Skema Vault dan cloud secret manager yang disebut dalam kode belum diimplementasikan. Password database di Compose adalah placeholder lokal yang tersimpan di repositori, dan volume secret bernama di sana bukan sistem pengelolaan secret produksi. Sebelum penggunaan nyata, siapkan kredensial dan signing key unik di luar kontrol versi, batasi aksesnya, dan gunakan mekanisme secret deployment yang didukung service.

## TLS dan paparan jaringan {#tls}

Stack Compose ini melayani HTTP pada port 8080 dan tidak mengonfigurasi terminator TLS. AUTH_ISSUER ditetapkan ke nilai HTTP localhost. Stack ini tidak menyediakan konfigurasi reverse proxy atau TLS produksi.

Sebelum penggunaan nyata, konfigurasikan terminasi HTTPS dan pembaruan sertifikat pada infrastruktur yang Anda kelola, atur issuer ke URL issuer HTTPS publik, dan cegah akses publik langsung ke listener service. Hapus port Postgres dan Redis yang dipublikasikan ke host dan pertahankan kedua service tersebut di jaringan privat. Ganti Mailpit dengan relay SMTP sungguhan dan konfigurasikan URL aman yang didukung. Atur AUTH_ENV dan logging untuk lingkungan deployment alih-alih menyalin nilai lokal. Konfigurasikan pengaturan proxy hanya jika perilaku penerusan proxy tersebut Anda kendalikan.

## Pencadangan {#backup}

Repositori ini tidak menyediakan perintah backup atau konfigurasi penyimpanan backup yang didukung. Volume Postgres bernama tetap ada setelah make down, tetapi penyimpanan pada host yang sama bukan backup. Rencana deployment meminta backup database di failure domain terpisah dan perlindungan signing key secara terpisah; stack Compose ini tidak menerapkan prosedur tersebut.

Sebelum menyimpan data nyata, siapkan proses backup database independen dan lindungi signing key yang cocok secara terpisah. Tetapkan retensi dan kontrol akses, lalu pastikan backup dapat dibaca di lingkungan terisolasi.

## Pemulihan {#restore}

Repositori ini tidak menyediakan perintah pemulihan atau runbook pemulihan teruji yang didukung untuk stack Compose ini. Jangan menganggap pembuatan ulang container atau penyimpanan volume bernamanya sebagai rencana pemulihan. Pemulihan harus menggunakan backup database terverifikasi dan set signing key yang cocok, serta harus diuji di lingkungan terisolasi sebelum instance menangani data nyata.

## Peningkatan dan migrasi {#upgrade}

Makefile menyediakan migrasi melalui make migrate-up. Perintah tersebut membaca AUTH_MIGRATE_DSN dan terhubung sebagai role schema-owner. Migrasi tidak dijalankan otomatis saat service dimulai. Untuk checkout lokal, terapkan migrasi sebelum membangun ulang service:

~~~sh
AUTH_MIGRATE_DSN='postgres://auth_owner:local_dev_only@localhost:5432/auth?sslmode=disable' make migrate-up
make up-all
~~~

Untuk instance apa pun yang datanya perlu dipertahankan, siapkan backup dan prosedur pemulihan terverifikasi terlebih dahulu. Tinjau migrasi dan persyaratan kompatibilitas sebelum memperbarui service. Target migrasi repositori ini adalah alat bantu pengembangan lokal, bukan proses rilis atau rollback produksi yang lengkap.

## Hal yang tidak dicakup panduan ini {#not-covered}

Panduan ini tidak menyediakan profil Compose produksi, konfigurasi proxy TLS, bootstrap administrator pertama, tooling backup atau pemulihan, maupun prosedur rilis dan rollback produksi. Stack lokal memublikasikan port database, menyertakan server email pengujian, menggunakan kredensial placeholder, dan menetapkan konfigurasi pengembangan lokal. Ubah bagian tersebut dan siapkan prosedur operasional yang belum tersedia sebelum menggunakan deployment apa pun dengan pengguna atau data nyata.
