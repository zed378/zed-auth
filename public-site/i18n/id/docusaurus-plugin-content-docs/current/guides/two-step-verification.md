---
id: two-step-verification
title: Menyiapkan verifikasi dua langkah dan kembali masuk tanpa ponsel
description: 'Untuk orang yang sign-in: menambahkan aplikasi autentikator atau passkey, menyimpan kode pemulihan, dan tindakan saat perangkat hilang.'
sidebar_position: 5
---

# Menyiapkan verifikasi dua langkah dan kembali masuk tanpa ponsel {#set-up-two-step-verification-and-get-back-in-without-your-phone}

Halaman ini ditujukan bagi **orang yang sign-in** ke aplikasi yang menggunakan Zed Auth. Jika Anda
membangun atau mengoperasikan aplikasi seperti itu, gunakan [panduan step-up](/docs/guides/step-up-with-amr) dan
[panduan administrator](/docs/guides/require-mfa).

Verifikasi dua langkah berarti password yang dicuri saja tidak cukup. Setelah memasukkan
password, Anda membuktikan bahwa Anda memiliki sesuatu yang lain: kode dari aplikasi di ponsel, atau
passkey.

## Tempat menyiapkannya {#where-to-set-it-up}

Buka **Akun Anda** di [konsol](/docs/console). Tautannya berada di bagian atas
setiap halaman setelah Anda sign-in. Akun Anda dapat dibuka dari ponsel maupun komputer,
jadi Anda dapat menyiapkan aplikasi di perangkat yang akan menjalankannya. Lihat
[Session dan token](/docs/concepts/sessions) untuk mengetahui cara kerja session sign-in dan pencabutan session di berbagai perangkat.

Bagian **Autentikasi multi-faktor** menampilkan faktor yang sudah Anda miliki dan pilihan yang dapat
ditambahkan. Jika bagian itu menyatakan bahwa faktor kedua belum tersedia, layanan yang Anda gunakan belum mengaktifkannya. Tanyakan kepada orang yang mengoperasikannya.

:::note[Mengubah cara sign-in memerlukan sign-in baru-baru ini]

Menambah atau menghapus faktor dan membuat kode pemulihan memerlukan sign-in dalam **10 menit terakhir**. Jika sign-in Anda lebih lama, halaman akan meminta Anda sign-in lagi lalu mengembalikan Anda ke halaman tersebut.
Ini bukan kesalahan: orang yang menemukan komputer Anda dalam keadaan tidak terkunci seharusnya tidak dapat
mengubah perlindungan akun Anda.

:::

## Opsi 1: aplikasi autentikator {#option-1-an-authenticator-app}

Aplikasi apa pun yang menampilkan kode enam digit yang berubah setiap 30 detik dapat digunakan. Google
Authenticator, Microsoft Authenticator, 1Password, dan Bitwarden adalah beberapa contohnya.

1. Pilih **Tambahkan aplikasi autentikator**.
2. Pindai kode QR dengan aplikasi tersebut. Jika tidak dapat memindainya, ketik key yang ditampilkan di bawah kode
   itu ke dalam aplikasi.
3. Masukkan kode enam digit yang kini ditampilkan aplikasi untuk membuktikan bahwa keduanya terhubung.

Faktor belum diaktifkan sampai langkah 3 berhasil. Jika Anda berhenti di tengah jalan,
keadaan akun Anda tetap sama seperti sebelumnya.

## Opsi 2: passkey atau security key {#option-2-a-passkey-or-security-key}

Passkey disimpan di perangkat Anda dan dibuka dengan sidik jari, wajah, PIN, atau
key hardware. Tidak ada orang yang dapat membacakannya kepada Anda lewat telepon, sehingga halaman sign-in palsu tidak dapat
membujuk Anda untuk menyerahkannya.

1. Pilih **Tambahkan passkey**. Anda akan dibawa ke halaman Zed Auth untuk mendaftarkannya. Ini
   memang disengaja: passkey terikat pada situs web tempat passkey itu dibuat.
2. Ikuti petunjuk browser Anda.
3. Anda akan kembali ke akun Anda.

Passkey di sini merupakan langkah **kedua** setelah password, bukan penggantinya.

## Kode pemulihan: jangan lewatkan bagian ini {#recovery-codes-do-not-skip-this-part}

Saat Anda menambahkan faktor dan belum memiliki kode pemulihan yang belum digunakan, Anda akan menerima **sepuluh kode pemulihan**.
Kode-kode itu hanya ditampilkan sekali. Bentuknya seperti `ABCD-EFGH-JK23-MN45` dan masing-masing hanya dapat digunakan sekali.

Kode ini membantu Anda masuk kembali jika ponsel hilang. Simpan di tempat selain ponsel:
pengelola password, atau cetak dan simpan di tempat aman.

- **Huruf besar-kecil, tanda hubung, dan spasi tidak berpengaruh** saat Anda mengetik kode. Kode tidak pernah memuat
  angka `0`, `1`, `8`, atau `9`. Jika Anda membaca `0` padahal kode berisi `O`, kode itu
  akan diterima sebagai `O`.
- **Akun Anda menampilkan jumlah kode yang tersisa** dan memberi peringatan jika jumlahnya **tiga atau kurang**.
- **Buat set baru** dari akun Anda kapan saja. Set baru menggantikan semua kode lama, baik yang sudah digunakan maupun belum.

Jika Anda menambahkan faktor lain saat masih memiliki kode yang belum digunakan, kode tersebut tetap ada dan Anda tidak diberi kode tambahan.

## Sign-in {#signing-in}

Setelah memasukkan password, Anda akan diminta menyelesaikan langkah kedua. Jika Anda memiliki aplikasi dan passkey,
Anda dapat memilih yang akan digunakan.

Kode yang ditolak biasanya disebabkan masalah waktu, bukan aplikasi yang rusak. Kode diterima dalam rentang **30 detik sebelum atau sesudah** waktu saat ini. Ponsel dengan jam yang selisihnya lebih jauh dari itu akan menghasilkan kode yang benar tetapi ditolak. Aktifkan tanggal dan waktu otomatis di ponsel, lalu coba lagi.

Setelah **sepuluh kode salah dalam lima belas menit**, semua kode akan ditolak untuk sementara, termasuk kode yang benar. Tunggu, lalu coba lagi. Akun Anda tidak dikunci dan tidak ada orang yang dapat mempercepat prosesnya.

## Ponsel Anda hilang {#you-lost-your-phone}

**Jika Anda memiliki kode pemulihan:**

1. Sign-in dengan password seperti biasa.
2. Pada langkah kedua, ketik kode yang belum digunakan di **Kode pemulihan**, lalu pilih **Gunakan kode pemulihan**.
3. Setelah masuk, buka **Akun Anda** dan:
   - **hapus faktor yang hilang**, agar ponsel yang hilang tidak dapat digunakan untuk sign-in;
   - **tambahkan faktor baru** di perangkat baru Anda;
   - **buat kode pemulihan baru**, karena Anda baru saja menggunakan satu kode;
   - di bagian **Tempat Anda sign-in**, **cabut** session pada perangkat yang hilang, atau pilih **Cabut semua session lain**.

Jika organisasi Anda mewajibkan faktor kedua, Anda tidak dapat menghapus satu-satunya faktor. Tambahkan faktor baru terlebih dahulu, lalu hapus faktor lama.

**Jika Anda tidak memiliki kode pemulihan**, Anda tidak dapat masuk kembali sendiri. Ini memang disengaja. Hubungi administrator organisasi Anda.

Administrator dapat menghapus faktor Anda agar password saja dapat digunakan lagi, lalu Anda menyiapkan faktor baru. Sebelum melakukannya, **bersiaplah untuk diminta membuktikan identitas Anda**, misalnya lewat panggilan video atau dengan menelepon nomor yang sudah mereka miliki. Mereka tidak akan mengirimkan kode atau password baru. Reset hanya menghapus faktor Anda; proses itu tidak memberi siapa pun akses selain melalui password Anda sendiri.

## Jika organisasi Anda mewajibkannya {#if-your-organization-requires-it}

Organisasi Anda dapat mewajibkan faktor kedua bagi semua orang. Jika itu diberlakukan:

- **Jika Anda sudah memilikinya**, tidak ada yang berubah.
- **Jika belum**, **Akun Anda** memberi tahu tanggal batas untuk menambahkannya. Sampai tanggal itu, Anda sign-in seperti biasa.
- **Setelah tanggal itu**, saat sign-in Anda akan langsung dibawa untuk menyiapkan aplikasi autentikator sebelum dapat melanjutkan. Kode pemulihan diberikan pada langkah yang sama.

## Sign-in yang tidak Anda lakukan {#a-sign-in-you-did-not-make}

Jika layanan mengirimkan pemberitahuan sign-in, pemberitahuan tentang sign-in yang tidak Anda kenali memiliki tautan
**Ini bukan saya**. Tautan itu mengeluarkan Anda dari semua perangkat, membuat password Anda saat ini tidak dapat digunakan, dan mengirimkan tautan untuk memilih password baru lewat email. Pengiriman pemberitahuan bergantung pada orang yang mengoperasikan layanan.

Mengubah password dari **Akun Anda** juga mengeluarkan Anda dari semua perangkat lain.
