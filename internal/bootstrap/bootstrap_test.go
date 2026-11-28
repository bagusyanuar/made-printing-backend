package bootstrap_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bagusyanuar/made-printing-backend/internal/bootstrap"
	"github.com/bagusyanuar/made-printing-backend/internal/config"
)

func TestSetupApp_BaseEndpoints(t *testing.T) {
	cfg := &config.Config{
		AppName:    "made-printing-backend",
		AppVersion: "0.1.0",
		AppEnv:     "local",
	}

	app, err := bootstrap.SetupApp(cfg, nil, nil)
	require.NoError(t, err)

	tests := []struct {
		name         string
		url          string
		expectedCode int
	}{
		{
			name:         "Root Endpoint",
			url:          "/",
			expectedCode: http.StatusOK,
		},
		{
			name:         "Liveness Probe",
			url:          "/health/live",
			expectedCode: http.StatusOK,
		},
		{
			name:         "Readiness Probe Without DB",
			url:          "/health/ready",
			expectedCode: http.StatusServiceUnavailable,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tc.url, nil)
			resp, err := app.Test(req)
			require.NoError(t, err)
			assert.Equal(t, tc.expectedCode, resp.StatusCode)
		})
	}
}

func TestSetupApp_ProductionRequiresJWTKeys(t *testing.T) {
	cfg := &config.Config{
		AppName:    "made-printing-backend",
		AppVersion: "0.1.0",
		AppEnv:     "production",
	}

	_, err := bootstrap.SetupApp(cfg, nil, nil)
	require.Error(t, err)
}
