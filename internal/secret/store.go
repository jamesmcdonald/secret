package secret

import (
	"context"
	"fmt"

	"github.com/jamesmcdonald/secret/pkg/configspec"
)

type ListResult struct {
	Name string
}

type Store interface {
	Connect() error
	Complete(ctx context.Context, completer, partial string) ([]string, error)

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

type Factory func(config map[string]any) (Store, error)

var stores = make(map[string]Factory)

func RegisterStore(name string, factory Factory) {
	stores[name] = factory
}

func NewStore(name string, config map[string]any, connect bool) (Store, error) {
	f, ok := stores[name]
	if !ok {
		return nil, fmt.Errorf("store backend %s not registered", name)
	}
	store, err := f(config)
	if err != nil {
		return nil, err
	}
	configspec.Apply(store, config)
	if connect {
		err = store.Connect()
	}
	return store, err
}
