package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/proptech-gis/core-api/internal/model"
)

var (
	ErrNotFound          = errors.New("not found")
	ErrInvalidTransition = errors.New("invalid status transition")
)

type CreateListingParams struct {
	UserID            uuid.UUID
	UserRole          string
	PNU               string
	DongHo            string
	RoadAddress       string
	BuildingName      string
	Sido              string
	Sigungu           string
	Eupmyeondong      string
	Lat               float64
	Lng               float64
	SourceType        model.SourceType
	DealType          model.DealType
	DepositKRW        int64
	MonthlyRentKRW    int
	ExclusiveAreaSqm  float64
	Floor             int
	Title             string
	Description       string
	AgencyLicenseNo   string
	OwnerName         string
	AVMEstimatedKRW   int64
	OfficialPriceKRW  int64
	IsIllegalBuilding bool
	SafetyReport      model.SafetyReport
	EncryptedSnapshot []byte
}

type CreateListingResult struct {
	ListingID uuid.UUID
	UnitID    uuid.UUID
	Status    model.ListingStatus
}

type UpdateStatusResult struct {
	ListingID            uuid.UUID
	UnitID               uuid.UUID
	PNU                  string
	DongHo               string
	PreviousStatus       model.ListingStatus
	NewStatus            model.ListingStatus
	RegistryUnsubscribed bool
}

type WebhookUpdateParams struct {
	PNU                string
	DongHo             string
	ChangeType         string
	NewSeniorDebtKRW   int64
	HasSeizureOrTrust  bool
	OwnerMatched       bool
	EncryptedSnapshot  []byte
}

type UnitListingSnapshot struct {
	ListingID         uuid.UUID
	DealType          model.DealType
	DepositKRW        int64
	AVMEstimatedKRW   int64
	OfficialPriceKRW  int64
	IsIllegalBuilding bool
}

type WebhookUpdateResult struct {
	UnitID             uuid.UUID
	UpdatedListings    int
	AffectedListingIDs []uuid.UUID
	NewSafetyGrade     model.SafetyGrade
}

// Store abstracts spatial and relational persistence (PostGIS or in-memory).
type Store interface {
	Ping(ctx context.Context) error
	GetViewportClusters(ctx context.Context, q model.ViewportQuery) ([]model.RegionCluster, error)
	GetViewportListings(ctx context.Context, q model.ViewportQuery, limit int) ([]model.ListingSummary, error)
	GetRadiusListings(ctx context.Context, q model.RadiusQuery) ([]model.ListingSummary, error)
	GetListingDetail(ctx context.Context, id uuid.UUID) (*model.ListingDetailResponse, error)
	GetListingCreatedBy(ctx context.Context, id uuid.UUID) (uuid.UUID, error)
	CreateListing(ctx context.Context, params CreateListingParams) (*CreateListingResult, error)
	UpdateListingStatus(ctx context.Context, id uuid.UUID, newStatus model.ListingStatus) (*UpdateStatusResult, error)
	GetUnitListingsForWebhook(ctx context.Context, pnu, dongHo string) (uuid.UUID, []UnitListingSnapshot, error)
	ApplyWebhookSafetyUpdate(ctx context.Context, unitID uuid.UUID, reports []model.SafetyReport, worstGrade model.SafetyGrade, encryptedSnapshot []byte) (int, error)
}

// CacheRepo abstracts 24h registry verification caching (Redis or in-memory).
type CacheRepo interface {
	Ping(ctx context.Context) error
	GetRegistryCache(ctx context.Context, pnu, dongHo string) (*model.RegistryCacheEntry, bool, error)
	SetRegistryCache(ctx context.Context, entry model.RegistryCacheEntry, ttl time.Duration) error
	DeleteRegistryCache(ctx context.Context, pnu, dongHo string) error
	ClaimWebhookReplay(ctx context.Context, key string, ttl time.Duration) (bool, error)
}

// StreamPublisher abstracts Redis Streams event publishing.
type StreamPublisher interface {
	Publish(ctx context.Context, stream string, payload map[string]any) error
}
