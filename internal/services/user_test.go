package services

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"

	"github.com/CSR-LC/csr-be/internal/generated/ent"
	"github.com/CSR-LC/csr-be/internal/generated/mocks"
	"github.com/CSR-LC/csr-be/pkg/domain"
)

type UserServiceTestSuite struct {
	suite.Suite
	tokenRepository *mocks.MockTokenRepository
	userRepository  *mocks.MockUserRepository
	userService     domain.TokenManager
	jwtSecret       string
	logger          *zap.Logger
}

func TestUserServiceSuite(t *testing.T) {
	suite.Run(t, new(UserServiceTestSuite))
}

func (s *UserServiceTestSuite) SetupTest() {
	s.tokenRepository = mocks.NewMockTokenRepository(s.T())
	s.userRepository = mocks.NewMockUserRepository(s.T())
	s.jwtSecret = "secret"
	s.logger = zap.NewNop()
	s.userService = NewTokenManager(s.userRepository, s.tokenRepository, s.jwtSecret, s.logger)
}

func (s *UserServiceTestSuite) TestUserService_GenerateTokens_UserNotFound() {
	t := s.T()
	login := "login"
	password := "password"
	ctx := context.Background()

	err := &ent.NotFoundError{}

	s.userRepository.EXPECT().GetUserByLogin(ctx, login).Return(nil, err).Once()
	accessToken, refreshToken, isInternalErr, errGen := s.userService.GenerateTokens(ctx, login, password)
	require.Error(t, errGen)
	require.True(t, ent.IsNotFound(errGen))
	require.Empty(t, accessToken)
	require.Empty(t, refreshToken)
	require.False(t, isInternalErr)
}

func (s *UserServiceTestSuite) TestUserService_GenerateTokens_RepoErr() {
	t := s.T()
	login := "login"
	password := "password"
	ctx := context.Background()

	err := errors.New("error")

	s.userRepository.EXPECT().GetUserByLogin(ctx, login).Return(nil, err).Once()
	accessToken, refreshToken, isInternalErr, errGen := s.userService.GenerateTokens(ctx, login, password)
	require.Error(t, errGen)
	require.False(t, ent.IsNotFound(errGen))
	require.Empty(t, accessToken)
	require.Empty(t, refreshToken)
	require.True(t, isInternalErr)
}

func (s *UserServiceTestSuite) TestUserService_GenerateTokens_HashCompareErr() {
	t := s.T()
	login := "login"
	password := "password"
	ctx := context.Background()

	user := tokenTestUser(t, login, "different-password")

	s.userRepository.EXPECT().GetUserByLogin(ctx, login).Return(user, nil).Once()
	accessToken, refreshToken, isInternalErr, errGen := s.userService.GenerateTokens(ctx, login, password)
	require.Error(t, errGen)
	require.False(t, ent.IsNotFound(errGen))
	require.Empty(t, accessToken)
	require.Empty(t, refreshToken)
	require.False(t, isInternalErr)
}

func (s *UserServiceTestSuite) TestUserService_GenerateTokens_DeletedUserError() {
	t := s.T()
	login := "login"
	password := "password"
	ctx := context.Background()

	user := tokenTestUser(t, login, password)
	user.IsDeleted = true

	s.userRepository.EXPECT().GetUserByLogin(ctx, login).Return(user, nil).Once()
	accessToken, refreshToken, isInternalErr, errGen := s.userService.GenerateTokens(ctx, login, password)
	require.Error(t, errGen)
	require.Empty(t, accessToken)
	require.Empty(t, refreshToken)
	require.False(t, isInternalErr)
}

func (s *UserServiceTestSuite) TestUserService_GenerateTokens_TokenRepoErr() {
	t := s.T()
	login := "login"
	password := "password"
	ctx := context.Background()

	user := tokenTestUser(t, login, password)
	err := errors.New("token store failed")
	s.userRepository.EXPECT().GetUserByLogin(ctx, login).Return(user, nil).Once()
	s.tokenRepository.EXPECT().CreateTokens(ctx, user.ID, mock.AnythingOfType("string"),
		mock.AnythingOfType("string")).Return(err).Once()
	accessToken, refreshToken, isInternalErr, errGen := s.userService.GenerateTokens(ctx, login, password)
	require.Error(t, errGen)
	require.False(t, ent.IsNotFound(errGen))
	require.Empty(t, accessToken)
	require.Empty(t, refreshToken)
	require.True(t, isInternalErr)
}

func (s *UserServiceTestSuite) TestUserService_GenerateTokens_OK() {
	t := s.T()
	login := "login"
	password := "password"
	ctx := context.Background()

	user := tokenTestUser(t, login, password)
	s.userRepository.EXPECT().GetUserByLogin(ctx, login).Return(user, nil).Once()
	s.tokenRepository.EXPECT().CreateTokens(ctx, user.ID, mock.AnythingOfType("string"),
		mock.AnythingOfType("string")).Return(nil).Once()
	accessToken, refreshToken, isInternalErr, errGen := s.userService.GenerateTokens(ctx, login, password)
	require.NoError(t, errGen)
	require.NotEmpty(t, accessToken)
	require.NotEmpty(t, refreshToken)
	require.False(t, isInternalErr)
}

func tokenTestUser(t *testing.T, login, password string) *ent.User {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	require.NoError(t, err)
	return &ent.User{ID: 1, Login: login, Password: string(hash)}
}
