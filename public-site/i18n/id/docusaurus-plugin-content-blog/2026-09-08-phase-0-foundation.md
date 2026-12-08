---
slug: phase-0-foundation
title: "Phase 0: fondasi"
authors: [zed]
tags: [release]
date: 2026-09-08
---

Fondasi sudah tersedia: layanan dapat dibangun, di-deploy, dan dijalankan dengan
PostgreSQL dan Redis sungguhan. Isolasi lintas-tenant ditegakkan oleh database,
bukan kode aplikasi.

Belum ada fitur yang digunakan langsung oleh pengguna. Entri ini mencatat hal yang
sudah tersedia agar [roadmap](https://github.com/zed378/zed-auth/blob/main/docs/PLAN/16-IMPLEMENTATION-ROADMAP.md)
dapat dibandingkan dengan implementasi nyata.

<!-- truncate -->

### Ditambahkan {#added}

- **Layanan sudah di-deploy.** Logging terstruktur dengan redaksi berdasarkan nama
  key, metrik Prometheus pada listener yang terpisah dari listener publik, dan tracing
  OpenTelemetry. Probe liveness dan readiness dibedakan. Jika pemeriksaan liveness
  mengakses database, gangguan database akan membuat setiap instance dimulai ulang.
- **Row-level security pada setiap tabel yang dicakup tenant.** Aplikasi terhubung
  menggunakan role yang tidak dapat melewatinya, dan menolak untuk dijalankan jika
  role tersebut ternyata dapat melewatinya. Query yang tidak menyertakan filter
  organisasi tidak mengembalikan hasil, bukan baris milik tenant lain.
- **Audit log append-only**, dibagi berdasarkan bulan, dengan penulisan di dalam
  transaksi tindakan yang menyebabkannya. Jika penulisan audit gagal, tindakan juga
  gagal.
- **Kontrak API sebagai sumber kebenaran.** Interface Go pada server dibuat dari
  `openapi/openapi.yaml`, sehingga handler yang tidak lagi sesuai kontrak akan gagal
  dikompilasi. [Referensi API](/docs/api-reference) di situs ini dibuat dari file
  yang sama.
- **Kerangka console manajemen**, termasuk design token, navigasi, dan fondasi
  aksesibilitas. Belum ada layar.
- **Situs ini.**

### Diperbaiki {#fixed}

- Enam kerentanan pada standard library Go, salah satunya timeout header request yang
  tidak diterapkan saat pemeriksaan HTTP/2 tanpa enkripsi.
- Bug konfigurasi yang memberikan kredensial database kepada container layanan
  sehingga kredensial itu dapat melewati row-level security. Bug ditemukan oleh
  pemeriksaan CI yang mengurai konfigurasi hasil render, bukan membaca file.

### Berikutnya {#next}

Phase 1 menghadirkan OIDC provider, penerbitan token, manajemen pengguna, dan layar
console pertama. Saat itu [quickstart](/docs/quickstart) mulai dapat digunakan.
