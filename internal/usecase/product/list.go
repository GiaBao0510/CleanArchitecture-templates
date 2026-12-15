package product

import (
	"context"

	"github.com/GiaBao0510/CleanArchitecture-templates/internal/usecase/shared/apperror"
)

func (s *Service) List(ctx context.Context, req ListProductRequest) (ListProductResponse, error) {
	if req.Limit <= 0 {
		req.Limit = 10
	}
	if req.Limit > 100 {
		req.Limit = 100
	}
	if req.Offset < 0 {
		req.Offset = 0
	}

	items, err := s.repo.List(ctx, req.Limit, req.Offset)
	if err != nil {
		return ListProductResponse{}, apperror.From(err) // lỗi được phân loại Kind
	}

	out := ListProductResponse{Limit: req.Limit, Offset: req.Offset, Items: make([]ProductResponse, 0, len(items))}
	for _, it := range items {
		out.Items = append(out.Items, toOutput(it))
	}

	return out, nil
}
