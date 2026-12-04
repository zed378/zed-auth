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

Anda memerlukan Docker Engine dengan plugin Docker Compose (termasuk dukungan --wait), GNU Make, shell POSIX, dan curl untuk menggunakan perintah di bawah. Target migrasi menjalankan Go dari modul backend, yang menetapkan Go 1.26.11. Docker perlu dapat mengambil image yang dipatok versinya dan modul Go pada penggunaan pertama. Repositori ini tidak menentukan memori minimum, penyimpanan minimum, atau sistem operasi host yang didukung.

## Menjalankan stack lokal {#start}

Dari root repositori, jalankan perintah ini dalam shell POSIX (termasuk Git Bash). Jalankan database dan Mailpit, terapkan migrasi sebagai schema owner, lalu bangun image dan buat signing key sebelum menjalankan service. Gunakan database kosong; jangan jalankan skrip seed E2E yang membuat pengguna dan organisasi pengujian.

~~~sh
# Prevent Git Bash from rewriting container paths; harmless on Linux.
export MSYS_NO_PATHCONV=1 MSYS2_ARG_CONV_EXCL='*'
docker compose -f deploy/docker-compose.yml up -d --wait postgres redis mailpit
AUTH_MIGRATE_DSN='postgres://auth_owner:local_dev_only@localhost:5432/auth?sslmode=disable' make migrate-up
docker compose -f deploy/docker-compose.yml build authservice

# The nonroot runtime user needs ownership of the signing-key directory.
docker volume create --label com.docker.compose.project=zed-auth --label com.docker.compose.volume=auth_secrets zed-auth_auth_secrets
docker run --rm -v zed-auth_auth_secrets:/s alpine:3.21 chown -R 65532:65532 /s
docker compose -f deploy/docker-compose.yml run --rm --no-deps \
  -e AUTH_MIGRATE_DSN='postgres://auth_owner:local_dev_only@postgres:5432/auth?sslmode=disable' \
  -e AUTH_SECRETS_DIR=/etc/zed-auth/secrets \
  --entrypoint /keyctl authservice generate
docker compose -f deploy/docker-compose.yml run --rm --no-deps \
  -e AUTH_MIGRATE_DSN='postgres://auth_owner:local_dev_only@postgres:5432/auth?sslmode=disable' \
  --entrypoint /keyctl authservice rotate
~~~

Pengubahan kepemilikan volume memungkinkan UID 65532 menulis private key. Generate dan rotate di sini merupakan penyiapan awal, bukan perintah untuk diulang setiap startup. Service memuat cache signing key saat startup.

Bootstrap mewajibkan MFA secara default. Sebelum menjalankan service, buat MFA seal key sepanjang 32 byte pada volume yang sama dan ekspor referensi yang diteruskan Compose ke container service dan operator. Pertahankan key saat restart agar faktor terdaftar tetap dapat dibaca. Jangan pernah mencetak atau memasukkan nilai key ke kontrol versi.

~~~sh
# Generate once and preserve the key across restarts; never print it.
docker run --rm -v zed-auth_auth_secrets:/s alpine:3.21 sh -c \
  '[ -s /s/mfa-seal-key ] || head -c 32 /dev/urandom > /s/mfa-seal-key; chown 65532:65532 /s/mfa-seal-key; chmod 400 /s/mfa-seal-key'
export AUTH_MFA_SEAL_KEY_REF='file:/etc/zed-auth/secrets/mfa-seal-key'
~~~

Untuk evaluasi lokal tanpa kewajiban MFA, lewati blok key MFA dan tambahkan `-require-mfa=false` pada perintah bootstrap di bawah. Jika kewajiban MFA aktif, bootstrap menolak AUTH_MFA_SEAL_KEY_REF kosong; service memerlukan key yang dapat diakses untuk pendaftaran faktor. Jalankan service dan tunggu hingga siap:

~~~sh
docker compose -f deploy/docker-compose.yml up -d --wait authservice
curl -fsS http://localhost:8080/readyz
docker compose -f deploy/docker-compose.yml ps
~~~

Jika key MFA dikonfigurasi setelah startup, ekspor referensinya dan ulangi perintah startup service agar container dibuat ulang dengan environment tersebut.

Password local_dev_only dan issuer HTTP di file Compose adalah placeholder pengembangan. Jangan gunakan kembali nilainya atau paparkan stack ini ke internet publik. Migrasi memerlukan Go dan menggunakan port Postgres yang dipublikasikan pada host.

Untuk menghentikan container tanpa menghapus volume bernama, jalankan make down. Target clean di Makefile juga menghapus volume bernama, sehingga menghapus data database lokal dan volume secret.

## Administrator pertama {#first-administrator}

Jalankan bootstrap-admin dengan kredensial schema owner yang hanya diteruskan ke container operator sekali pakai ini. Jangan masukkan AUTH_MIGRATE_DSN ke environment service yang berjalan. Compose menyediakan AUTH_ISSUER sebagai http://localhost:8080 dan meneruskan AUTH_MFA_SEAL_KEY_REF yang diekspor.

~~~sh
docker compose -f deploy/docker-compose.yml run --rm --no-deps \
  -e AUTH_MIGRATE_DSN='postgres://auth_owner:local_dev_only@postgres:5432/auth?sslmode=disable' \
  --entrypoint /bootstrap-admin authservice \
  -email admin@example.test -console-url http://localhost:4173 \
  -org default -display-name 'Local administrator'
~~~

Perintah ini secara atomik membuat instance (atau menggunakan satu instance kosong yang ada), organisasi, pengguna berstatus undangan tanpa password, manager role INSTANCE_OWNER dan ORG_OWNER, serta project console dengan aplikasi SPA, beserta event audit. Nama organisasi secara default adalah default jika `-org` tidak diberikan; `-display-name` opsional. Secara default, organisasi yang dibuat oleh bootstrap-admin mewajibkan pendaftaran MFA saat pertama kali masuk, tanpa masa tenggang. Opsi `-require-mfa=false` membuat organisasi tanpa kewajiban MFA. Kewajiban MFA yang diaktifkan organisasi di kemudian hari tetap memiliki masa tenggang 14 hari seperti biasa (`authn.MFAGracePeriod`).

URL console harus berupa origin HTTPS absolut, atau HTTP pada host loopback untuk penggunaan lokal. URL tidak boleh berisi informasi pengguna, path selain /, query, fragmen, atau wildcard; garis miring terakhir dihapus. AUTH_ISSUER wajib diisi dan mengikuti aturan skema yang sama. SPA mendaftarkan redirect /auth/callback dan /auth/silent, URL pascalogout dengan dan tanpa garis miring terakhir, origin console, serta grant authorization_code dan refresh_token. Gunakan localhost secara konsisten tanpa mencampurnya dengan 127.0.0.1.

Perintah mencetak id entitas, client id console, waktu kedaluwarsa, dan tautan sekali pakai pada path /password/set milik AUTH_ISSUER. Buka tautan dan pilih password. Tautan kedaluwarsa dalam **satu jam** dan hanya dapat digunakan sekali. Tautan dicetak sekali ke stdout, tidak dikirim lewat email; hanya hash-nya yang disimpan. Perlakukan tautan sebagai kredensial dan jangan simpan dalam log atau kontrol versi. Tidak ada input password melalui flag maupun environment. Jika tautan kedaluwarsa atau hilang sebelum password ditetapkan, terbitkan pengganti:

~~~sh
docker compose -f deploy/docker-compose.yml run --rm --no-deps \
  -e AUTH_MIGRATE_DSN='postgres://auth_owner:local_dev_only@postgres:5432/auth?sslmode=disable' \
  --entrypoint /bootstrap-admin authservice \
  -reissue-link -email admin@example.test
~~~

Penerbitan ulang menonaktifkan token undangan yang belum digunakan dan hanya berlaku bagi INSTANCE_OWNER yang belum pernah menetapkan password. Perintah ini tidak dapat mereset password administrator yang sudah ditetapkan atau memulihkan faktor MFA yang hilang. Jika Anda kehilangan autentikator dan seluruh recovery code, bootstrap-admin tidak dapat memulihkan akses ke akun Anda.

Bootstrap hanya bekerja pada database kosong: perintah menolak jika sudah ada pengguna, organisasi, atau manager role, jika ada lebih dari satu instance, atau jika koneksi menggunakan runtime role alih-alih pemilik tabel. Tidak ada opsi force; perintah tidak dapat menambahkan administrator kedua ke deployment yang sudah digunakan. Terapkan migrasi terlebih dahulu. Masih **belum ada API untuk mengelola manager role**; bootstrap tidak menambahkannya.

Setelah menetapkan password, bangun console menggunakan client id yang dicetak (pengenal publik, bukan secret). Diperlukan Node.js 22 atau lebih baru dan npm. Variabel Vite ditanamkan dalam bundle; perubahan nilainya memerlukan build ulang.

~~~sh
cd console
npm ci
# Replace this placeholder with the console client id printed by bootstrap-admin.
CONSOLE_CLIENT_ID='REPLACE_WITH_PRINTED_CLIENT_ID'
VITE_AUTH_ISSUER='http://localhost:8080' \
VITE_AUTH_CLIENT_ID="$CONSOLE_CLIENT_ID" \
VITE_API_BASE_URL='http://localhost:8080' npm run build
npm run preview -- --host localhost --port 4173 --strictPort
~~~

Buka http://localhost:4173 lalu masuk menggunakan email dan password yang baru ditetapkan. Jika kewajiban MFA organisasi default tetap aktif, selesaikan pendaftaran MFA pada halaman autentikasi sebelum proses masuk selesai: daftarkan autentikator, konfirmasi kodenya, dan simpan recovery code dengan aman. Console harus menggunakan origin yang sama dengan nilai `-console-url`.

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

Panduan ini tidak menyediakan profil Compose produksi, konfigurasi proxy TLS, tooling backup atau pemulihan, maupun prosedur rilis dan rollback produksi. Stack lokal memublikasikan port database, menyertakan server email pengujian, menggunakan kredensial placeholder, dan menetapkan konfigurasi pengembangan lokal. Ubah bagian tersebut dan siapkan prosedur operasional yang belum tersedia sebelum menggunakan deployment apa pun dengan pengguna atau data nyata.
