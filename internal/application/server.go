package application

//go:generate go tool oapi-codegen -config ../../oapi-codegen-config.yaml ../../api/openapi/v1/crudl_api.yaml

import (
	"fmt"
	"service/internal/infrastructure"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// MyServer реализует интерфейс ServerInterface.
type MyServer struct {
	repo *infrastructure.Repository
}

func NewMyServer(repo *infrastructure.Repository) *MyServer {
	return &MyServer{repo: repo}
}

// parseMonthYear преобразует строку "MM-YYYY" в time.Time (1 число месяца).
func parseMonthYear(s string) (time.Time, error) {
	t, err := time.Parse("01-2006", s)
	if err != nil {
		return time.Time{}, fmt.Errorf("parse date %q: %w", s, err)
	}

	return t, nil
}

// GetSubscriptions – список всех подписок.
func (s *MyServer) GetSubscriptions(c *fiber.Ctx) error {
	items, err := s.repo.List(c.Context())
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	out := make([]Subscription, len(items))
	for _, it := range items {
		out = append(out, Subscription{
			Id:          &it.ID,
			ServiceName: it.ServiceName,
			Price:       it.Price,
			UserId:      it.UserID,
			StartDate:   formatMonthYear(it.StartDate),
			EndDate:     formatMonthYearPtr(it.EndDate),
		})
	}

	return c.JSON(out)
}

// PostSubscriptions – создать подписку.
func (s *MyServer) PostSubscriptions(c *fiber.Ctx) error {
	var req CreateSubscriptionRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	start, err := parseMonthYear(req.StartDate)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	var end *time.Time

	if req.EndDate != nil {
		t, err := parseMonthYear(*req.EndDate)
		if err != nil {
			return fiber.NewError(fiber.StatusBadRequest, err.Error())
		}

		end = &t
	}

	sub := &infrastructure.Subscription{
		ServiceName: req.ServiceName,
		Price:       int32(req.Price),
		UserID:      req.UserId,
		StartDate:   start,
		EndDate:     end,
	}

	res, err := s.repo.Create(c.Context(), sub)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.Status(fiber.StatusCreated).JSON(Subscription{
		Id:          &res.ID,
		ServiceName: res.ServiceName,
		Price:       res.Price,
		UserId:      res.UserID,
		StartDate:   formatMonthYear(res.StartDate),
		EndDate:     formatMonthYearPtr(res.EndDate),
	})
}

// GetSubscriptionsId – получить по id.
func (s *MyServer) GetSubscriptionsId(c *fiber.Ctx, id int) error {
	sub, err := s.repo.Get(c.Context(), id)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	if sub == nil {
		return fiber.NewError(fiber.StatusNotFound, "not found")
	}

	return c.JSON(Subscription{
		Id:          &sub.ID,
		ServiceName: sub.ServiceName,
		Price:       sub.Price,
		UserId:      sub.UserID,
		StartDate:   formatMonthYear(sub.StartDate),
		EndDate:     formatMonthYearPtr(sub.EndDate),
	})
}

// PutSubscriptionsId – обновить.
func (s *MyServer) PutSubscriptionsId(c *fiber.Ctx, id int) error {
	var req UpdateSubscriptionRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	var upd infrastructure.Subscription
	if req.ServiceName != nil {
		upd.ServiceName = *req.ServiceName
	}

	if req.Price != nil {
		upd.Price = int32(*req.Price)
	}

	if req.StartDate != nil {
		t, err := parseMonthYear(*req.StartDate)
		if err != nil {
			return fiber.NewError(fiber.StatusBadRequest, err.Error())
		}

		upd.StartDate = t
	}

	if req.EndDate != nil {
		t, err := parseMonthYear(*req.EndDate)
		if err != nil {
			return fiber.NewError(fiber.StatusBadRequest, err.Error())
		}

		upd.EndDate = &t
	}

	sub, err := s.repo.Update(c.Context(), id, upd)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	if sub == nil {
		return fiber.NewError(fiber.StatusNotFound, "not found")
	}

	return c.JSON(Subscription{
		Id:          &sub.ID,
		ServiceName: sub.ServiceName,
		Price:       sub.Price,
		UserId:      sub.UserID,
		StartDate:   formatMonthYear(sub.StartDate),
		EndDate:     formatMonthYearPtr(sub.EndDate),
	})
}

// DeleteSubscriptionsId – удалить.
func (s *MyServer) DeleteSubscriptionsId(c *fiber.Ctx, id int) error {
	ok, err := s.repo.Delete(c.Context(), id)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	if !ok {
		return fiber.NewError(fiber.StatusNotFound, "not found")
	}

	return c.SendStatus(fiber.StatusNoContent)
}

// PostSubscriptionsSummary – агрегировать.
func (s *MyServer) PostSubscriptionsSummary(c *fiber.Ctx) error {
	var req SummaryRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	from, err := parseMonthYear(req.From)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	to, err := parseMonthYear(req.To)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	var uid *uuid.UUID
	if req.UserId != nil {
		uid = req.UserId
	}

	total, err := s.repo.Summary(c.Context(), from, to, uid, req.ServiceName)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(SummaryResponse{TotalCost: &total})
}
