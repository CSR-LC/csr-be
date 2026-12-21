package repositories

import (
	"context"
	"database/sql/driver"
	"errors"
	"fmt"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/go-openapi/strfmt"

	"github.com/CSR-LC/csr-be/internal/generated/ent"
	"github.com/CSR-LC/csr-be/internal/generated/ent/equipment"
	"github.com/CSR-LC/csr-be/internal/generated/ent/order"
	"github.com/CSR-LC/csr-be/internal/generated/ent/orderstatus"
	"github.com/CSR-LC/csr-be/internal/generated/ent/orderstatusname"
	"github.com/CSR-LC/csr-be/internal/generated/ent/user"
	"github.com/CSR-LC/csr-be/internal/generated/swagger/models"
	"github.com/CSR-LC/csr-be/internal/middlewares"
	"github.com/CSR-LC/csr-be/internal/utils"
	"github.com/CSR-LC/csr-be/pkg/domain"
)

type OrderValidationError struct {
	Err error
}

func (r OrderValidationError) Error() string {
	return r.Err.Error()
}

var ErrOrderNotFound = errors.New("order not found")

var fieldsToOrderOrders = []string{
	order.FieldID,
	order.FieldRentStart,
}

type orderRepository struct {
}

func NewOrderRepository() domain.OrderRepository {
	return &orderRepository{}
}

// Order and equipment timestamps drop offsets, so writes and query bounds must use UTC.
// Verify stored dates against original bookings before migrating to timestamptz (#141).
func getDates(start *strfmt.DateTime, end *strfmt.DateTime, maxSeconds int) (*time.Time, *time.Time, error) {
	rentStart := time.Time(*start).UTC()
	rentEnd := time.Time(*end).UTC()

	if int(rentEnd.Sub(rentStart).Seconds()) > maxSeconds {
		// This kind of validation cannot be performed on handler's layer
		return nil, nil, OrderValidationError{Err: errors.New("too big reservation period")}
	}

	return &rentStart, &rentEnd, nil
}

func getDatesV2(start, end *int64, maxSeconds int) (*time.Time, *time.Time, error) {
	if start == nil || end == nil {
		return nil, nil, OrderValidationError{Err: errors.New("start or end is nil")}
	}
	rentStart := time.Unix(0, *start).UTC()
	rentEnd := time.Unix(0, *end).UTC()
	if int(rentEnd.Sub(rentStart).Seconds()) > maxSeconds {
		return nil, nil, OrderValidationError{Err: errors.New("too big reservation period")}
	}
	return &rentStart, &rentEnd, nil
}

func getQuantity(quantity int, maxQuantity int) (*int, error) {
	if quantity > maxQuantity {
		// This kind of validation cannot be performed on handler's layer
		return nil, OrderValidationError{Err: fmt.Errorf("quantity limit exceeded: %d allowed", maxQuantity)}
	}

	return &quantity, nil
}

// List retrieves a list of orders from the order repository based on the provided criteria.
// It takes an optional ownerId to filter orders by owner and a domain.OrderFilter for
// additional filtering options. If ownerId is `nil` it retrievesall  orders for all users.
func (r *orderRepository) List(ctx context.Context, ownerId *int, filter domain.OrderFilter) ([]*ent.Order, error) {
	if !utils.IsValueInList(filter.OrderColumn, fieldsToOrderOrders) {
		return nil, errors.New("wrong column to order by")
	}
	orderFunc, err := utils.GetOrderFunc(filter.OrderBy, filter.OrderColumn)
	if err != nil {
		return nil, err
	}
	tx, err := middlewares.TxFromContext(ctx)
	if err != nil {
		return nil, err
	}
	query := tx.Order.Query().
		Order(orderFunc).Limit(filter.Limit).Offset(filter.Offset)

	if ownerId != nil {
		query = query.Where(order.HasUsersWith(user.ID(*ownerId)))
	}

	query = r.applyListFilters(query, filter)

	items, err := query.WithUsers().WithOrderStatus().WithEquipments().WithCurrentStatus().All(ctx)
	if err != nil {
		return nil, err
	}

	return items, err
}

func (r *orderRepository) OrdersTotal(ctx context.Context, ownerId *int, filter domain.OrderFilter) (int, error) {
	tx, err := middlewares.TxFromContext(ctx)
	if err != nil {
		return 0, err
	}
	query := tx.Order.Query()
	if ownerId != nil {
		query = query.Where(order.HasUsersWith(user.ID(*ownerId)))
	}
	query = r.applyListFilters(query, filter)
	return query.Count(ctx)
}

func (r *orderRepository) Create(ctx context.Context, data *models.OrderCreateRequest, ownerId int, equipmentIDs []int) (*ent.Order, error) {
	tx, err := middlewares.TxFromContext(ctx)
	if err != nil {
		return nil, err
	}
	if len(equipmentIDs) == 0 {
		return nil, errors.New("no equipments for order")
	}
	equipments := make([]*ent.Equipment, len(equipmentIDs))
	for i, eqID := range equipmentIDs {
		eq, err := tx.Equipment.Query().Where(equipment.ID(eqID)).
			WithCategory().WithCurrentStatus().WithPetKinds().WithPetSize().WithPhoto().Only(ctx)
		if err != nil {
			return nil, err
		}
		equipments[i] = eq
	}

	category, err := equipments[0].QueryCategory().First(ctx)
	if err != nil {
		return nil, err
	}

	rentStart, rentEnd, err := getDatesV2(data.RentStart, data.RentEnd, int(category.MaxReservationTime))
	if err != nil {
		return nil, err
	}

	owner, err := tx.User.Get(ctx, ownerId)
	if err != nil {
		return nil, err
	}

	ordersWithApprovedStatus, err := tx.Order.Query().
		Where(order.HasOrderStatusWith(orderstatus.
			HasOrderStatusNameWith(orderstatusname.StatusEQ(domain.OrderStatusApproved)))).
		Where(order.HasUsersWith(user.ID(ownerId))).
		Count(ctx)
	if err != nil {
		return nil, err
	}

	var isFirst bool

	if ordersWithApprovedStatus == 0 {
		isFirst = true
	}

	statusName, err := tx.OrderStatusName.Query().Where(orderstatusname.StatusEQ(domain.OrderStatusInReview)).Only(ctx)
	if err != nil {
		return nil, err
	}

	createdOrder, err := tx.Order.
		Create().
		SetDescription(data.Description).
		SetQuantity(1).
		SetRentStart(*rentStart).
		SetRentEnd(*rentEnd).
		SetUsers(owner).
		SetUsersID(owner.ID).
		SetIsFirst(isFirst).
		SetCurrentStatus(statusName).
		AddEquipments(equipments...).
		AddEquipmentIDs(equipmentIDs...).
		Save(ctx)
	if err != nil {
		return nil, err
	}

	_, err = tx.OrderStatus.Create().
		SetComment("Order created").
		SetCurrentDate(time.Now()).
		SetOrder(createdOrder).
		SetOrderStatusName(statusName).
		SetUsers(owner).
		SetUsersID(owner.ID).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	newOrder, err := tx.Order.Query().Where(order.IDEQ(createdOrder.ID)). // get order with relations
										WithUsers().WithOrderStatus().WithCurrentStatus().Only(ctx)
	if err != nil {
		return nil, err
	}
	newOrder, err = r.getFullOrder(ctx, newOrder)
	if err != nil {
		return nil, err
	}
	return newOrder, nil
}

func (r *orderRepository) Update(ctx context.Context, id int, data *models.OrderUpdateRequest, userId int) (*ent.Order, error) {
	tx, err := middlewares.TxFromContext(ctx)
	if err != nil {
		return nil, err
	}
	foundOrder, err := tx.Order.Get(ctx, id)
	if err != nil {
		return nil, err
	}

	owner, err := foundOrder.QueryUsers().First(ctx)
	if err != nil {
		return nil, err
	}

	if owner.ID != userId {
		return nil, OrderValidationError{Err: errors.New("permission denied")}
	}

	equipment, err := foundOrder.QueryEquipments().First(ctx)
	if err != nil {
		return nil, err
	}

	category, err := equipment.QueryCategory().First(ctx)
	if err != nil {
		return nil, err
	}

	rentStart, rentEnd, err := getDates(data.RentStart, data.RentEnd, int(category.MaxReservationTime))
	if err != nil {
		return nil, err
	}

	quantity, err := getQuantity(int(*data.Quantity), int(category.MaxReservationUnits))
	if err != nil {
		return nil, err
	}

	createdOrder, err := tx.Order.UpdateOne(foundOrder).
		SetRentStart(*rentStart).
		SetRentEnd(*rentEnd).
		SetDescription(*data.Description).
		SetQuantity(*quantity).
		Save(ctx)
	if err != nil {
		return nil, err
	}

	returnOrder, err := tx.Order.Query().Where(order.IDEQ(createdOrder.ID)). // get order with relations
											WithUsers().WithOrderStatus().WithCurrentStatus().Only(ctx)
	if err != nil {
		return nil, err
	}

	return r.getFullOrder(ctx, returnOrder)
}

func (r *orderRepository) applyListFilters(q *ent.OrderQuery, filter domain.OrderFilter) *ent.OrderQuery {
	if filter.Status != nil && *filter.Status != domain.OrderStatusAll {
		statuses, isAggregated := domain.OrderStatusAggregation[*filter.Status]
		if !isAggregated {
			statuses = []string{*filter.Status}
		}
		statusValues := make([]driver.Value, len(statuses))
		for i, s := range statuses {
			statusValues[i] = s
		}
		q = q.Where(order.HasCurrentStatusWith(func(s *sql.Selector) {
			s.Where(sql.InValues(s.C(orderstatusname.FieldStatus), statusValues...))
		}))
	}
	if filter.EquipmentID != nil {
		q = q.Where(order.HasEquipmentsWith(equipment.ID(*filter.EquipmentID)))
	}
	return q
}
func (r *orderRepository) getFullOrder(ctx context.Context, order *ent.Order) (*ent.Order, error) {
	for i, orderStatus := range order.Edges.OrderStatus { // get order status relations
		statusName, err := orderStatus.QueryOrderStatusName().Only(ctx)
		if err != nil {
			return nil, err
		}
		order.Edges.OrderStatus[i].Edges.OrderStatusName = statusName
		statusUser, err := orderStatus.QueryUsers().Only(ctx)
		if err != nil {
			return nil, err
		}
		order.Edges.OrderStatus[i].Edges.Users = statusUser
	}
	eq, err := order.QueryEquipments().
		WithCategory().WithSubcategory().WithCurrentStatus().
		WithPhoto().WithPetSize().WithPetKinds().
		All(ctx)
	if err != nil {
		return nil, err
	}
	order.Edges.Equipments = eq

	return order, nil
}

func (r *orderRepository) Get(ctx context.Context, id int) (*ent.Order, error) {
	tx, err := middlewares.TxFromContext(ctx)
	if err != nil {
		return nil, err
	}
	order, err := tx.Order.
		Query().
		Where(order.IDEQ(id)).
		WithUsers().
		WithCurrentStatus().
		Only(ctx)
	if err != nil {
		return nil, err
	}

	return r.getFullOrder(ctx, order)
}

func (r *orderRepository) Delete(ctx context.Context, id int) error {
	tx, err := middlewares.TxFromContext(ctx)
	if err != nil {
		return err
	}
	count, err := tx.Order.Delete().Where(order.IDEQ(id)).Exec(ctx)
	if err != nil {
		return err
	}
	if count == 0 {
		return ErrOrderNotFound
	}
	return nil
}
