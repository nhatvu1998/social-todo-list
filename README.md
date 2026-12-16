# Social Todo List

Repo thực hành cho lộ trình [Go trong 2 tuần](https://claude.ai/artifact/W2erc4egMEmWkdTf6Yy5En) (14/12 – 27/12/2026).
Đây là khung: server, Docker và test đã có sẵn, phần logic để bạn tự viết.

## Chạy

Cần Docker Desktop đang mở.

```bash
docker compose up -d --wait postgres
```

```bash
go run ./cmd/api
```

Mở http://localhost:8080/readyz. Các API chưa làm trả về `501 not_implemented`.

| Lệnh | Việc |
|---|---|
| `make up` / `make run` | PostgreSQL / API trên máy |
| `make app` | PostgreSQL và API, đều trong Docker |
| `make week2` | Thêm Redis, NATS (có JetStream), Jaeger (http://localhost:16686) |
| `make test` | Toàn bộ test, bật `-race` |
| `make todo` | Liệt kê test của các bài chưa làm |
| `make down` / `make reset` | Dừng / dừng và **xoá dữ liệu** |

API tự có giá trị mặc định cho local. Nó không tự đọc file `.env`; muốn dùng thì chạy
`set -a; source .env; set +a` trước (nhớ để `DB_DSN` trong dấu nháy đơn).

## Cách làm bài

1. Tìm `TODO(ngày N)` trong code.
2. Viết phần đó. Test của bài tự chuyển từ SKIP sang PASS hoặc FAIL.
3. `go test -race -v ./internal/item`

Test xanh chưa có nghĩa là đã xong: bài chưa làm được bỏ qua. Xem `make todo`.

## Lộ trình

### Tuần 1: một service

- [ ] **Ngày 1 · 14/12** Worker pool, fan-in, data race: [exercises/day01](exercises/day01/day01.go)
- [ ] **Ngày 2 · 15/12** CRUD bằng GIN và PostgreSQL: [storage](internal/item/storage_postgres.go), [handler](internal/item/transport_gin.go) *(không có test tự động, thử bằng Postman)*
- [ ] **Ngày 3 · 16/12** [Business layer](internal/item/business.go), [middleware Recover](internal/middleware/recover.go)
- [ ] **Ngày 4 · 17/12** bcrypt, JWT, middleware: [internal/auth](internal/auth/auth.go); thêm API register và login
- [ ] **Ngày 5 · 18/12** [Like/unlike](internal/like/like.go), seek paging trong `Service.List`
- [ ] **Ngày 6 · 19/12** [Local pub/sub](internal/pubsub/local.go), [job retry](internal/job/job.go), đếm `liked_count`; upload S3 *(tự thêm, cần tài khoản AWS)*
- [ ] **Ngày 7 · 20/12** Chạy lại mọi API, đẩy lên GitHub

### Tuần 2: microservices

- [ ] **Ngày 8 · 21/12** [REST client có timeout và retry](internal/userclient/client.go); build từng service bằng [Dockerfile](Dockerfile) có sẵn
- [ ] **Ngày 9 · 22/12** Tách `cmd/gateway`, `cmd/user`, `cmd/item`, `cmd/like`
- [ ] **Ngày 10 · 23/12** [Cache user bằng Redis](internal/cache/user.go), tracing sang Jaeger
- [ ] **Ngày 11 · 24/12** gRPC: [user.proto](proto/user/v1/user.proto)
- [ ] **Ngày 12 · 25/12** Đếm like qua NATS, [chặn panic trong subscriber](internal/subscriber/safe.go)
- [ ] **Ngày 13 · 26/12** Đưa mọi service vào [docker-compose.yml](docker-compose.yml)
- [ ] **Ngày 14 · 27/12** README, sơ đồ kiến trúc, tập kể project

## Cấu trúc

```
cmd/api            điểm vào, nối các phần với nhau
internal/item      transport_gin → business → storage_postgres
internal/common    kiểu lỗi chung và JSON lỗi
migrations         schema, chạy khi volume PostgreSQL còn trống
exercises          bài tập tách rời project
```
