# Finance Backend

A role-based finance dashboard backend built with **Go**, **Echo**, **MongoDB**, and **JWT authentication**.

---

## Tech Stack

| Layer        | Technology                  |
|--------------|-----------------------------|
| Language     | Go 1.22                     |
| Framework    | Echo v4                     |
| Database     | MongoDB                     |
| Auth         | JWT (HS256)                 |
| Validation   | go-playground/validator     |
| Password     | bcrypt                      |

---

## Project Structure

```
finance-backend/
├── main.go                  # Entry point — server setup, middleware, startup
├── config/
│   └── db.go                # MongoDB connection and collection accessor
├── models/
│   ├── user.go              # User struct, roles, status, request/response types
│   └── transaction.go       # Transaction struct, filter, request types
├── handlers/
│   ├── auth.go              # Register, Login
│   ├── user.go              # GetAll, UpdateRole, UpdateStatus
│   ├── transaction.go       # Create, GetAll, GetByID, Update, Delete
│   └── dashboard.go         # Summary, CategoryTotals, MonthlyTrends, RecentActivity
├── middleware/
│   ├── jwt.go               # Bearer token validation, claims extraction
│   └── rbac.go              # Role-based access control guard
├── services/
│   ├── auth.go              # Register/login business logic, token generation
│   ├── user.go              # Admin user management logic
│   ├── transaction.go       # Financial record CRUD and filtering logic
│   └── dashboard.go         # MongoDB aggregation pipelines for analytics
├── routes/
│   └── routes.go            # All route definitions with middleware applied
├── utils/
│   ├── response.go          # Standardised API response helpers
│   └── validator.go         # Echo-compatible request validator
├── .env.example             # Environment variable template
└── README.md
```

---

## Getting Started

### Prerequisites

- Go 1.22+
- MongoDB running locally or a MongoDB Atlas URI

### Setup

```bash
# 1. Clone the repository
git clone https://github.com/your-username/finance-backend.git
cd finance-backend

# 2. Install dependencies
go mod tidy

# 3. Configure environment
cp .env.example .env
# Edit .env with your MongoDB URI and JWT secret

# 4. Run the server
go run main.go
```

The server starts at `http://localhost:8080`.

### Environment Variables

| Variable          | Description                              | Default     |
|-------------------|------------------------------------------|-------------|
| `PORT`            | HTTP server port                         | `8080`      |
| `MONGO_URI`       | MongoDB connection string                | *(required)*|
| `MONGO_DB`        | MongoDB database name                    | `finance_db`|
| `JWT_SECRET`      | Secret key for signing JWT tokens        | *(required)*|
| `JWT_EXPIRY_HOURS`| Token validity in hours                  | `24`        |

---

## Role System

| Role      | Description                                              |
|-----------|----------------------------------------------------------|
| `viewer`  | Read-only access to transactions, summary, recent feed   |
| `analyst` | Viewer access + category breakdowns + monthly trends     |
| `admin`   | Full access including write operations and user management|

---

## API Reference

All protected endpoints require the header:
```
Authorization: Bearer <token>
```

All responses follow this envelope:
```json
{
  "success": true,
  "message": "human readable message",
  "data": {}
}
```
Errors return `"success": false` with an `"error"` field instead of `"data"`.

---

### Auth

#### Register
```
POST /api/auth/register
```
```json
{
  "name": "Alice",
  "email": "alice@example.com",
  "password": "secret123",
  "role": "analyst"
}
```
- `role` is optional — defaults to `viewer`
- Returns the created user object (no password field)

#### Login
```
POST /api/auth/login
```
```json
{
  "email": "alice@example.com",
  "password": "secret123"
}
```
- Returns `{ "token": "...", "user": { ... } }`
- Inactive accounts are rejected with `403 Forbidden`

---

### Users *(Admin only)*

#### List all users
```
GET /api/users?page=1&limit=20
```
Returns paginated user list with `total`, `page`, `limit`, `total_pages`.

#### Update user role
```
PATCH /api/users/:id/role
```
```json
{ "role": "analyst" }
```
- Admins cannot change their own role

#### Update user status
```
PATCH /api/users/:id/status
```
```json
{ "status": "inactive" }
```
- Admins cannot deactivate themselves
- Deactivated users cannot log in

---

### Transactions

#### Create *(Admin only)*
```
POST /api/transactions
```
```json
{
  "amount": 5000.00,
  "type": "income",
  "category": "Salary",
  "date": "2024-06-01",
  "notes": "June salary"
}
```

#### List with filters *(All roles)*
```
GET /api/transactions?type=expense&category=Food&start_date=2024-01-01&end_date=2024-12-31&page=1&limit=20
```

| Query Param  | Type   | Description                     |
|--------------|--------|---------------------------------|
| `type`       | string | `income` or `expense`           |
| `category`   | string | Exact category match            |
| `start_date` | string | `YYYY-MM-DD` lower bound        |
| `end_date`   | string | `YYYY-MM-DD` upper bound        |
| `page`       | int    | Page number (default: 1)        |
| `limit`      | int    | Items per page (default: 20, max: 100)|

#### Get by ID *(All roles)*
```
GET /api/transactions/:id
```

#### Update *(Admin only)*
```
PUT /api/transactions/:id
```
All fields are optional — only provided fields are updated.

#### Delete *(Admin only)*
```
DELETE /api/transactions/:id
```

---

### Dashboard

#### Summary *(All roles)*
```
GET /api/dashboard/summary
```
```json
{
  "total_income": 15000.00,
  "total_expenses": 8500.00,
  "net_balance": 6500.00,
  "total_records": 42
}
```

#### Recent activity *(All roles)*
```
GET /api/dashboard/recent?limit=10
```
Returns the most recent transactions sorted by date descending.

#### Category totals *(Analyst + Admin)*
```
GET /api/dashboard/categories?type=expense
```
- `type` is optional — omit to include both income and expense
```json
[
  { "category": "Food", "total": 1200.00, "count": 15 },
  { "category": "Transport", "total": 450.00, "count": 8 }
]
```

#### Monthly trends *(Analyst + Admin)*
```
GET /api/dashboard/trends?months=6
```
- `months` defaults to 6, max 24
```json
[
  { "year": 2024, "month": 1, "income": 5000, "expense": 2800, "net": 2200 },
  { "year": 2024, "month": 2, "income": 5000, "expense": 3100, "net": 1900 }
]
```

---

### Health Check *(Public)*
```
GET /health
```
```json
{ "status": "ok", "service": "finance-backend" }
```

---

## Error Codes

| Status | Meaning                                         |
|--------|-------------------------------------------------|
| 400    | Bad request — validation failed or invalid input|
| 401    | Unauthorized — missing or invalid token         |
| 403    | Forbidden — insufficient role permissions       |
| 404    | Not found — resource does not exist             |
| 409    | Conflict — duplicate email on register          |
| 500    | Internal server error                           |

---

## Design Decisions & Assumptions

**Role defaulting:** New registrations default to the `viewer` role if none is specified. Roles can only be escalated by an admin after account creation.

**Password security:** Passwords are hashed with `bcrypt` at default cost (10 rounds). Plain-text passwords are never stored or logged.

**JWT strategy:** Tokens are stateless HS256-signed JWTs. There is no token revocation mechanism — deactivating a user prevents new logins but does not invalidate already-issued tokens. For production, a token blacklist (e.g. Redis) should be added.

**Partial updates:** `PUT /api/transactions/:id` behaves as a partial update (PATCH semantics) — only fields present in the request body are modified. This avoids accidental data loss.

**Date handling:** All dates are stored and returned in UTC. The API accepts dates in `YYYY-MM-DD` format.

**Pagination:** All list endpoints support `page` and `limit` query parameters and return `total` and `total_pages` in the response.

**Self-protection:** Admins cannot change their own role or deactivate their own account to prevent accidental lockout.

**Separation of concerns:** Each layer (handler → service → database) has a single responsibility. Handlers parse HTTP, services contain business logic, services own all database interaction.

---

## Quick Test Flow

```bash
# 1. Register an admin
curl -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{"name":"Admin","email":"admin@example.com","password":"admin123","role":"admin"}'

# 2. Login
curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@example.com","password":"admin123"}'

# 3. Use the token from step 2
TOKEN="<paste token here>"

# 4. Create a transaction
curl -X POST http://localhost:8080/api/transactions \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"amount":5000,"type":"income","category":"Salary","date":"2024-06-01","notes":"June salary"}'

# 5. View dashboard summary
curl http://localhost:8080/api/dashboard/summary \
  -H "Authorization: Bearer $TOKEN"
```
