package user

import (
	"context"
)

func(s *Service) List(
	ctx context.Context, 
	res ListUserRequest,
) (ListUserResponse, error) {

	// Check limit and offset
	if res.Limit <= 0 {
		res.Limit = 10
	}
	if res.Limit > 100 {
		res.Limit = 100
	}
	if res.Offset < 0 {
		res.Offset = 0
	}

	result, err := s.repo.List(ctx, res.Limit, res.Offset)
	if err != nil {
		return ListUserResponse{}, err
	}

	var list = ListUserResponse{}
	list.Limit = res.Limit
	list.Offset = res.Offset

	for _, v := range result{
		list.Items = append(list.Items, UserResponse{
			ID: v.ID,
			Name: v.Name,
			Email: v.Email,
			CreatedAt: v.CreatedAt,
			UpdatedAt: v.UpdatedAt,
		})
	}

	return list, nil
}