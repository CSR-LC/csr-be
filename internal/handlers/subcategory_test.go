package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-openapi/loads"
	"github.com/go-openapi/runtime"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"go.uber.org/zap"

	"github.com/CSR-LC/csr-be/internal/generated/ent"
	"github.com/CSR-LC/csr-be/internal/generated/mocks"
	"github.com/CSR-LC/csr-be/internal/generated/swagger/models"
	"github.com/CSR-LC/csr-be/internal/generated/swagger/restapi"
	"github.com/CSR-LC/csr-be/internal/generated/swagger/restapi/operations"
	"github.com/CSR-LC/csr-be/internal/generated/swagger/restapi/operations/subcategories"
)

func TestSetSubcategoryHandler(t *testing.T) {
	logger := zap.NewNop()

	swaggerSpec, err := loads.Analyzed(restapi.SwaggerJSON, "")
	require.NoError(t, err)
	api := operations.NewBeAPI(swaggerSpec)
	SetSubcategoryHandler(logger, api)
	require.NotEmpty(t, api.SubcategoriesCreateNewSubcategoryHandler)
	require.NotEmpty(t, api.SubcategoriesGetSubcategoryByIDHandler)
	require.NotEmpty(t, api.SubcategoriesDeleteSubcategoryHandler)
	require.NotEmpty(t, api.SubcategoriesListSubcategoriesByCategoryIDHandler)
	require.NotEmpty(t, api.SubcategoriesUpdateSubcategoryHandler)
}

type SubcategoryTestSuite struct {
	suite.Suite
	logger     *zap.Logger
	repository *mocks.MockSubcategoryRepository
	handler    *Subcategory
}

func TestSubcategorySuite(t *testing.T) {
	suite.Run(t, new(SubcategoryTestSuite))
}

func (s *SubcategoryTestSuite) SetupTest() {
	s.logger = zap.NewNop()
	s.repository = mocks.NewMockSubcategoryRepository(s.T())
	s.handler = NewSubcategory(s.logger)
}

func (s *SubcategoryTestSuite) TestSubcategory_CreateSubcategory_RepoErr() {
	t := s.T()
	request := http.Request{}
	ctx := request.Context()

	subcategoryName := "test subcategory"
	maxReservationTime := int64(100)
	maxReservationUnit := int64(1)
	categoryID := int64(10)
	newSubcategory := models.NewSubcategory{
		MaxReservationTime:  &maxReservationTime,
		MaxReservationUnits: &maxReservationUnit,
		Name:                &subcategoryName,
	}
	data := subcategories.CreateNewSubcategoryParams{
		HTTPRequest:    &request,
		NewSubcategory: &newSubcategory,
		CategoryID:     categoryID,
	}
	err := errors.New("category not exists")
	s.repository.EXPECT().CreateSubcategory(ctx, int(categoryID), newSubcategory).
		Return(nil, err).Once()

	handlerFunc := s.handler.CreateNewSubcategoryFunc(s.repository)
	resp := handlerFunc.Handle(data, nil)
	responseRecorder := httptest.NewRecorder()
	producer := runtime.JSONProducer()
	resp.WriteResponse(responseRecorder, producer)
	require.Equal(t, http.StatusInternalServerError, responseRecorder.Code)
}

func (s *SubcategoryTestSuite) TestSubcategory_CreateSubcategory_OK() {
	t := s.T()
	request := http.Request{}
	ctx := request.Context()

	subcategoryName := "test subcategory"
	maxReservationTime := int64(10)
	maxReservationUnit := int64(5)
	categoryID := int64(1)
	newSubcategory := models.NewSubcategory{
		MaxReservationTime:  &maxReservationTime,
		MaxReservationUnits: &maxReservationUnit,
		Name:                &subcategoryName,
	}
	data := subcategories.CreateNewSubcategoryParams{
		HTTPRequest:    &request,
		NewSubcategory: &newSubcategory,
		CategoryID:     categoryID,
	}
	subcategoryToReturn := validSubcategory(t, 1)
	s.repository.EXPECT().CreateSubcategory(ctx, int(categoryID), newSubcategory).
		Return(subcategoryToReturn, nil).Once()

	handlerFunc := s.handler.CreateNewSubcategoryFunc(s.repository)
	resp := handlerFunc.Handle(data, nil)

	responseRecorder := httptest.NewRecorder()
	producer := runtime.JSONProducer()
	resp.WriteResponse(responseRecorder, producer)
	require.Equal(t, http.StatusCreated, responseRecorder.Code)

	returnedSubcategory := models.SubcategoryResponse{}
	err := json.Unmarshal(responseRecorder.Body.Bytes(), &returnedSubcategory)
	require.NoError(t, err)
	require.Equal(t, subcategoryToReturn.ID, int(*returnedSubcategory.Data.ID))
	require.Equal(t, subcategoryToReturn.Name, *returnedSubcategory.Data.Name)
	require.Equal(t, subcategoryToReturn.MaxReservationTime, *returnedSubcategory.Data.MaxReservationTime)
	require.Equal(t, subcategoryToReturn.MaxReservationUnits, *returnedSubcategory.Data.MaxReservationUnits)
}

func (s *SubcategoryTestSuite) TestSubcategory_GetAllSubcategories_RepoErr() {
	t := s.T()
	request := http.Request{}
	ctx := request.Context()

	categoryID := int64(10)
	data := subcategories.ListSubcategoriesByCategoryIDParams{
		HTTPRequest: &request,
		CategoryID:  categoryID,
	}

	err := errors.New("test")
	s.repository.EXPECT().ListSubcategories(ctx, int(categoryID)).
		Return(nil, err).Once()

	handlerFunc := s.handler.ListSubcategoriesFunc(s.repository)
	resp := handlerFunc.Handle(data, nil)

	returnedSubcategory := httptest.NewRecorder()
	producer := runtime.JSONProducer()
	resp.WriteResponse(returnedSubcategory, producer)
	require.Equal(t, http.StatusInternalServerError, returnedSubcategory.Code)
}

func (s *SubcategoryTestSuite) TestSubcategory_GetAllSubcategories_NotFound() {
	t := s.T()
	request := http.Request{}
	ctx := request.Context()

	categoryID := int64(3)
	data := subcategories.ListSubcategoriesByCategoryIDParams{
		HTTPRequest: &request,
		CategoryID:  categoryID,
	}

	s.repository.EXPECT().ListSubcategories(ctx, int(categoryID)).
		Return([]*ent.Subcategory{}, nil).Once()

	handlerFunc := s.handler.ListSubcategoriesFunc(s.repository)
	resp := handlerFunc.Handle(data, nil)

	responseRecorder := httptest.NewRecorder()
	producer := runtime.JSONProducer()
	resp.WriteResponse(responseRecorder, producer)
	require.Equal(t, http.StatusOK, responseRecorder.Code)

	returnedSubcategory := models.ListOfSubcategories{}
	err := json.Unmarshal(responseRecorder.Body.Bytes(), &returnedSubcategory)
	require.NoError(t, err)
	require.Empty(t, returnedSubcategory)
}

func (s *SubcategoryTestSuite) TestSubcategory_GetAllSubcategories_OK() {
	t := s.T()
	request := http.Request{}
	ctx := request.Context()

	categoryID := int64(1)
	data := subcategories.ListSubcategoriesByCategoryIDParams{
		HTTPRequest: &request,
		CategoryID:  categoryID,
	}

	subcategoriesToReturn := []*ent.Subcategory{
		validSubcategory(t, 1),
		validSubcategory(t, 2),
		validSubcategory(t, 3),
	}
	s.repository.EXPECT().ListSubcategories(ctx, int(categoryID)).
		Return(subcategoriesToReturn, nil).Once()

	handlerFunc := s.handler.ListSubcategoriesFunc(s.repository)
	resp := handlerFunc.Handle(data, nil)

	responseRecorder := httptest.NewRecorder()
	producer := runtime.JSONProducer()
	resp.WriteResponse(responseRecorder, producer)
	require.Equal(t, http.StatusOK, responseRecorder.Code)

	returnedSubcategory := models.ListOfSubcategories{}
	err := json.Unmarshal(responseRecorder.Body.Bytes(), &returnedSubcategory)
	require.NoError(t, err)
	require.Equal(t, len(subcategoriesToReturn), len(returnedSubcategory))
}

func (s *SubcategoryTestSuite) TestSubcategory_GetSubcategoryByID_RepoErr() {
	t := s.T()
	request := http.Request{}
	ctx := request.Context()

	data := subcategories.GetSubcategoryByIDParams{
		HTTPRequest:   &request,
		SubcategoryID: 1,
	}

	err := errors.New("test")
	s.repository.EXPECT().SubcategoryByID(ctx, int(data.SubcategoryID)).
		Return(nil, err).Once()

	handlerFunc := s.handler.GetSubcategoryByIDFunc(s.repository)
	resp := handlerFunc.Handle(data, nil)

	responseRecorder := httptest.NewRecorder()
	producer := runtime.JSONProducer()
	resp.WriteResponse(responseRecorder, producer)
	require.Equal(t, http.StatusInternalServerError, responseRecorder.Code)
}

func (s *SubcategoryTestSuite) TestSubcategory_GetSubcategoryByID_OK() {
	t := s.T()
	request := http.Request{}
	ctx := request.Context()

	data := subcategories.GetSubcategoryByIDParams{
		HTTPRequest:   &request,
		SubcategoryID: 1,
	}

	subcatToReturn := validSubcategory(t, 1)
	s.repository.EXPECT().SubcategoryByID(ctx, int(data.SubcategoryID)).
		Return(subcatToReturn, nil).Once()

	handlerFunc := s.handler.GetSubcategoryByIDFunc(s.repository)
	resp := handlerFunc.Handle(data, nil)

	responseRecorder := httptest.NewRecorder()
	producer := runtime.JSONProducer()
	resp.WriteResponse(responseRecorder, producer)
	require.Equal(t, http.StatusOK, responseRecorder.Code)

	returnedSubcategory := models.SubcategoryResponse{}
	err := json.Unmarshal(responseRecorder.Body.Bytes(), &returnedSubcategory)
	require.NoError(t, err)
	require.Equal(t, subcatToReturn.ID, int(*returnedSubcategory.Data.ID))
	require.Equal(t, subcatToReturn.Name, *returnedSubcategory.Data.Name)
	require.Equal(t, subcatToReturn.MaxReservationTime, *returnedSubcategory.Data.MaxReservationTime)
	require.Equal(t, subcatToReturn.MaxReservationUnits, *returnedSubcategory.Data.MaxReservationUnits)
	require.Equal(t, subcatToReturn.Edges.Category.ID, int(*returnedSubcategory.Data.Category))
}

func (s *SubcategoryTestSuite) TestSubcategory_DeleteSubcategory_RepoErr() {
	t := s.T()
	request := http.Request{}
	ctx := request.Context()

	data := subcategories.DeleteSubcategoryParams{
		HTTPRequest:   &request,
		SubcategoryID: 1,
	}

	err := errors.New("test")
	s.repository.EXPECT().DeleteSubcategoryByID(ctx, int(data.SubcategoryID)).Return(err).Once()

	handlerFunc := s.handler.DeleteSubcategoryFunc(s.repository)
	resp := handlerFunc.Handle(data, nil)

	responseRecorder := httptest.NewRecorder()
	producer := runtime.JSONProducer()
	resp.WriteResponse(responseRecorder, producer)
	require.Equal(t, http.StatusInternalServerError, responseRecorder.Code)
}

func (s *SubcategoryTestSuite) TestSubcategory_DeleteSubcategory_OK() {
	t := s.T()
	request := http.Request{}
	ctx := request.Context()

	data := subcategories.DeleteSubcategoryParams{
		HTTPRequest:   &request,
		SubcategoryID: 1,
	}

	s.repository.EXPECT().DeleteSubcategoryByID(ctx, int(data.SubcategoryID)).Return(nil).Once()

	handlerFunc := s.handler.DeleteSubcategoryFunc(s.repository)
	resp := handlerFunc.Handle(data, nil)

	responseRecorder := httptest.NewRecorder()
	producer := runtime.JSONProducer()
	resp.WriteResponse(responseRecorder, producer)
	require.Equal(t, http.StatusOK, responseRecorder.Code)
}

func (s *SubcategoryTestSuite) TestSubcategory_UpdateSubcategory_RepoErr() {
	t := s.T()
	request := http.Request{}
	ctx := request.Context()

	name := "test"
	update := models.NewSubcategory{
		Name: &name,
	}
	data := subcategories.UpdateSubcategoryParams{
		HTTPRequest:       &request,
		SubcategoryID:     1,
		UpdateSubcategory: &update,
	}

	err := errors.New("test")
	s.repository.EXPECT().UpdateSubcategory(ctx, int(data.SubcategoryID), update).
		Return(nil, err).Once()

	handlerFunc := s.handler.UpdateSubcategoryFunc(s.repository)
	resp := handlerFunc.Handle(data, nil)

	responseRecorder := httptest.NewRecorder()
	producer := runtime.JSONProducer()
	resp.WriteResponse(responseRecorder, producer)
	require.Equal(t, http.StatusInternalServerError, responseRecorder.Code)
}

func (s *SubcategoryTestSuite) TestSubcategory_UpdateSubcategory_OK() {
	t := s.T()
	request := http.Request{}
	ctx := request.Context()

	name := "test"
	update := models.NewSubcategory{
		Name: &name,
	}
	data := subcategories.UpdateSubcategoryParams{
		HTTPRequest:       &request,
		SubcategoryID:     1,
		UpdateSubcategory: &update,
	}

	updatedSubcategory := validSubcategory(t, 1)
	updatedSubcategory.Name = name
	s.repository.EXPECT().UpdateSubcategory(ctx, int(data.SubcategoryID), update).
		Return(updatedSubcategory, nil).Once()

	handlerFunc := s.handler.UpdateSubcategoryFunc(s.repository)
	resp := handlerFunc.Handle(data, nil)

	responseRecorder := httptest.NewRecorder()
	producer := runtime.JSONProducer()
	resp.WriteResponse(responseRecorder, producer)
	require.Equal(t, http.StatusOK, responseRecorder.Code)

	returnedSubcategory := models.SubcategoryResponse{}
	err := json.Unmarshal(responseRecorder.Body.Bytes(), &returnedSubcategory)
	require.NoError(t, err)
	require.Equal(t, updatedSubcategory.ID, int(*returnedSubcategory.Data.ID))
	require.Equal(t, updatedSubcategory.MaxReservationUnits, *returnedSubcategory.Data.MaxReservationUnits)
	require.Equal(t, updatedSubcategory.MaxReservationTime, *returnedSubcategory.Data.MaxReservationTime)
	require.Equal(t, updatedSubcategory.Edges.Category.ID, int(*returnedSubcategory.Data.Category))
}

func validSubcategory(t *testing.T, id int) *ent.Subcategory {
	t.Helper()
	return &ent.Subcategory{
		ID:                  id,
		Name:                fmt.Sprintf("subcategory %d", id),
		MaxReservationTime:  10,
		MaxReservationUnits: 5,
		Edges: ent.SubcategoryEdges{
			Category: validCategory(t, 1),
		},
	}
}
