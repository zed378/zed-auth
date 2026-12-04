---
id: step-up-with-amr
title: Mewajibkan sign-in yang lebih kuat untuk tindakan sensitif
description: Baca amr dan auth_time dari ID token untuk menentukan apakah sign-in cukup kuat dan baru, lalu minta sign-in baru jika belum.
sidebar_position: 6
---

# Mewajibkan sign-in yang lebih kuat untuk tindakan sensitif {#require-a-stronger-sign-in-for-sensitive-actions}

Session yang valid menunjukkan bahwa seseorang telah sign-in. Session itu tidak menunjukkan apakah mereka sign-in **baru-baru ini**, atau
**dengan metode selain password**. Untuk sebagian besar bagian aplikasi Anda, itu tidak masalah. Namun, untuk memindahkan
uang, mengubah tujuan pencairan, atau menghapus project, hal itu mungkin penting.

Step-up berarti memeriksa keadaan saat tindakan sensitif dilakukan, lalu mengarahkan pengguna kembali
ke alur sign-in jika hasilnya tidak memenuhi syarat. Zed Auth memberi Anda dua claim untuk diperiksa dan satu
parameter untuk mewajibkan sign-in baru.

## Dua claim {#the-two-claims}

Keduanya hanya ada di **ID token**.

| Claim | Keterangan |
|---|---|
| `auth_time` | Waktu pengguna benar-benar melakukan autentikasi, dalam detik sejak epoch. Aktivitas yang berlanjut tidak mengubah nilainya. Nilai hanya berubah jika pengguna sign-in lagi. |
| `amr` | Cara pengguna melakukan autentikasi: array terurut yang berisi metode yang **benar-benar digunakan** dalam sign-in tersebut. |

`amr` dibentuk dari tindakan pengguna, bukan dari hal yang sudah mereka siapkan. Pengguna yang memiliki aplikasi autentikator tetapi tidak diminta menggunakannya akan membawa `["pwd"]`, bukan `["mfa", "otp", "pwd"]`.

### Nilai yang dapat dimuat `amr` {#the-values-amr-can-hold}

| Nilai | Arti |
|---|---|
| `pwd` | Password digunakan. |
| `otp` | Kode dari aplikasi autentikator (TOTP) digunakan. |
| `hwk` | Passkey atau security key (WebAuthn) digunakan. |
| `mfa` | Lebih dari satu **jenis** faktor digunakan. |

Tidak ada nilai lain yang dikeluarkan. Kombinasi yang akan Anda lihat:

| Cara pengguna sign-in | `amr` |
|---|---|
| Hanya password | `["pwd"]` |
| Password, lalu aplikasi autentikator | `["mfa", "otp", "pwd"]` |
| Password, lalu passkey | `["hwk", "mfa", "pwd"]` |
| Password, lalu kode pemulihan | `["mfa", "pwd"]` |

**Kode pemulihan menambahkan `mfa` saja.** Kode itu bukan `otp`: pengguna kehilangan perangkatnya, sedangkan pemeriksaan yang meminta `otp` menanyakan apakah mereka memiliki perangkat tersebut. Jadi, sign-in dengan kode pemulihan lolos pemeriksaan `mfa` dan gagal pada pemeriksaan `otp` atau `hwk`.
Itu memang disengaja. Langkah berikutnya bagi pengguna tersebut seharusnya menyiapkan faktor lagi, bukan meloloskan pemeriksaan Anda yang paling ketat.

## Di mana pemeriksaan dilakukan {#where-the-check-belongs}

**Access token tidak membawa `amr` atau `auth_time`.** API yang menerima token bearer tidak dapat melihat cara pengguna sign-in. Pemeriksaan dilakukan di aplikasi yang menerima ID token: backend web Anda, atau client Anda di depan API.

**Refresh tidak menerbitkan ID token.** Tidak ada autentikasi saat refresh, jadi tidak ada informasi baru yang dapat dinyatakan. Simpan claim dari ID token saat sign-in (lihat
[Rotasi refresh token](/docs/guides/refresh-token-rotation) dan
[Session dan token](/docs/concepts/sessions)). Access token hasil refresh tidak membuat waktu sign-in menjadi lebih baru.

Selalu verifikasi ID token terlebih dahulu: signature terhadap JWKS, `iss`, `aud` yang sama dengan client ID Anda, `exp`, dan `nonce` jika Anda mengirimkannya. Claim pada token yang belum diverifikasi dapat berisi apa pun yang diketik seseorang.

## Contoh: menyetujui pencairan dana {#a-worked-example-approving-a-payout}

Aturannya: persetujuan pencairan dana memerlukan sign-in dalam lima menit terakhir yang menggunakan faktor kedua.

```ts
type IdClaims = { auth_time: number; amr: string[] };

const MAX_AGE_SECONDS = 5 * 60;

function strongEnoughForPayout(claims: IdClaims, nowSeconds: number): boolean {
  const recent = nowSeconds - claims.auth_time <= MAX_AGE_SECONDS;
  // `mfa`, not "anything other than pwd". It is the one value that means
  // "more than one kind of factor", including a recovery code.
  const multiFactor = claims.amr.includes("mfa");
  return recent && multiFactor;
}
```

Jika hasilnya `false`, arahkan pengguna kembali untuk sign-in, lalu kembalikan mereka ke tindakan tersebut:

```text
GET /oauth/authorize
  ?response_type=code
  &client_id=YOUR_CLIENT_ID
  &redirect_uri=https://app.example.com/callback
  &scope=openid
  &code_challenge=...&code_challenge_method=S256
  &state=...&nonce=...
  &prompt=login
  &max_age=300
```

- **`prompt=login`** membuat Zed Auth meminta kredensial meskipun sudah ada session.
  Tanpanya, session aktif akan langsung mengembalikan pengguna dengan `auth_time` lama yang sama,
  sehingga pemeriksaan Anda akan gagal terus. Session pengguna yang lain tidak diakhiri.
- **`max_age=300`** menyatakan hal yang sama dengan cara lain: session yang lebih lama dari 300 detik tidak diterima. Mengirim keduanya tidak masalah dan memperjelas maksudnya di log Anda.

Saat kode kembali, tukarkan kode itu, verifikasi ID token baru, lalu **jalankan pemeriksaan yang sama lagi**. Jangan berasumsi bahwa sign-in baru sudah memenuhi syarat.

## Batasan step-up {#what-step-up-cannot-do}

**Anda tidak dapat meminta faktor tertentu.** Zed Auth mengabaikan `acr_values`. Setelah memasukkan password, pengguna ditawari semua faktor yang sudah mereka siapkan dan memilih salah satunya. Jika aturan Anda memerlukan `hwk` dan pengguna memilih aplikasi autentikator, ID token baru akan membawa `otp` dan pemeriksaan Anda akan gagal lagi.

Tangani hal ini di antarmuka Anda sendiri agar pengguna tidak terus berputar:

- **`amr` tidak memuat `otp` atau `hwk`:** pengguna tidak memiliki faktor kedua, atau menggunakan kode pemulihan. Sign-in lagi tidak akan mengubahnya. Beri tahu mereka untuk menyiapkan faktor di **Akun Anda** pada [konsol](/docs/console) (lihat
  [Verifikasi dua langkah](/docs/guides/two-step-verification)), lalu tautkan ke halaman itu.
- **`amr` memuat jenis faktor yang salah:** jelaskan jenis faktor yang diperlukan oleh tindakan tersebut, lalu tawarkan satu kali percobaan lagi.
- **Sign-in sudah terlalu lama:** inilah kondisi yang benar-benar dapat diperbaiki dengan sign-in baru.

**Step-up hanya sekuat faktor terlemah yang didaftarkan pengguna.** Aturan yang meminta
`mfa` dapat dipenuhi dengan kode TOTP. Jika tindakan memerlukan autentikasi yang tahan phishing,
wajibkan `hwk`. Terima bahwa pengguna tanpa passkey tidak dapat melakukannya.

## Daftar periksa {#checklist}

- [ ] ID token diverifikasi sebelum claim-nya dibaca.
- [ ] Pemeriksaan menggunakan `auth_time` untuk memeriksa kebaruan, bukan waktu session Anda sendiri dimulai.
- [ ] Faktor ganda diperiksa dengan memastikan `amr` memuat `mfa` (atau `otp` / `hwk` tertentu),
      bukan dengan memeriksa bahwa "`amr` bukan `["pwd"]`".
- [ ] Request autentikasi ulang memuat `prompt=login`.
- [ ] ID token baru diperiksa lagi setelah redirect.
- [ ] Pengguna yang tidak dapat memenuhi aturan diberi tahu alasannya, bukan dikirim ke alur sign-in sekali lagi.

Lihat [Endpoint otorisasi](/docs/api-reference/authorize) untuk definisi lengkap parameter `prompt` dan
`max_age`.
