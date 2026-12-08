---
id: validate-role-claims
title: Memvalidasi claim peran di service Anda
description: 'Baca peran dalam access token dengan benar: format claim yang tepat dan hal yang tidak aman untuk disimpulkan darinya.'
sidebar_position: 3
---

# Memvalidasi claim peran di service Anda {#validate-role-claims-in-your-service}

Service Anda menerima access token dan perlu memutuskan tindakan yang boleh dilakukan pemegangnya. Berikut cara membacanya, dan
yang lebih penting, hal yang **tidak** dapat disimpulkan dari pembacaan tersebut.

## Verifikasi token terlebih dahulu {#verify-the-token-first}

Sebelum claim apa pun layak diperiksa:

1. Signature diverifikasi terhadap key dari `/.well-known/jwks.json` (lihat
   [JSON Web Key Set](/docs/api-reference/get-jwks)), yang dipilih berdasarkan `kid` token.
2. `iss` adalah issuer Zed Auth Anda, persis.
3. `aud` memuat `client_id` **milik Anda**. Token yang diterbitkan untuk aplikasi lain bukan
   token untuk Anda, meskipun signature-nya valid.
4. `exp` belum terlewati, dan `nbf`/`iat` masuk akal.
5. `typ` di header adalah `at+jwt`. ID token juga dapat diverifikasi dan memiliki `aud` milik Anda,
   tetapi **bukan** access token. Menerimanya berarti menerima kredensial yang diberikan kepada browser untuk tujuan lain.

Semua hal ini ditangani oleh library JWT standar. Dua pemeriksaan yang biasanya dilewatkan adalah `aud` dan
`typ`, dan keduanya membedakan pemeriksaan sungguhan dari kesan bahwa pemeriksaan sudah dilakukan.

## Claim {#the-claim}

Peran berada di bawah claim yang dinamai berdasarkan project tempat token diterbitkan:

```json
"urn:authservice:iam:org:project:PROJECT_ID:roles": {
  "cashier": { "org_id": "ORG_ID" }
}
```

`PROJECT_ID` adalah ID project Anda yang disisipkan ke dalam key. Nilainya merupakan **object
dengan key peran**, bukan array, sehingga key peran duplikat akan menyatu dan tidak menghasilkan claim yang rusak.

Dalam token untuk pengguna yang memiliki dua peran:

```json
"urn:authservice:iam:org:project:65a30a19-9bc8-4773-b105-97840ac83590:roles": {
  "cashier":  { "org_id": "8f3e6b2a-1c4d-4e5f-9a0b-7c8d9e0f1a2b" },
  "auditor":  { "org_id": "8f3e6b2a-1c4d-4e5f-9a0b-7c8d9e0f1a2b" }
}
```

Untuk pengguna yang tidak memiliki peran dalam project Anda, claim tersebut berupa object kosong `{}` (atau
tidak ada jika tidak ada project). Periksa dengan hati-hati: claim yang tidak ada dan object kosong sama-sama berarti tidak ada peran.

### Alasan `org_id` ada di setiap nilai {#why-org_id-is-inside-each-value}

Hal ini tampak berlebihan ketika setiap peran dalam token berasal dari organisasi pengguna sendiri, sehingga
nilainya berulang.

Field ini ada untuk delegasi Fase 4: ketika sebuah project didelegasikan ke organisasi lain,
nama peran yang sama dapat dijangkau dari dua konteks organisasi, dan inilah yang membedakan keduanya. Menyertakannya sejak awal mencegah perubahan bentuk claim yang dapat merusak kompatibilitas nanti.
Sign-in lintas organisasi belum tersedia, sehingga token yang diterbitkan saat ini hanya membawa
peran dari organisasi pengguna sendiri; peran yang didelegasikan dievaluasi oleh
[`/v1/authz/check`](/docs/guides/authorization-checks). Anda dapat membaca `org_id`, tetapi tidak perlu mensyaratkan nilainya berbeda saat ini.

### Peran administratif {#administrative-roles}

Peran yang mengatur Zed Auth sendiri berada di claim terpisah dan tidak dibatasi pada project:

```json
"urn:authservice:manager_roles": ["ORG_ADMIN"]
```

Claim ini berupa array string dan tidak ada pada sebagian besar pengguna. **Service Anda hampir pasti tidak perlu membacanya.** Claim itu menunjukkan bahwa seseorang mengelola identity provider, bukan bahwa mereka boleh menyetujui pesanan pembelian di aplikasi Anda.

## Membacanya {#reading-it}

```go
const roleClaimPrefix = "urn:authservice:iam:org:project:"

// Roles returns the role keys this token carries for one project.
func Roles(claims map[string]any, projectID string) []string {
    raw, ok := claims[roleClaimPrefix+projectID+":roles"].(map[string]any)
    if !ok {
        // Absent, or not an object. Both mean no roles — never an error, and
        // never a reason to fall back to a default set.
        return nil
    }
    keys := make([]string, 0, len(raw))
    for key := range raw {
        keys = append(keys, key)
    }
    return keys
}
```

```typescript
const ROLE_CLAIM_PREFIX = "urn:authservice:iam:org:project:";

export function rolesFor(claims: Record<string, unknown>, projectId: string): string[] {
  const claim = claims[`${ROLE_CLAIM_PREFIX}${projectId}:roles`];
  if (typeof claim !== "object" || claim === null) return [];
  return Object.keys(claim as Record<string, unknown>);
}
```

Lalu periksa apakah peran yang diperlukan endpoint Anda ada. Jangan memeriksa daftar peran yang kebetulan sudah Anda ketahui: peran yang ditambahkan bulan depan tidak boleh lolos diam-diam hanya karena pemeriksaan Anda berbunyi "apa pun selain `viewer`".

## Hal yang tidak diberitahukan token kepada Anda {#what-the-token-does-not-tell-you}

**Claim adalah snapshot yang diambil saat token diterbitkan.** Peran yang dicabut satu menit lalu masih ada di token yang diterbitkan dua menit lalu, dan tidak ada cara untuk mengubah token yang sudah dipegang seseorang. Access token berlaku sepuluh menit, jadi itulah batas terlama claim menjadi usang.

Untuk sebagian besar keputusan, ini tidak masalah. Inilah tujuan token mandiri: tidak perlu bolak-balik, tidak bergantung pada identity provider yang harus selalu dapat dijangkau, dan tidak menambah latensi pada setiap request.

Cara ini **tidak** cocok untuk:

- tindakan yang destruktif atau tidak dapat dibatalkan;
- tindakan yang melibatkan uang;
- tindakan yang perlu Anda pertanggungjawabkan kepada auditor nantinya.

Untuk hal tersebut, periksa saat tindakan dilakukan:
[gunakan `/v1/authz/check` untuk keputusan real-time](/docs/guides/authorization-checks).

Tidak ada pilihan tengah ketika token "hampir live". Token adalah snapshot atau pemeriksaan bolak-balik, dan berpura-pura sebaliknya dapat membuat pencabutan yang diyakini berlaku seketika ternyata terlambat hingga sepuluh menit.

## Batas ukuran claim {#the-bound-on-claim-size}

Token memuat paling banyak **64 key peran untuk satu project**. Jika jumlahnya lebih dari itu, daftar dipotong, bukan claim yang dihapus, sehingga nilai yang tersisa selalu merupakan subset yang benar dari peran yang dimiliki pengguna.

Konsekuensinya jelas: konsumen mungkin **menolak tindakan yang seharusnya diizinkan**, dan tidak akan pernah **mengizinkan tindakan yang seharusnya ditolak**. Jika pengguna Anda dapat memiliki lebih dari 64 peran dalam satu project, model peran biasanya perlu memakai lebih sedikit peran yang cakupannya lebih luas. Namun, sampai saat itu, arah kegagalannya tetap aman.

## Daftar periksa {#a-checklist}

- [ ] Signature diverifikasi terhadap key set yang dipublikasikan, berdasarkan `kid`
- [ ] `iss` sama persis dengan issuer Anda
- [ ] `aud` memuat `client_id` Anda sendiri
- [ ] `typ` adalah `at+jwt`, bukan `JWT`
- [ ] `exp` diperiksa
- [ ] Claim peran dibaca menggunakan key lengkapnya, dengan ID project Anda disisipkan
- [ ] Claim yang tidak ada dianggap tidak memiliki peran, bukan sebagai error atau nilai default
- [ ] Keputusan yang tidak dapat dibatalkan meminta keputusan ke service, bukan hanya memercayai claim

Untuk mengetahui hubungan peran, grant, dan peran administratif, lihat
[Konsep otorisasi](/docs/concepts/authorization) dan [Menentukan peran dan menetapkannya](/docs/guides/define-roles).
