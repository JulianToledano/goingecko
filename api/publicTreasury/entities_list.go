package publicTreasury

import (
	"context"
	"net/url"
	"strconv"

	"github.com/JulianToledano/goingecko/v3/api/internal"
	"github.com/JulianToledano/goingecko/v3/api/publicTreasury/types"
)

// EntitiesListOption is an interface that extends internal.Option to provide options specific to the entities list endpoint.
type EntitiesListOption interface {
	internal.Option

	IsEntitiesListOption()
}

// WithEntitiesEntityType returns an EntitiesListOption that filters entities by type.
// Supported values are "company" and "government".
func WithEntitiesEntityType(entityType string) EntitiesListOption {
	return entitiesEntityTypeOption{entityType}
}

// WithEntitiesPerPage returns an EntitiesListOption that sets the number of entities returned per page.
func WithEntitiesPerPage(perPage int) EntitiesListOption {
	return entitiesPerPageOption{perPage}
}

// WithEntitiesPage returns an EntitiesListOption that sets the page of entities to return.
func WithEntitiesPage(page int) EntitiesListOption {
	return entitiesPageOption{page}
}

// EntitiesList allows you to query all supported public treasury entities with entity ID, name, symbol, and country.
func (c *PublicTreasuryClient) EntitiesList(ctx context.Context, options ...EntitiesListOption) ([]types.Entity, error) {
	params := url.Values{}
	for _, opt := range options {
		opt.Apply(&params)
	}

	return internal.GetValue[[]types.Entity](ctx, c, c.URL, params, "/entities/list")
}

type entitiesEntityTypeOption struct{ entityType string }

func (o entitiesEntityTypeOption) Apply(v *url.Values) {
	v.Set("entity_type", o.entityType)
}

func (o entitiesEntityTypeOption) IsEntitiesListOption() {}

type entitiesPerPageOption struct{ perPage int }

func (o entitiesPerPageOption) Apply(v *url.Values) {
	v.Set("per_page", strconv.Itoa(o.perPage))
}

func (o entitiesPerPageOption) IsEntitiesListOption() {}

type entitiesPageOption struct{ page int }

func (o entitiesPageOption) Apply(v *url.Values) {
	v.Set("page", strconv.Itoa(o.page))
}

func (o entitiesPageOption) IsEntitiesListOption() {}
