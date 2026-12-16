.PHONY: up down reset run test todo app week2

up:      ## MySQL
	docker compose up -d --wait mysql
down:    ## Dừng tất cả, giữ dữ liệu
	docker compose --profile app --profile week2 down
reset:   ## XOÁ dữ liệu MySQL, chạy lại migration
	docker compose --profile app --profile week2 down -v
run:     ## Chạy API trên máy
	go run ./cmd/api
test:
	go test -race ./...
todo:    ## Bài nào còn chưa làm
	@go test -v ./... | grep -E 'TODO ngày' | sort -u
app:     ## MySQL + API trong Docker
	docker compose --profile app up -d --build --wait
week2:   ## Thêm Redis, NATS, Jaeger
	docker compose --profile week2 up -d
