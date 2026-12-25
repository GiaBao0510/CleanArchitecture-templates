package product

import (
	"context"

	"github.com/GiaBao0510/CleanArchitecture-templates/internal/usecase/shared/apperror"
	"github.com/GiaBao0510/CleanArchitecture-templates/pkg/utils"
)

func (s *Service) List(ctx context.Context, req ListProductRequest) (ListProductResponse, error) {
	req.Limit, req.Offset = utils.NormalizePage(req.Limit, req.Offset, 10, 100)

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
