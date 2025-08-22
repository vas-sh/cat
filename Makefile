create-db:
	sudo docker run -e POSTGRES_DB=catdb -e POSTGRES_USER=catuser -e POSTGRES_PASSWORD=5555 -d -p 5435:5432 postgres:17.4-alpine3.21
run:
	go run cmd/main.go