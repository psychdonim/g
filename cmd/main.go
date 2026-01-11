package main

import (
	"gitlab.com/psychdonim/G/internal/query/querye"
	"gitlab.com/psychdonim/G/internal/server/tcp"
	"gitlab.com/psychdonim/G/internal/storage/inmemory"
)

func main() {
	storage := new(inmemory.InMemory)

	queryEngine := new(querye.QueryE)
	queryEngine.Hook(storage)

	server := new(tcp.TcpServer)
	server.Hook(queryEngine)

	server.Start()
}
