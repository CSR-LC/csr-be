package services_test

import (
	"context"
	"testing"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/CSR-LC/csr-be/internal/generated/ent"
	"github.com/CSR-LC/csr-be/internal/generated/ent/enttest"
	"github.com/CSR-LC/csr-be/internal/generated/mocks"
	"github.com/CSR-LC/csr-be/internal/middlewares"
	"github.com/CSR-LC/csr-be/internal/repositories"
	"github.com/CSR-LC/csr-be/internal/services"
)

func TestVerifyEmailChange(t *testing.T) {
	for _, tc := range []struct {
		name      string
		lifetime  time.Duration
		wantEmail string
	}{
		{"valid", time.Hour, "new@example.com"},
		{"expired", -time.Hour, "original@example.com"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := enttest.Open(t, "sqlite3", "file:emailchange?mode=memory&cache=shared&_fk=1")
			defer client.Close()
			tx, err := client.Tx(t.Context())
			require.NoError(t, err)
			defer tx.Rollback()
			ctx := context.WithValue(t.Context(), middlewares.TxContextKey, tx)
			user := tx.User.Create().SetLogin("original@example.com").SetEmail("original@example.com").
				SetPassword("unused").SaveX(ctx)
			tokens := repositories.NewConfirmEmailRepository()
			users := repositories.NewUserRepository()
			service := services.NewEmailChangeService(mocks.NewMockSender(t), users, tokens, zap.NewNop())
			require.NoError(t, tokens.CreateToken(ctx, "previous", time.Now().Add(time.Hour), user.ID, "previous@example.com"))
			require.NoError(t, tokens.CreateToken(ctx, "current", time.Now().Add(tc.lifetime), user.ID, "new@example.com"))
			require.True(t, ent.IsNotFound(service.VerifyTokenAndChangeEmail(ctx, "previous")))

			err = service.VerifyTokenAndChangeEmail(ctx, "current")
			if tc.lifetime < 0 {
				require.EqualError(t, err, "token expired")
			} else {
				require.NoError(t, err)
			}
			got, err := users.GetUserByID(ctx, user.ID)
			require.NoError(t, err)
			require.Equal(t, tc.wantEmail, got.Email)
			require.Equal(t, tc.wantEmail, got.Login)
			_, err = tokens.GetToken(ctx, "current")
			require.True(t, ent.IsNotFound(err))
		})
	}
}
