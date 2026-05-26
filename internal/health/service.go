package health

import (
	"context"
	"time"
)

//go:generate mockery --name DependencyChecker --filename mock_dependency_checker.go --outpkg mocks --output ./mocks --structname MockDependencyChecker

type DependencyChecker interface {
	Check(ctx context.Context) (url string, ok bool)
}

type Service struct {
	Checkers []DependencyChecker
}

func NewService(checkers ...DependencyChecker) *Service {
	return &Service{Checkers: checkers}
}

type ComponentStatus struct {
	Status    string `json:"status"`
	Timestamp string `json:"timestamp"`
}

type ReadinessResult struct {
	Status  string                     `json:"status"`
	Details map[string]ComponentStatus `json:"details"`
}

func (s *Service) Readiness(ctx context.Context) ReadinessResult {
	details := make(map[string]ComponentStatus, len(s.Checkers))
	overall := "up"

	for _, c := range s.Checkers {
		url, ok := c.Check(ctx)
		status := "up"
		if !ok {
			status = "down"
			overall = "down"
		}
		details[url] = ComponentStatus{
			Status:    status,
			Timestamp: time.Now().UTC().Format(time.RFC3339Nano),
		}
	}

	return ReadinessResult{Status: overall, Details: details}
}
