# Naming Convention Guidelines

Consistency in naming across all layers prevents confusion and reduces cognitive overhead.

## 1. Directory and File Names

*   **Lowercase with Underscore (snake_case)**: All Go files must be named using snake_case (e.g., `order_repository.go`, `order_handler.go`, `order_payment_usecase.go`).
*   **Package Names**: Short, concise, lowercase, single word where possible (e.g., `domain`, `usecase`, `infrastructure`, `delivery`).
*   **Module Directories**: Singular noun for domain modules (e.g., `user`, `auth`, `rbac`, `product`, `reseller`, `order`, `cashflow`, `expense`, `payable`, `receivable`, `capital`, `supplier`, `report`, `dashboard`, `sync`).

## 2. Struct and Interface Naming

*   **Entities**: Singular noun in PascalCase (e.g., `User`, `Order`, `Product`, `Reseller`).
*   **Repository Interfaces**: Suffix with `Repository` in `domain/` (e.g., `UserRepository`, `OrderRepository`).
*   **Repository Implementations**: Unexported struct in `infrastructure/` (e.g., `userRepository`, `orderRepository`) exposed via constructor `NewUserRepository(db *gorm.DB) domain.UserRepository`.
*   **Usecase Struct**: Suffix with `Usecase` (e.g., `UserUsecase`, `OrderPaymentUsecase`).
*   **Handler Struct**: Suffix with `Handler` in `delivery/` (e.g., `UserHandler`, `OrderHandler`).
*   **DTOs**:
    *   Requests: Suffix with `Request` (e.g., `CreateOrderRequest`, `LoginRequest`).
    *   Responses: Suffix with `Response` (e.g., `UserResponse`, `OrderResponse`).

## 3. Method Naming

*   **Repository**: Focus on data access actions:
    *   `GetByID(ctx, id)`
    *   `GetByIDs(ctx, ids)`
    *   `List(ctx, filter, pagination)`
    *   `GetLookup(ctx, filter, pagination)`
    *   `Create(ctx, entity)`
    *   `Update(ctx, entity)`
    *   `Delete(ctx, id)`
*   **Usecase**: Focus on business verbs:
    *   `CreateOrder`, `SubmitOrder`, `ProcessPayment`, `CancelOrder`, `Login`, `RefreshToken`.
*   **Handler**: Focus on HTTP action:
    *   `Create`, `GetByID`, `List`, `GetLookup`, `Update`, `Delete`.

## 4. Sentinel Errors & Error Codes

*   Always prefix sentinel errors with `Err` in PascalCase (e.g., `ErrUserNotFound`, `ErrOrderNotFound`, `ErrInvalidCredentials`).
*   Error codes in HTTP responses must be uppercase snake_case strings matching the error (e.g., `"USER_NOT_FOUND"`, `"ORDER_NOT_FOUND"`, `"VALIDATION_ERROR"`).

## 5. URI & Endpoint Naming

*   Use **plural nouns** consistently for REST resources (`/api/v1/users`, `/api/v1/orders`, `/api/v1/capitals`, `/api/v1/cash-accounts`, `/api/v1/fund-transfers`, `/api/v1/finishings`).
*   Keep operational/transactional resources separate from `/api/v1/reports/...` and `/api/v1/analytics/...`.
*   Avoid duplicate endpoints for the same business action.
