package services_test

import (
	"context"
	"testing"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"github.com/stretchr/testify/mock"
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
			service := services.NewEmailChangeService(mocks.NewMockSender(t), users, tokens, zap.NewNop(), time.Hour)
			require.NoError(t, tokens.CreateToken(ctx, "previous", time.Now().Add(time.Hour), user.ID, "previous@example.com"))
			expiry := time.Now().Add(tc.lifetime).In(time.FixedZone("NPT", 5*3600+45*60))
			require.NoError(t, tokens.CreateToken(ctx, "current", expiry, user.ID, "new@example.com"))
			stored, err := tokens.GetToken(ctx, "current")
			require.NoError(t, err)
			require.True(t, expiry.Equal(stored.TTL))
			_, offset := stored.TTL.Zone()
			require.Zero(t, offset)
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

func TestSendEmailConfirmationLink(t *testing.T) {
	const (
		login    = "original@example.com"
		newEmail = "new@example.com"
		lifetime = 37 * time.Minute
	)

	client := enttest.Open(t, "sqlite3", "file:emailchange?mode=memory&cache=shared&_fk=1")
	defer client.Close()
	user := client.User.Create().SetLogin(login).SetName("Alex").SetEmail(login).
		SetPassword("unused").SaveX(t.Context())
	sender := mocks.NewMockSender(t)
	var sentToken string
	sender.EXPECT().SendEmailConfirmationLink(newEmail, login, mock.Anything).
		Run(func(_, _, token string) { sentToken = token }).Return(nil).Once()
	users := repositories.NewUserRepository()
	tokens := repositories.NewConfirmEmailRepository()
	service := services.NewEmailChangeService(sender, users, tokens, zap.NewNop(), lifetime)

	tx, err := client.Tx(t.Context())
	require.NoError(t, err)
	defer tx.Rollback()
	ctx := context.WithValue(t.Context(), middlewares.TxContextKey, tx)
	before := time.Now()
	require.NoError(t, service.SendEmailConfirmationLink(ctx, login, newEmail))
	after := time.Now()
	require.NotEmpty(t, sentToken)
	require.NoError(t, tx.Commit())

	confirmTx, err := client.Tx(t.Context())
	require.NoError(t, err)
	defer confirmTx.Rollback()
	ctx = context.WithValue(t.Context(), middlewares.TxContextKey, confirmTx)
	saved, err := tokens.GetToken(ctx, sentToken)
	require.NoError(t, err)
	require.WithinRange(t, saved.TTL, before.Add(lifetime), after.Add(lifetime))
	require.NoError(t, service.VerifyTokenAndChangeEmail(ctx, sentToken))
	require.NoError(t, confirmTx.Commit())

	updated := client.User.GetX(t.Context(), user.ID)
	require.Equal(t, newEmail, updated.Email)
	require.Equal(t, newEmail, updated.Login)
	require.Zero(t, client.EmailConfirm.Query().CountX(t.Context()))
}
