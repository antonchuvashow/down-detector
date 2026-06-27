package routeapp

import (
	"context"
	"fmt"

	"detector/internal/route/application/dto"
	"detector/internal/route/domain"

	"github.com/google/uuid"
)

type Service struct {
	repo    Repository
	eventCh chan<- Event
}

func NewService(repo Repository) (*Service, chan Event) {
	eventCh := make(chan Event)
	return &Service{repo: repo, eventCh: eventCh}, eventCh
}

func (s *Service) GetAllRoutes(ctx context.Context) ([]route.Route, error) {
	return s.repo.GetAllRoutes(ctx)
}

func (s *Service) Get(ctx context.Context, id route.ID) (route.Route, error) {
	return s.repo.Get(ctx, id)
}

func (s *Service) Add(ctx context.Context, routeCommand routedto.AddCommand) (route.Route, error) {
	id, err := newRouteID()
	if err != nil {
		return route.Route{}, fmt.Errorf("could not generate RouteID: %w", err)
	}

	r := route.Route{
		ID:  id,
		URL: routeCommand.URL,
	}

	err = s.repo.Add(ctx, r)
	if err != nil {
		return route.Route{}, err
	}

	s.eventCh <- Event{Type: EventTypeCreate, Route: &r, RouteID: id, Ctx: ctx}
	return r, nil
}

func (s *Service) Update(ctx context.Context, route route.Route) error {
	err := s.repo.Update(ctx, route)
	if err != nil {
		return err
	}

	s.eventCh <- Event{Type: EventTypeUpdate, Route: &route, RouteID: route.ID, Ctx: ctx}
	return nil
}

func (s *Service) Delete(ctx context.Context, id route.ID) error {
	err := s.repo.Delete(ctx, id)
	if err != nil {
		return err
	}

	s.eventCh <- Event{Type: EventTypeDelete, Route: nil, RouteID: id, Ctx: ctx}
	return nil
}

func newRouteID() (route.ID, error) {
	routeID, err := uuid.NewV7()
	if err != nil {
		return "", err
	}

	return route.ID(routeID.String()), nil
}
