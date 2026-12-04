---
id: console-index
title: Menggunakan console
description: Cara menggunakan console manajemen Zed Auth.
sidebar_position: 1
---

# Menggunakan console {#using-the-console}

Console manajemen mengelola project, aplikasi, pengguna, role, grant, dan kebijakan
akses organisasi melalui Management API publik.

:::note[Apa yang tersedia saat ini]

Console mencakup layar autentikasi dan administrasi inti, ditambah fitur **Phase 4**:
**Project Grants**, **Granted Projects**, serta pendaftaran dan pengaturan aplikasi
SAML.
**Akun Anda** tersedia bagi setiap pengguna yang sudah sign in.

Social sign-in dan webhook masih dalam pengembangan. Kebijakan berbasis atribut belum
tersedia. Branding organisasi, verifikasi kepemilikan domain, kebijakan di seluruh
instance, dan audit log instance belum memiliki layar console yang berfungsi.

:::

## Apa itu console {#what-the-console-is}

Console adalah client OIDC biasa. Console melakukan login melalui alur Authorization
Code + PKCE yang juga digunakan aplikasi lain, lalu memanggil REST API publik yang sama.
Tidak ada antarmuka privat di baliknya.

Ini adalah batasan yang disengaja, bukan detail implementasi. Artinya:

- **Apa pun yang dapat Anda lakukan di console, dapat Anda otomatisasi.** Tidak ada
  kemampuan yang hanya bisa diakses dengan mengeklik.
- **Kontrol mengikuti role administratif Anda.** API memeriksa otorisasi pada setiap
  request, termasuk request yang dibuat di luar console. Tombol yang tersembunyi hanya
  membantu navigasi, bukan mengendalikan akses.
- **Tim menggunakan alur login yang dikirimkannya.** Jika alur OIDC rusak, orang yang
  dapat memperbaikinya akan menjadi yang pertama mengetahuinya.

## Pilih organisasi terlebih dahulu {#choose-the-organization-first}

Organisasi yang ditampilkan di header menjadi konteks untuk layar saat ini. Jika Anda
mengelola lebih dari satu organisasi, gunakan pemilih sebelum membuka atau mengubah
resource. Console memuat ulang data yang cakupannya mengikuti organisasi saat konteks
itu berubah.

Sebagian besar layar administrasi memerlukan administrator organisasi, owner, atau
instance owner. **Policies** dan **Delete project** memerlukan owner organisasi atau
instance owner. Anggota biasa dapat menggunakan **Akun Anda** tanpa akses administratif.

Layar administrasi memerlukan layar berukuran tablet atau lebih besar. **Akun Anda** juga
tersedia di ponsel.

## Layar {#screens}

| Layar | Kegunaan |
|---|---|
| Sign in | Alur Authorization Code + PKCE yang sama dengan yang digunakan aplikasi lain. Token disimpan di memori tab dan tidak pernah di `localStorage`. |
| Ringkasan organisasi | Menunjukkan dalam lima detik apakah ada hal yang perlu ditangani: pengguna aktif, project, undangan tertunda, dan aktivitas terbaru. |
| Projects | Membuat dan mencari project, membuka aplikasinya, serta menghapus project kosong dengan akses owner. |
| Applications | Mendaftarkan aplikasi OIDC atau aplikasi SAML Phase 4, membaca client ID, mengedit redirect URI OIDC, merotasi secret client confidential, dan mengedit pengaturan SAML. |
| Roles and Authorizations | Di dalam project: role yang ditetapkan beserta permission key yang dibawanya, serta pengguna yang memegang tiap role. |
| Users | Daftar pengguna, detail pengguna, dan undangan dua langkah. Detail pengguna memiliki tab **Sessions**, tempat administrator dapat melihat dan mencabut sesi anggota, serta tab **Multi-factor** yang hanya dapat dibaca kecuali untuk reset ketika seseorang kehilangan perangkat dan recovery code-nya. |
| Policies | Aturan password, masa berlaku session, metode sign-in yang diizinkan, dan apakah faktor kedua diwajibkan, termasuk jumlah anggota yang belum memilikinya sebelum Anda mengaktifkan kewajiban tersebut. Perubahan yang mengurangi akses meminta konfirmasi dan menyebutkan siapa yang terdampak. |
| Organization settings | Untuk owner organisasi: mengedit nama tampilan organisasi dan domain resolusi tenant. Branding khusus dan verifikasi domain belum tersedia. |
| Project Grants (Phase 4) | Di dalam project: membagikan role terpilih dengan organisasi lain dan mencabut delegasi tersebut. |
| Granted Projects (Phase 4) | Tampilan organisasi penerima untuk project yang dibagikan kepadanya; menetapkan role yang didelegasikan kepada anggotanya sendiri dan menghapus penetapan yang sudah berakhir. |
| Audit log | Urutan terbaru lebih dahulu, dapat difilter berdasarkan jenis event, aktor, dan rentang waktu, serta menampilkan payload setiap event sebagaimana disimpan. |
| Instance organizations | Khusus `INSTANCE_OWNER`: melihat daftar, membuat, menangguhkan, dan mengaktifkan kembali organisasi di seluruh instance. Kebijakan seluruh instance dan audit log instance belum tersedia. |
| Akun Anda | Tersedia bagi setiap pengguna yang sudah sign in, bukan hanya administrator, dan menjadi satu-satunya layar yang dirancang untuk ponsel: profil, perubahan password, faktor kedua dan recovery code, serta semua tempat Anda sedang sign in. |

## Mendaftarkan aplikasi dan merotasi secret-nya {#register-an-application-and-rotate-its-secret}

1. Buka **Projects**, pilih project, lalu buka **Applications**.
2. Pilih **Register application** dan lengkapi formulir sesuai jenis aplikasi.
   Client publik tidak menerima client secret. Untuk client confidential, simpan
   secret yang ditampilkan setelah pendaftaran di secret store deploy Anda.
3. Untuk merotasi kredensial client confidential, pilih **Rotate secret** dan baca
   konfirmasi sebelum melanjutkan. Secret sebelumnya tetap valid selama **24 jam**.
   Perbarui semua deploy yang menggunakannya sebelum masa tumpang tindih berakhir.
4. Salin secret baru dan konfirmasikan bahwa Anda sudah menyimpannya sebelum menutup
   dialog penampilannya. Secret hanya ditampilkan sekali dan tidak dapat diambil lagi.

Untuk integrasi sign-in lengkap, ikuti [quickstart](/docs/quickstart).
Pendaftaran SAML Phase 4 dan penanganan sertifikat dibahas dalam
[Menyiapkan SAML](/docs/guides/setup-saml).

Untuk mengubah pendaftaran client OIDC yang sudah ada, pilih **Edit redirect URIs**.
Masukkan satu URI persis per baris di **Redirect URIs** dan **Post-logout redirect URIs**,
lalu pilih **Save redirect URIs**. Perubahan hanya berlaku setelah disimpan; menghapus
alamat dapat menghentikan sign-in atau sign-out pada deploy yang menggunakannya.
**Undo changes** memulihkan kedua daftar ke nilai saat editor dibuka. Mengosongkan
daftar post-logout akan menghapus semua redirect post-logout yang terdaftar.
Kesalahan validasi mempertahankan draf agar Anda dapat memperbaikinya dan menyimpan
lagi.

Operasi pembaruan yang sama tersedia di
[referensi Management API](/docs/api-reference). **SAML settings** adalah editor
terpisah untuk pendaftaran SAML aplikasi.

## Menghapus project kosong {#delete-an-empty-project}

Owner organisasi atau instance owner dapat membuka menu aksi baris project lalu memilih
**Delete project**. Baca peringatan penghapusan permanen, lalu konfirmasikan.

Layanan menolak penghapusan selama aplikasi dan role masih ada. Dialog menampilkan
jumlah resource penghalang yang dikembalikan layanan dan tautan ke daftarnya.
Selesaikan resource tersebut terlebih dahulu; menghapus project bukan jalan pintas
untuk menghapus semua aplikasi dan role di dalamnya.

## Mengundang dan mengelola pengguna {#invite-and-manage-a-user}

Gunakan **Users** untuk mencari seseorang atau memulai undangan dua langkah. Periksa
hasil akhirnya untuk mengetahui apakah email undangan berhasil dikirim: membuat akun
dan mengirimkan email adalah dua hasil yang terpisah. Pemeriksaan ketersediaan email
di formulir hanya sebagai informasi; layanan menetapkan keunikan akhirnya saat Anda
mengirimkan formulir.

Buka tab **Profile** pengguna, pilih **Edit profile**, lalu gunakan **Save profile**
untuk mengirim perubahan. Membatalkan akan membiarkan profil tersimpan tetap sama.
Penonaktifan meminta konfirmasi dan mengakhiri session, refresh token, serta tautan
undangan atau reset pengguna yang masih berlaku. Aktivasi kembali melalui API
memulihkan akun, bukan session lamanya. Lihat [Mengundang pengguna dan mengelola akses
akun](/docs/guides/manage-users) untuk prosedur pemulihan pengiriman, reset, dan
aktivasi kembali.

Administrator dapat memeriksa dan mencabut session anggota melalui **Sessions**.
Tab **Multi-factor** menampilkan faktor yang terdaftar pada anggota dan menyediakan
reset administratif untuk pemulihan ketika perangkat hilang. Gunakan layar **Akun
Anda** milik sendiri untuk mendaftarkan atau menghapus faktor, mengganti recovery code,
mengubah password, dan mengelola session. Lihat [Verifikasi dua langkah](/docs/guides/two-step-verification)
untuk alur pendaftaran dan pemulihan, serta [Sessions dan token](/docs/concepts/sessions)
untuk memahami perilaku pencabutan session.

## Menetapkan role langsung dan role terdelegasi Phase 4 {#assign-direct-roles-and-phase-4-delegated-roles}

Untuk project milik organisasi Anda, gunakan **Roles** untuk menentukan role dan
permission key-nya. Di **Authorizations**, cari seseorang lalu pilih namanya untuk
memeriksa atau mengubah penetapan role langsung (lihat [Menentukan role dan
menetapkannya](/docs/guides/define-roles)). Alur ini dilakukan per orang, bukan daftar
lengkap semua orang yang memiliki akses ke project.

Gunakan tab **Project Grants** pada project untuk membagikan role terpilih kepada
partner. Partner menggunakan **Granted Projects** untuk menetapkan hanya role
terdelegasi tersebut kepada anggotanya sendiri. Badge sumber membedakan akses
terdelegasi dan menyebutkan organisasi pemberi. Delegasi yang sudah berakhir
menghilangkan kontrol penetapan, tetapi opsi pembersihan tetap tersedia.

Ikuti [konsep delegasi](/docs/concepts/delegation),
[Membuat Project Grant](/docs/guides/create-project-grant), dan
[Menetapkan role terdelegasi](/docs/guides/assign-delegated-roles) untuk memahami
batas akses, langkah di console, permission, dan pemanggilan API yang setara.

:::caution[Delegasi tidak mengaktifkan sign-in lintas organisasi]

Sign-in lintas organisasi belum tersedia. Role terdelegasi dievaluasi oleh
[`/v1/authz/check`](/docs/guides/authorization-checks), tetapi tidak muncul dalam
access token yang diterbitkan. Membuat delegasi atau menetapkan role-nya tidak
mengaktifkan sign-in pengguna partner ke aplikasi Anda.

:::

## Meninjau perubahan kebijakan akses {#review-access-policy-changes}

Owner dapat mengedit persyaratan password, masa berlaku session, metode sign-in yang
diizinkan, dan kewajiban MFA di **Policies**. Perubahan disimpan secara eksplisit.
Pengurangan akses menampilkan ringkasan dampak sebelum tindakan akhir; periksa
ringkasan itu sebelum menyimpan. Saat mewajibkan MFA, muat dahulu jumlah anggota
terdampak agar konfirmasi dapat menyebutkan berapa anggota yang belum mendaftarkan
faktor. Jika pembacaan dampak gagal, Anda dapat mencobanya lagi sambil
mempertahankan draf.

Editor kebijakan berbasis atribut tidak tersedia. Layar kebijakan yang ada mengelola
pengaturan akses organisasi; layar itu tidak membuat kebijakan Rego atau mengevaluasi
atribut resource. Lihat [Mewajibkan MFA](/docs/guides/require-mfa) untuk perilaku
kewajiban yang tersedia saat ini.
