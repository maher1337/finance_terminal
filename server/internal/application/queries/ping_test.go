package queries

import (
	"context"
	"errors"
	"testing"

	"finance-terminal/server/internal/domain/marketdata"
)

// fakeProvider is a test double implementing domain/marketdata.Provider. Handlers
// are tested against fakes rather than real adapters, per our testing rules.
type fakeProvider struct {
	name    string
	pingErr error
}

func (f fakeProvider) Name() string               { return f.name }
func (f fakeProvider) Ping(context.Context) error { return f.pingErr }
func (f fakeProvider) GetQuote(context.Context, marketdata.Ticker) (marketdata.Quote, error) {
	return marketdata.Quote{}, nil
}

func TestPingHandler(t *testing.T) {
	boom := errors.New("provider unreachable")

	tests := []struct {
		name       string
		provider   fakeProvider
		wantStatus string
		wantErr    bool
	}{
		{
			name:       "healthy provider",
			provider:   fakeProvider{name: "stub"},
			wantStatus: "ok",
		},
		{
			name:       "unreachable provider",
			provider:   fakeProvider{name: "stub", pingErr: boom},
			wantStatus: "degraded",
			wantErr:    true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := NewPingHandler(tc.provider)

			got, err := h.Handle(context.Background(), Ping{})

			if tc.wantErr != (err != nil) {
				t.Fatalf("Handle error = %v, wantErr = %v", err, tc.wantErr)
			}
			if got.Status != tc.wantStatus {
				t.Errorf("Status = %q, want %q", got.Status, tc.wantStatus)
			}
			if got.Provider != tc.provider.name {
				t.Errorf("Provider = %q, want %q", got.Provider, tc.provider.name)
			}
		})
	}
}
