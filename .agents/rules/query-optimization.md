# Query Optimization Guidelines

Guidelines for high-performance GORM database interactions with PostgreSQL and OpenTelemetry instrumentation.

## 1. Avoid N+1 Queries (Batch Fetching)

*   **NEVER** query related records inside a loop (N+1 queries).
*   For cross-module relations, collect foreign IDs in a slice, call `GetByIDs(ctx, ids)` once, and build an in-memory map:
    ```go
    userIDs := make([]string, 0, len(orders))
    for _, o := range orders {
        userIDs = append(userIDs, o.DesignerID)
    }
    users, err := uc.userRepo.GetByIDs(ctx, uniqueStrings(userIDs))
    // Map by ID for O(1) lookup
    ```

## 2. Mandatory Pagination & Scopes

*   List endpoints **MUST** use pagination. Never return unbounded result sets (`SELECT * FROM table`).
*   Use `response.ParsePagination(c)` to parse and clamp `page`, `per_page` (default 20, max 100), and optional `sort_by`.
*   Apply pagination via GORM scopes (`.Scopes(params.Paginate())`).
*   Perform a separate `Count` query for total rows before fetching paged data:
    ```go
    var total int64
    if err := r.getDB(ctx).Model(&OrderModel{}).Count(&total).Error; err != nil {
        return nil, 0, err
    }

    var models []OrderModel
    err := r.getDB(ctx).
        Select("id", "job_number", "status", "payment_status", "grand_total", "created_at").
        Scopes(params.Paginate()).
        Order("created_at DESC").
        Find(&models).Error
    ```

## 3. Explicit Column Selection

*   Avoid `SELECT *`. Explicitly specify columns needed using `.Select(...)` to reduce memory allocation and database I/O.

## 4. Context Propagation (OTel & Cancellation)

*   Always use `trx.GetDB(ctx, r.db)` (which chains `.WithContext(ctx)`) on every GORM operation.
*   This guarantees both prompt cancellation when an HTTP client disconnects and accurate SQL child spans in OpenObserve via `otelgorm`.
