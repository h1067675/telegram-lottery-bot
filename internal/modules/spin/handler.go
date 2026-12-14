package spin

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/google/uuid"
)

type Handler struct {
	service *Service
	log     *slog.Logger
}

func NewHandler(service *Service, log *slog.Logger) *Handler {
	return &Handler{service: service, log: log}
}

type spinRequest struct {
	LotteryID string `json:"lottery_id"`
}

type confirmRequest struct {
	SpinID         int64 `json:"spin_id"`
	LandedSectorID int64 `json:"sector_id"`
}

func (h *Handler) Spin(w http.ResponseWriter, r *http.Request) {
	telegramID := getTelegramIDFromContext(r.Context())
	if telegramID == 0 {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var req spinRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}

	lotteryID, err := uuid.Parse(req.LotteryID)
	if err != nil {
		http.Error(w, "invalid lottery_id", http.StatusBadRequest)
		return
	}

	resp, err := h.service.DoSpin(r.Context(), lotteryID, telegramID)
	if err != nil {
		if errors.Is(err, ErrFulfillmentLimitReached) {
			h.log.Error("fulfillment limit reached", "lottery_id", lotteryID, "user", telegramID)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusTooManyRequests)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"error":         "Лимит активных подарков исчерпан. Крутить можно после исполнения хотя бы одного подарка.",
				"limit_reached": true,
			})
			return
		}
		h.log.Error("spin failed", "error", err, "lottery_id", lotteryID, "user", telegramID)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (h *Handler) Confirm(w http.ResponseWriter, r *http.Request) {
	telegramID := getTelegramIDFromContext(r.Context())
	if telegramID == 0 {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var req confirmRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.log.Error("failed to decode confirm request", "error", err)
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}

	// 🔥 ДОБАВЛЕНО: Жесткий лог, чтобы увидеть, что именно распарсил Go
	h.log.Info("🔥 [BACKEND DEBUG] ПОЛУЧЕН PAYLOAD CONFIRM",
		"spin_id", req.SpinID,
		"landed_sector_id", req.LandedSectorID,
	)

	if err := h.service.ConfirmSpin(r.Context(), req.SpinID, req.LandedSectorID); err != nil {
		h.log.Error("confirm failed", "error", err, "spin_id", req.SpinID)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]bool{"success": true})
}

// --- Контекстные утилиты для передачи telegram_id ---

type contextKey string

const ctxTelegramID contextKey = "telegram_id"

func ContextWithTelegramID(ctx context.Context, telegramID int64) context.Context {
	return context.WithValue(ctx, ctxTelegramID, telegramID)
}

func getTelegramIDFromContext(ctx context.Context) int64 {
	val, _ := ctx.Value(ctxTelegramID).(int64)
	return val
}

// --- Вспомогательный endpoint: получить сектора лотереи для фронта ---

func (h *Handler) GetSectors(w http.ResponseWriter, r *http.Request) {
	telegramID := getTelegramIDFromContext(r.Context())
	if telegramID == 0 {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	lotteryIDStr := r.URL.Query().Get("lottery_id")
	lotteryID, err := uuid.Parse(lotteryIDStr)
	if err != nil {
		http.Error(w, "invalid lottery_id", http.StatusBadRequest)
		return
	}

	sectors, err := h.service.repo.GetSectors(r.Context(), lotteryID)
	if err != nil {
		http.Error(w, "failed to load sectors", http.StatusInternalServerError)
		return
	}

	type sectorDTO struct {
		ID         int64  `json:"id"`
		Position   int    `json:"position"`
		PrizeName  string `json:"prize_name"`
		IsFreeSpin bool   `json:"is_free_spin"`
	}

	var dtos []sectorDTO
	for _, s := range sectors {
		dtos = append(dtos, sectorDTO{
			ID:         s.ID,
			Position:   s.Position,
			PrizeName:  s.PrizeName,
			IsFreeSpin: s.IsFreeSpin,
		})
	}

	// Загружаем информацию о лотерее
	lottery, err := h.service.repo.GetLotteryForSpin(r.Context(), lotteryID, telegramID)
	if err != nil {
		http.Error(w, "failed to load lottery", http.StatusInternalServerError)
		return
	}

	// Получаем оставшиеся попытки
	spinsLeft, err := h.service.repo.GetSpinsLeft(r.Context(), lotteryID)
	if err != nil {
		http.Error(w, "failed to get spins left", http.StatusInternalServerError)
		return
	}

	// Получаем количество активных fulfillment-запросов
	activeFulfillments := 0
	if lottery.MaxWinsPerDay > 0 {
		activeFulfillments, _ = h.service.repo.CountActiveFulfillments(r.Context(), lotteryID)
	}

	// Определяем, можно ли крутить
	canSpin := spinsLeft > 0 && (lottery.MaxWinsPerDay == 0 || activeFulfillments < lottery.MaxWinsPerDay)

	response := map[string]interface{}{
		"sectors":            dtos,
		"spins_left":         spinsLeft,
		"max_wins_per_day":   lottery.MaxWinsPerDay,
		"active_fulfillments": activeFulfillments,
		"can_spin":           canSpin,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// getSpinsLeft — для получения оставшихся попыток
func (h *Handler) GetSpinsLeft(w http.ResponseWriter, r *http.Request) {
	telegramID := getTelegramIDFromContext(r.Context())
	if telegramID == 0 {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	lotteryIDStr := r.URL.Query().Get("lottery_id")
	lotteryID, err := uuid.Parse(lotteryIDStr)
	if err != nil {
		http.Error(w, "invalid lottery_id", http.StatusBadRequest)
		return
	}

	left, err := h.service.repo.GetSpinsLeft(r.Context(), lotteryID)
	if err != nil {
		http.Error(w, "failed", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]int{"spins_left": left})
}

// strconv для совместимости (используется в других местах)
var _ = strconv.Itoa
