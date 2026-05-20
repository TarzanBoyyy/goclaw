package http

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/nextlevelbuilder/goclaw/internal/engineering"
)

func TestEngineeringHandler_RequiresAuth(t *testing.T) {
	InitGatewayToken("test-token")
	t.Cleanup(func() { InitGatewayToken("") })

	h := NewEngineeringHandler(nil, nil, nil, nil)
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	req := httptest.NewRequest(http.MethodGet, "/v1/engineering/board", nil)
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d; body=%s", rr.Code, http.StatusUnauthorized, rr.Body.String())
	}
}

func TestEngineeringHandler_ErrorMapping(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want int
	}{
		{name: "unauthorized transition", err: engineering.ErrUnauthorizedTransition, want: http.StatusForbidden},
		{name: "invalid transition", err: engineering.ErrInvalidTransition, want: http.StatusUnprocessableEntity},
		{name: "human gate", err: engineering.ErrGateRequiresHuman, want: http.StatusUnprocessableEntity},
		{name: "subtask not found", err: engineering.ErrSubtaskNotFound, want: http.StatusNotFound},
	}

	h := &EngineeringHandler{}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/v1/tasks/00000000-0000-0000-0000-000000000001/engineering/subtasks", nil)
			rr := httptest.NewRecorder()

			h.writeErr(rr, req, tt.err, "test")

			if rr.Code != tt.want {
				t.Fatalf("status = %d, want %d; body=%s", rr.Code, tt.want, rr.Body.String())
			}
		})
	}
}
