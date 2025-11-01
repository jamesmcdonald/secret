package gcp

import (
	"context"
	"fmt"
	"strings"

	resourcemanager "cloud.google.com/go/resourcemanager/apiv3"
	"cloud.google.com/go/resourcemanager/apiv3/resourcemanagerpb"
	"google.golang.org/api/iterator"
)

type Completer func(context.Context, string) ([]string, error)

func (s *gcpStore) Complete(ctx context.Context, completer, partial string) ([]string, error) {
	comp, ok := s.completers[completer]
	if !ok {
		return nil, fmt.Errorf("unknown completer: %s", completer)
	}
	return comp(ctx, partial)
}

func listProjects(ctx context.Context, filter string) ([]string, error) {
	client, err := resourcemanager.NewProjectsClient(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to create projects client: %w", err)
	}
	defer client.Close()

	pi := client.SearchProjects(ctx, &resourcemanagerpb.SearchProjectsRequest{
		Query: fmt.Sprintf("projectId:%s*", filter),
	})
	var projects []string
	for {
		p, err := pi.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("failed to list projects: %w", err)
		}
		projects = append(projects, p.ProjectId)
	}
	return projects, nil
}

func (s *gcpStore) listSecrets(ctx context.Context, filter string) ([]string, error) {
	res, err := s.List(ctx, "")
	if err != nil {
		return nil, fmt.Errorf("failed to list secrets: %w", err)
	}
	var names []string
	for _, s := range res {
		if strings.HasPrefix(s.Name, filter) {
			names = append(names, s.Name)
		}
	}
	return names, nil
}
