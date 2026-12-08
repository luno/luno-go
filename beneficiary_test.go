package luno

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDeleteBeneficiary(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodDelete, r.Method)
		require.Equal(t, "/api/1/beneficiaries/123", r.URL.Path)

		_, _, ok := r.BasicAuth()
		require.True(t, ok, "DeleteBeneficiary must send credentials")

		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	cl := NewClient()
	cl.SetBaseURL(srv.URL)
	require.NoError(t, cl.SetAuth("key-id", "key-secret"))

	res, err := cl.DeleteBeneficiary(context.Background(), &DeleteBeneficiaryRequest{Id: 123})
	require.NoError(t, err)
	require.NotNil(t, res)
}

func TestDeleteBeneficiaryError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"error_code":"ErrNotFound","error":"beneficiary not found"}`))
	}))
	defer srv.Close()

	cl := NewClient()
	cl.SetBaseURL(srv.URL)
	require.NoError(t, cl.SetAuth("key-id", "key-secret"))

	res, err := cl.DeleteBeneficiary(context.Background(), &DeleteBeneficiaryRequest{Id: 123})
	require.Error(t, err)
	require.Nil(t, res)
}
