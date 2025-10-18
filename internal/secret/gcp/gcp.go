package gcp

import (
	"context"
	"fmt"
	"strings"

	secretmanager "cloud.google.com/go/secretmanager/apiv1"
	"cloud.google.com/go/secretmanager/apiv1/secretmanagerpb"
	"github.com/jamesmcdonald/secret/internal/secret"
	"github.com/jamesmcdonald/secret/pkg/configspec"
	"google.golang.org/api/iterator"
)

func init() {
	secret.RegisterStore("gcp", New)
}

func New(config map[string]any) (secret.Store, error) {
	fmt.Println("gcp new")
	store := &gcpStore{}
	err := configspec.Apply(store, config)
	return store, err
}

type gcpStore struct {
	Project   string `configspec:"project,desc=GCP Project ID"`
	Env       string `configspec:"env,short=e,desc=Environment"`
	Namespace string `configspec:"namespace,short=n,desc=Kubernetes Namespace for env secrets"`
	client    *secretmanager.Client
}

func (s *gcpStore) Connect() error {
	fmt.Println("gcp connect")
	if s.client != nil {
		return nil
	}

	if s.Project != "" && s.Env != "" {
		return fmt.Errorf("cannot specify both project and env")
	}

	if s.Project == "" {
		if s.Env == "" {
			return fmt.Errorf("either project or env must be specified")
		}

		return fmt.Errorf("env mode not yet implemented")
	}

	client, err := secretmanager.NewClient(context.Background())
	if err != nil {
		return fmt.Errorf("failed to create secretmanager client: %w", err)
	}
	s.client = client
	return nil

}

func (s *gcpStore) Create(ctx context.Context, name string, sec *secret.Secret) error {
	return nil
}
func (s *gcpStore) Get(ctx context.Context, name string) (*secret.Secret, error) {
	return nil, nil
}
func (s *gcpStore) Exists(ctx context.Context, name string) (bool, error) {
	return false, nil
}
func (s *gcpStore) GetRaw(ctx context.Context, name string) ([]byte, error) {
	return nil, nil
}
func (s *gcpStore) Put(ctx context.Context, name string, sec *secret.Secret) (int, error) {
	return 0, nil
}
func (s *gcpStore) Update(ctx context.Context, name string, sec *secret.Secret) error {
	return nil
}
func (s *gcpStore) Delete(ctx context.Context, name string) error {
	return nil
}
func (s *gcpStore) List(ctx context.Context, filter string) ([]secret.ListResult, error) {
	listSecretsRequest := &secretmanagerpb.ListSecretsRequest{
		Parent: fmt.Sprintf("projects/%s", s.Project),
		Filter: filter,
	}

	var res []secret.ListResult

	it := s.client.ListSecrets(ctx, listSecretsRequest)
	for {
		item, err := it.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("failed to iterate secrets: %w", err)
		}
		parts := strings.Split(item.Name, "/")
		name := parts[len(parts)-1]
		res = append(res, secret.ListResult{Name: name})
	}
	return res, nil
}

func (s *gcpStore) Close() error {
	if s.client == nil {
		return nil
	}
	err := s.client.Close()
	s.client = nil
	return err
}
