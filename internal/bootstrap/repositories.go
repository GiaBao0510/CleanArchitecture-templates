package bootstrap

import (
	orderUC "github.com/GiaBao0510/CleanArchitecture-templates/internal/usecase/order"
	productUC "github.com/GiaBao0510/CleanArchitecture-templates/internal/usecase/product"
	userUC "github.com/GiaBao0510/CleanArchitecture-templates/internal/usecase/user"
)

// RepositoryBundle gom toàn bộ Repository được sử dụng bởi ứng dụng.
// Các field đều là interface của Usecase/Domain boundary
type RepositoryBundle struct{
	User userUC.Repository
	Order orderUC.Repository
	Product productUC.Repository 
}