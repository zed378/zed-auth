---
id: consume-webhooks
title: Konsumsi webhook
description: Pengiriman webhook direncanakan; gunakan kontrak yang dipublikasikan setelah fitur ini dirilis.
sidebar_position: 13
---

# Konsumsi webhook {#consume-webhooks}

Pengiriman webhook belum tersedia. Saat ini layanan belum mengirim request event ke
endpoint pelanggan, jadi belum ada header penandatanganan, jadwal percobaan ulang, atau
API pengiriman yang dapat dikonfigurasi. Jangan membangun integrasi berdasarkan asumsi
tentang format payload atau signature.

Roadmap mencakup event seperti `user.created`, `user.deactivated`, `role.assigned`,
`role.revoked`, `login.success`, dan `login.failed`. Saat pengiriman dirilis, panduan ini
akan mendokumentasikan envelope event yang tepat, verifikasi signature, perlindungan
replay, perilaku percobaan ulang, dan API pengelolaan endpoint berdasarkan kontrak yang
diimplementasikan.

Sampai saat itu, gunakan Management API untuk membaca pengguna, role, dan grant saat ini.
Lihat [referensi API yang dibuat otomatis](/docs/api-reference) untuk endpoint yang
tersedia sekarang.
