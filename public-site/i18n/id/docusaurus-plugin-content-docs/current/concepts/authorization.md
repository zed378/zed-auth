---
id: authorization
title: Otorisasi
description: Cara Zed Auth menentukan apakah suatu tindakan diizinkan, melalui peran, delegasi, dan kebijakan.
sidebar_position: 2
---

# Otorisasi {#authorization}

Pada setiap request, Zed Auth menjawab satu pertanyaan: **apakah subject ini diizinkan
melakukan tindakan ini pada resource ini?**

Jawabannya terdiri dari tiga lapisan. Ketiganya saling melengkapi, bukan saling bersaing.
Setiap lapisan menangani kasus yang tidak dapat ditangani lapisan sebelumnya, dan sebagian
besar sistem tidak memerlukan lapisan ketiga.

Halaman ini menjelaskan desainnya. Lihat [roadmap](https://github.com/zed378/zed-auth/blob/main/docs/PLAN/16-IMPLEMENTATION-ROADMAP.md)
untuk mengetahui fase yang menghadirkan tiap lapisan.

## Lapisan 1: Peran {#layer-1--roles}

Seorang pengguna diberi sebuah peran dalam proyek. Peran tersebut membawa izin. Pemeriksaannya
berupa pencarian: apakah pengguna ini memiliki peran dalam proyek ini yang mencakup izin ini?

Cara ini mencakup sebagian besar kebutuhan nyata dan cepat. Kecepatan penting karena setiap
request yang dilindungi di setiap aplikasi pengguna membayar biaya pemeriksaan ini.

### Informasi dalam token dan kapan informasi itu tidak lagi berlaku {#what-the-token-tells-you-and-when-it-stops-being-true}

Access token membawa peran yang dimiliki pengguna **dalam proyek penerbit token tersebut**,
di bawah claim yang dinamai berdasarkan proyek:

```json
"urn:authservice:iam:org:project:PROJECT_ID:roles": {
  "cashier": { "org_id": "ORG_ID" }
}
```

Hanya proyek itu. Token yang diterbitkan untuk satu aplikasi tidak membawa peran pemegangnya
di aplikasi lain, sehingga ukuran token tetap sama saat organisasi menambahkan proyek.

`org_id` di dalam setiap nilai tampak berlebihan, tetapi keberadaannya disengaja: setelah
proyek didelegasikan ke organisasi lain, nama peran yang sama dapat muncul dalam dua konteks,
dan nilai ini membedakan keduanya. Nilai ini disertakan sejak awal agar penambahannya nanti
tidak menjadi perubahan yang harus ditangani setiap konsumen.

Peran administratif, yaitu peran yang mengatur siapa yang mengelola Zed Auth, terpisah dan
tidak memiliki cakupan proyek:

```json
"urn:authservice:manager_roles": ["ORG_ADMIN"]
```

Untuk pengguna yang tidak memiliki peran tersebut, claim ini **tidak ada**, alih-alih bernilai
kosong. Kondisi ini berlaku bagi sebagian besar pengguna.

**Claim ini adalah snapshot yang diambil saat token diterbitkan.** Jika peran dicabut semenit
kemudian, token yang dibuat sebelumnya tetap menyatakannya sampai token kedaluwarsa. Token
yang sudah berada di tangan seseorang tidak dapat diubah lagi.

Itulah konsekuensi token mandiri, dan alasan pencabutan tidak sama dengan kedaluwarsa. Untuk
sebagian besar keputusan, snapshot ini sudah tepat: tidak memerlukan round trip dan kondisi
yang tertinggal beberapa menit bukan risiko. Untuk keputusan yang tidak cocok menggunakan
snapshot, misalnya tindakan yang merusak, melibatkan uang, atau akan ditanyakan auditor,
lakukan pemeriksaan saat tindakan berlangsung, bukan dengan memercayai token. Jaga masa
berlaku access token tetap singkat agar jeda waktunya kecil.

### Seberapa cepat pencabutan berlaku {#how-quickly-a-revocation-takes-effect}

Pemeriksaan saat tindakan berlangsung memberikan jawaban terkini. Istilah "terkini" di sini
memiliki arti khusus yang perlu dijelaskan secara langsung.

Grant dan definisi peran di-cache selama **30 detik**, dan cache dibersihkan segera setelah
salah satunya berubah. Jadi, dalam kondisi normal, pencabutan berlaku pada **pemeriksaan
berikutnya**. Anda tidak perlu menunggu jeda tertentu.

Batas 30 detik menjadi pengaman untuk dua kondisi yang tidak dapat ditangani oleh pembersihan
cache: cache tidak dapat dijangkau saat perubahan terjadi, atau seseorang mengubah grant di
luar API. **Jika salah satu kondisi itu terjadi, izin yang telah dicabut mungkin masih berlaku
hingga 30 detik.**

Itulah batas sebenarnya. Jangka waktunya cukup singkat untuk dinyatakan dengan jelas, tetapi
cukup lama untuk diperhitungkan pada tindakan yang tidak dapat dibatalkan. Jika Anda membuat
langkah yang tidak dapat dibatalkan, anggap 30 detik sebagai jangka waktu yang Anda terima.

Pengguna dengan banyak grant memiliki batas: claim membawa paling banyak 64 peran untuk satu
proyek. Jika jumlahnya melebihi batas, claim dipangkas, bukan dihilangkan, sehingga peran yang
tersisa selalu merupakan subset benar dari peran yang dimiliki pengguna. Akibatnya, konsumen
mungkin menolak sesuatu yang seharusnya diizinkan, tetapi tidak akan mengizinkan sesuatu yang
seharusnya ditolak. Model peran yang memerlukan lebih dari 64 peran berbeda dalam satu proyek
biasanya menunjukkan bahwa jumlah perannya perlu dikurangi dan cakupannya diperluas.

### Tiga hal yang Anda definisikan {#the-three-things-you-define}

**Key izin** memiliki format `resource:action`, misalnya `sale:create` atau
`billing.invoice:write`. Isinya adalah objek dan tindakannya. Gunakan huruf kecil, dan
resource boleh menggunakan titik untuk mengelompokkan satu keluarga. Kumpulan karakter
dibatasi dengan sengaja: key izin akan berada di dalam claim JWT, jadi key tersebut tidak
boleh mengubah strukturnya.

**Peran** adalah sekumpulan key izin bernama yang menjadi milik tepat satu proyek. `admin`
di satu proyek tidak berkaitan dengan `admin` di proyek lain. Tanpa batas ini, sebuah nama
peran bisa bermakna satu hal di sistem penagihan dan hal lain di gudang, tanpa disadari sampai
perbedaan itu menjadi masalah. Peran boleh tidak memiliki izin; labelnya tetap berguna sebelum
izin yang mendasarinya tersedia.

**Grant** adalah kumpulan peran seorang pengguna dalam satu proyek, yaitu baris yang benar-benar
memberikan akses. Satu baris untuk setiap pengguna per proyek, yang memuat seluruh kumpulan
perannya. Pengguna tanpa grant tidak memiliki akses: tidak ada peran implisit atau default,
jadi Anda tidak perlu menalar hal-hal yang *tidak* dibawa suatu peran.

Dua aturan berikut berlaku karena grant merujuk peran menggunakan key:

- Key peran tidak dapat diubah oleh siapa pun. Mengganti namanya akan diam-diam mencabut akses
  dari semua orang yang memilikinya.
- Peran yang masih dirujuk oleh grant mana pun tidak dapat dihapus. Penghapusan ditolak dan
  jumlah referensinya ditampilkan, bukan dilakukan secara berantai. Penghapusan berantai akan
  mencabut akses semua pemegangnya sebagai respons atas request yang tampak seperti sekadar
  merapikan data, tanpa menjelaskan setelahnya alasan mereka kehilangan akses.

Lihat [definisikan peran dan tetapkan peran](/docs/guides/define-roles) untuk melihat request-nya.

### Siapa yang mengelola apa {#who-administers-what}

Terpisah dari peran aplikasi, ada lima peran administratif yang mengatur Zed Auth, bersama
`MEMBER` untuk keanggotaan organisasi biasa:

| Peran | Mengelola |
|---|---|
| `INSTANCE_OWNER` | Seluruh deployment, mencakup semua organisasi |
| `ORG_OWNER` | Satu organisasi, termasuk kebijakannya dan penghapusan organisasi itu sendiri |
| `ORG_ADMIN` | Proyek, pengguna, dan grant milik satu organisasi |
| `PROJECT_OWNER` | Definisi peran dan Project Grants di satu proyek (Fase 4) |
| `PROJECT_GRANT_OWNER` | Penetapan peran yang didelegasikan untuk satu Project Grant aktif yang diterima organisasinya |
| `MEMBER` | Tidak mengelola hal administratif, hanya menjadi anggota organisasi |

`INSTANCE_OWNER`, `ORG_OWNER`, `ORG_ADMIN`, `PROJECT_OWNER`, dan `MEMBER` tersusun bertingkat:
masing-masing memenuhi semua persyaratan untuk tingkat di bawahnya dalam rantai tersebut.
Karena itu, `ORG_ADMIN` memenuhi persyaratan `PROJECT_OWNER` untuk proyek mana pun dalam
organisasinya, tanpa memerlukan satu baris per proyek. Cakupan `PROJECT_GRANT_OWNER` dibatasi
secara ketat pada satu grant yang diterima di Fase 4. Peran itu juga dipenuhi oleh `ORG_ADMIN`
atau peran yang lebih tinggi di organisasi penerima. `INSTANCE_OWNER` adalah satu-satunya
peran dengan cakupan di luar organisasi, sehingga dapat mengelola organisasi tempat pemiliknya
bukan anggota.

Penetapan peran langsung kepada pengguna dan pendaftaran aplikasi memerlukan `ORG_ADMIN` atau
peran yang lebih tinggi. Penghapusan aplikasi memerlukan `ORG_OWNER` atau peran yang lebih tinggi.

Peran ini disertakan dalam claim token terpisah dan dijelaskan di
[validasi claim peran](/docs/guides/validate-role-claims). Aplikasi Anda hampir pasti tidak
perlu membacanya: claim itu menyatakan bahwa seseorang mengelola identity provider, bukan
bahwa orang tersebut boleh menyetujui pesanan pembelian di perangkat lunak Anda.

## Lapisan 2: Project Grant (delegasi) {#layer-2--project-grants-delegation}

Lapisan ini menangani kasus yang tidak dapat diungkapkan oleh peran saja: **membiarkan
organisasi lain mengelola akses ke proyek Anda tanpa memberi mereka kuasa untuk mengelola
seluruh aksesnya.**

Pemasok memerlukan akses agar stafnya dapat menggunakan sistem pengadaan Anda. Anda tidak
ingin mengelola pengguna mereka, karena mereka bergabung, keluar, dan berganti peran tanpa
memberi tahu Anda. Namun, Anda juga tidak dapat memberi mereka kebebasan untuk memberikan
peran apa saja.

Project Grant mendelegasikan proyek ke organisasi mereka beserta daftar eksplisit peran yang
boleh mereka berikan. Administrator mereka kemudian mengelola timnya sendiri dan hanya dapat
memberikan peran dari daftar tersebut.

Dua sifat membuat mekanisme ini dapat dipercaya, bukan sekadar praktis:

**Kumpulan peran yang diizinkan diperiksa di setiap request, bukan hanya saat grant dibuat.**
Jika Anda mempersempit peran yang boleh didelegasikan oleh mitra, grant yang sudah ada langsung
dibatasi. Pemeriksaan yang hanya dilakukan saat pembuatan grant akan membuat pencabutan sekadar
berlaku di atas kertas. Grant lama akan tetap berfungsi, dan masalahnya baru terlihat saat audit.

**Delegasi tidak diteruskan.** Organisasi yang menerima proyek hasil delegasi tidak dapat
mendelegasikannya lagi. Jika tidak, jumlah orang yang dapat mengakses proyek Anda akan bertambah
tanpa tindakan dari Anda, kebalikan dari tujuan delegasi.

Sudah dibangun pada Fase 4. Untuk batas kepercayaan, alur kerja, dan pemeriksaan langsung, lihat
[delegasi antarorganisasi](/docs/concepts/delegation),
[Buat Project Grant](/docs/guides/create-project-grant),
[Tetapkan peran yang didelegasikan](/docs/guides/assign-delegated-roles), dan
[pemeriksaan otorisasi](/docs/guides/authorization-checks).

## Lapisan 3: Kebijakan berbasis atribut {#layer-3--attribute-based-policies}

Lapisan ini menangani aturan yang bergantung pada konteks, bukan identitas: batas persetujuan
yang berubah sesuai jumlah, akses yang dibatasi ke suatu departemen, atau tindakan yang hanya
diizinkan selama jam kerja.

Aturan dinyatakan sebagai kebijakan yang dievaluasi berdasarkan atribut subject, resource, dan
request. Kebijakan ini ditambahkan *di atas* peran, bukan menggantikannya. Peran menyatakan
bahwa Anda adalah pemberi persetujuan; kebijakan menentukan apakah Anda boleh menyetujui request
tertentu ini.

Lapisan ini sengaja bersifat opsional dan ditempatkan paling akhir. Kontrol akses berbasis atribut
lebih ekspresif daripada peran dan jauh lebih sulit dipahami. Sistem yang memulainya dari sini
akan berakhir dengan aturan yang perilakunya tidak dapat diperkirakan siapa pun. Zed Auth hanya
menambahkannya jika ada kebutuhan konkret yang benar-benar tidak dapat ditangani oleh peran.

*Akan hadir pada Fase 4b, hanya jika ada kebutuhan nyata yang membenarkannya.*

## Hal yang selalu benar {#what-is-always-true}

**Server yang memutuskan.** Console menyembunyikan kontrol yang tidak dapat digunakan pengguna
karena menampilkannya adalah desain yang buruk. Namun, penyembunyian itu bukan kontrol keamanan.
API melakukan pemeriksaannya sendiri pada setiap request, tanpa memedulikan apa yang ditampilkan
antarmuka, karena antarmuka tidak termasuk batas kepercayaan. Siapa pun dapat memanggil API secara
langsung.

**Setiap keputusan yang mengubah akses dicatat.** Pemberian atau pencabutan peran, pembuatan
delegasi, maupun penyempitannya, masing-masing menulis event audit dalam transaksi yang sama
dengan perubahan itu sendiri. Jika penulisan audit gagal, perubahan juga gagal. Konsekuensi ini
disengaja: menolak bertindak lebih baik daripada bertindak tanpa catatan, karena pada log audit
yang memiliki celah tanpa penjelasan, Anda tidak dapat mengetahui bahwa celah itu ada.

**Akses ditolak secara default.** Izin yang belum diberikan berarti tidak dimiliki. Tidak ada
pewarisan implisit yang mengharuskan Anda menalar izin apa saja yang *tidak* dibawa suatu peran.
