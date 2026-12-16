package nextmail

import (
	"context"
	"net/http"

	"nextmail.sh/internal/paths"
)

func (s *DNSConnectionsService) List(ctx context.Context, opts ...RequestOption) (Object, error) {
	o := newCallOptions("dnsConnections.list", opts)

	return s.t.object(ctx, o, call{path: paths.DNSConnections})
}

func (s *DNSConnectionsService) Start(ctx context.Context, opts ...RequestOption) (Object, error) {
	o := newCallOptions("dnsConnections.start", opts)

	var body any
	if o.has("returnUrl") {
		body = Body{"returnUrl": o.value("returnUrl")}
	}

	return s.t.object(ctx, o, call{
		path:   paths.DNSConnections,
		method: http.MethodPost,
		body:   body,
	})
}

func (s *DNSConnectionsService) Claim(ctx context.Context, code string, opts ...RequestOption) (Object, error) {
	o := newCallOptions("dnsConnections.claim", opts)

	return s.t.object(ctx, o, call{
		path:   paths.DNSConnectionClaim,
		method: http.MethodPost,
		body:   Body{"code": code},
	})
}

func (s *DNSConnectionsService) GetReturnOrigins(ctx context.Context, opts ...RequestOption) (Object, error) {
	o := newCallOptions("dnsConnections.getReturnOrigins", opts)

	return s.t.object(ctx, o, call{path: paths.DNSReturnOrigins})
}

func (s *DNSConnectionsService) SetReturnOrigins(ctx context.Context, origins []string, opts ...RequestOption) (Object, error) {
	o := newCallOptions("dnsConnections.setReturnOrigins", opts)

	if origins == nil {
		origins = []string{}
	}

	return s.t.object(ctx, o, call{
		path:       paths.DNSReturnOrigins,
		method:     http.MethodPut,
		body:       Body{"origins": origins},
		repeatable: true,
	})
}

func (s *DNSConnectionsService) Get(ctx context.Context, id string, opts ...RequestOption) (Object, error) {
	o := newCallOptions("dnsConnections.get", opts)

	return s.t.object(ctx, o, call{path: paths.DNSConnection, params: []any{"id", id}})
}

func (s *DNSConnectionsService) Delete(ctx context.Context, id string, opts ...RequestOption) (Object, error) {
	o := newCallOptions("dnsConnections.delete", opts)

	return s.t.object(ctx, o, call{
		path:   paths.DNSConnection,
		params: []any{"id", id},
		method: http.MethodDelete,
	})
}
