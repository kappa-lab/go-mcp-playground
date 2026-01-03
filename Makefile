build/server: 
	go build -o tmp/main cmd/server/main.go 

run/server:
	go run cmd/server/main.go