package mastermaterials

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	defaultPerPage = 25
	maxPerPage     = 100
)

const (
	defaultCurrency   = "IDR"
	defaultPriceBasis = "estimate"
)

var (
	ErrMaterialNotFound   = errors.New("master material not found")
	ErrMaterialCodeExists = errors.New("master material code already exists")
	ErrInvalidCriticality = errors.New("invalid material criticality")
)

type ListInput struct {
	Search           string
	Category         string
	Subcategory      string
	Active           string
	Page             int
	PerPage          int
	searchTerms      []string
	aliasSearchTerms []string
}

type CreateMaterialInput struct {
	MaterialCode            string  `json:"material_code" validate:"required,max=50"`
	Category                string  `json:"category" validate:"required,max=120"`
	Subcategory             string  `json:"subcategory,omitempty" validate:"omitempty,max=120"`
	MaterialName            string  `json:"material_name" validate:"required,max=200"`
	Specification           string  `json:"specification,omitempty" validate:"omitempty,max=1000"`
	Unit                    string  `json:"unit" validate:"required,max=50"`
	ReferencePrice          float64 `json:"reference_price,omitempty" validate:"omitempty,gte=0,lte=999999999999.99"`
	Currency                string  `json:"currency,omitempty" validate:"omitempty,len=3"`
	PriceBasis              string  `json:"price_basis,omitempty" validate:"omitempty,oneof=estimate last_purchase vendor_catalog budgetary_quote contract"`
	DefaultProcurementRoute string  `json:"default_procurement_route,omitempty" validate:"omitempty,max=50"`
	LeadTimeDays            int32   `json:"lead_time_days,omitempty" validate:"omitempty,gte=0,lte=365"`
	Criticality             string  `json:"criticality,omitempty" validate:"omitempty,oneof=low normal high critical"`
	IsActive                *bool   `json:"is_active,omitempty"`
	Notes                   string  `json:"notes,omitempty" validate:"omitempty,max=2000"`
}

type UpdateMaterialInput struct {
	Category                string  `json:"category" validate:"required,max=120"`
	Subcategory             string  `json:"subcategory,omitempty" validate:"omitempty,max=120"`
	MaterialName            string  `json:"material_name" validate:"required,max=200"`
	Specification           string  `json:"specification,omitempty" validate:"omitempty,max=1000"`
	Unit                    string  `json:"unit" validate:"required,max=50"`
	ReferencePrice          float64 `json:"reference_price,omitempty" validate:"omitempty,gte=0,lte=999999999999.99"`
	Currency                string  `json:"currency,omitempty" validate:"omitempty,len=3"`
	PriceBasis              string  `json:"price_basis,omitempty" validate:"omitempty,oneof=estimate last_purchase vendor_catalog budgetary_quote contract"`
	DefaultProcurementRoute string  `json:"default_procurement_route,omitempty" validate:"omitempty,max=50"`
	LeadTimeDays            int32   `json:"lead_time_days,omitempty" validate:"omitempty,gte=0,lte=365"`
	Criticality             string  `json:"criticality,omitempty" validate:"omitempty,oneof=low normal high critical"`
	IsActive                bool    `json:"is_active"`
	Notes                   string  `json:"notes,omitempty" validate:"omitempty,max=2000"`
}

type MaterialResponse struct {
	ID                      uuid.UUID  `json:"id"`
	MaterialCode            string     `json:"material_code"`
	Category                string     `json:"category"`
	Subcategory             string     `json:"subcategory"`
	MaterialName            string     `json:"material_name"`
	Specification           string     `json:"specification"`
	Unit                    string     `json:"unit"`
	ReferencePrice          float64    `json:"reference_price"`
	Currency                string     `json:"currency"`
	PriceBasis              string     `json:"price_basis"`
	PriceUpdatedAt          *time.Time `json:"price_updated_at,omitempty"`
	DefaultProcurementRoute string     `json:"default_procurement_route"`
	LeadTimeDays            int32      `json:"lead_time_days"`
	Criticality             string     `json:"criticality"`
	IsActive                bool       `json:"is_active"`
	Notes                   string     `json:"notes"`
	CreatedAt               time.Time  `json:"created_at"`
	UpdatedAt               time.Time  `json:"updated_at"`
}

type CategoryCount struct {
	Category string `json:"category"`
	Count    int64  `json:"count"`
}

type StatsResponse struct {
	Total        int64           `json:"total"`
	Active       int64           `json:"active"`
	Inactive     int64           `json:"inactive"`
	Priced       int64           `json:"priced"`
	MissingPrice int64           `json:"missing_price"`
	Categories   []CategoryCount `json:"categories"`
}

type Service interface {
	ListMaterials(ctx context.Context, input ListInput) ([]MaterialResponse, int64, int, int, error)
	CreateMaterial(ctx context.Context, input CreateMaterialInput) (*MaterialResponse, error)
	UpdateMaterial(ctx context.Context, id uuid.UUID, input UpdateMaterialInput) (*MaterialResponse, error)
	GetStats(ctx context.Context) (*StatsResponse, error)
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) ListMaterials(ctx context.Context, input ListInput) ([]MaterialResponse, int64, int, int, error) {
	normalized := normalizeListInput(input)
	records, total, err := s.repo.ListMaterials(ctx, normalized)
	if err != nil {
		return nil, 0, 0, 0, fmt.Errorf("listing master materials: %w", err)
	}

	responses := make([]MaterialResponse, 0, len(records))
	for _, record := range records {
		responses = append(responses, toMaterialResponse(record))
	}

	return responses, total, normalized.Page, normalized.PerPage, nil
}

func (s *service) CreateMaterial(ctx context.Context, input CreateMaterialInput) (*MaterialResponse, error) {
	record, err := s.repo.CreateMaterial(ctx, createParams{
		MaterialCode:            strings.ToUpper(strings.TrimSpace(input.MaterialCode)),
		Category:                strings.TrimSpace(input.Category),
		Subcategory:             strings.TrimSpace(input.Subcategory),
		MaterialName:            strings.TrimSpace(input.MaterialName),
		Specification:           strings.TrimSpace(input.Specification),
		Unit:                    strings.TrimSpace(input.Unit),
		ReferencePrice:          input.ReferencePrice,
		Currency:                normalizeCurrency(input.Currency),
		PriceBasis:              normalizePriceBasis(input.PriceBasis),
		DefaultProcurementRoute: normalizeRoute(input.DefaultProcurementRoute),
		LeadTimeDays:            normalizeLeadTime(input.LeadTimeDays),
		Criticality:             normalizeCriticality(input.Criticality),
		IsActive:                normalizeActive(input.IsActive),
		Notes:                   strings.TrimSpace(input.Notes),
	})
	if err != nil {
		return nil, err
	}

	response := toMaterialResponse(record)
	return &response, nil
}

func (s *service) UpdateMaterial(ctx context.Context, id uuid.UUID, input UpdateMaterialInput) (*MaterialResponse, error) {
	record, err := s.repo.UpdateMaterial(ctx, id, updateParams{
		Category:                strings.TrimSpace(input.Category),
		Subcategory:             strings.TrimSpace(input.Subcategory),
		MaterialName:            strings.TrimSpace(input.MaterialName),
		Specification:           strings.TrimSpace(input.Specification),
		Unit:                    strings.TrimSpace(input.Unit),
		ReferencePrice:          input.ReferencePrice,
		Currency:                normalizeCurrency(input.Currency),
		PriceBasis:              normalizePriceBasis(input.PriceBasis),
		DefaultProcurementRoute: normalizeRoute(input.DefaultProcurementRoute),
		LeadTimeDays:            normalizeLeadTime(input.LeadTimeDays),
		Criticality:             normalizeCriticality(input.Criticality),
		IsActive:                input.IsActive,
		Notes:                   strings.TrimSpace(input.Notes),
	})
	if err != nil {
		return nil, err
	}

	response := toMaterialResponse(record)
	return &response, nil
}

func (s *service) GetStats(ctx context.Context) (*StatsResponse, error) {
	stats, err := s.repo.GetStats(ctx)
	if err != nil {
		return nil, fmt.Errorf("getting master material stats: %w", err)
	}
	return stats, nil
}

func normalizeListInput(input ListInput) ListInput {
	page := input.Page
	if page < 1 {
		page = 1
	}

	perPage := input.PerPage
	if perPage < 1 {
		perPage = defaultPerPage
	}
	if perPage > maxPerPage {
		perPage = maxPerPage
	}

	searchTerms := normalizeSearchTerms(input.Search)

	return ListInput{
		Search:           strings.TrimSpace(input.Search),
		Category:         strings.TrimSpace(input.Category),
		Subcategory:      strings.TrimSpace(input.Subcategory),
		Active:           strings.TrimSpace(input.Active),
		Page:             page,
		PerPage:          perPage,
		searchTerms:      searchTerms.broad,
		aliasSearchTerms: searchTerms.aliases,
	}
}

var materialSearchAliases = map[string][]string{
	"atap":    {"roof", "roofing"},
	"baja":    {"steel"},
	"bata":    {"brick"},
	"besi":    {"rebar", "steel", "reinforcement"},
	"beton":   {"concrete"},
	"cat":     {"paint"},
	"genset":  {"generator"},
	"jendela": {"window"},
	"kabel":   {"cable"},
	"kaca":    {"glass"},
	"keramik": {"tile"},
	"lampu":   {"lamp", "light", "lighting"},
	"pasir":   {"sand", "fine aggregate"},
	"pintu":   {"door"},
	"pipa":    {"pipe"},
	"plafon":  {"ceiling"},
	"pompa":   {"pump"},
	"semen":   {"cement", "cementitious"},
}

type materialSearchTerms struct {
	broad   []string
	aliases []string
}

func normalizeSearchTerms(search string) materialSearchTerms {
	trimmed := strings.ToLower(strings.TrimSpace(search))
	if trimmed == "" {
		return materialSearchTerms{
			broad:   []string{},
			aliases: []string{},
		}
	}

	broadTerms := make([]string, 0, 1)
	aliasTerms := make([]string, 0, 4)
	seenBroadTerms := make(map[string]struct{})
	seenAliasTerms := make(map[string]struct{})
	addTerm := func(terms *[]string, seen map[string]struct{}, term string) {
		normalized := strings.TrimSpace(term)
		if normalized == "" {
			return
		}
		if _, exists := seen[normalized]; exists {
			return
		}
		seen[normalized] = struct{}{}
		*terms = append(*terms, normalized)
	}

	addTerm(&broadTerms, seenBroadTerms, trimmed)
	for _, word := range strings.Fields(trimmed) {
		aliases, exists := materialSearchAliases[word]
		if !exists {
			continue
		}

		for _, alias := range aliases {
			addTerm(&aliasTerms, seenAliasTerms, alias)
		}
	}

	return materialSearchTerms{
		broad:   broadTerms,
		aliases: aliasTerms,
	}
}

func normalizeRoute(value string) string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return "competitive_rfq"
	}
	return trimmed
}

func normalizeCurrency(value string) string {
	trimmed := strings.ToUpper(strings.TrimSpace(value))
	if trimmed == "" {
		return defaultCurrency
	}
	return trimmed
}

func normalizePriceBasis(value string) string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return defaultPriceBasis
	}
	return trimmed
}

func normalizeLeadTime(value int32) int32 {
	if value < 0 {
		return 0
	}
	if value == 0 {
		return 14
	}
	return value
}

func normalizeCriticality(value string) string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return "normal"
	}
	return trimmed
}

func normalizeActive(value *bool) bool {
	if value == nil {
		return true
	}
	return *value
}

func toMaterialResponse(record materialRecord) MaterialResponse {
	return MaterialResponse{
		ID:                      record.ID,
		MaterialCode:            record.MaterialCode,
		Category:                record.Category,
		Subcategory:             record.Subcategory,
		MaterialName:            record.MaterialName,
		Specification:           record.Specification,
		Unit:                    record.Unit,
		ReferencePrice:          record.ReferencePrice,
		Currency:                record.Currency,
		PriceBasis:              record.PriceBasis,
		PriceUpdatedAt:          record.PriceUpdatedAt,
		DefaultProcurementRoute: record.DefaultProcurementRoute,
		LeadTimeDays:            record.LeadTimeDays,
		Criticality:             record.Criticality,
		IsActive:                record.IsActive,
		Notes:                   record.Notes,
		CreatedAt:               record.CreatedAt,
		UpdatedAt:               record.UpdatedAt,
	}
}
