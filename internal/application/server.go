package application

//go:generate go tool oapi-codegen -config ../../oapi-codegen-config.yaml ../../api/openapi/v1/crudl_api.yaml

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/z0tedd/Subscription_service/internal/domain"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type SubscriptionRepository interface {
	Create(ctx context.Context, s *domain.Subscription) (*domain.Subscription, error)
	Read(ctx context.Context, id int) (*domain.Subscription, error)
	Update(ctx context.Context, id int, upd *domain.Subscription) (*domain.Subscription, error)
	Delete(ctx context.Context, id int) (bool, error)
	List(ctx context.Context) ([]domain.Subscription, error)
	Summary(ctx context.Context, from, to time.Time, userID *uuid.UUID, serviceName *string) (int64, error)
}

// SubscriptionServer реализует интерфейс ServerInterface.
type SubscriptionServer struct {
	repo   SubscriptionRepository
	logger *slog.Logger
}

func NewSubscriptionServer(repo SubscriptionRepository, logger *slog.Logger) *SubscriptionServer {
	return &SubscriptionServer{repo: repo, logger: logger}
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
func (s *SubscriptionServer) GetSubscriptions(c *fiber.Ctx) error {
	items, err := s.repo.List(c.Context())
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	out := make([]Subscription, 0, len(items))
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
func (s *SubscriptionServer) PostSubscriptions(c *fiber.Ctx) error {
	var req CreateSubscriptionRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	start, err := parseMonthYear(req.StartDate)
	if err != nil {
		s.logger.Error("failed to parse date in post", slog.Any("error-msg", err.Error()))
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	var end *time.Time

	if req.EndDate != nil {
		t, err := parseMonthYear(*req.EndDate)
		if err != nil {
			s.logger.Error("failed to parse date in post", slog.Any("error-msg", err.Error()))
			return fiber.NewError(fiber.StatusBadRequest, err.Error())
		}

		end = &t
		if end.Before(start) {
			s.logger.Error("end date is before start date", slog.Any("start-date", start), slog.Any("end-date", end))
			return fiber.NewError(fiber.StatusBadRequest, "end_date is before start_date")
		}
	}

	sub := &domain.Subscription{
		ServiceName: req.ServiceName,
		Price:       req.Price,
		UserID:      req.UserId,
		StartDate:   start,
		EndDate:     end,
	}

	res, err := s.repo.Create(c.Context(), sub)
	if err != nil {
		s.logger.Error("repository isn't responding", slog.Any("error-msg", err.Error()))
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
// //nolint:staticcheck,revive//Должен удолетворять интерфейсу из server.gen.go.
func (s *SubscriptionServer) GetSubscriptionsId(c *fiber.Ctx, id int) error {
	sub, err := s.repo.Read(c.Context(), id)
	if err != nil {
		s.logger.Error("repository isn't responding", slog.Any("error-msg", err.Error()))
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	if sub == nil {
		s.logger.Error("Sub is not found", slog.Any("sub-id", id))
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
//

func (s *SubscriptionServer) PutSubscriptionsId(c *fiber.Ctx, id int) error { //nolint
	var req UpdateSubscriptionRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	var upd domain.Subscription
	if req.ServiceName != nil {
		upd.ServiceName = *req.ServiceName
	}

	if req.Price != nil {
		upd.Price = *req.Price
	}

	if req.StartDate != nil {
		t, err := parseMonthYear(*req.StartDate)
		if err != nil {
			s.logger.Error("failed to parse date in post", slog.Any("error-msg", err.Error()), slog.Any("start_date", req.StartDate))
			return fiber.NewError(fiber.StatusBadRequest, err.Error())
		}

		upd.StartDate = t
	}

	if req.EndDate != nil {
		t, err := parseMonthYear(*req.EndDate)
		if err != nil {
			s.logger.Error("failed to parse date in post", slog.Any("error-msg", err.Error()), slog.Any("end_date", req.EndDate))
			return fiber.NewError(fiber.StatusBadRequest, err.Error())
		}

		upd.EndDate = &t
		if upd.EndDate.Before(upd.StartDate) {
			return fiber.NewError(fiber.StatusBadRequest, "end_date is before start_date")
		}
	}

	sub, err := s.repo.Update(c.Context(), id, &upd)
	if err != nil {
		s.logger.Error("repository isn't responding", slog.Any("error-msg", err.Error()))
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	if sub == nil {
		s.logger.Error("sub isn't found when updating", slog.Any("sub-id", id))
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
// //nolint:ST1003,revive//Должен удолетворять интерфейсу из server.gen.go.
func (s *SubscriptionServer) DeleteSubscriptionsId(c *fiber.Ctx, id int) error {
	ok, err := s.repo.Delete(c.Context(), id)
	if err != nil {
		s.logger.Error("repository isn't responding", slog.Any("error-msg", err.Error()))
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	if !ok {
		s.logger.Error("sub isn't found when deleting", slog.Any("sub-id", id))
		return fiber.NewError(fiber.StatusNotFound, "not found")
	}

	return c.SendStatus(fiber.StatusNoContent)
}

// PostSubscriptionsSummary – агрегировать.
func (s *SubscriptionServer) PostSubscriptionsSummary(c *fiber.Ctx) error {
	var req SummaryRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	from, err := parseMonthYear(req.From)
	if err != nil {
		s.logger.Error("failed to parse date in summary request", slog.Any("error-msg", err.Error()), slog.Any("from_date", req.From))
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	to, err := parseMonthYear(req.To)
	if err != nil {
		s.logger.Error("failed to parse date in summary request", slog.Any("error-msg", err.Error()), slog.Any("to_date", req.To))
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	var uid *uuid.UUID
	if req.UserId != nil {
		uid = req.UserId
	}

	total, err := s.repo.Summary(c.Context(), from, to, uid, req.ServiceName)
	if err != nil {
		s.logger.Error("repository isn't responding", slog.Any("error-msg", err.Error()))
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(SummaryResponse{TotalCost: &total})
}
