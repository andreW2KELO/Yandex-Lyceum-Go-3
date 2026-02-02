package Step_8_GRPC

// gRPC это система вызова удаленных процедур (Remote Procedure Calls — RPC)

// первоначально разработанная в Google в 2015 году. gRPC основан на идее определения сервиса,
// указания методов, которые можно вызывать удаленно, с их параметрами и типами возвращаемых значений.

// генерация кода с помощью команды:
// protoc --go_out=. --go_opt=paths=source_relative     --go-grpc_out=. --go-grpc_opt=paths=source_relative     proto/geometry.proto
// После генерации кода, возможно, вам понадобиться подтянуть зависимости:
// go mod tidy

// go run ./cmd/server/main.go
// go run ./cmd/client/main.go
