package product

import (
	"context"

	pb "github.com/GiaBao0510/CleanArchitecture-templates/gen/proto/product/v1"
	domain "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/product"
	uc "github.com/GiaBao0510/CleanArchitecture-templates/internal/usecase/product"
	grpcerrors "github.com/GiaBao0510/CleanArchitecture-templates/internal/adapter/delivery/grpc/errors"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Server struct {
	pb.UnimplementedProductServiceServer
	service *uc.Service
} 

func NewServer(svc *uc.Service) *Server { 
	return &Server{
		service: svc,
	}
}

func toProto(u uc.ProductResponse) *pb.ProductResponse {
	return &pb.ProductResponse{
		Id: u.ID.String(),
		Name: u.Name,
		Price: u.Price,
		CreatedAt:timestamppb.New(u.CreatedAt),
		UpdatedAt: timestamppb.New(u.UpdatedAt),
	}
}

func domainToProto_Product(u *domain.Product) *pb.ProductResponse{
	return &pb.ProductResponse{
		Id: u.ID.String(),
		Name: u.Name,
		Price: u.Price,
		CreatedAt:timestamppb.New(u.CreatedAt),
		UpdatedAt: timestamppb.New(u.UpdatedAt),
	}
}

// create
func (s *Server) CreateProduct(ctx context.Context, req *pb.CreateProductRequest) (*pb.ProductResponse, error) {
	out, err := s.service.Create(ctx, uc.CreateProductRequest{
		Name: req.GetName(),
		Price: req.GetPrice(),
	})

	if err != nil {
		return nil, grpcerrors.Map(err)
	}
	return toProto(out), nil
}

// get
func(s *Server) GetProduct(ctx context.Context, req *pb.GetProductRequest) (*pb.ProductResponse, error) {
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
func(s *Server) ListProduct(ctx context.Context, req *pb.ListProductsRequest) (*pb.ListProductsResponse, error) {
	out, err := s.service.List(ctx, uc.ListProductRequest{
		Limit: req.GetLimit(),
		Offset: req.GetOffset(),
	})
	if err != nil {
		return nil, grpcerrors.Map(err)
	}

	result := &pb.ListProductsResponse{
		Products: make([]*pb.ProductResponse, 0, len(out)),
	}

	for _, u := range out {
		result.Products = append(result.Products, domainToProto_Product(u))
	}
	return result, nil
}

// UpdateProduct implements Product.ProductServiceServer.
func(s *Server) UpdateProduct( ctx context.Context, req *pb.UpdateProductRequest) (*pb.ProductResponse, error) {
	id, err := grpcerrors.ParseID(req.GetId())
	if err != nil {
		return nil, grpcerrors.Map(err)
	}

	out, err := s.service.Update(ctx, uc.UpdateProductRequest{
		ID: id,
		Name: req.GetName(),
		Price: req.GetPrice(),
	})
	if err != nil {
		return nil, grpcerrors.Map(err)
	}

	return toProto(out), nil
}

func(s *Server) DeleteProduct( ctx context.Context, req *pb.DeleteProductRequest) (*pb.DeleteProductResponse, error) {
	id, err := grpcerrors.ParseID(req.GetId())
	if err != nil {
		return nil, grpcerrors.Map(err)
	}

	if err := s.service.Delete(ctx, id); err != nil {
		return nil, grpcerrors.Map(err)
	}
	return &pb.DeleteProductResponse{}, nil
}