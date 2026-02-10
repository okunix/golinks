package services

import (
	"context"

	"github.com/okunix/golinks/link"
)

type LinkService interface {
	GetLinkById(ctx context.Context, id int64) (*link.Link, error)
	GetLinkBySlug(ctx context.Context, slug string) (*link.Link, error)
	GetLinks(ctx context.Context, limit, offset int64) ([]*link.Link, int64, error)
	AddLink(ctx context.Context, req link.AddLinkRequest) (*link.Link, error)
	VisitLink(ctx context.Context, slug string, ipAddress *string) (*link.Link, error)
}

type linkService struct {
	linkRepo link.LinkRepo
}

func NewLinkService(linkRepo link.LinkRepo) LinkService {
	return &linkService{linkRepo: linkRepo}
}

func (l *linkService) GetLinkById(ctx context.Context, id int64) (*link.Link, error) {
	return l.linkRepo.GetLinkById(ctx, id)
}

func (l *linkService) GetLinkBySlug(ctx context.Context, slug string) (*link.Link, error) {
	return l.linkRepo.GetLinkBySlug(ctx, slug)
}

func (l *linkService) GetLinks(
	ctx context.Context,
	limit, offset int64,
) ([]*link.Link, int64, error) {
	return l.linkRepo.GetLinks(ctx, limit, offset)
}

func (l *linkService) AddLink(ctx context.Context, req link.AddLinkRequest) (*link.Link, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	id, err := l.linkRepo.AddLink(ctx, req.Name, req.Address, req.Slug)
	if err != nil {
		return nil, err
	}
	return l.linkRepo.GetLinkById(ctx, id)
}

func (l *linkService) VisitLink(
	ctx context.Context,
	slug string,
	ipAddress *string,
) (*link.Link, error) {
	return l.linkRepo.VisitLink(ctx, slug, ipAddress)
}
