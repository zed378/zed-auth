---
id: define-roles
title: Definisikan role dan tetapkan kepada pengguna
description: Buat role untuk aplikasi Anda, beri permission, lalu berikan kepada pengguna.
sidebar_position: 2
---

# Definisikan role dan tetapkan kepada pengguna {#define-roles-and-assign-them}

Di akhir panduan ini, Anda akan memiliki role dengan permission, pengguna yang
memegangnya, dan token yang menyatakannya. Setiap perintah merupakan panggilan nyata ke
Management API.

Anda memerlukan access token untuk administrator dengan `ORG_ADMIN` pada organisasi,
serta UUID organisasi, project, dan pengguna sasaran. [Quickstart](/docs/quickstart)
diakhiri dengan management token, dan [Konsep otorisasi](/docs/concepts/authorization)
menjelaskan hierarki role secara lengkap.

```bash
ORG="<your-organization-uuid>"       # your organization UUID
PROJECT="<your-project-uuid>"        # the project your application belongs to
USER="<target-user-uuid>"            # the member receiving the grant
TOKEN="<org-admin-access-token>"     # an ORG_ADMIN access token
API="https://auth.example.com"
```

## 1. Tentukan permission sebelum role {#1-decide-the-permissions-before-the-roles}

Key permission berbentuk `resource:action` - objek dan tindakannya:

```
sale:create
sale:read
billing.invoice:write
```

Gunakan huruf kecil, dan resource boleh memakai titik untuk mengelompokkan satu keluarga
(`billing.invoice`). Aturan persisnya dijelaskan dalam [referensi API untuk mendefinisikan role](/docs/api-reference/create-role).
Singkatnya, key harus aman untuk dimasukkan ke dalam klaim JWT, sehingga kumpulan
karakternya sengaja dibatasi.

Tuliskan lebih dulu permission yang benar-benar diperiksa aplikasi Anda, lalu
kelompokkan ke dalam role. Jika dilakukan sebaliknya, role akan dinamai berdasarkan
jabatan, padahal jabatan lebih sering berubah daripada fungsi perangkat lunak.

## 2. Buat role {#2-create-the-role}

```bash
curl -sX POST "$API/v1/organizations/$ORG/projects/$PROJECT/roles" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
        "key": "cashier",
        "display_name": "Cashier",
        "permission_keys": ["sale:create", "sale:read"]
      }'
```

`key` muncul di token dan dirujuk oleh grant. Key ini **unik dalam satu project dan
tidak dapat diubah setelah dibuat**. Grant menyebut role berdasarkan key dan tidak ada
foreign key untuk melakukan cascade, sehingga penggantian nama akan diam-diam menghapus
akses semua pemegangnya.

`admin` di satu project tidak berkaitan dengan `admin` di project lain. Role sengaja
dibatasi per project. Alternatifnya adalah nama role yang memiliki arti berbeda di sistem
billing dan gudang, tanpa disadari siapa pun sampai masalah terjadi.

Lima nama dicadangkan: `instance_owner`, `org_owner`, `org_admin`, `project_owner`, dan
`project_grant_owner`. Nama-nama ini dipakai untuk role administratif yang mengatur Zed
Auth. Jika nama itu dipakai juga oleh role project, token akan memuat role tersebut di
samping role manajer yang memiliki arti berbeda.

### Role boleh tidak memiliki permission {#a-role-may-have-no-permissions}

```json
{ "key": "auditor", "display_name": "Auditor", "permission_keys": [] }
```

Ini diizinkan dan terkadang tepat: label berguna sebelum permission di baliknya tersedia.
Role tersebut tidak memberikan apa pun sampai Anda menambahkan permission.

## 3. Berikan kepada pengguna {#3-grant-it-to-a-user}

```bash
curl -sX POST "$API/v1/organizations/$ORG/users/$USER/grants" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{ "project_id": "'"$PROJECT"'", "role_keys": ["cashier"] }'
```

Setiap pengguna hanya memiliki satu grant per project, yang memuat semua role pengguna
tersebut di sana. Untuk mengubah kumpulannya, ganti seluruh daftar:

```bash
curl -sX PATCH "$API/v1/organizations/$ORG/users/$USER/grants/$PROJECT" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{ "role_keys": ["cashier", "auditor"] }'
```

**Kirim seluruh kumpulan setiap kali.** Pembaruan sebagian pada array bersifat ambigu:
menambah, menghapus, atau mengganti? Event audit mencatat perubahan dan memerlukan
keadaan lengkap sebelum dan sesudahnya.

`role_keys` tidak boleh kosong. Grant yang tidak memberikan apa pun seharusnya tidak
ada; untuk menghapus akses, hapus grant:

```bash
curl -sX DELETE "$API/v1/organizations/$ORG/users/$USER/grants/$PROJECT" \
  -H "Authorization: Bearer $TOKEN"
```

Perubahan ini berlaku langsung: barisnya dihapus, bukan ditandai. Token yang sudah
diterbitkan tetap memuat role saat token dibuat sampai masa berlakunya habis. Itulah
alasan [`/v1/authz/check`](/docs/guides/authorization-checks) tersedia.

### Anda tidak dapat memberikan grant kepada diri sendiri {#you-cannot-grant-to-yourself}

`ORG_ADMIN` mengelola semua pengguna dalam organisasi dan juga merupakan salah satunya,
sehingga tidak ada aturan permission yang dapat menyatakan "semua orang kecuali Anda".
Permintaan ini ditolak secara eksplisit. Mintalah administrator lain.

## 4. Baca kembali datanya {#4-read-it-back}

```bash
curl -s "$API/v1/organizations/$ORG/users/$USER/grants" \
  -H "Authorization: Bearer $TOKEN"
```

```json
{
  "grants": [
    {
      "user_id": "11111111-1111-4111-8111-111111111111",
      "project_id": "65a30a19-9bc8-4773-b105-97840ac83590",
      "project_grant_id": null,
      "role_keys": ["cashier"]
    }
  ]
}
```

Daftar kosong adalah kondisi normal untuk akun baru, bukan error. **Pengguna tanpa grant
tidak memiliki akses sama sekali**: tidak ada role implisit atau default, sehingga tidak
ada yang diwarisi dan tidak ada yang perlu dikhawatirkan tentang hal yang *tidak* dibawa
oleh suatu role.

## 5. Lihat role di dalam token {#5-see-it-in-a-token}

Pengguna login melalui aplikasi Anda, dan access token-nya memuat role tersebut:

```json
"urn:authservice:iam:org:project:65a30a19-9bc8-4773-b105-97840ac83590:roles": {
  "cashier": { "org_id": "8f3e6b2a-1c4d-4e5f-9a0b-7c8d9e0f1a2b" }
}
```

Panduan berikutnya menjelaskan apa yang perlu dilakukan:
[validasi klaim role di layanan Anda](/docs/guides/validate-role-claims).

## Hapus role {#deleting-a-role}

Kirim UUID `id` role yang dikembalikan saat Anda membuat atau menampilkan daftarnya,
bukan `key`-nya:

```bash
ROLE="<role-uuid>"
curl -sX DELETE "$API/v1/organizations/$ORG/projects/$PROJECT/roles/$ROLE" \
  -H "Authorization: Bearer $TOKEN"
```

**Penghapusan ditolak selama ada grant pengguna yang merujuk role tersebut atau Project
Grant Phase 4 aktif yang mendelegasikannya**, beserta jumlahnya. Role tidak dihapus
secara cascade, dan ini disengaja: cascade akan menghapus akses semua pemegang role di
setiap aplikasi yang membacanya akibat permintaan yang tampak seperti merapikan data,
tanpa meninggalkan penjelasan mengapa mereka kehilangan akses.

Hapus grant terlebih dahulu atau biarkan role tetap ada. `grant_count` pada role memberi
tahu jumlah grant pengguna yang merujuknya sebelum Anda mencoba menghapusnya.

Anda dapat melakukan langkah yang sama di [console](/docs/console), pada tab **Roles**
dan **Authorizations** di project, atau melihat skema lengkap dalam referensi API
[Roles](/docs/api-reference/create-role) dan
[Grants](/docs/api-reference/grant-roles-to-user).

## Delegasikan role ke organisasi lain {#delegating-roles-to-another-organization}

Delegasi project ke organisasi lain agar administratornya dapat menetapkan role terpilih
kepada pengguna mereka sendiri ditangani oleh Project Grant Phase 4. Tidak ada perubahan
pada grant langsung Anda sendiri; lihat [konsep delegasi](/docs/concepts/delegation),
[Buat Project Grant](/docs/guides/create-project-grant), dan
[Tetapkan role delegasian](/docs/guides/assign-delegated-roles).
