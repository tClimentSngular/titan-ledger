package grpc

import (
	"context"

	"github.com/tClimentSngular/titan-ledger/internal/adapters/grpc/pb"
	"github.com/tClimentSngular/titan-ledger/internal/core/ports"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Server struct {
	pb.UnimplementedLedgerServiceServer
	service ports.AccountService
}

func NewServer(service ports.AccountService) *Server {
	return &Server{
		service: service,
	}
}

func (s *Server) CreateAccount(ctx context.Context, req *pb.CreateAccountRequest) (*pb.CreateAccountResponse, error) {
	// Llamamos a la lógica de negocio
	account, err := s.service.CreateAccount(ctx, req.Id, req.OwnerName)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to create account: %v", err)
	}

	//Mapeamos la respuesta de Dominio->Proto
	return &pb.CreateAccountResponse{
		Id:        account.ID,
		OwnerName: account.OwnerName,
		Balance:   account.Balance,
	}, nil
}

func (s *Server) Deposit(ctx context.Context, req *pb.DepositRequest) (*pb.Empty, error) {
	err := s.service.Deposit(ctx, req.Id, req.Amount)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to deposit: %v", err)
	}
	return &pb.Empty{}, nil
}

func (s *Server) Withdraw(ctx context.Context, req *pb.WithdrawRequest) (*pb.Empty, error) {
	err := s.service.Withdraw(ctx, req.Id, req.Amount)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to withdraw: %v", err)
	}
	return &pb.Empty{}, nil
}

func (s *Server) GetAccount(ctx context.Context, req *pb.GetAccountRequest) (*pb.AccountResponse, error) {
	account, err := s.service.GetAccount(ctx, req.Id)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "account not found")
	}

	return &pb.AccountResponse{
		Id:        account.ID,
		OwnerName: account.OwnerName,
		Balance:   account.Balance,
	}, nil
}
