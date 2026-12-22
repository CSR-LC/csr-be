package repositories

import (
	"context"
	"math"
	"testing"
	"time"

	"github.com/CSR-LC/csr-be/internal/generated/ent"
	"github.com/CSR-LC/csr-be/internal/generated/ent/enttest"
	"github.com/CSR-LC/csr-be/internal/generated/ent/equipment"
	"github.com/CSR-LC/csr-be/internal/generated/ent/equipmentstatusname"
	"github.com/CSR-LC/csr-be/internal/generated/swagger/models"
	"github.com/CSR-LC/csr-be/internal/middlewares"
	"github.com/CSR-LC/csr-be/internal/utils"
	"github.com/CSR-LC/csr-be/pkg/domain"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

const day = time.Hour * 24

type EquipmentSuite struct {
	suite.Suite
	ctx        context.Context
	client     *ent.Client
	repository domain.EquipmentRepository
	equipments map[int]*ent.Equipment
	user       *ent.User
}

func TestEquipmentSuite(t *testing.T) {
	s := new(EquipmentSuite)
	suite.Run(t, s)
}

func (s *EquipmentSuite) SetupTest() {
	t := s.T()
	s.ctx = context.Background()
	client := enttest.Open(t, "sqlite3", "file:equipments?mode=memory&cache=shared&_fk=1")
	s.client = client
	s.repository = NewEquipmentRepository()

	_, err := s.client.EquipmentStatusName.Delete().Exec(s.ctx) // clean up
	if err != nil {
		t.Fatal(err)
	}
	availStatus, err := s.client.EquipmentStatusName.Create().SetName(domain.EquipmentStatusAvailable).Save(s.ctx)
	if err != nil {
		t.Fatal(err)
	}

	notAvailStatus, err := s.client.EquipmentStatusName.Create().SetName(domain.EquipmentStatusNotAvailable).Save(s.ctx)
	if err != nil {
		t.Fatal(err)
	}

	name := "admin"
	s.user = &ent.User{
		Login: "admin", Email: "admin@email.com", Password: "12345", Name: &name,
	}
	_, err = s.client.User.Delete().Exec(s.ctx)
	if err != nil {
		t.Fatal(err)
	}
	u, err := s.client.User.Create().
		SetLogin(s.user.Login).SetEmail(s.user.Email).
		SetPassword(s.user.Password).SetName(*s.user.Name).
		Save(s.ctx)
	if err != nil {
		t.Fatal(err)
	}
	s.user = u

	categoryName := "category"
	_, err = s.client.Category.Delete().Exec(s.ctx) // clean up
	if err != nil {
		t.Fatal(err)
	}
	category, err := s.client.Category.Create().SetName(categoryName).Save(s.ctx)
	if err != nil {
		t.Fatal(err)
	}

	photoID := "photoID"
	_, err = s.client.Photo.Delete().Exec(s.ctx) // clean up
	require.NoError(t, err)

	photo, err := s.client.Photo.Create().SetID(photoID).Save(s.ctx)
	require.NoError(t, err)

	subcategoryName := "subcategory"
	_, err = s.client.Subcategory.Delete().Exec(s.ctx) // clean up
	if err != nil {
		t.Fatal(err)
	}
	subcategory, err := s.client.Subcategory.Create().SetName(subcategoryName).SetCategory(category).Save(s.ctx)
	if err != nil {
		t.Fatal(err)
	}

	petSize, err := s.client.PetSize.Create().SetSize("testSize").SetName("testSizeName").Save(s.ctx)
	if err != nil {
		t.Fatal(err)
	}

	_, err = s.client.PetKind.Delete().Exec(s.ctx) // clean up
	if err != nil {
		t.Fatal(err)
	}

	petKind, err := s.client.PetKind.Create().SetName("testNamePetKind").Save(s.ctx)
	if err != nil {
		t.Fatal(err)
	}

	s.equipments = make(map[int]*ent.Equipment)
	s.equipments[1] = &ent.Equipment{
		Name:  "test 1",
		Title: "equipment 1",
	}
	s.equipments[2] = &ent.Equipment{
		Name:  "equipment 2",
		Title: "equipment 2",
	}
	s.equipments[3] = &ent.Equipment{
		Name:  "test 3",
		Title: "equipment 3",
	}
	s.equipments[4] = &ent.Equipment{
		Name:  "equipment 4",
		Title: "equipment 4",
	}
	s.equipments[5] = &ent.Equipment{
		Name:        "test 5",
		Title:       "equipment 5",
		TermsOfUse:  "https://site.com",
		TechIssue:   true,
		Supplier:    "Виталий",
		ReceiptDate: "02.01.2006",
		Description: "удовлетворительное, местами облупляется краска",
		Condition:   "WARNING: do not put on cats!",
	}

	_, err = s.client.Equipment.Delete().Exec(s.ctx)
	if err != nil {
		t.Fatal(err)
	}
	for i, value := range s.equipments {
		eqStatus := availStatus
		if i == 5 {
			eqStatus = notAvailStatus
		}
		eq, errCreate := s.client.Equipment.Create().
			SetName(value.Name).
			SetTitle(value.Title).
			SetTermsOfUse(value.TermsOfUse).
			SetTechIssue(value.TechIssue).
			SetSupplier(value.Supplier).
			SetReceiptDate(value.ReceiptDate).
			SetDescription(value.Description).
			SetCondition(value.Condition).
			SetCurrentStatus(eqStatus).
			SetCategory(category).
			SetSubcategory(subcategory).
			SetPhoto(photo).
			SetPetSizeID(petSize.ID).
			AddPetKinds(petKind).
			Save(s.ctx)
		if errCreate != nil {
			t.Fatal(errCreate)
		}
		s.equipments[i].ID = eq.ID
	}

	_, err = s.client.EquipmentStatus.Delete().Exec(s.ctx)
	if err != nil {
		t.Fatal(err)
	}

	eq, err := s.client.Equipment.Query().Where(equipment.Title("equipment 1")).Only(s.ctx)
	if err != nil {
		t.Fatal(err)
	}

	_, err = s.client.EquipmentStatus.Create().
		SetEquipments(eq).
		SetEquipmentStatusName(availStatus).
		SetStartDate(time.Now()).
		SetEndDate(time.Now().AddDate(0, 0, 1)).
		Save(s.ctx)
	if err != nil {
		t.Fatal(err)
	}
}

func (s *EquipmentSuite) TearDownTest() {
	s.client.Close()
}

func (s *EquipmentSuite) TestEquipmentRepository_AllEquipmentsEmptyOrderBy() {
	t := s.T()
	limit := math.MaxInt
	offset := 0
	orderBy := ""
	orderColumn := equipment.FieldID
	ctx := s.ctx
	tx, err := s.client.Tx(ctx)
	require.NoError(t, err)
	ctx = context.WithValue(ctx, middlewares.TxContextKey, tx)
	equipments, err := s.repository.AllEquipments(ctx, limit, offset, orderBy, orderColumn)
	require.Error(t, err)
	require.NoError(t, tx.Rollback())
	require.Nil(t, equipments)
}

func (s *EquipmentSuite) TestEquipmentRepository_AllEquipmentsWrongOrderColumn() {
	t := s.T()
	limit := math.MaxInt
	offset := 0
	orderBy := utils.AscOrder
	orderColumn := ""
	ctx := s.ctx
	tx, err := s.client.Tx(ctx)
	require.NoError(t, err)
	ctx = context.WithValue(ctx, middlewares.TxContextKey, tx)
	equipments, err := s.repository.EquipmentsByFilter(ctx, models.EquipmentFilter{},
		limit, offset, orderBy, orderColumn)
	require.Error(t, err)
	require.NoError(t, tx.Rollback())
	require.Nil(t, equipments)
}

func (s *EquipmentSuite) TestEquipmentRepository_AllEquipmentsOrderColumnNotExists() {
	t := s.T()
	limit := math.MaxInt
	offset := 0
	orderBy := utils.AscOrder
	orderColumn := "price"
	ctx := s.ctx
	tx, err := s.client.Tx(ctx)
	require.NoError(t, err)
	ctx = context.WithValue(ctx, middlewares.TxContextKey, tx)
	equipments, err := s.repository.AllEquipments(ctx, limit, offset, orderBy, orderColumn)
	require.Error(t, err)
	require.NoError(t, tx.Rollback())
	require.Nil(t, equipments)
}

func (s *EquipmentSuite) TestEquipmentRepository_AllEquipmentsOrderByIDDesc() {
	t := s.T()
	limit := math.MaxInt
	offset := 0
	orderBy := utils.DescOrder
	orderColumn := equipment.FieldID
	ctx := s.ctx
	tx, err := s.client.Tx(ctx)
	require.NoError(t, err)
	ctx = context.WithValue(ctx, middlewares.TxContextKey, tx)
	equipments, err := s.repository.AllEquipments(ctx, limit, offset, orderBy, orderColumn)
	if err != nil {
		t.Fatal(err)
	}
	require.NoError(t, tx.Commit())
	require.Equal(t, len(s.equipments), len(equipments))
	prevEquipmentID := math.MaxInt
	for _, value := range equipments {
		require.True(t, mapContainsEquipment(value, s.equipments))
		require.Less(t, value.ID, prevEquipmentID)
		prevEquipmentID = value.ID
	}
}

func (s *EquipmentSuite) TestEquipmentRepository_AllEquipmentsOrderByNameDesc() {
	t := s.T()
	limit := math.MaxInt
	offset := 0
	orderBy := utils.DescOrder
	orderColumn := equipment.FieldName
	ctx := s.ctx
	tx, err := s.client.Tx(ctx)
	require.NoError(t, err)
	ctx = context.WithValue(ctx, middlewares.TxContextKey, tx)
	equipments, err := s.repository.AllEquipments(ctx, limit, offset, orderBy, orderColumn)
	if err != nil {
		t.Fatal(err)
	}
	require.NoError(t, tx.Commit())
	require.Equal(t, len(s.equipments), len(equipments))
	prevEquipmentName := "zzzzzzzzzzzzzzzzzzzzzzzzzzz"
	for _, value := range equipments {
		require.True(t, mapContainsEquipment(value, s.equipments))
		require.Less(t, value.Name, prevEquipmentName)
		prevEquipmentName = value.Name
	}
}

func (s *EquipmentSuite) TestEquipmentRepository_AllEquipmentsOrderByTitleDesc() {
	t := s.T()
	limit := math.MaxInt
	offset := 0
	orderBy := utils.DescOrder
	orderColumn := equipment.FieldTitle
	ctx := s.ctx
	tx, err := s.client.Tx(ctx)
	require.NoError(t, err)
	ctx = context.WithValue(ctx, middlewares.TxContextKey, tx)
	equipments, err := s.repository.AllEquipments(ctx, limit, offset, orderBy, orderColumn)
	if err != nil {
		t.Fatal(err)
	}
	require.NoError(t, tx.Commit())
	require.Equal(t, len(s.equipments), len(equipments))
	prevEquipmentTitle := "zzzzzzzzzzzzzzzzzzzzzzzzzzz"
	for _, value := range equipments {
		require.True(t, mapContainsEquipment(value, s.equipments))
		require.Less(t, value.Title, prevEquipmentTitle)
		prevEquipmentTitle = value.Title
	}
}

func (s *EquipmentSuite) TestEquipmentRepository_AllEquipmentsOrderByIDAsc() {
	t := s.T()
	limit := math.MaxInt
	offset := 0
	orderBy := utils.AscOrder
	orderColumn := equipment.FieldID
	ctx := s.ctx
	tx, err := s.client.Tx(ctx)
	require.NoError(t, err)
	ctx = context.WithValue(ctx, middlewares.TxContextKey, tx)
	equipments, err := s.repository.AllEquipments(ctx, limit, offset, orderBy, orderColumn)
	if err != nil {
		t.Fatal(err)
	}
	require.NoError(t, tx.Commit())
	require.Equal(t, len(s.equipments), len(equipments))
	prevEquipmentID := 0
	for _, value := range equipments {
		require.True(t, mapContainsEquipment(value, s.equipments))
		require.Greater(t, value.ID, prevEquipmentID)
		prevEquipmentID = value.ID
	}
}

func (s *EquipmentSuite) TestEquipmentRepository_AllEquipmentsOrderByNameAsc() {
	t := s.T()
	limit := math.MaxInt
	offset := 0
	orderBy := utils.AscOrder
	orderColumn := equipment.FieldName
	ctx := s.ctx
	tx, err := s.client.Tx(ctx)
	require.NoError(t, err)
	ctx = context.WithValue(ctx, middlewares.TxContextKey, tx)
	equipments, err := s.repository.AllEquipments(ctx, limit, offset, orderBy, orderColumn)
	if err != nil {
		t.Fatal(err)
	}
	require.NoError(t, tx.Commit())
	require.Equal(t, len(s.equipments), len(equipments))
	prevEquipmentName := ""
	for _, value := range equipments {
		require.True(t, mapContainsEquipment(value, s.equipments))
		require.Greater(t, value.Name, prevEquipmentName)
		prevEquipmentName = value.Name
	}
}

func (s *EquipmentSuite) TestEquipmentRepository_AllEquipmentsOrderByTitleAsc() {
	t := s.T()
	limit := math.MaxInt
	offset := 0
	orderBy := utils.AscOrder
	orderColumn := equipment.FieldTitle
	ctx := s.ctx
	tx, err := s.client.Tx(ctx)
	require.NoError(t, err)
	ctx = context.WithValue(ctx, middlewares.TxContextKey, tx)
	equipments, err := s.repository.AllEquipments(ctx, limit, offset, orderBy, orderColumn)
	if err != nil {
		t.Fatal(err)
	}
	require.NoError(t, tx.Commit())
	require.Equal(t, len(s.equipments), len(equipments))
	prevEquipmentTitle := ""
	for _, value := range equipments {
		require.True(t, mapContainsEquipment(value, s.equipments))
		require.Greater(t, value.Title, prevEquipmentTitle)
		prevEquipmentTitle = value.Title
	}
}

func (s *EquipmentSuite) TestEquipmentRepository_AllEquipmentsLimit() {
	t := s.T()
	limit := 3
	offset := 0
	orderBy := utils.AscOrder
	orderColumn := equipment.FieldTitle
	ctx := s.ctx
	tx, err := s.client.Tx(ctx)
	require.NoError(t, err)
	ctx = context.WithValue(ctx, middlewares.TxContextKey, tx)
	equipments, err := s.repository.AllEquipments(ctx, limit, offset, orderBy, orderColumn)
	if err != nil {
		t.Fatal(err)
	}
	require.NoError(t, tx.Commit())
	require.Equal(t, 3, len(equipments))
	for i, value := range equipments {
		require.True(t, mapContainsEquipment(value, s.equipments))
		require.Equal(t, s.equipments[i+1].Name, value.Name)
	}
}

func (s *EquipmentSuite) TestEquipmentRepository_AllEquipmentsOffset() {
	t := s.T()
	limit := 3
	offset := 3
	orderBy := utils.AscOrder
	orderColumn := equipment.FieldTitle
	ctx := s.ctx
	tx, err := s.client.Tx(ctx)
	require.NoError(t, err)
	ctx = context.WithValue(ctx, middlewares.TxContextKey, tx)
	equipments, err := s.repository.AllEquipments(ctx, limit, offset, orderBy, orderColumn)
	if err != nil {
		t.Fatal(err)
	}
	require.NoError(t, tx.Commit())
	require.Equal(t, 2, len(equipments))
	for i, value := range equipments {
		require.True(t, mapContainsEquipment(value, s.equipments))
		require.Equal(t, s.equipments[i+1+offset].Name, value.Name)
	}
}

func (s *EquipmentSuite) TestEquipmentRepository_AllEquipmentsTotal() {
	t := s.T()
	ctx := s.ctx
	tx, err := s.client.Tx(ctx)
	require.NoError(t, err)
	ctx = context.WithValue(ctx, middlewares.TxContextKey, tx)
	totalEquipment, err := s.repository.AllEquipmentsTotal(ctx)
	if err != nil {
		t.Fatal(err)
	}
	require.NoError(t, tx.Commit())
	require.Equal(t, len(s.equipments), totalEquipment)
}

func (s *EquipmentSuite) TestEquipmentRepository_FindEquipmentsOrderByTitleDesc() {
	t := s.T()
	limit := math.MaxInt
	offset := 0
	orderBy := "desc"
	orderColumn := "title"
	filter := models.EquipmentFilter{NameSubstring: "test"}
	ctx := s.ctx
	tx, err := s.client.Tx(ctx)
	require.NoError(t, err)
	ctx = context.WithValue(ctx, middlewares.TxContextKey, tx)
	equipments, err := s.repository.EquipmentsByFilter(ctx, filter, limit, offset, orderBy, orderColumn)
	if err != nil {
		t.Fatal(err)
	}
	require.NoError(t, tx.Commit())
	require.Equal(t, 3, len(equipments))
	prevEquipmentTitle := "zzzzzzzzzzzzzzzzzzzzzz"
	for _, value := range equipments {
		require.True(t, mapContainsEquipment(value, s.equipments))
		require.Contains(t, value.Name, filter.NameSubstring)
		require.Less(t, value.Title, prevEquipmentTitle)
		prevEquipmentTitle = value.Title
	}
}

// TODO fix later
//func (s *EquipmentSuite) TestEquipmentRepository_FindEquipment_CaseInsensitiveString() {
//	t := s.T()
//	limit := 1
//	offset := 0
//	orderBy := "asc"
//	orderColumn := "title"
//	filter := models.EquipmentFilter{
//		Name:            "tEsT 5",
//		Title:           "EQuiPmeNT 5",
//		TermsOfUse:      "htTps://SITE.coM",
//		TechnicalIssues: "естЬ",
//		Supplier:        "виталий",
//		ReceiptDate:     "2018",
//		Description:     "удовлетворительное, МЕСТАМИ облупляется краска",
//		Condition:       "warning: do not PUT on cats!",
//	}
//	ctx := s.ctx
//	tx, err := s.client.Tx(ctx)
//	require.NoError(t, err)
//	ctx = context.WithValue(ctx, middlewares.TxContextKey, tx)
//	equipments, err := s.repository.EquipmentsByFilter(ctx, filter, limit, offset, orderBy, orderColumn)
//	require.NoError(t, err)
//	require.NoError(t, tx.Commit())
//	require.Equal(t, 1, len(equipments))
//
//	for _, value := range equipments {
//		require.True(t, strings.EqualFold(value.Name, filter.Name))
//		require.True(t, strings.EqualFold(value.Title, filter.Title))
//		require.True(t, strings.EqualFold(value.Description, filter.Description))
//		require.True(t, strings.EqualFold(value.TermsOfUse, filter.TermsOfUse))
//		require.True(t, strings.EqualFold(value.TechIssue, filter.TechnicalIssues))
//		require.True(t, strings.EqualFold(value.Supplier, filter.Supplier))
//		require.True(t, strings.EqualFold(value.ReceiptDate, filter.ReceiptDate))
//		require.True(t, strings.EqualFold(value.Condition, filter.Condition))
//	}
//}

func (s *EquipmentSuite) TestEquipmentRepository_FindEquipmentsLimit() {
	t := s.T()
	limit := 2
	offset := 0
	orderBy := "asc"
	orderColumn := "title"
	filter := models.EquipmentFilter{NameSubstring: "test"}
	ctx := s.ctx
	tx, err := s.client.Tx(ctx)
	require.NoError(t, err)
	ctx = context.WithValue(ctx, middlewares.TxContextKey, tx)
	equipments, err := s.repository.EquipmentsByFilter(ctx, filter, limit, offset, orderBy, orderColumn)
	if err != nil {
		t.Fatal(err)
	}
	require.NoError(t, tx.Commit())
	require.Equal(t, 2, len(equipments))
	prevEquipmentTitle := ""
	for _, value := range equipments {
		require.True(t, mapContainsEquipment(value, s.equipments))
		require.Contains(t, value.Name, filter.NameSubstring)
		require.Greater(t, value.Title, prevEquipmentTitle)
		prevEquipmentTitle = value.Title
	}
}

func (s *EquipmentSuite) TestEquipmentRepository_FindEquipmentsOffset() {
	t := s.T()
	limit := 2
	offset := 2
	orderBy := "asc"
	orderColumn := "name"
	name := "test"
	filter := models.EquipmentFilter{NameSubstring: "tEsT"}
	ctx := s.ctx
	tx, err := s.client.Tx(ctx)
	require.NoError(t, err)
	ctx = context.WithValue(ctx, middlewares.TxContextKey, tx)
	equipments, err := s.repository.EquipmentsByFilter(ctx, filter, limit, offset, orderBy, orderColumn)
	if err != nil {
		t.Fatal(err)
	}
	require.NoError(t, tx.Commit())
	require.Equal(t, 1, len(equipments))
	for _, value := range equipments {
		require.True(t, mapContainsEquipment(value, s.equipments))
		require.Contains(t, value.Name, name)
	}
}

func (s *EquipmentSuite) TestEquipmentRepository_FindEquipmentsTotal() {
	t := s.T()
	filter := models.EquipmentFilter{NameSubstring: "test"}
	ctx := s.ctx
	tx, err := s.client.Tx(ctx)
	require.NoError(t, err)
	ctx = context.WithValue(ctx, middlewares.TxContextKey, tx)
	totalEquipment, err := s.repository.EquipmentsByFilterTotal(ctx, filter)
	if err != nil {
		t.Fatal(err)
	}
	require.NoError(t, tx.Commit())
	require.Equal(t, 3, totalEquipment)
}

func (s *EquipmentSuite) TestEquipmentRepository_BlockEquipment() {
	t := s.T()
	ctx := s.ctx
	tx, err := s.client.Tx(ctx)
	require.NoError(t, err)
	eqTitle := "equipment 2"

	blockStartDate := time.Date(2026, time.October, 25, 2, 30, 0, 0, time.FixedZone("CEST", 2*3600))
	blockEndDate := time.Date(2026, time.October, 25, 2, 30, 0, 0, time.FixedZone("CET", 3600))
	eqToBlock, err := tx.Equipment.Query().WithCurrentStatus().Where(equipment.Title(eqTitle)).Only(ctx)
	require.NoError(t, err)
	require.Empty(t, eqToBlock.Edges.EquipmentStatus)
	approvedStatus, err := tx.OrderStatusName.Create().SetStatus(domain.OrderStatusApproved).Save(ctx)
	require.NoError(t, err)
	_, err = tx.OrderStatusName.Create().SetStatus(domain.OrderStatusBlocked).Save(s.ctx)
	require.NoError(t, err)

	order, err := tx.Order.Create().
		AddEquipmentIDs(eqToBlock.ID).
		SetDescription("test order").
		SetQuantity(1).
		SetCurrentStatus(approvedStatus).
		SetRentStart(blockStartDate.UTC()).
		SetRentEnd(blockEndDate.UTC()).
		SetUsers(s.user).
		Save(s.ctx)
	require.NoError(t, err)

	_, err = tx.OrderStatus.Create().
		SetComment("qwe").
		SetCurrentDate(time.Now()).
		SetOrderID(order.ID).
		SetUsers(s.user).
		SetOrderStatusName(approvedStatus).
		Save(ctx)
	require.NoError(t, err)

	orToBlock, err := tx.Order.Query().WithOrderStatus().WithCurrentStatus().First(ctx)
	require.NoError(t, err)
	ctx = context.WithValue(ctx, middlewares.TxContextKey, tx)
	err = s.repository.BlockEquipment(ctx, eqToBlock.ID, blockStartDate, blockEndDate, s.user.ID)
	require.NoError(t, err)
	eqBlocked, err := tx.Equipment.Query().WithEquipmentStatus().WithCurrentStatus().Where(equipment.Title(eqTitle)).Only(ctx)
	require.NoError(t, err)
	orBlocked, err := tx.Order.Query().WithOrderStatus().WithCurrentStatus().First(ctx)
	require.NoError(t, err)

	require.Len(t, eqBlocked.Edges.EquipmentStatus, 1)
	require.Equal(t, blockStartDate.UTC(), eqBlocked.Edges.EquipmentStatus[0].StartDate)
	require.Equal(t, blockEndDate.UTC(), eqBlocked.Edges.EquipmentStatus[0].EndDate)
	require.NotEqual(t, orToBlock.Edges.CurrentStatus.Status, orBlocked.Edges.CurrentStatus.Status)
	require.NoError(t, tx.Commit())
}

func (s *EquipmentSuite) TestEquipmentRepository_UnblockEquipment() {
	t := s.T()
	ctx := s.ctx
	tx, err := s.client.Tx(ctx)
	require.NoError(t, err)

	eqStatusNotAvailable, err := tx.EquipmentStatusName.
		Query().
		Where(equipmentstatusname.Name(domain.EquipmentStatusNotAvailable)).
		Only(ctx)
	require.NoError(t, err)
	require.NotNil(t, eqStatusNotAvailable)

	eqToUnblock, err := tx.Equipment.
		Query().
		WithCurrentStatus().
		Where(equipment.Title("equipment 5")).
		Only(ctx)
	require.NoError(t, err)
	require.NotNil(t, eqToUnblock)

	eqStatus, err := s.client.EquipmentStatus.
		Create().
		SetEquipments(s.equipments[5]).
		SetEquipmentStatusName(eqStatusNotAvailable).
		SetComment("test equipment status for equipment 5").
		SetStartDate(time.Now()).
		SetEndDate(time.Now().AddDate(0, 0, 1)).
		Save(s.ctx)
	require.NoError(t, err)
	require.NotNil(t, eqStatus)

	ctx = context.WithValue(ctx, middlewares.TxContextKey, tx)
	err = s.repository.UnblockEquipment(ctx, eqToUnblock.ID)
	require.NoError(t, err)

	eqUnblocked, err := tx.Equipment.
		Query().
		WithEquipmentStatus().
		WithCurrentStatus().
		Where(equipment.Title("equipment 5")).
		Only(ctx)
	require.NoError(t, err)
	require.NotNil(t, eqUnblocked)

	require.Empty(t, eqUnblocked.Edges.EquipmentStatus)
	require.NotEqual(t, eqToUnblock.Edges.CurrentStatus.Name, eqUnblocked.Edges.CurrentStatus.Name)
	require.NoError(t, tx.Commit())
}

func (s *EquipmentSuite) TestEquipmentRepository_TaskUnblockExpiredEquipment() {
	t := s.T()
	ctx := s.ctx
	client := s.client

	type blockPeriod struct {
		starts      time.Duration // Relatively to now
		ends        time.Duration // Relatively to now
		mustDeleted bool          // The status built from this struct must be deleted by the UnblockAllExpiredEquipment()
	}
	type testData struct {
		name       string
		periods    []blockPeriod
		mustAvail  bool   // Current equipment must become available after the UnblockAllExpiredEquipment()
		currStatus string // The  current status (eq.EquipmentStatusName) to be set during initialization. Will be set "not available" if empty and to the value if not
	}
	// Use days, because sqlite might store just date (YYYY-MM-DD without time)
	testdata := []testData{
		{"Box", []blockPeriod{{-5 * day, -4 * day, true}}, true, ""},
		{"Syringe", []blockPeriod{{-4 * day, -1 * day, true}, {2 * day, 3 * day, false}}, true, ""},
		{"Cage", []blockPeriod{{-5 * day, -4 * day, true}, {-3 * day, -1 * day, true}}, true, ""},
		{"Collar", []blockPeriod{{-4 * day, 10 * day, false}}, false, ""},                          // This must stay blocked
		{"Belt", []blockPeriod{{1 * day, 20 * day, false}}, true, domain.EquipmentStatusAvailable}, // This was not blocked yet
	}

	_, err := client.Equipment.Delete().Exec(ctx)
	require.NoError(t, err)
	_, err = client.EquipmentStatus.Delete().Exec(ctx)
	require.NoError(t, err)

	esnNotAvail, err := client.EquipmentStatusName.Query().Where(equipmentstatusname.Name(domain.EquipmentStatusNotAvailable)).Only(ctx)
	require.NoError(t, err)
	require.NotNil(t, esnNotAvail)

	var numUnblockedEqExp = 0
	var numDeletedStatusesExp = 0
	for _, test := range testdata {
		var esn *ent.EquipmentStatusName
		if test.currStatus == "" {
			esn = esnNotAvail
		} else {
			esn, err = client.EquipmentStatusName.Query().Where(equipmentstatusname.Name(test.currStatus)).Only(ctx)
			require.NoError(t, err)
		}

		e, err := client.Equipment.Create().SetName(test.name).SetCurrentStatus(esn).Save(ctx)
		require.NoError(t, err)

		for _, period := range test.periods {
			_, err := client.EquipmentStatus.Create().SetEquipmentStatusName(esnNotAvail).
				SetStartDate(time.Now().Add(period.starts)).
				SetEndDate(time.Now().Add(period.ends)).
				SetEquipments(e).
				Save(ctx)
			require.NoError(t, err)

			if period.mustDeleted {
				numDeletedStatusesExp++
			}
		}
		if test.mustAvail {
			numUnblockedEqExp++
		}
	}

	numDeletedStatuses, err := s.repository.UnblockAllExpiredEquipment(ctx, client)
	require.NoError(t, err)
	require.Equal(t, numDeletedStatusesExp, numDeletedStatuses)

	eqAvail, err := client.Equipment.Query().
		Where(equipment.HasCurrentStatusWith(equipmentstatusname.NameEQ(domain.EquipmentStatusAvailable))).
		All(ctx)
	require.NoError(t, err)
	require.Equal(t, numUnblockedEqExp, len(eqAvail))
}

func mapContainsEquipment(eq *ent.Equipment, m map[int]*ent.Equipment) bool {
	for _, v := range m {
		if eq.Name == v.Name && eq.Title == v.Title {
			return true
		}
	}
	return false
}

func (s *EquipmentSuite) TestEquipmentRepository_CreateUpdateAndReload() {
	t := s.T()
	tx, err := s.client.Tx(s.ctx)
	require.NoError(t, err)
	defer tx.Rollback()
	ctx := context.WithValue(s.ctx, middlewares.TxContextKey, tx)

	available := tx.EquipmentStatusName.Query().Where(equipmentstatusname.Name(domain.EquipmentStatusAvailable)).OnlyX(ctx)
	oldKind := tx.PetKind.Query().OnlyX(ctx)
	newKind := tx.PetKind.Create().SetName("New kind").SaveX(ctx)
	receipt := time.Date(2026, time.March, 4, 12, 0, 0, 0, time.Local)
	input := models.Equipment{
		Name: new("Carrier"), Title: new("Small carrier"), Description: new("Foldable"),
		TermsOfUse: "Return clean", Supplier: new("Supplier"), TechnicalIssues: new(false),
		CompensationCost: new(int64(45)), MaximumDays: new(int64(7)), ReceiptDate: new(receipt.Unix()),
		InventoryNumber: new("C-10"), PhotoID: new(tx.Photo.Query().OnlyIDX(ctx)),
		Status: new(int64(available.ID)), Category: new(int64(tx.Category.Query().OnlyIDX(ctx))),
		Subcategory: int64(tx.Subcategory.Query().OnlyIDX(ctx)), PetSize: new(int64(tx.PetSize.Query().OnlyIDX(ctx))),
		PetKinds: []int64{int64(oldKind.ID)},
	}
	created, err := s.repository.CreateEquipment(ctx, input, available)
	require.NoError(t, err)
	require.Equal(t, "C-10", created.InventoryNumber)
	require.Len(t, created.Edges.PetKinds, 1)
	require.Equal(t, oldKind.ID, created.Edges.PetKinds[0].ID)

	input.Title = new("Repaired carrier")
	input.InventoryNumber = new("C-10B")
	input.TechnicalIssues = new(true)
	input.Condition = "Latch needs repair"
	input.PetKinds = []int64{int64(newKind.ID)}
	updated, err := s.repository.UpdateEquipmentByID(ctx, created.ID, &input)
	require.NoError(t, err)
	require.Equal(t, created.ID, updated.ID)
	require.Equal(t, *input.Title, updated.Title)
	require.Equal(t, *input.InventoryNumber, updated.InventoryNumber)
	require.True(t, updated.TechIssue)
	require.Equal(t, input.Condition, updated.Condition)
	require.NoError(t, tx.Commit())

	saved := s.client.Equipment.GetX(s.ctx, created.ID)
	require.Equal(t, "C-10B", saved.InventoryNumber)
	require.Equal(t, "04.03.2026", saved.ReceiptDate)
	require.Equal(t, []int{newKind.ID}, saved.QueryPetKinds().IDsX(s.ctx))
	require.Equal(t, available.ID, saved.QueryCurrentStatus().OnlyIDX(s.ctx))
}

func (s *EquipmentSuite) TestEquipmentRepository_ArchiveClosesOrderOnce() {
	t := s.T()
	tx, err := s.client.Tx(s.ctx)
	require.NoError(t, err)
	defer tx.Rollback()
	ctx := context.WithValue(s.ctx, middlewares.TxContextKey, tx)
	item := s.equipments[2]
	archived := tx.EquipmentStatusName.Create().SetName("archived").SaveX(ctx)
	booked := tx.EquipmentStatusName.Create().SetName(domain.EquipmentStatusBooked).SaveX(ctx)
	closed := tx.OrderStatusName.Create().SetStatus(domain.OrderStatusClosed).SaveX(ctx)
	approved := tx.OrderStatusName.Create().SetStatus(domain.OrderStatusApproved).SaveX(ctx)
	start := time.Now().UTC()
	rental := tx.Order.Create().SetUsers(s.user).AddEquipmentIDs(item.ID).
		SetDescription("Rental").SetQuantity(1).SetCurrentStatus(approved).
		SetRentStart(start).SetRentEnd(start.Add(2 * day)).SaveX(ctx)
	for _, from := range []time.Time{start, start.Add(day)} {
		tx.EquipmentStatus.Create().SetEquipments(item).SetOrder(rental).
			SetEquipmentStatusName(booked).SetStartDate(from).SetEndDate(from.Add(day)).SaveX(ctx)
	}

	require.NoError(t, s.repository.ArchiveEquipment(ctx, item.ID, s.user.ID))
	require.NoError(t, tx.Commit())

	item = s.client.Equipment.GetX(s.ctx, item.ID)
	require.Equal(t, archived.ID, item.QueryCurrentStatus().OnlyIDX(s.ctx))
	statuses := item.QueryEquipmentStatus().AllX(s.ctx)
	require.Len(t, statuses, 2)
	for _, status := range statuses {
		require.Equal(t, archived.ID, status.QueryEquipmentStatusName().OnlyIDX(s.ctx))
	}
	order := s.client.Order.GetX(s.ctx, rental.ID)
	require.Equal(t, closed.ID, order.QueryCurrentStatus().OnlyIDX(s.ctx))
	event := order.QueryOrderStatus().OnlyX(s.ctx)
	require.Equal(t, closed.ID, event.QueryOrderStatusName().OnlyIDX(s.ctx))
	require.Equal(t, s.user.ID, event.QueryUsers().OnlyIDX(s.ctx))
	other := s.client.Equipment.GetX(s.ctx, s.equipments[3].ID)
	require.Equal(t, domain.EquipmentStatusAvailable, other.QueryCurrentStatus().OnlyX(s.ctx).Name)
}

func (s *EquipmentSuite) TestEquipmentRepository_ArchiveWithoutOrders() {
	t := s.T()
	tx, err := s.client.Tx(s.ctx)
	require.NoError(t, err)
	defer tx.Rollback()
	ctx := context.WithValue(s.ctx, middlewares.TxContextKey, tx)
	archived := tx.EquipmentStatusName.Create().SetName("archived").SaveX(ctx)
	tx.OrderStatusName.Create().SetStatus(domain.OrderStatusClosed).SaveX(ctx)
	id := s.equipments[2].ID
	require.NoError(t, s.repository.ArchiveEquipment(ctx, id, s.user.ID))
	item, err := s.repository.EquipmentByID(ctx, id)
	require.NoError(t, err)
	require.Equal(t, archived.ID, item.Edges.CurrentStatus.ID)
	require.Zero(t, tx.OrderStatus.Query().CountX(ctx))
	require.True(t, ent.IsNotFound(s.repository.ArchiveEquipment(ctx, -1, s.user.ID)))
}

func (s *EquipmentSuite) TestEquipmentRepository_ExpiredBlocksAreHiddenBeforeCleanup() {
	t := s.T()
	tx, err := s.client.Tx(s.ctx)
	require.NoError(t, err)
	defer tx.Rollback()
	ctx := context.WithValue(s.ctx, middlewares.TxContextKey, tx)
	item := s.equipments[5]
	blocked := tx.EquipmentStatusName.Query().Where(equipmentstatusname.Name(domain.EquipmentStatusNotAvailable)).OnlyX(ctx)
	now := time.Now().UTC()
	tx.EquipmentStatus.Create().SetEquipments(item).SetEquipmentStatusName(blocked).
		SetStartDate(now.Add(-2 * time.Hour)).SetEndDate(now.Add(-time.Hour)).SaveX(ctx)
	active := tx.EquipmentStatus.Create().SetEquipments(item).SetEquipmentStatusName(blocked).
		SetStartDate(now.Add(-time.Minute)).SetEndDate(now.Add(time.Hour)).SaveX(ctx)
	got, err := s.repository.EquipmentByID(ctx, item.ID)
	require.NoError(t, err)
	require.Len(t, got.Edges.EquipmentStatus, 1)
	require.Equal(t, active.ID, got.Edges.EquipmentStatus[0].ID)
}
