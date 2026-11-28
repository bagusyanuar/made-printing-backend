# Legacy Business Rules & Domain Logic (`erp-digital-printing-be`)

Ringkasan aturan bisnis, rumus perhitungan, state machine, dan efek samping lintas modul yang diekstrak dari codebase legacy.

---

## 1. Order Lifecycle & State Machine

### Status Constants
- **Order Status:** `DRAFT`, `PENDING_PAYMENT`, `IN_PRODUCTION`, `READY_FOR_PICKUP`, `COMPLETED`, `CANCELLED`, `REFUND`
- **Payment Status:** `UNPAID`, `PARTIAL_PAID`, `PAID`
  *(Filter `PARTIALLY_REFUNDED` di query repository adalah kondisi virtual: `amount_paid > 0.01 AND EXISTS (order_payments dengan payment_type = 'REFUND')`.)*

### Transisi Status & Aturan
1. **`SaveDraft`:** Membuat order `DRAFT` (`UNPAID`, `invoice_number = nil`).
2. **`SubmitToCashier`:** Membuat order langsung `PENDING_PAYMENT` (`UNPAID`, `invoice_number = nil`).
3. **`UpdateDraft`:** Hanya boleh saat status `DRAFT` atau `PENDING_PAYMENT`. Menghapus & menyisipkan ulang `order_items` serta `order_item_finishings`, lalu hitung ulang total.
4. **`MergeOrder(targetID, sourceID)`:** Kedua order harus berstatus `DRAFT` atau `PENDING_PAYMENT` (dan berbeda ID). Item dari source di-clone ke target, jalankan `UpdateDraft` pada target, lalu `Cancel` pada source dengan alasan `"Digabungkan ke pesanan <target.JobNumber>"`.
5. **`SubmitExistingToCashier`:** Hanya boleh dari `DRAFT` → `PENDING_PAYMENT`.
6. **`ProcessPayment`:** Hanya boleh saat status `PENDING_PAYMENT`. Mengatur `CashierID`, data customer/reseller, hitung ulang harga, proses pembayaran, cek credit limit reseller (jika belum lunas), terbitkan `InvoiceNumber` + `InvoicedAt`, lalu ubah status ke `IN_PRODUCTION`.
7. **`UpdateStatus`:** Matriks transisi manual:
   - `DRAFT` → `PENDING_PAYMENT` | `CANCELLED`
   - `PENDING_PAYMENT` → `DRAFT` | `CANCELLED`
   - `IN_PRODUCTION` → `READY_FOR_PICKUP` | `CANCELLED`
   - `READY_FOR_PICKUP` → `COMPLETED` | `CANCELLED`
   - Guard ke `COMPLETED`: wajib `payment_status == PAID`.
   - Guard ke `CANCELLED`: gagal jika `amount_paid > 0` atau `payment_status != UNPAID` (harus lewat `Refund`).
8. **`Cancel(id, reason)`:** Ditolak jika status `CANCELLED`, `COMPLETED`, `REFUND`, atau `amount_paid > 0` / `payment_status != UNPAID`. Mengisi `cancel_reason` & `cancelled_at`.
9. **`Refund(id, cashierID, paymentMethod, amount, reason)`:** Ditolak jika `CANCELLED`, atau sudah `REFUND` dengan `amount_paid <= 0.01`. Mengurangi `amount_paid`; jika sisa `<= 0.01` maka clamp ke `0`, `payment_status = UNPAID`, `status = REFUND`; selainnya `payment_status = PARTIAL_PAID` dan status produksi tetap.
10. **SPK (`GetSPKByID`):** Mengeluarkan item yang kategorinya memiliki `is_production == false`, lalu mengelompokkan item berdasarkan `category.SPKCategoryID` (jika ada) atau `category.ID` (atau `"Uncategorized"`).

### Format Penomoran
- **JobNumber:** `JOB/YYYYMMDD/%04d` (sequence harian via `MAX(job_number)` `Unscoped()`).
- **InvoiceNumber:** `INV/YYYYMM/%05d` (sequence bulanan saat `ProcessPayment` via `MAX(invoice_number)` `Unscoped()`).
- **ExpenseNumber:** `EXP/YYYYMMDD/%04d` (di legacy memakai `COUNT(*) + 1` tanpa `Unscoped()`).

> [!NOTE]
> Di `made-printing-backend`, penomoran offline POS wajib memakai format aman offline per terminal/device sesuai aturan PowerSync di [`AGENTS.md`](../../AGENTS.md).

---

## 2. Rumus Pricing & Dimensi

### Valid UOM & Perhitungan Kuantitas (`calcQty`)
- **`m2`** (wajib `LengthM > 0`, `WidthM > 0`):
  $$\text{calcQty} = \text{roundQty}(\text{LengthM} \times \text{WidthM} \times \text{Quantity})$$
- **`m_lari`** (wajib `LengthM > 0`):
  $$\text{calcQty} = \text{roundQty}(\text{LengthM} \times \text{Quantity})$$
- **`pcs` / `box`** (`LengthM = nil`, `WidthM = nil`):
  $$\text{calcQty} = \text{Quantity}$$

### Resolusi Customer Level & Price Tier
- Tanpa reseller: pakai `End User` (`b3c8f3a3-b26a-4638-b7f2-841a54774844`).
- Dengan reseller: pakai `reseller.CustomerLevelID` jika ada, fallback ke `Reseller` (`d2c67ef8-82e4-4d8b-968b-5a1e2f5b6154`).
- Lookup `price_tiers` berdasarkan `qtyInt = max(1, int(calcQty))` di rentang `min_qty <= qtyInt` dan `(max_qty >= qtyInt OR max_qty IS NULL)`.
- Harga satuan varian: $\text{PricePerUnit} = \text{priceTier.PricePerUnit} + \text{variant.AdditionalCost}$.
- *(Catatan legacy: `CustomerLevel.DiscountPercentage` dan `Product.BasePrice` ada di DB tetapi tidak dipakai dalam kalkulasi harga.)*

### Subtotal Item & Grand Total
- **Biaya Finishing per Item:** $\text{finishingCost} = \sum f.\text{Price}$ (disimpan di `OrderItem.AdditionalCost`).
- **Subtotal Item:**
  $$\text{Subtotal} = \text{roundMoney}\big((\text{unitPrice} \times \text{calcQty}) + (\text{finishingCost} \times \text{Quantity})\big)$$
  *(Biaya finishing dikali integer `Quantity`, **bukan** luas/panjang `calcQty`.)*
- **Order Totals:**
  $$\text{TotalProductPrice} = \text{roundMoney}\Big(\sum \text{unitPrice}_i \times \text{calcQty}_i\Big)$$
  $$\text{TotalAdditionalCost} = \text{roundMoney}\Big(\sum \text{finishingCost}_i \times \text{Quantity}_i\Big)$$
  $$\text{GrandTotal} = \text{roundMoney}(\text{TotalProductPrice} + \text{TotalAdditionalCost})$$
- Pembulatan legacy: `roundMoney` = 2 desimal, `roundQty` = 4 desimal. Tidak ada pajak atau diskon level order.

---

## 3. Pembayaran, Kembalian (Overpaid), Credit Limit & Piutang

- **Metode Pembayaran:** `cash`, `qris`, `transfer`, `tempo` (koreksi via `UpdatePaymentMethod` hanya mendukung `cash`, `qris`, `transfer`).
- **Tipe `OrderPayment`:** `FULL_PAYMENT`, `DOWN_PAYMENT`, `REPAYMENT`, `REFUND`.
- **Penanganan Overpaid / Kembalian Cash:**  
  Jika total bayar `amountPaid > grandTotal`, hitung `excess = roundMoney(amountPaid - grandTotal)`. Kurangi `excess` dari item pembayaran `cash` yang nominalnya `>= excess` (atau jika tidak ada, iterasi mundur dari payment terakhir yang `>= excess`), lalu clamp `amountPaid = grandTotal` agar saldo `cash_accounts` dan `cash_flows` tidak membengkak oleh uang kembalian.
- **Toleransi Lunas (`0.01`):** `PAID` jika `amountPaid >= grandTotal` atau `(grandTotal - amountPaid) <= 0.01`; `PARTIAL_PAID` jika `amountPaid > 0`; selainnya `UNPAID`.
- **Cek Credit Limit Reseller (`ProcessPayment`):**  
  Jika order reseller berstatus `UNPAID` / `PARTIAL_PAID` atau memakai `tempo`, jumlahkan piutang berjalan reseller (di `ProcessPayment` menjumlahkan order `IN_PRODUCTION` & `READY_FOR_PICKUP` yang belum lunas, lalu mengecek `outstandingDebt + newDebt <= reseller.CreditLimit`).
- **Piutang Customer (`customer-receivables`):** Agregasi read-only dari `orders` (`payment_status IN ('UNPAID','PARTIAL_PAID')`, `status NOT IN ('DRAFT','PENDING_PAYMENT','CANCELLED','REFUND')`, `invoice_number IS NOT NULL`). Customer retail dikelompokkan berdasarkan nomor HP yang dinormalisasi (`>= 5` digit) atau per order ID jika nomor tidak valid.

---

## 4. CashFlow, CashAccounts, Transfers, Capital, Expenses & P&L

- Seluruh mutasi saldo mengunci baris `cash_accounts` dengan `SELECT ... FOR UPDATE` (penguncian ganda selalu diurutkan alfabetis berdasarkan `name` untuk mencegah deadlock).
- `CashFlow` memakai `Type`: `DEBIT` (kas masuk) dan `CREDIT` (kas keluar), dengan `NetBalance = TotalDebit - TotalCredit`.

### Matriks Efek Samping ke `cash_accounts` & `cash_flows`
| Aksi | Efek `CashAccount.Balance` | `CashFlow.ReferenceType` | `CashFlow.Type` | Cek Saldo Cukup? |
|---|---|---|---|---|
| `Order.ProcessPayment` / `Repay` | `+ amount` | `ORDER_PAYMENT` | `DEBIT` | — |
| `Order.Refund` | `- amount` | `REFUND` | `CREDIT` | Tidak |
| `Order.UpdatePaymentMethod` | `- amt` akun lama, `+ amt` akun baru (dibalik jika `REFUND`) | Update `payment_method` pada baris existing | Tetap | Tidak |
| `CashFlow.CreateAdjustment` | `+ amount` (`DEBIT`) / `- amount` (`CREDIT`) | `ADJUSTMENT` | `DEBIT` / `CREDIT` | Tidak |
| `FundTransfer.Transfer` | `- amount` asal, `+ amount` tujuan | `FUND_TRANSFER` (2 baris) | `CREDIT` + `DEBIT` | **Ya** |
| `FundTransfer.Cancel` | Reversal saldo + soft delete `CashFlow` | `FUND_TRANSFER` | Dihapus | Tidak |
| `Capital.Create` (`INJECTION` / `WITHDRAWAL`) | `+ amount` / `- amount` | `CAPITAL_INJECTION` / `CAPITAL_WITHDRAWAL` | `DEBIT` / `CREDIT` | **Ya** (saat `WITHDRAWAL`) |
| `Capital.Delete` | Reversal saldo + soft delete `CashFlow` | `CAPITAL_*` | Dihapus | **Ya** (saat batal `INJECTION`) |
| `Expense.CreateExpense` / `PayInstallment` / `PayExpense` | `- amount` | `EXPENSE_PAYMENT` | `CREDIT` | Tidak |
| `Expense.DeleteExpense` | `+ amount` + soft delete `CashFlow` | `EXPENSE_PAYMENT` | Dihapus | Tidak |

### Expenses, Diskon Sintetis & Profit & Loss
- **Kategori Pengeluaran:** `PRODUCTION` (wajib punya `ProductCategoryID`, dihitung sebagai COGS) dan `OPERATIONAL` (dihitung sebagai Opex).
- **Diskon Pembelian di Expense:** Jika `Discount > 0`, legacy menyisipkan 1 `ExpenseItem` bernilai negatif (`-Discount`) dengan UUID kategori khusus `00000000-0000-0000-0000-000000000000` (`"Potongan Pembelian (Diskon)"`), lalu mem-filternya saat read & query P&L. *(Sebaiknya diganti kolom `discount` eksplisit di rewrite.)*
- **Profit & Loss (`report_repository.go`):**
  - **Revenue:** `SUM(order_items.subtotal)` untuk order ber-invoice yang statusnya bukan `DRAFT`, `CANCELLED`, `REFUND`.
  - **COGS:** `SUM(expense_items.amount)` pada kategori `PRODUCTION` (`product_category_id IS NOT NULL`, mengecualikan UUID diskon).
  - **Opex:** `SUM(expense_items.amount)` pada kategori `OPERATIONAL` (mengecualikan UUID diskon).
  - **Gross Profit:** `Revenue - COGS`; **Net Profit:** `GrossProfit - Opex`.

---

## 5. Printer Service (`cmd/printer/main.go`)

- Binary Windows-only (`//go:build windows`) menggunakan `kardianos/service` (`ERPPrinterAgent`) yang mendengarkan `127.0.0.1:9876` (CORS `AllowPrivateNetwork: true`).
- Berfungsi sebagai bridge lokal antara frontend React di browser dengan printer thermal Windows (`github.com/alexbrainman/printer`) untuk mengirim raw byte **ESC/POS** (`POST /print` dengan `printer_name` & `raw_data`).
- **Tidak terhubung ke PostgreSQL maupun API backend utama.**
