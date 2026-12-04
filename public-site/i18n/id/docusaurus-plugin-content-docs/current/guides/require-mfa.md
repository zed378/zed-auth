---
id: require-mfa
title: Mewajibkan verifikasi dua langkah untuk organisasi Anda
description: "Untuk administrator: dampak mengaktifkan kewajiban MFA, masa tenggang 14 hari, cara mengukur siapa yang terdampak lebih dahulu, dan cara mereset anggota yang terkunci dari akunnya."
sidebar_position: 8
---

# Mewajibkan verifikasi dua langkah untuk organisasi Anda {#require-two-step-verification-for-your-organization}

Halaman ini ditujukan untuk **administrator organisasi**. Anggota organisasi Anda
memiliki panduan sendiri: [menyiapkan verifikasi dua langkah](/docs/guides/two-step-verification).
Pertimbangkan untuk mengirimkan panduan tersebut kepada mereka sebelum Anda mulai.

## Dampak pengaturan ini {#what-the-setting-does}

Jika `mfa_required` aktif, semua orang yang login melalui organisasi Anda memerlukan
faktor kedua. Dampaknya bergantung pada kondisi masing-masing:

| Anggota | Yang terjadi saat login |
|---|---|
| Sudah memiliki aplikasi authenticator atau passkey | Tidak ada perubahan. Mereka diminta menggunakannya, seperti sebelumnya. |
| Belum memiliki faktor, **selama masa tenggang** | Mereka login seperti biasa. **Akun Anda** di console menampilkan tenggatnya. |
| Belum memiliki faktor, **setelah masa tenggang** | Setelah memasukkan password, mereka diarahkan untuk menyiapkan aplikasi authenticator dan mendapat kode pemulihan pada langkah yang sama. **Session belum dibuat sampai mereka selesai**, jadi tidak ada langkah yang dapat dilewati. |

Mengaktifkannya tidak membuat **siapa pun** logout. Pengaturan berlaku saat setiap
orang login berikutnya.

Selama kewajiban ini aktif, anggota **tidak dapat menghapus satu-satunya faktor
miliknya**. Mereka dapat menambahkan faktor baru terlebih dahulu, lalu menghapus yang
lama.

Service account yang menggunakan `client_credentials` tidak terdampak: tidak ada
pengguna yang perlu diminta faktor kedua.

:::note[Langkah wajib hanya menyediakan aplikasi authenticator]

Passkey tidak dapat didaftarkan pada langkah tersebut. Orang yang ingin menggunakan
passkey dapat menambahkannya dari **Akun Anda**, sebelum atau sesudahnya.

:::

## Masa tenggang {#the-grace-period}

**Empat belas hari**, dihitung sejak kewajiban diaktifkan.

- **Layanan mencatat waktu tersebut.** Anda tidak dapat mengaturnya. Permintaan yang
  mencoba mengirim `mfa_required_since` akan ditolak, jadi tidak ada yang dapat
  memundurkan tenggat untuk langsung mengunci rekan kerja.
- **Menyimpan pengaturan lain tidak memulai ulang masa tenggang.** Hanya perubahan dari
  nonaktif menjadi aktif yang memulainya.
- **Menonaktifkan lalu mengaktifkannya kembali tidak memberi tambahan waktu.** Waktu
  mulai awal tetap digunakan.

Masa tenggang mencegah pengaktifan kewajiban ini langsung mengunci anggota. Tanpanya,
setiap anggota yang belum memiliki faktor akan terkunci begitu Anda menyimpan
pengaturan, dan cara tercepat mengatasi antrean permintaan bantuan itu adalah
menonaktifkan perlindungan kembali.

## Sebelum mengaktifkannya: ukur siapa yang terdampak {#before-you-switch-it-on-measure-who-it-affects}

```bash
curl -sS "$API/v1/organizations/$ORG_ID/mfa-impact" \
  -H "Authorization: Bearer $TOKEN"
```

```json
{
  "members": 42,
  "without_factor": 17,
  "mfa_required": false,
  "grace_period_days": 14,
  "grace_ends_at": null
}
```

Memerlukan `ORG_ADMIN`. `without_factor` adalah jumlah anggota aktif yang tidak
memiliki faktor kedua. Mereka akan menemui langkah pendaftaran setelah masa tenggang
berakhir. Pengguna yang dinonaktifkan tidak dihitung karena tidak dapat login.

Respons hanya berisi **jumlah, tidak pernah nama**. Daftar rekan kerja yang belum
memiliki faktor kedua tidak diperlukan untuk mengambil keputusan ini, dan justru
menjadi daftar yang diinginkan orang yang memegang token administrator curian.

Jika `without_factor` mencakup banyak anggota, beri tahu mereka lebih dahulu dan
kirimkan [panduan pengguna](/docs/guides/two-step-verification).

## Mengaktifkannya {#switching-it-on}

**Di console:** **Kebijakan** → **Multi-factor** → **Wajibkan faktor kedua**, lalu
**Simpan kebijakan** (lihat [Menggunakan console](/docs/console)). Layar menampilkan
jumlah anggota yang belum memiliki faktor kedua. Anda akan diminta mengonfirmasi saat
menyimpan, dan jumlah tersebut serta lama masa tenggang akan ditampilkan.

**Melalui API:** memerlukan `ORG_OWNER`. Lihat
[Mendapatkan dampak MFA](/docs/api-reference/get-mfa-impact) dan
[Memperbarui organisasi](/docs/api-reference/update-organization).

```bash
curl -sS -X PATCH "$API/v1/organizations/$ORG_ID" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{ "settings": { "mfa_required": true } }'
```

Organisasi yang dibuat dengan `"mfa_required": true` pada pengaturannya diperlakukan
dengan cara yang sama. Masa tenggangnya dimulai saat organisasi dibuat.

Setelah itu, `mfa-impact` melaporkan tenggatnya:

```json
{
  "members": 42,
  "without_factor": 17,
  "mfa_required": true,
  "grace_period_days": 14,
  "grace_ends_at": "2026-09-28T09:30:00Z"
}
```

Periksa `without_factor` saat tenggat mendekat. Jumlahnya seharusnya berkurang.

## Yang dicatat {#what-is-recorded}

| Peristiwa | Waktu |
|---|---|
| `organization.mfa_required.enabled` | Kewajiban diaktifkan, termasuk saat organisasi dibuat. Menyertakan `grace_ends_at`. |
| `organization.mfa_required.disabled` | Kewajiban dinonaktifkan. |
| `user.mfa.enrolled` | Faktor anggota mulai dapat digunakan. |
| `user.mfa.removed` | Faktor anggota dihapus. |
| `user.mfa.recovery_used` | Anggota login menggunakan kode pemulihan. Kodenya tidak pernah dicatat. |
| `user.mfa.reset_by_admin` | Administrator mereset faktor milik anggota. |

Menonaktifkan kewajiban ini sengaja memiliki jenis peristiwa tersendiri. Pertanyaan
"Siapa yang menonaktifkan MFA, dan kapan?" muncul saat insiden, dan jawabannya
seharusnya dapat ditemukan dengan satu filter audit log, bukan dengan mencari di
payload JSON.

## Anggota tidak dapat login {#a-member-cannot-sign-in}

Sebagian besar laporan "kode saya tidak berfungsi" bukan karena perangkat hilang.
Periksa hal-hal berikut terlebih dahulu:

1. **Jam di ponsel.** Kode diterima dalam rentang 30 detik sebelum atau sesudah waktu
   saat ini. Jika jam ponsel meleset lebih jauh, kode yang benar pun ditolak. Pengaturan
   tanggal dan waktu otomatis akan memperbaikinya.
2. **Entri yang salah di aplikasi.** Seseorang yang memiliki beberapa akun mungkin
   sedang membaca kode dari akun lain.
3. **Terlalu banyak percobaan.** Setelah sepuluh kode salah dalam lima belas menit,
   semua kode, termasuk yang benar, ditolak untuk sementara. **Jangan mereset faktor
   mereka untuk mengatasi hal ini.** Jeda tersebut berfungsi sebagaimana mestinya, dan
   mereset faktor untuk orang yang sedang mencoba menebak kode akan tampak seperti
   serangan yang berhasil.

Jika perangkatnya hilang tetapi masih memiliki **kode pemulihan**, mereka tidak
memerlukan bantuan Anda: mereka login dengan salah satu kode, lalu mengganti faktor
dan kode dari **Akun Anda**.

### Mereset faktor anggota {#resetting-a-members-factors}

Lakukan hanya jika perangkat hilang **dan** mereka tidak memiliki kode pemulihan.

**Pertama, pastikan identitas orang yang Anda ajak bicara melalui jalur lain, bukan
jalur asal permintaan.** Lakukan panggilan video dengan orang yang Anda kenal atau
hubungi nomor telepon yang sudah Anda miliki untuknya. Jangan mengandalkan email dari
akun yang bersangkutan, informasi yang mungkin diketahui rekan kerja, atau alasan
terburu-buru. Jika seseorang mendesak agar reset dilakukan tanpa menunggu panggilan
balik, hal itu perlu diperhatikan. Layanan tidak dapat melakukan pemeriksaan ini untuk
Anda. **Jika Anda tidak dapat memverifikasi identitasnya, jangan lakukan reset.**

Kemudian, di console, buka pengguna, pilih tab **Multi-factor**, lalu pilih **Reset
multi-factor**. Atau gunakan API (lihat
[Menghapus verifikasi dua langkah pengguna](/docs/api-reference/reset-user-mfa)), yang
memerlukan `ORG_ADMIN`:

```bash
curl -sS -X POST "$API/v1/organizations/$ORG_ID/users/$USER_ID/mfa-reset" \
  -H "Authorization: Bearer $TOKEN"
```

Operasi ini menghapus semua faktor dan kode pemulihan anggota, lalu melaporkan
jumlahnya. Respons **tidak memberikan kredensial**: tidak ada kode, password, atau
session. Password milik anggota tetap menjadi satu-satunya cara masuk. Administrator
yang dapat membuat kredensial aktif untuk akun orang lain dapat mengambil alih akun
tersebut, dan aktivitasnya akan terlihat seperti login biasa.

Setelah reset, anggota login dengan passwordnya. Jika masa tenggang kewajiban sudah
berakhir, mereka langsung diarahkan untuk menyiapkan aplikasi authenticator baru.
Jika belum, mereka sebaiknya segera menambahkan faktor dari **Akun Anda**.

## Sebelum mengandalkannya {#before-you-rely-on-it}

- **Deployment harus dikonfigurasi untuk multi-factor.** Jika belum, **Akun Anda**
  memberi tahu anggota bahwa faktor kedua tidak tersedia dan tidak ada yang dapat
  didaftarkan. Layanan kemudian mengizinkan login alih-alih mengunci semua orang, dan
  mencatat error bahwa organisasi mewajibkan MFA tetapi layanan tidak dapat
  menerapkannya. Jika Anda menjalankan layanan, buat alert untuk baris log tersebut.
- **Kode pemulihan dihitung sebagai faktor kedua** untuk kewajiban ini. Anggota yang
  login dengan kode tersebut sudah memenuhi persyaratan. Pemeriksaan step-up di
  aplikasi mungkin tetap meminta faktor tambahan; lihat
  [mewajibkan login yang lebih kuat](/docs/guides/step-up-with-amr).
