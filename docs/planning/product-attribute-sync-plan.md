# Planning: Sinkronisasi `attribute_options` ↔ `product_attribute_values` (Modul `product`)

Dokumen ini mencatat perbaikan bug legacy terkait opsi atribut yang dihapus/diubah di master `attributes` namun tidak tersinkron pada varian produk yang sudah dibuat.

---

## 1. Masalah di Legacy
- Saat varian produk dibuat, nilai opsi (mis. `"A3 Coba"` dari `BAHAN A3+`) disimpan hanya sebagai snapshot teks di `product_variants` dan `product_attribute_values.value` tanpa FK ke `attribute_options.id`.
- Akibatnya, ketika opsi `"A3 Coba"` dihapus/diubah di master `attributes`, varian produk lama tetap menampilkan `"A3 Coba"` di lookup produk.

---

## 2. Rancangan Perbaikan Saat Implementasi Modul `product`

1. **Tambahkan `attribute_option_id` pada `product_attribute_values`:**
   - Kolom `attribute_option_id UUID NULL REFERENCES attribute_options(id) ON DELETE RESTRICT`.
   - Diisi ketika `attribute.value_type == 'options'`; tetap `NULL` untuk `text` / `number` / `boolean`.
   - `value TEXT` tetap disimpan sebagai fallback/tampilan dan kompatibilitas data legacy.
2. **Auto-sync saat rename opsi di `attribute_options`:**
   - Jika `attribute_options.value` diubah (mempertahankan `id` yang sama), baca nilai terbaru dari `attribute_options` (atau sinkronkan `product_attribute_values.value` + `variant_name` jika diperlukan).
3. **Proteksi & Cascade Soft-Delete saat Hapus Opsi (`attribute_options`):**
   - Semua penghapusan di katalog (`attribute_options`, `product_variants`, `product_attribute_values`, `products`) menggunakan **soft delete** (`deleted_at`), bukan hard delete.
   - Definisi **"masih dipakai"**: `attribute_option_id` masih direferensikan oleh `product_attribute_values` (`deleted_at IS NULL`) yang terhubung ke `product_variants` (`deleted_at IS NULL`) dan `products` (`deleted_at IS NULL`).
   - Jika **tidak dipakai** di varian produk aktif (meski pernah dipakai di transaksi lama atau varian yang sudah di-soft-delete) → langsung soft-delete (`200 OK`).
   - Jika **masih dipakai**:
     - **Default:** tolak dengan `409 Conflict` beserta daftar nama produk/varian yang terdampak.
     - **Konfirmasi (`?force=true`):** jika admin mengonfirmasi penghapusan paksa, jalankan soft-delete berantai dalam **1 transaksi DB**: soft-delete `attribute_options` + seluruh `product_variants` yang memakainya + `product_attribute_values` + `price_tiers` milik varian tersebut (jangan hanya menghapus `product_attribute_values` agar varian kombinasi tidak pincang).
4. **Dampak ke Modul `order`, Report, dan Offline POS (PowerSync):**
   - **`order_items` wajib menyimpan snapshot** (`product_name`, `variant_name`, `unit_price`, dll.) saat transaksi dibuat agar nota & histori transaksi tidak berubah.
   - **Query Rekap / Report:** gunakan snapshot `order_items` atau query katalog dengan `Unscoped` (tanpa filter `deleted_at IS NULL`) sehingga varian lampau yang sudah di-soft-delete tetap tampil utuh di laporan (tidak `NULL`).
   - **PowerSync Offline Order:** order yang dibuat kasir saat offline sebelum sync penghapusan varian turun tetap diterima server meski `product_variant` sudah berstatus soft-deleted.
5. **Catatan Migrasi Data (`db-migration-plan.md`):**
   - Saat ETL `product_attribute_values` dari DB legacy, cocokkan `(attribute_id, LOWER(TRIM(value)))` ke `attribute_options.id` secara best-effort (jika cocok isi `attribute_option_id`, jika tidak biarkan `NULL` agar migrasi tetap lolos 100%).
