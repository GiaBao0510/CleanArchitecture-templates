package user

import (
	"context"

	"github.com/GiaBao0510/CleanArchitecture-templates/internal/usecase/shared/apperror"
	"github.com/GiaBao0510/CleanArchitecture-templates/pkg/utils"
)

func(s *Service) List(ctx context.Context, req ListUserRequest) (ListUserResponse, error) {

	req.Limit, req.Offset = utils.NormalizePage(req.Limit, req.Offset, 10, 100)

	reqult, err := s.repo.List(ctx, req.Limit, req.Offset)
	if err != nil {
		return ListUserResponse{}, apperror.From(err)
	}

	var list = ListUserResponse{}
	list.Limit = req.Limit
	list.Offset = req.Offset

	for _, v := range reqult{
		list.Items = append(list.Items, toOutput(v))
	}

	return list, nil
}