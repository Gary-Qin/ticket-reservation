setlocal
set DATABASE_URL=postgres://app:app@localhost:5432/tickets
set REDIS_URL=redis://localhost:6379/0
go run ./cmd/api