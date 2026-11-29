---
name: concurrency-locking
description: >-
  Prevent race conditions, lost updates, duplicate numbering, and deadlocks on
  concurrent database mutations in PostgreSQL + GORM. Use when implementing
  sequence reordering, document numbering, stock/balance updates, payments,
  refunds, or multi-row transfers.
---

# Concurrency & Race-Condition Locking Guide

Use this skill whenever a mutation reads existing state and writes back a derived value (`MAX(sequence) + 1`, `balance - amount`, `stock - qty`, `paid_amount + payment`, sequence shifting, or sequential invoice/SPK numbers).

---

## 1. Lock Selection Matrix

| Mutation Pattern | Locking Strategy | Why |
| :--- | :--- | :--- |
| **Table-wide sequence / numbering** (`categories.sequence`, `products.sequence`, `orders.order_number`, `spk_number`) | **`SELECT pg_advisory_xact_lock(<key>)`** | Serializes inserts & multi-row shifts even when the target row does not exist yet; zero deadlock; auto-released on commit/rollback. |
| **Single-entity balance / stock / payment** (`accounts.balance`, `orders.paid_amount`, `payables.remaining`) | **`SELECT ... FOR UPDATE`** (`clause.Locking{Strength: "UPDATE"}`) | Locks only the target row(s), allowing unrelated accounts/orders to proceed concurrently. |
| **Multi-row transfer** (e.g., cash transfer from Account A to Account B) | **`SELECT ... FOR UPDATE` with canonical ID sort** (`sort.Strings([]string{fromID, toID})`) | Always locking rows in deterministic UUID order prevents A→B / B→A deadlocks. |
| **Simple counter / delta** (no pre-read branch needed) | **Atomic SQL update** (`UPDATE ... SET qty = qty - ? WHERE id = ? AND qty >= ?`) | Single atomic statement without read-modify-write race. |
| **Offline POS / PowerSync retries** | **Idempotency key / client UUID + unique index** | Prevents duplicate mutations on network retries. |

---

## 2. Critical Rule: Read AFTER Acquiring the Lock

Never read the value (`GetByID`, `GetMaxSequence`, `GetBalance`) *before* starting the transaction and acquiring the lock.

```go
// ✅ CORRECT: Lock first inside trx.Manager, then read fresh state
err := u.txManager.Execute(ctx, func(txCtx context.Context) error {
    if err := u.repo.AcquireSequenceLock(txCtx); err != nil {
        return err
    }
    cat, err := u.repo.GetByID(txCtx, id) // Fresh sequence guaranteed
    if err != nil {
        return err
    }
    // ... shift & update ...
})

// ❌ RACE CONDITION: Reading before transaction/lock can return stale data
cat, err := u.repo.GetByID(ctx, id)
err = u.txManager.Execute(ctx, func(txCtx context.Context) error {
    // Another request may have already changed cat.Sequence!
})
```

---

## 3. Advisory Lock Key Registry

Keep advisory lock keys unique across modules to avoid unintended cross-module blocking:

| Key (`int64`) | Scope | Owner Module |
| :--- | :--- | :--- |
| `100003` | `categories.sequence` mutations | `internal/modules/category` |
| `100004` | `suppliers.sequence` mutations | `internal/modules/supplier` |
| `100005` | `products.sequence` mutations | `internal/modules/product` |
| `100006` | `expense_categories.sequence` mutations | `internal/modules/expensecategory` |

When adding a new advisory lock in another module, pick the next unused key and register it in this table.

---

## 4. Checklist for Race-Prone Mutations

- [ ] Is the entire read-modify-write wrapped in `trx.Manager.Execute`?
- [ ] Is the lock (`pg_advisory_xact_lock` or `FOR UPDATE`) acquired **before** reading the mutable state?
- [ ] When locking multiple rows with `FOR UPDATE`, are IDs sorted deterministically first?
- [ ] Are read-only endpoints (`List`, `GetLookup`) left lock-free?
