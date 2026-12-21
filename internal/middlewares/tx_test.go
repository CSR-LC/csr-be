package middlewares

import (
	"net/http"
	"net/http/httptest"
	"testing"

	_ "github.com/mattn/go-sqlite3"
	"github.com/stretchr/testify/require"

	"github.com/CSR-LC/csr-be/internal/generated/ent/enttest"
)

func TestTxCommitsOnlySuccessfulRequests(t *testing.T) {
	for _, tc := range []struct {
		name     string
		status   int
		wantRows int
	}{
		{"created", http.StatusCreated, 1},
		{"bad request", http.StatusBadRequest, 0},
		{"server error", http.StatusInternalServerError, 0},
		{"panic", 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := enttest.Open(t, "sqlite3", "file:tx?mode=memory&cache=shared&_fk=1")
			defer client.Close()
			handler := Tx(client)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				tx, err := TxFromContext(r.Context())
				require.NoError(t, err)
				tx.Category.Create().SetName("Carrier").SaveX(r.Context())
				if tc.status == 0 {
					panic("failed after write")
				}
				w.WriteHeader(tc.status)
			}))
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/", nil)
			if tc.status == 0 {
				require.PanicsWithValue(t, "failed after write", func() { handler.ServeHTTP(rec, req) })
			} else {
				handler.ServeHTTP(rec, req)
				require.Equal(t, tc.status, rec.Code)
			}
			require.Equal(t, tc.wantRows, client.Category.Query().CountX(t.Context()))
		})
	}
}

func TestTxDoesNotCallHandlerWhenDatabaseIsClosed(t *testing.T) {
	client := enttest.Open(t, "sqlite3", "file:tx?mode=memory&cache=shared&_fk=1")
	require.NoError(t, client.Close())
	handler := Tx(client)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("handler ran without a transaction")
	}))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/", nil))
	require.Equal(t, http.StatusInternalServerError, rec.Code)
}
