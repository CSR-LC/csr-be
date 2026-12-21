package email

import (
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/CSR-LC/csr-be/internal/config"
	"github.com/CSR-LC/csr-be/internal/generated/mocks"
	"github.com/CSR-LC/csr-be/pkg/domain"
)

func checkEmail(t *testing.T, subject string, send func(domain.Sender, string, string, string) error) {
	t.Helper()
	conf := config.Email{
		SenderFromName:    "CSR",
		SenderFromAddress: "sender@example.com",
		SenderWebsiteUrl:  "https://example.com",
		IsSendRequired:    true,
	}
	const recipient = "user@example.com"
	client := mocks.NewMockSMTPClient(t)
	client.EXPECT().Send(mock.Anything).Run(func(data *domain.SendData) {
		require.Equal(t, conf.SenderFromName, data.FromName)
		require.Equal(t, conf.SenderFromAddress, data.FromAddr)
		require.Equal(t, recipient, data.ToAddr)
		require.Equal(t, subject, data.Subject)
		require.Contains(t, data.Text, "test-value")
	}).Return(nil).Once()
	require.NoError(t, send(NewSenderSmtp(conf, client), recipient, "Alex", "test-value"))
}

func TestSenderImpl_SendResetLink(t *testing.T) {
	checkEmail(t, "Password Reset", domain.Sender.SendResetLink)
}

func TestSenderImpl_SendNewPassword(t *testing.T) {
	checkEmail(t, "New Password", domain.Sender.SendNewPassword)
}

func TestSenderImpl_SendRegistrationConfirmLink(t *testing.T) {
	checkEmail(t, "Registration confirmation", domain.Sender.SendRegistrationConfirmLink)
}

func TestSenderImpl_SendEmailConfirmationLink(t *testing.T) {
	checkEmail(t, "Email confirmation", domain.Sender.SendEmailConfirmationLink)
}
