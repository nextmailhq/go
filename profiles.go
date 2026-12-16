package nextmail

import (
	"context"
	"net/http"

	"nextmail.sh/internal/paths"
	"nextmail.sh/internal/query"
)

func profilesListQuery(o *callOptions) values {
	return values{
		{query.Q, o.value("q")},
		{query.ExternalID, o.value("externalId")},
		{query.Paused, o.value("paused")},
	}
}

func (s *ProfilesService) List(ctx context.Context, opts ...RequestOption) (*Page, error) {
	o := newCallOptions("profiles.list", opts)

	return s.t.page(ctx, o, call{path: paths.Profiles, query: profilesListQuery(o)}, cursorPages)
}

func (s *ProfilesService) ListAll(ctx context.Context, opts ...RequestOption) ([]Object, error) {
	o := newCallOptions("profiles.listAll", opts)

	return s.t.all(ctx, o, call{path: paths.Profiles, query: profilesListQuery(o)}, cursorPages)
}

func (s *ProfilesService) Iterate(ctx context.Context, opts ...RequestOption) *Iterator {
	o := newCallOptions("profiles.iterate", opts)

	return s.t.iterate(ctx, o, call{path: paths.Profiles, query: profilesListQuery(o)}, cursorPages)
}

func (s *ProfilesService) Get(ctx context.Context, id string, opts ...RequestOption) (Object, error) {
	o := newCallOptions("profiles.get", opts)

	return s.t.object(ctx, o, call{path: paths.Profile, params: []any{"id", id}})
}

func (s *ProfilesService) Create(ctx context.Context, body Body, opts ...RequestOption) (Object, error) {
	o := newCallOptions("profiles.create", opts)
	keyed := o.has(optionIdempotencyKey)

	return s.t.object(ctx, o, call{
		path:       paths.Profiles,
		method:     http.MethodPost,
		body:       bodyOf(body),
		idempotent: keyed,
		repeatable: keyed,
	})
}

func (s *ProfilesService) Update(ctx context.Context, id string, patch Body, opts ...RequestOption) (Object, error) {
	o := newCallOptions("profiles.update", opts)

	return s.t.object(ctx, o, call{
		path:       paths.Profile,
		params:     []any{"id", id},
		method:     http.MethodPatch,
		body:       bodyOf(patch),
		repeatable: true,
	})
}

func (s *ProfilesService) Delete(ctx context.Context, id string, opts ...RequestOption) (Object, error) {
	o := newCallOptions("profiles.delete", opts)

	return s.t.object(ctx, o, call{
		path:   paths.Profile,
		params: []any{"id", id},
		method: http.MethodDelete,
	})
}
