package order


import (
	"context"

	pb "github.com/GiaBao0510/CleanArchitecture-templates/gen/proto/order/v1"
	domain "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/order"
	uc "github.com/GiaBao0510/CleanArchitecture-templates/internal/usecase/order"
	grpcerrors "github.com/GiaBao0510/CleanArchitecture-templates/internal/adapter/delivery/grpc/errors"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Server struct {
	pb.UnimplementedOrderServiceServer
	service *uc.Service
} 

func NewServer(svc *uc.Service) *Server { 
	return &Server{
		service: svc,
	}
}

func toProto(u uc.OrderResponse) *pb.OrderResponse {
	return &pb.OrderResponse{
		Id: u.ID.String(),
		Quantity: int64(u.Quantity),
		Total: u.Total,
		CreatedAt:timestamppb.New(u.CreatedAt),
		UpdatedAt: timestamppb.New(u.UpdatedAt),
	}
}

func domainToProto_Order(u *domain.Order) *pb.OrderResponse{
	return &pb.OrderResponse{
		Id: u.ID.String(),
		Quantity: int64(u.Quantity),
		Total: u.Total,
		CreatedAt:timestamppb.New(u.CreatedAt),
		UpdatedAt: timestamppb.New(u.UpdatedAt),
	}
}

// create
func (s *Server) CreateOrder(ctx context.Context, req *pb.CreateOrderRequest) (*pb.OrderResponse, error) {
	out, err := s.service.Create(ctx, uc.CreateOrderRequest {
		Quantity: int(req.GetQuantity()),
		Total: req.GetTotal(),
	})

	if err != nil {
		return nil, grpcerrors.Map(err)
	}
	return toProto(out), nil
}

// get
func(s *Server) GetOrder(ctx context.Context, req *pb.GetOrderRequest) (*pb.OrderResponse, error) {
	id, err := grpcerrors.ParseID(req.GetId())
	if err != nil {
		return nil, grpcerrors.Map(err)
	}

	out, err := s.service.Get(ctx, id)
	if err != nil {
		return nil, grpcerrors.Map(err)
	}

	return toProto(out), nil
}

//List
func(s *Server) ListOrder(ctx context.Context, req *pb.ListOrdersRequest) (*pb.ListOrdersResponse, error) {
	out, err := s.service.List(ctx, uc.ListOrderRequest{
		Limit: req.GetLimit(),
		Offset: req.GetOffset(),
	})
	if err != nil {
		return nil, grpcerrors.Map(err)
	}

	result := &pb.ListOrdersResponse{
		Orders: make([]*pb.OrderResponse, 0, len(out)),
	}

	for _, u := range out {
		result.Orders = append(result.Orders, domainToProto_Order(u))
	}
	return result, nil
}

// UpdateOrder implements Order.OrderServiceServer.
func(s *Server) UpdateOrder( ctx context.Context, req *pb.UpdateOrderRequest) (*pb.OrderResponse, error) {
	id, err := grpcerrors.ParseID(req.GetId())
	if err != nil {
		return nil, grpcerrors.Map(err)
	}

	out, err := s.service.Update(ctx, uc.UpdateOrderRequest{
		ID: id,
		Quantity: int(req.GetQuantity()),
		Total: req.GetTotal(),
	})
	if err != nil {
		return nil, grpcerrors.Map(err)
	}

	return toProto(out), nil
}

func(s *Server) DeleteOrder( ctx context.Context, req *pb.DeleteOrderRequest) (*pb.DeleteOrderResponse, error) {
	id, err := grpcerrors.ParseID(req.GetId())
	if err != nil {
		return nil, grpcerrors.Map(err)
	}

	if err := s.service.Delete(ctx, id); err != nil {
		return nil, grpcerrors.Map(err)
	}
	return &pb.DeleteOrderResponse{}, nil
}