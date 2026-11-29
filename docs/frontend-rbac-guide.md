# Frontend RBAC Integration Guide (`anyOf` & Action Guards)

Dokumen ini menjadi referensi bagi tim Frontend (Web Admin & POS) dalam mengimplementasikan visibility menu, proteksi tombol aksi, dan halaman manajemen Role Checklist menggunakan API RBAC `made-printing-backend`.

---

## 1. Sumber Data Permission User

FE mengambil daftar `roles` dan `permissions` (`string[]`, format `<module>:<action>`, contoh: `users:read`, `categories:create`, `orders:pay`) dari session/profil user yang sedang login (`/auth/login` & `/auth/me` — *catatan: endpoint auth akan menyertakan field ini setelah integrasi auth-rbac*).

Helper dasar di FE:

```ts
export function hasPermission(userPermissions: string[], required: string): boolean {
  return userPermissions.includes(required);
}

export function hasAnyPermission(userPermissions: string[], anyOf: string[]): boolean {
  if (anyOf.length === 0) return true;
  return anyOf.some((perm) => userPermissions.includes(perm));
}
```

---

## 2. Menu & Route Visibility: Gunakan `anyOf` (`OR`)

Untuk menampilkan item menu di sidebar atau mengizinkan akses ke sebuah halaman, **gunakan `anyOf` (minimal memiliki salah satu permission)**, bukan mengunci hanya ke `*:read`.

### Kenapa `anyOf`?
Pada alur ERP & POS digital printing, ada peran operasional yang boleh membuat/membayar transaksi di POS tanpa diberi akses melihat seluruh histori transaksi:
- Contoh: Kasir atau Desainer memiliki `orders:create` / `orders:pay` untuk membuka halaman POS, meskipun tidak memiliki `orders:read` (daftar semua order & omzet).

### Contoh Konfigurasi Menu di FE

```ts
const menuConfig = [
  {
    group: 'Master Data',
    children: [
      { label: 'Kategori Produk', path: '/categories', anyOf: ['categories:read'] },
      { label: 'Pengguna', path: '/users', anyOf: ['users:read'] },
    ],
  },
  {
    group: 'Transaksi',
    children: [
      { label: 'POS / Kasir', path: '/pos', anyOf: ['orders:create', 'orders:pay'] },
      { label: 'Daftar Order', path: '/orders', anyOf: ['orders:read'] },
    ],
  },
  {
    group: 'Pengaturan',
    children: [
      { label: 'Roles & Permissions', path: '/rbac', anyOf: ['rbac:read', 'rbac:manage'] },
    ],
  },
];
```

**Aturan Parent Group:** Sembunyikan grup menu (misalnya `Master Data`) secara otomatis apabila seluruh `children` di dalamnya tidak lolos pengecekan `hasAnyPermission`.

---

## 3. Tombol & Aksi di Dalam Halaman: Gunakan Exact Match

Di dalam halaman, setiap tombol atau fitur mutasi dicek menggunakan permission spesifik (`hasPermission`):

- Tombol **Tambah** → `hasPermission(perms, 'categories:create')`
- Tombol **Edit** → `hasPermission(perms, 'categories:update')`
- Tombol **Hapus** → `hasPermission(perms, 'categories:delete')`
- **Drag & Drop Reorder** → `hasPermission(perms, 'categories:update')` *(atau `categories:reorder` jika dipisah)*

> **Catatan:** Hiding UI di FE hanya untuk UX. Backend tetap menjadi *source of truth* melalui `middleware.RequirePermission(...)` dan akan mengembalikan `403 AUTH_FORBIDDEN` jika user tidak berhak.

---

## 4. Dropdown / Combobox (`/lookup`) Tidak Perlu Cek Permission Admin

Endpoint `GET /api/v1/<resources>/lookup` (misal `/categories/lookup`, `/users/lookup`, `/rbac/roles/lookup`) hanya membutuhkan token login (`middleware.Auth`) dan tidak membutuhkan permission `*:read`. FE dapat langsung memanggil `/lookup` untuk mengisi dropdown form tanpa takut terkena `403`.

---

## 5. Halaman Role Checklist (Manajemen RBAC)

1. **Ambil daftar checklist permission (dikelompokkan per modul):**
   `GET /api/v1/rbac/permissions`
2. **Ambil detail role & permission yang sedang aktif tercentang:**
   `GET /api/v1/rbac/roles/:id`
3. **Simpan perubahan checklist sekaligus (idempotent bulk sync):**
   `PUT /api/v1/rbac/roles/:id/permissions` dengan body `{ "permission_ids": [...] }`
4. **Proteksi UI untuk `is_system: true`:**
   - Sembunyikan tombol **Hapus Role** dan nonaktifkan input **Code** jika `role.is_system === true`.
   - Untuk role `OWNER`, permission `rbac:read` dan `rbac:manage` tidak dapat dicabut (anti-lockout).
