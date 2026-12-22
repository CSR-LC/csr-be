package repositories

import (
	"context"
	"fmt"
	"math"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"golang.org/x/crypto/bcrypt"

	"github.com/CSR-LC/csr-be/internal/generated/ent"
	"github.com/CSR-LC/csr-be/internal/generated/ent/enttest"
	"github.com/CSR-LC/csr-be/internal/generated/ent/user"
	"github.com/CSR-LC/csr-be/internal/generated/swagger/models"
	"github.com/CSR-LC/csr-be/internal/middlewares"
	"github.com/CSR-LC/csr-be/internal/utils"
)

type UserSuite struct {
	suite.Suite
	ctx    context.Context
	client *ent.Client
	users  map[int]*ent.User
}

func TestUserSuite(t *testing.T) {
	s := new(UserSuite)
	suite.Run(t, s)
}

func (s *UserSuite) SetupTest() {
	t := s.T()
	s.ctx = context.Background()
	client := enttest.Open(t, "sqlite3", "file:users?mode=memory&cache=shared&_fk=1")
	s.client = client

	s.users = make(map[int]*ent.User)
	for i := 1; i <= 12; i++ {
		name := fmt.Sprintf("user%d", i)
		s.users[i] = &ent.User{
			Login:    fmt.Sprintf("user_%d", i),
			Email:    fmt.Sprintf("user_%d@mail.com", i),
			Password: "password",
			Name:     &name,
		}
	}

	_, err := s.client.User.Delete().Exec(s.ctx)
	if err != nil {
		t.Fatal(err)
	}
	for i, value := range s.users {
		user, errCreate := s.client.User.Create().
			SetName(*value.Name).
			SetLogin(value.Login).
			SetPassword(value.Password).
			SetEmail(value.Email).
			Save(s.ctx)
		if errCreate != nil {
			t.Fatal(errCreate)
		}
		s.users[i].ID = user.ID
	}
}

func (s *UserSuite) TearDownTest() {
	s.client.Close()
}

func (s *UserSuite) TestUserRepository_UsersListTotal() {
	t := s.T()
	repository := NewUserRepository()
	ctx := s.ctx
	tx, err := s.client.Tx(ctx)
	require.NoError(t, err)
	ctx = context.WithValue(ctx, middlewares.TxContextKey, tx)
	totalUsers, err := repository.UsersListTotal(ctx)
	if err != nil {
		t.Fatal(err)
	}
	require.NoError(t, tx.Commit())
	require.Equal(t, len(s.users), totalUsers)
}

func (s *UserSuite) TestUserRepository_UsersListTotal_NoDeletedUsersInList() {
	// Setup test transaction and repo
	t := s.T()
	ctx := s.ctx
	tx, err := s.client.Tx(ctx)
	require.NoError(t, err)
	ctx = context.WithValue(ctx, middlewares.TxContextKey, tx)
	repo := NewUserRepository()

	// Insert a deleted user
	_, err = tx.User.Create().
		SetLogin("test_deleted").
		SetEmail("test_deleted").
		SetPassword("test_deleted").
		SetName("test_deleted").
		SetIsDeleted(true).
		Save(ctx)
	require.NoError(t, err)

	// Check
	totalUsers, err := repo.UsersListTotal(ctx)
	if err != nil {
		t.Fatal(err)
	}
	require.NoError(t, err)
	require.Equal(t, len(s.users), totalUsers)

	require.NoError(s.T(), tx.Rollback())
}

func (s *UserSuite) TestUserRepository_UsersList_NoDeletedUsersInList() {
	// Setup test transaction and repo
	t := s.T()
	ctx := s.ctx
	tx, err := s.client.Tx(ctx)
	require.NoError(t, err)
	ctx = context.WithValue(ctx, middlewares.TxContextKey, tx)
	repo := NewUserRepository()

	// Insert a deleted user
	_, err = tx.User.Create().
		SetLogin("test_deleted").
		SetEmail("test_deleted").
		SetPassword("test_deleted").
		SetName("test_deleted").
		SetIsDeleted(true).
		Save(ctx)
	require.NoError(t, err)

	// Check
	limit := math.MaxInt
	offset := 0
	orderBy := utils.AscOrder
	orderColumn := user.FieldID
	users, err := repo.UserList(ctx, limit, offset, orderBy, orderColumn)
	if err != nil {
		t.Fatal(err)
	}
	require.NoError(t, err)
	require.Equal(t, len(s.users), len(users))

	require.NoError(s.T(), tx.Rollback())
}

func (s *UserSuite) TestUserRepository_UserList_EmptyOrderBy() {
	t := s.T()
	limit := math.MaxInt
	offset := 0
	orderBy := ""
	orderColumn := user.FieldID
	repository := NewUserRepository()
	ctx := s.ctx
	tx, err := s.client.Tx(ctx)
	require.NoError(t, err)
	ctx = context.WithValue(ctx, middlewares.TxContextKey, tx)
	users, err := repository.UserList(ctx, limit, offset, orderBy, orderColumn)
	require.Error(t, err)
	require.NoError(t, tx.Rollback())
	require.Nil(t, users)
}

func (s *UserSuite) TestUserRepository_UserList_EmptyOrderColumn() {
	t := s.T()
	limit := math.MaxInt
	offset := 0
	orderBy := utils.AscOrder
	orderColumn := ""
	repository := NewUserRepository()
	ctx := s.ctx
	tx, err := s.client.Tx(ctx)
	require.NoError(t, err)
	ctx = context.WithValue(ctx, middlewares.TxContextKey, tx)
	users, err := repository.UserList(ctx, limit, offset, orderBy, orderColumn)
	require.Error(t, err)
	require.NoError(t, tx.Rollback())
	require.Nil(t, users)
}

func (s *UserSuite) TestUserRepository_UserList_WrongOrderColumn() {
	t := s.T()
	limit := math.MaxInt
	offset := 0
	orderBy := utils.AscOrder
	orderColumn := user.FieldIsReadonly
	repository := NewUserRepository()
	ctx := s.ctx
	tx, err := s.client.Tx(ctx)
	require.NoError(t, err)
	ctx = context.WithValue(ctx, middlewares.TxContextKey, tx)
	users, err := repository.UserList(ctx, limit, offset, orderBy, orderColumn)
	require.Error(t, err)
	require.NoError(t, tx.Rollback())
	require.Nil(t, users)
}

func (s *UserSuite) TestUserRepository_UserList_OrderByIDDesc() {
	t := s.T()
	limit := math.MaxInt
	offset := 0
	orderBy := utils.DescOrder
	orderColumn := user.FieldID
	repository := NewUserRepository()
	ctx := s.ctx
	tx, err := s.client.Tx(ctx)
	require.NoError(t, err)
	ctx = context.WithValue(ctx, middlewares.TxContextKey, tx)
	users, err := repository.UserList(ctx, limit, offset, orderBy, orderColumn)
	require.NoError(t, err)
	require.NoError(t, tx.Commit())
	require.Equal(t, len(s.users), len(users))
	prevUserID := math.MaxInt
	for _, value := range users {
		require.True(t, mapContainsUser(t, value, s.users))
		require.LessOrEqual(t, value.ID, prevUserID)
		prevUserID = value.ID
	}
}

func (s *UserSuite) TestUserRepository_UserList_OrderByNameDesc() {
	t := s.T()
	limit := math.MaxInt
	offset := 0
	orderBy := utils.DescOrder
	orderColumn := user.FieldName
	repository := NewUserRepository()
	ctx := s.ctx
	tx, err := s.client.Tx(ctx)
	require.NoError(t, err)
	ctx = context.WithValue(ctx, middlewares.TxContextKey, tx)
	users, err := repository.UserList(ctx, limit, offset, orderBy, orderColumn)
	require.NoError(t, err)
	require.NoError(t, tx.Commit())
	require.Equal(t, len(s.users), len(users))
	prevUserName := "zzzzzzzzzzzzzzzzzzzzz"
	for _, value := range users {
		require.True(t, mapContainsUser(t, value, s.users))
		require.LessOrEqual(t, *value.Name, prevUserName)
		prevUserName = *value.Name
	}
}

func (s *UserSuite) TestUserRepository_UserList_OrderByIDAsc() {
	t := s.T()
	limit := math.MaxInt
	offset := 0
	orderBy := utils.AscOrder
	orderColumn := user.FieldID
	repository := NewUserRepository()
	ctx := s.ctx
	tx, err := s.client.Tx(ctx)
	require.NoError(t, err)
	ctx = context.WithValue(ctx, middlewares.TxContextKey, tx)
	users, err := repository.UserList(ctx, limit, offset, orderBy, orderColumn)
	require.NoError(t, err)
	require.NoError(t, tx.Commit())
	require.Equal(t, len(s.users), len(users))
	prevUserID := 0
	for _, value := range users {
		require.True(t, mapContainsUser(t, value, s.users))
		require.GreaterOrEqual(t, value.ID, prevUserID)
		prevUserID = value.ID
	}
}

func (s *UserSuite) TestUserRepository_UserList_OrderByNameAsc() {
	t := s.T()
	limit := math.MaxInt
	offset := 0
	orderBy := utils.AscOrder
	orderColumn := user.FieldName
	repository := NewUserRepository()
	ctx := s.ctx
	tx, err := s.client.Tx(ctx)
	require.NoError(t, err)
	ctx = context.WithValue(ctx, middlewares.TxContextKey, tx)
	users, err := repository.UserList(ctx, limit, offset, orderBy, orderColumn)
	require.NoError(t, err)
	require.NoError(t, tx.Commit())
	require.Equal(t, len(s.users), len(users))
	prevUserName := ""
	for _, value := range users {
		require.True(t, mapContainsUser(t, value, s.users))
		require.GreaterOrEqual(t, *value.Name, prevUserName)
		prevUserName = *value.Name
	}
}

func (s *UserSuite) TestUserRepository_UserList_Limit() {
	t := s.T()
	limit := 5
	offset := 0
	orderBy := utils.AscOrder
	orderColumn := user.FieldID
	repository := NewUserRepository()
	ctx := s.ctx
	tx, err := s.client.Tx(ctx)
	require.NoError(t, err)
	ctx = context.WithValue(ctx, middlewares.TxContextKey, tx)
	users, err := repository.UserList(ctx, limit, offset, orderBy, orderColumn)
	if err != nil {
		t.Fatal(err)
	}
	require.NoError(t, tx.Commit())
	require.Equal(t, limit, len(users))
}

func (s *UserSuite) TestUserRepository_UserList_Offset() {
	t := s.T()
	limit := 0
	offset := 5
	orderBy := utils.AscOrder
	orderColumn := user.FieldID
	repository := NewUserRepository()
	ctx := s.ctx
	tx, err := s.client.Tx(ctx)
	require.NoError(t, err)
	ctx = context.WithValue(ctx, middlewares.TxContextKey, tx)
	users, err := repository.UserList(ctx, limit, offset, orderBy, orderColumn)
	if err != nil {
		t.Fatal(err)
	}
	require.NoError(t, tx.Commit())
	require.Equal(t, len(s.users)-offset, len(users))
}

func (s *UserSuite) TestUserRepository_ChangePasswordByLogin() {
	// Setup test transaction and repo
	t := s.T()
	ctx := s.ctx
	tx, err := s.client.Tx(ctx)
	require.NoError(t, err)
	ctx = context.WithValue(ctx, middlewares.TxContextKey, tx)
	repo := NewUserRepository()

	// Insert a test user
	user, err := tx.User.Create().
		SetLogin("test_change_password").
		SetEmail("test_change_password").
		SetPassword("test_change_password").
		SetName("test_change_password").
		Save(ctx)
	require.NoError(t, err)

	// Call ChangePasswordByLogin
	newPassword := "password1"
	err = repo.ChangePasswordByLogin(ctx, user.Login, newPassword)
	require.NoError(t, err)

	// Check updated
	updatedUser, err := tx.User.Get(ctx, user.ID)
	require.NoError(t, err)
	err = bcrypt.CompareHashAndPassword([]byte(updatedUser.Password), []byte(newPassword))
	require.NoError(t, err)

	require.NoError(s.T(), tx.Rollback())
}

func (s *UserSuite) TestUserRepository_SetIsReadonly() {
	// Setup test transaction and repo
	t := s.T()
	ctx := s.ctx
	tx, err := s.client.Tx(ctx)
	require.NoError(t, err)
	ctx = context.WithValue(ctx, middlewares.TxContextKey, tx)
	repo := NewUserRepository()

	// Insert a test user
	user, err := tx.User.Create().
		SetLogin("test_readonly").
		SetEmail("test_readonly").
		SetPassword("test_readonly").
		SetName("test_readonly").
		SetIsReadonly(false).
		Save(ctx)
	require.NoError(t, err)

	// Call SetIsReadonly
	err = repo.SetIsReadonly(ctx, user.ID, true)
	require.NoError(t, err)

	// Check updated
	updatedUser, err := tx.User.Get(ctx, user.ID)
	require.NoError(t, err)
	assert.True(t, updatedUser.IsReadonly)

	// Call SetIsReadonly with an invalid ID
	err = repo.SetIsReadonly(ctx, 9999, true)
	require.Error(t, err)

	require.NoError(s.T(), tx.Rollback())
}

func (s *UserSuite) TestUserRepository_DeleteUser_OK() {
	t := s.T()
	repository := NewUserRepository()
	ctx := s.ctx
	login := s.users[1].Login
	require.NotEmpty(t, login)

	tx, err := s.client.Tx(ctx)
	require.NoError(t, err)
	ctx = context.WithValue(ctx, middlewares.TxContextKey, tx)
	user, err := repository.UserByLogin(ctx, login)
	require.NoError(t, err)
	require.NoError(t, tx.Commit())

	assert.Equal(t, user.IsDeleted, false)

	tx, err = s.client.Tx(ctx)
	require.NoError(t, err)
	ctx = context.WithValue(ctx, middlewares.TxContextKey, tx)
	err = repository.Delete(ctx, user.ID)
	require.NoError(t, err)
	require.NoError(t, tx.Commit())

	tx, err = s.client.Tx(ctx)
	require.NoError(t, err)
	ctx = context.WithValue(ctx, middlewares.TxContextKey, tx)
	updatedUser, err := repository.UserByLogin(ctx, login)
	require.NoError(t, err)
	require.NoError(t, tx.Commit())
	assert.Equal(t, updatedUser.IsDeleted, true)
}

func mapContainsUser(t *testing.T, eq *ent.User, m map[int]*ent.User) bool {
	t.Helper()
	for _, v := range m {
		if *eq.Name == *v.Name && eq.ID == v.ID && eq.Login == v.Login && eq.Email == v.Email {
			return true
		}
	}
	return false
}

func (s *UserSuite) TestUserRepository_PartialProfileUpdate() {
	t := s.T()
	tx, err := s.client.Tx(s.ctx)
	require.NoError(t, err)
	defer tx.Rollback()
	ctx := context.WithValue(s.ctx, middlewares.TxContextKey, tx)
	repo := NewUserRepository()
	target := s.users[1]
	require.Error(t, repo.UpdateUserByID(ctx, target.ID, nil))
	patch := &models.PatchUserRequest{
		Name: "Alex", Surname: "Lee", PhoneNumber: "5550100",
		OrgName: "Shelter", Website: "https://example.com",
	}
	require.NoError(t, repo.UpdateUserByID(ctx, target.ID, patch))
	require.NoError(t, repo.UpdateUserByID(ctx, target.ID, &models.PatchUserRequest{PhoneNumber: "5550101"}))

	got, err := repo.GetUserByID(ctx, target.ID)
	require.NoError(t, err)
	require.Equal(t, &patch.Name, got.Name)
	require.Equal(t, &patch.Surname, got.Surname)
	require.Equal(t, &patch.OrgName, got.OrgName)
	require.Equal(t, &patch.Website, got.Website)
	require.Equal(t, new("5550101"), got.Phone)
	require.Equal(t, target.Login, got.Login)
	require.Equal(t, target.Email, got.Email)
	other, err := repo.GetUserByID(ctx, s.users[2].ID)
	require.NoError(t, err)
	require.Equal(t, s.users[2].Name, other.Name)
	require.Nil(t, other.Phone)
}

func (s *UserSuite) TestUserRepository_ConfirmAndUndoRegistration() {
	t := s.T()
	tx, err := s.client.Tx(s.ctx)
	require.NoError(t, err)
	defer tx.Rollback()
	ctx := context.WithValue(s.ctx, middlewares.TxContextKey, tx)
	repo := NewUserRepository()
	login := s.users[1].Login
	require.NoError(t, repo.ConfirmRegistration(ctx, login))
	confirmed, err := repo.GetUserByLogin(ctx, login)
	require.NoError(t, err)
	require.True(t, confirmed.IsRegistrationConfirmed)
	other, err := repo.GetUserByLogin(ctx, s.users[2].Login)
	require.NoError(t, err)
	require.False(t, other.IsRegistrationConfirmed)
	require.NoError(t, repo.UnConfirmRegistration(ctx, login))
	unconfirmed, err := repo.GetUserByLogin(ctx, login)
	require.NoError(t, err)
	require.False(t, unconfirmed.IsRegistrationConfirmed)
}
