postgres:
	sudo docker run --name postgres15-alpine -p 5432:5432 -e POSTGRES_USER=root -e POSTGRES_PASSWORD=1234 -d postgres:15.2-alpine

createdb:
	sudo docker exec -it postgres15-alpine createdb --username=root --owner=root simple_bank

dropdb:
	sudo docker exec -it postgres15-alpine dropdb simple_bank

migrateup:
	migrate -path db/migration -database="postgresql://root:1234@localhost:5432/simple_bank?sslmode=disable" -verbose up

migrateup1:
	migrate -path db/migration -database="postgresql://root:1234@localhost:5432/simple_bank?sslmode=disable" -verbose up 1

migratedown:
	migrate -path db/migration -database="postgresql://root:1234@localhost:5432/simple_bank?sslmode=disable" -verbose down

migratedown1:
	migrate -path db/migration -database="postgresql://root:1234@localhost:5432/simple_bank?sslmode=disable" -verbose down 1

awsmigrateup:
	migrate -path db/migration -database="postgresql://postgres:Lorraine_Got_Nasi_Kucing@lorraine.cyg3phzfa3cu.ap-northeast-1.rds.amazonaws.com:5432/simple_bank" -verbose up

awsmigratedown:
	migrate -path db/migration -database="postgresql://postgres:Lorraine_Got_Nasi_Kucing@lorraine.cyg3phzfa3cu.ap-northeast-1.rds.amazonaws.com:5432/simple_bank" -verbose down

sqlc:
	sqlc generate

test:
	go test -v -cover ./...

server:
	go run main.go

.PHONY: postgres createdb dropdb migrateup migratedown sqlc test server awsmigrateup awsmigratedown migrateup1 migratedown1