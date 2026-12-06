setlocal
set TEST_DATABASE_URL=postgres://app:app@localhost:5432/tickets_test
set TEST_REDIS_URL=redis://localhost:6379/1
go test -race %*