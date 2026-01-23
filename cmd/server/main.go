package main

import (
	"fmt"
	"log"
	"net"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	// Importamos tu adaptador con un alias para no confundirlo con la librería oficial
	grpcAdapter "github.com/tClimentSngular/titan-ledger/internal/adapters/grpc"
	"github.com/tClimentSngular/titan-ledger/internal/adapters/grpc/pb"
	"github.com/tClimentSngular/titan-ledger/internal/adapters/repository"
	"github.com/tClimentSngular/titan-ledger/internal/core/services"
)

func main() {
	// 0 - Configuración de un listener
	port := ":9090"

	lis, err := net.Listen("tcp", port)
	if err != nil {
		log.Fatalf("Fallo al escuchar en el puerto %v: %v", port, err)
	}

	// 1 - Inicialización de los adaptadores
	// Cambiamos de un repo en memoria a otro en postgreSQL
	//repo := repository.NewMemAccountRepository()
	connStr := "postgres://titan:secret@localhost:5432/ledger_db"
	repo, err := repository.NewPostgresRepository(connStr)
	if err != nil {
		log.Fatalf("Fallo al conectarse a la BBDD: %v", err)
	}
	log.Println("✅ Conectado a Postgres y tabla asegurada.")

	// 2 - Inyección de dependencias - Cabelado. Le pasamos el repo que hemos definido
	accountService := services.NewAccountService(repo)

	// 3 - Preparamos el adaptador primario(gRPC), creando lo que traduce proto a dominio
	myGrpcServer := grpcAdapter.NewServer(accountService)

	// 4 - Servidor GRPC
	//Creamos el servidor base de googe
	grpcServer := grpc.NewServer()

	//Y registramos nuestros servicio en el servidor base
	pb.RegisterLedgerServiceServer(grpcServer, myGrpcServer)

	reflection.Register(grpcServer) //Para que grpcurl vea los servicios

	//5 - ejecución
	fmt.Printf("🚀 Titan Ledger corriendo en el puerto %s\n", port)

	// Serve es una llamada bloqueante. El programa se queda aquí esperando peticiones.
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("Fallo al levantar el servidor: %v", err)
	}

}
