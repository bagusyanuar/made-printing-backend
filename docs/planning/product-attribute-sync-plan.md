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
3. **Proteksi saat hapus opsi (`attribute_options`):**
   - Sebelum menghapus opsi di `PUT /attributes/:id` (atau endpoint hapus opsi), cek apakah `attribute_option_id` masih direferensikan oleh `product_attribute_values` aktif.
   - Jika masih dipakai → tolak dengan `409 Conflict` beserta nama produk/varian terkait (atau sediakan flag `is_active = false` agar opsi tidak muncul untuk produk baru tanpa merusak produk lama).
4. **Catatan Migrasi Data (`db-migration-plan.md`):**
   - Saat ETL `product_attribute_values` dari DB legacy, cocokkan `(attribute_id, LOWER(TRIM(value)))` ke `attribute_options.id` secara best-effort (jika cocok isi `attribute_option_id`, jika tidak biarkan `NULL` agar migrasi tetap lolos 100%).
