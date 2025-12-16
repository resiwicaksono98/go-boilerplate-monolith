package user

import "context"

type Service struct {
	Repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{Repo: repo}
}

func (s *Service) Create(ctx context.Context, u *User) error {
	return s.Repo.Create(ctx, u)
}

func (s *Service) GetByID(ctx context.Context, id int64) (*User, error) {
	return s.Repo.GetByID(ctx, id)
}

