package main

func main() {
	httpServer := NewHttpServer(":8000")
	go httpServer.run()

	gRPCServer := NewGRPCService(":9000")
	gRPCServer.Run()
}
