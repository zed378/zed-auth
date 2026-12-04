---
id: refresh-token-rotation
title: Menangani rotasi refresh token tanpa membuat pengguna logout
description: Setiap refresh menghasilkan refresh token baru dan menonaktifkan token lama. Pelajari cara kerja deteksi penggunaan ulang, jendela percobaan ulang 30 detik, dan kesalahan client yang memicu pencabutan seluruh family.
sidebar_position: 7
---

# Menangani rotasi refresh token tanpa membuat pengguna logout {#handle-refresh-token-rotation-without-logging-your-users-out}

Setiap kali aplikasi Anda menggunakan refresh token, Zed Auth mengembalikan token
**baru** dan menonaktifkan token yang Anda kirim. Jika token yang sudah dinonaktifkan
digunakan lagi, Zed Auth menganggap token itu telah disalin, lalu mencabut semua token
turunan dari login tersebut.

Itulah perlindungannya. Namun, client yang menyimpan token dengan ceroboh atau
melakukan refresh dari dua tempat sekaligus akan membuat penggunanya logout sendiri.
Layanan melakukan tepat seperti yang dirancang. Halaman ini menjelaskan cara agar
client Anda tidak menjadi seperti itu.

## Masa berlaku {#the-lifetimes}

| Token | Masa berlaku |
|---|---|
| Access token | 10 menit |
| ID token | 5 menit |
| Refresh token | 14 hari sejak token itu diterbitkan. Setiap rotasi menerbitkan token baru dengan masa berlaku 14 hari yang dimulai kembali, tetapi tidak pernah melewati akhir family. |
| Family refresh token | 90 hari sejak login pertama. **Rotasi tidak pernah memperpanjangnya.** |

**Family** adalah semua refresh token turunan dari satu login. Setelah 90 hari, seluruh
family berhenti berfungsi, meskipun baru saja digunakan, dan pengguna harus login
kembali. Ini adalah batas yang disengaja: tanpa batas ini, client yang melakukan
refresh dengan timer dapat membuat kredensial curian tetap berlaku tanpa batas.

Refresh token juga berhenti berfungsi saat **session browser asalnya berakhir**:
pengguna logout, mencabut session itu dari **Akun Anda** di
[console](/docs/console), mengubah password (yang me-logout semua session lain), atau
administrator mencabutnya. Lihat [Session dan token](/docs/concepts/sessions) serta
referensi API [Endpoint token](/docs/api-reference/token) /
[Pencabutan token](/docs/api-reference/revoke).

Refresh token hanya diberikan jika Anda meminta `offline_access` dalam authorization
request dan aplikasi Anda didaftarkan dengan grant type `refresh_token`.

## Melakukan refresh {#a-refresh}

Lakukan autentikasi persis seperti saat menukar kode: gunakan client secret pada
header `Authorization` untuk confidential client, atau `client_id` saja untuk public
client.

```bash
curl -sS -X POST "$ISSUER/oauth/token" \
  -u "$CLIENT_ID:$CLIENT_SECRET" \
  -d grant_type=refresh_token \
  -d "refresh_token=$REFRESH_TOKEN"
```

```json
{
  "access_token": "eyJhbGciOiJSUzI1NiIsImtpZCI6…",
  "refresh_token": "q3r8V0m1k…",
  "token_type": "Bearer",
  "expires_in": 600,
  "scope": "openid offline_access"
}
```

Perhatikan dua hal:

- **Ada `refresh_token` baru.** Token yang Anda kirim kini dinonaktifkan. Simpan token
  baru sebelum melakukan hal lain.
- **Tidak ada `id_token`.** Tidak ada autentikasi baru saat ini. Jika Anda memerlukan
  `auth_time` atau `amr`, simpan nilainya dari login awal (lihat
  [step-up](/docs/guides/step-up-with-amr)).

Anda dapat mengirim `scope` yang lebih sempit daripada grant awal. Anda tidak dapat
memperluasnya.

## Cara kerja deteksi penggunaan ulang {#reuse-detection-precisely}

Jika refresh token yang sudah dirotasi digunakan lagi, salah satu dari dua hal berikut
akan terjadi.

**Token dianggap sebagai percobaan ulang** hanya jika **kedua** syarat berikut terpenuhi:

1. Token digunakan **dalam 30 detik** setelah dirotasi, **dan**
2. **Token penggantinya belum pernah digunakan.**

Dalam hal itu, Anda mendapat pasangan token baru dan token pengganti yang tidak pernah
Anda terima akan dicabut. Ini menangani kasus yang menjadi alasan adanya jendela waktu
tersebut: Anda mengirim refresh, Zed Auth merotasi token dan membalas, tetapi balasannya
tidak sampai karena koneksi terputus, proxy timeout, atau proses dihentikan saat respons
sedang dikirim. Anda masih memegang token lama, itu satu-satunya token yang Anda miliki,
dan mencoba lagi dengan token itu akan berhasil.

**Selain itu, token dianggap dicuri.** Setiap token dalam family dicabut, termasuk token
terbaru yang dipegang client sah Anda. Respons permintaan:

```json
{ "error": "invalid_grant", "error_description": "the refresh token is not valid" }
```

Responsnya sengaja sama seperti untuk token yang kedaluwarsa, dicabut, atau tidak
dikenal. Pihak yang mengirim token salinan tidak mendapat informasi apakah token itu
pernah valid. Bagi operator, peristiwa ini tidak tersembunyi: peristiwa dicatat di audit
log sebagai `token.refresh.reuse_detected`, beserta jumlah detik sejak rotasi ketika
token lama muncul kembali, dan memicu alert.

**Syarat kedua adalah hal yang paling penting.** Jendela 30 detik saja akan memberi
kesempatan 30 detik kepada siapa pun yang mencegat token, karena mereka punya alasan
untuk langsung menggunakannya. Yang membedakan percobaan ulang dari pemutaran ulang
adalah percobaan ulang terjadi *karena token baru tidak pernah diterima*. Jika token
baru sudah digunakan, berarti token itu telah diterima, dan pihak yang menggunakan
token lama adalah orang lain.

## Kesalahan yang memicu deteksi {#the-mistakes-that-trigger-it}

### Dua refresh sekaligus {#two-refreshes-at-once}

Dua tab browser, dua proses worker, atau dua pemanggilan API sama-sama mendeteksi bahwa
access token kedaluwarsa lalu melakukan refresh dengan refresh token yang sama.

- Jika permintaan kedua tiba sebelum token baru dari permintaan pertama digunakan,
  permintaan kedua dianggap sebagai percobaan ulang. Permintaan berhasil, dan **token
  baru dari permintaan pertama dicabut**. Salinan client mana pun yang menyimpan hasil
  pertama akan gagal saat melakukan refresh berikutnya.
- Jika token baru pertama sudah digunakan saat itu, permintaan kedua dianggap sebagai
  penggunaan ulang dan **seluruh family dicabut**.

Apa pun yang terjadi, seseorang akan logout. **Lakukan refresh dari tepat satu tempat
pada satu waktu.** Di browser, gunakan lock lintas tab (Web Locks API atau pemimpin
`BroadcastChannel`) sebelum melakukan refresh, lalu baca ulang token yang tersimpan
setelah lock diperoleh karena tab lain mungkin sudah melakukan refresh. Di server,
pastikan hanya ada satu refresh yang sedang berjalan untuk setiap token, dan minta
semua pemanggil menunggu hasilnya.

### Menyimpan token baru setelah menggunakannya {#storing-the-new-token-after-using-it}

Client yang mengirim permintaan dengan access token baru, lalu baru menyimpan refresh
token baru, dapat crash di antaranya. Saat dimulai kembali, client membaca refresh
token lama dan mengirim token yang penggantinya sudah digunakan. Ini dianggap sebagai
penggunaan ulang.

**Simpan refresh token baru lebih dahulu. Gunakan hal lain setelahnya.** Jika
penyimpanan gagal, anggap refresh gagal.

### Mencoba ulang terus-menerus {#retrying-forever}

Percobaan ulang dengan token lama hanya berhasil dalam 30 detik setelah rotasi dan
hanya selama token penggantinya belum digunakan. Setelah itu, mencoba lagi sama saja
dengan tindakan penyerang dan responsnya akan sama.

Jika menerima `invalid_grant`, **berhenti**. Hapus semua token yang Anda pegang untuk
pengguna itu dan minta mereka login kembali. Jangan mengulang permintaan.

### Memulihkan token dari backup atau perangkat lain {#restoring-tokens-from-a-backup-or-another-device}

Menyinkronkan refresh token ke perangkat kedua atau memulihkan penyimpanan aplikasi
dari backup akan mengedarkan kembali token lama. Saat pertama kali token digunakan,
family dicabut di semua perangkat. Refresh token hanya boleh digunakan oleh satu
instalasi client Anda.

## Rutinitas refresh yang benar {#a-refresh-routine-that-gets-it-right}

```ts
let inFlight: Promise<Tokens> | null = null;

export function refresh(): Promise<Tokens> {
  // One refresh at a time. Every caller shares the same result.
  inFlight ??= doRefresh().finally(() => {
    inFlight = null;
  });
  return inFlight;
}

async function doRefresh(): Promise<Tokens> {
  const current = await storage.read();

  for (let attempt = 0; attempt < 2; attempt++) {
    let response: Response;
    try {
      response = await postToken({ grant_type: "refresh_token", refresh_token: current.refresh });
    } catch {
      // The answer may have been lost after the service rotated. Retrying once
      // with the same token, immediately, is what the 30-second window is for.
      continue;
    }

    if (response.status === 400) {
      // invalid_grant: expired, revoked, or the family was killed. Not retryable.
      await storage.clear();
      throw new SignInRequired();
    }
    if (!response.ok) {
      // A server error. Same reasoning as a lost response: one immediate retry.
      continue;
    }

    const body = await response.json();
    // Persist before use, so a crash cannot leave the old token in storage
    // after the new one has been spent.
    await storage.write({ access: body.access_token, refresh: body.refresh_token });
    return storage.read();
  }

  throw new NetworkUnavailable();
}
```

Di browser dengan beberapa tab, lindungi `doRefresh` dengan lock lintas tab juga.
Penjaga `inFlight` di memori hanya mencakup satu tab.

## Jika pengguna Anda terus logout {#if-your-users-are-being-logged-out}

Cari peristiwa `token.refresh.reuse_detected` untuk `client_id` Anda di audit log.
`seconds_after_rotation` biasanya menunjukkan penyebabnya:

| `seconds_after_rotation` | Kemungkinan penyebab |
|---|---|
| Kurang dari satu atau dua detik | Refresh bersamaan: tab, worker, atau percobaan ulang saling mendahului |
| Detik hingga menit | Loop percobaan ulang, atau crash di antara penggunaan token dan penyimpanannya |
| Jam atau hari | Token dipulihkan dari penyimpanan, disinkronkan ke perangkat lain, atau disalin. Anggap kemungkinan ini sebagai pencurian sungguhan. |
