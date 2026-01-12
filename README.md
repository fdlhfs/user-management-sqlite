# go-user-crud

Simple Go CRUD server using SQLite.

**Overview**
- **Project:**: Minimal REST API for `User` entity (create, list, get, update, delete).
- **Server entry:**: [cmd/server/main.go](cmd/server/main.go)
- **Router:**: [internal/interfaces/http/router.go](internal/interfaces/http/router.go)
- **Handler:**: [internal/infrastructure/http/user_handler.go](internal/infrastructure/http/user_handler.go)
- **SQLite repo:**: [internal/infrastructure/persistence/sqlite_user_repository.go](internal/infrastructure/persistence/sqlite_user_repository.go)

**Prerequisites**
- **Go:**: 1.20+ (project uses `go 1.24`).
- **Git:**: optional to clone repository.

Note: This repository uses the pure-Go SQLite driver `modernc.org/sqlite` so a C compiler (gcc) is NOT required. If you replace the driver with `github.com/mattn/go-sqlite3`, you must install a C toolchain (e.g., MinGW) and enable CGO.

**Setup**
1. Open a terminal in the project root.
2. Tidy modules (installs deps):

```bash
go mod tidy
```

3. Confirm the code imports `modernc.org/sqlite` (no CGO required):
- [internal/infrastructure/persistence/sqlite_user_repository.go](internal/infrastructure/persistence/sqlite_user_repository.go)
- [cmd/server/main.go](cmd/server/main.go)

**Run (development)**

To run the server directly:

```bash
go run cmd/server/main.go
```

The server listens on `:8080` by default. The first run will create `users.db` in the working directory and auto-create the `users` table.

**Build (produce binary)**

```bash
go build -o bin/server cmd/server/main.go
./bin/server
```

On Windows (PowerShell):

```powershell
go build -o .\bin\server.exe cmd/server/main.go
.\bin\server.exe
```

**API Endpoints**
- **Create user**: `POST /users`
  - Body: JSON `{ "name": "Alice", "email": "alice@example.com" }`
  - Returns: `201 Created`

- **List users**: `GET /users`
  - Returns: JSON array of users

- **Get user**: `GET /users/{id}`
  - Returns: JSON for the user or `404` if not found

- **Update user**: `PUT /users/{id}`
  - Body: JSON `{ "name": "New Name", "email": "new@example.com" }`

- **Delete user**: `DELETE /users/{id}`
  - Returns: `204 No Content`

**Examples (curl)**

Create:

```bash
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{"name":"Alice","email":"alice@example.com"}'
```

List:

```bash
curl http://localhost:8080/users
```

Get:

```bash
curl http://localhost:8080/users/1
```

Update:

```bash
curl -X PUT http://localhost:8080/users/1 \
  -H "Content-Type: application/json" \
  -d '{"name":"Alice Updated","email":"alice2@example.com"}'
```

Delete:

```bash
curl -X DELETE http://localhost:8080/users/1
```

**Testing (cross-platform)**

Start the server in one terminal:

```bash
go run cmd/server/main.go
```

Then use the platform-specific examples below.

Windows — PowerShell (recommended, `Invoke-RestMethod`):

```powershell
$base = 'http://localhost:8080'

# Create
$body = @{ name = 'Alice'; email = 'alice@example.com' } | ConvertTo-Json
Invoke-RestMethod -Uri "$base/users" -Method Post -Body $body -ContentType 'application/json'

# List
Invoke-RestMethod -Uri "$base/users" -Method Get

# Get
Invoke-RestMethod -Uri "$base/users/1" -Method Get

# Update
$body = @{ name = 'Alice Updated'; email = 'alice2@example.com' } | ConvertTo-Json
Invoke-RestMethod -Uri "$base/users/1" -Method Put -Body $body -ContentType 'application/json'

# Delete
Invoke-RestMethod -Uri "$base/users/1" -Method Delete

# Cleanup empty entries
$users = Invoke-RestMethod -Uri "$base/users" -Method Get
foreach ($u in $users) { if ([string]::IsNullOrEmpty($u.name) -or [string]::IsNullOrEmpty($u.email)) { Invoke-RestMethod -Uri "$base/users/$($u.id)" -Method Delete } }
```

Linux / macOS (bash) — curl (recommended):

```bash
# Create
curl -v -H "Content-Type: application/json" --data '{"name":"Alice","email":"alice@example.com"}' http://localhost:8080/users

# List
curl http://localhost:8080/users

# Get
curl http://localhost:8080/users/1

# Update
curl -v -X PUT -H "Content-Type: application/json" --data '{"name":"Alice Updated","email":"alice2@example.com"}' http://localhost:8080/users/1

# Delete
curl -v -X DELETE http://localhost:8080/users/1
```



Created by Fadillah Fajrisani