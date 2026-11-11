package server

import (
	pb "github.com/GiaBao0510/CleanArchitecture-templates/gen/proto/user/v1"
	useradapter "github.com/GiaBao0510/CleanArchitecture-templates/internal/adapter/delivery/grpc/user"
	"google.golang.org/grpc"
)

// Hàm NewGRPC tạo một gRPC server mới và đăng ký UserServiceServer với server đó. Nó trả về một con trỏ đến grpc.Server.
func NewGRPC(userServer *useradapter.Server) *grpc.Server {
	s := grpc.NewServer()

	pb.RegisterUserServiceServer(s, userServer)
	return s
}
