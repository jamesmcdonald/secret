package secret

import "context"

type ListResult struct {
	Name string
}

type Store interface {
	Create(ctx context.Context, name string, s *Secret) error
	Get(ctx context.Context, name string) (*Secret, error)
	Exists(ctx context.Context, name string) (bool, error)
	GetRaw(ctx context.Context, name string) ([]byte, error)
	Put(ctx context.Context, name string, s *Secret) (int, error)
	Update(ctx context.Context, name string, s *Secret) error
	Delete(ctx context.Context, name string) error
	List(ctx context.Context, filter string) ([]ListResult, error)
	Close() error
}
