package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/proptech-gis/core-api/internal/model"
)

type PostgresStore struct {
	pool *pgxpool.Pool
}

func NewPostgresStore(ctx context.Context, databaseURL string) (*PostgresStore, error) {
	cfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, err
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return &PostgresStore{pool: pool}, nil
}

func (p *PostgresStore) Close() {
	p.pool.Close()
}

func (p *PostgresStore) Ping(ctx context.Context) error {
	return p.pool.Ping(ctx)
}

func (p *PostgresStore) GetViewportClusters(ctx context.Context, q model.ViewportQuery) ([]model.RegionCluster, error) {
	// Query live aggregated clusters within envelope so filters (deal_type, max_deposit, safety_only, region)
	// work accurately, while falling back to mv_region_listing_clusters structure when unfiltered.
	var sb strings.Builder
	args := []any{q.SWLng, q.SWLat, q.NELng, q.NELat}
	argIdx := 5

	if q.DealType == nil && q.MaxDeposit == nil && !q.SafetyOnly && strings.TrimSpace(q.Region) == "" {
		sb.WriteString(`
			SELECT sido, sigungu, eupmyeondong, listing_count, avg_deposit_krw,
			       ST_Y(center_geom) AS lat, ST_X(center_geom) AS lng
			FROM mv_region_listing_clusters
			WHERE center_geom && ST_MakeEnvelope($1, $2, $3, $4, 4326)
			ORDER BY eupmyeondong ASC
		`)
	} else {
		sb.WriteString(`
			SELECT b.sido, b.sigungu, b.eupmyeondong,
			       COUNT(l.id)::INT AS listing_count,
			       ROUND(AVG(l.deposit_krw))::BIGINT AS avg_deposit_krw,
			       ST_Y(ST_Centroid(ST_Collect(b.location))) AS lat,
			       ST_X(ST_Centroid(ST_Collect(b.location))) AS lng
			FROM listings l
			JOIN property_units u ON u.id = l.unit_id
			JOIN buildings b ON b.id = u.building_id
			WHERE l.status = 'ACTIVE'
			  AND b.location && ST_MakeEnvelope($1, $2, $3, $4, 4326)
		`)
		if q.DealType != nil {
			sb.WriteString(fmt.Sprintf(" AND l.deal_type = $%d", argIdx))
			args = append(args, string(*q.DealType))
			argIdx++
		}
		if q.MaxDeposit != nil {
			sb.WriteString(fmt.Sprintf(" AND l.deposit_krw <= $%d", argIdx))
			args = append(args, *q.MaxDeposit)
			argIdx++
		}
		if q.SafetyOnly {
			sb.WriteString(" AND l.safety_grade <> 'DANGER'")
		}
		if r := strings.TrimSpace(q.Region); r != "" {
			sb.WriteString(fmt.Sprintf(" AND (b.sido ILIKE $%d OR b.sigungu ILIKE $%d OR b.eupmyeondong ILIKE $%d OR b.road_address ILIKE $%d)", argIdx, argIdx, argIdx, argIdx))
			args = append(args, "%"+r+"%")
			argIdx++
		}
		sb.WriteString(" GROUP BY b.sido, b.sigungu, b.eupmyeondong ORDER BY b.eupmyeondong ASC")
	}

	rows, err := p.pool.Query(ctx, sb.String(), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]model.RegionCluster, 0)
	for rows.Next() {
		var c model.RegionCluster
		if err := rows.Scan(&c.Sido, &c.Sigungu, &c.Eupmyeondong, &c.ListingCount, &c.AvgDepositKRW, &c.Lat, &c.Lng); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (p *PostgresStore) GetViewportListings(ctx context.Context, q model.ViewportQuery, limit int) ([]model.ListingSummary, error) {
	if limit <= 0 {
		limit = 500
	}
	var sb strings.Builder
	args := []any{q.SWLng, q.SWLat, q.NELng, q.NELat}
	argIdx := 5

	sb.WriteString(`
		SELECT l.id, l.unit_id, b.pnu, u.dong_ho, b.name, b.road_address, b.eupmyeondong,
		       ST_Y(b.location) AS lat, ST_X(b.location) AS lng,
		       l.source_type, l.deal_type, l.deposit_krw, l.monthly_rent_krw,
		       u.exclusive_area_sqm, u.floor, l.safety_grade, l.status, l.title,
		       l.description, COALESCE(l.agency_license_no, ''), COALESCE(l.owner_name, '')
		FROM listings l
		JOIN property_units u ON u.id = l.unit_id
		JOIN buildings b ON b.id = u.building_id
		WHERE l.status = 'ACTIVE'
		  AND b.location && ST_MakeEnvelope($1, $2, $3, $4, 4326)
	`)
	if q.DealType != nil {
		sb.WriteString(fmt.Sprintf(" AND l.deal_type = $%d", argIdx))
		args = append(args, string(*q.DealType))
		argIdx++
	}
	if q.MaxDeposit != nil {
		sb.WriteString(fmt.Sprintf(" AND l.deposit_krw <= $%d", argIdx))
		args = append(args, *q.MaxDeposit)
		argIdx++
	}
	if q.SafetyOnly {
		sb.WriteString(" AND l.safety_grade <> 'DANGER'")
	}
	if r := strings.TrimSpace(q.Region); r != "" {
		sb.WriteString(fmt.Sprintf(" AND (b.sido ILIKE $%d OR b.sigungu ILIKE $%d OR b.eupmyeondong ILIKE $%d OR b.road_address ILIKE $%d)", argIdx, argIdx, argIdx, argIdx))
		args = append(args, "%"+r+"%")
		argIdx++
	}
	sb.WriteString(fmt.Sprintf(" ORDER BY l.created_at DESC LIMIT $%d", argIdx))
	args = append(args, limit)

	rows, err := p.pool.Query(ctx, sb.String(), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]model.ListingSummary, 0)
	for rows.Next() {
		var item model.ListingSummary
		if err := rows.Scan(
			&item.ID, &item.UnitID, &item.PNU, &item.DongHo, &item.BuildingName,
			&item.RoadAddress, &item.Eupmyeondong, &item.Lat, &item.Lng,
			&item.SourceType, &item.DealType, &item.DepositKRW, &item.MonthlyRentKRW,
			&item.ExclusiveAreaSqm, &item.Floor, &item.SafetyGrade, &item.Status,
			&item.Title, &item.Description, &item.AgencyLicenseNo, &item.OwnerName,
		); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (p *PostgresStore) GetRadiusListings(ctx context.Context, q model.RadiusQuery) ([]model.ListingSummary, error) {
	var sb strings.Builder
	args := []any{q.Lng, q.Lat, q.RadiusM}
	argIdx := 4

	sb.WriteString(`
		SELECT l.id, l.unit_id, b.pnu, u.dong_ho, b.name, b.road_address, b.eupmyeondong,
		       ST_Y(b.location) AS lat, ST_X(b.location) AS lng,
		       l.source_type, l.deal_type, l.deposit_krw, l.monthly_rent_krw,
		       u.exclusive_area_sqm, u.floor, l.safety_grade, l.status, l.title,
		       l.description, COALESCE(l.agency_license_no, ''), COALESCE(l.owner_name, ''),
		       ROUND(ST_Distance(b.location::geography, ST_SetSRID(ST_MakePoint($1, $2), 4326)::geography)::NUMERIC, 2)::DOUBLE PRECISION AS dist_m
		FROM listings l
		JOIN property_units u ON u.id = l.unit_id
		JOIN buildings b ON b.id = u.building_id
		WHERE l.status = 'ACTIVE'
		  AND ST_DWithin(b.location::geography, ST_SetSRID(ST_MakePoint($1, $2), 4326)::geography, $3)
	`)
	if q.DealType != nil {
		sb.WriteString(fmt.Sprintf(" AND l.deal_type = $%d", argIdx))
		args = append(args, string(*q.DealType))
		argIdx++
	}
	if q.MaxDeposit != nil {
		sb.WriteString(fmt.Sprintf(" AND l.deposit_krw <= $%d", argIdx))
		args = append(args, *q.MaxDeposit)
		argIdx++
	}
	if q.SafetyOnly {
		sb.WriteString(" AND l.safety_grade <> 'DANGER'")
	}
	if r := strings.TrimSpace(q.Region); r != "" {
		sb.WriteString(fmt.Sprintf(" AND (b.sido ILIKE $%d OR b.sigungu ILIKE $%d OR b.eupmyeondong ILIKE $%d OR b.road_address ILIKE $%d)", argIdx, argIdx, argIdx, argIdx))
		args = append(args, "%"+r+"%")
		argIdx++
	}
	sb.WriteString(" ORDER BY dist_m ASC LIMIT 500")

	rows, err := p.pool.Query(ctx, sb.String(), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]model.ListingSummary, 0)
	for rows.Next() {
		var item model.ListingSummary
		var dist float64
		if err := rows.Scan(
			&item.ID, &item.UnitID, &item.PNU, &item.DongHo, &item.BuildingName,
			&item.RoadAddress, &item.Eupmyeondong, &item.Lat, &item.Lng,
			&item.SourceType, &item.DealType, &item.DepositKRW, &item.MonthlyRentKRW,
			&item.ExclusiveAreaSqm, &item.Floor, &item.SafetyGrade, &item.Status,
			&item.Title, &item.Description, &item.AgencyLicenseNo, &item.OwnerName, &dist,
		); err != nil {
			return nil, err
		}
		item.DistM = &dist
		out = append(out, item)
	}
	return out, rows.Err()
}

func (p *PostgresStore) GetListingDetail(ctx context.Context, id uuid.UUID) (*model.ListingDetailResponse, error) {
	var summary model.ListingSummary
	var bldg model.BuildingDetail

	err := p.pool.QueryRow(ctx, `
		SELECT l.id, l.unit_id, b.pnu, u.dong_ho, b.name, b.road_address, b.eupmyeondong,
		       ST_Y(b.location) AS lat, ST_X(b.location) AS lng,
		       l.source_type, l.deal_type, l.deposit_krw, l.monthly_rent_krw,
		       u.exclusive_area_sqm, u.floor, l.safety_grade, l.status, l.title,
		       l.description, COALESCE(l.agency_license_no, ''), COALESCE(l.owner_name, ''),
		       b.built_year, b.total_floors, b.official_price_krw, u.avm_estimated_price_krw
		FROM listings l
		JOIN property_units u ON u.id = l.unit_id
		JOIN buildings b ON b.id = u.building_id
		WHERE l.id = $1
	`, id).Scan(
		&summary.ID, &summary.UnitID, &summary.PNU, &summary.DongHo, &summary.BuildingName,
		&summary.RoadAddress, &summary.Eupmyeondong, &summary.Lat, &summary.Lng,
		&summary.SourceType, &summary.DealType, &summary.DepositKRW, &summary.MonthlyRentKRW,
		&summary.ExclusiveAreaSqm, &summary.Floor, &summary.SafetyGrade, &summary.Status,
		&summary.Title, &summary.Description, &summary.AgencyLicenseNo, &summary.OwnerName,
		&bldg.BuiltYear, &bldg.TotalFloors, &bldg.OfficialPriceKRW, &bldg.AVMEstimatedPriceKRW,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	bldg.Name = summary.BuildingName

	var sr model.SafetyReport
	err = p.pool.QueryRow(ctx, `
		SELECT id, listing_id, total_senior_debt_krw, jeonse_ratio, owner_matched,
		       has_seizure_or_trust, is_illegal_building, hug_eligible, hug_max_deposit_krw,
		       safety_grade, summary_reason, verified_at
		FROM safety_reports
		WHERE listing_id = $1
	`, id).Scan(
		&sr.ID, &sr.ListingID, &sr.TotalSeniorDebtKRW, &sr.JeonseRatio, &sr.OwnerMatched,
		&sr.HasSeizureOrTrust, &sr.IsIllegalBuilding, &sr.HUGEligible, &sr.HUGMaxDepositKRW,
		&sr.SafetyGrade, &sr.SummaryReason, &sr.VerifiedAt,
	)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	sr.RiskRatio = sr.JeonseRatio

	rows, err := p.pool.Query(ctx, `
		SELECT id, pnu, deal_type, exclusive_area_sqm, price_krw, TO_CHAR(contract_date, 'YYYY-MM-DD')
		FROM real_transactions
		WHERE pnu = $1
		ORDER BY contract_date DESC
		LIMIT 20
	`, summary.PNU)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	txs := make([]model.RealTransaction, 0)
	for rows.Next() {
		var tx model.RealTransaction
		if err := rows.Scan(&tx.ID, &tx.PNU, &tx.DealType, &tx.ExclusiveAreaSqm, &tx.PriceKRW, &tx.ContractDate); err != nil {
			return nil, err
		}
		txs = append(txs, tx)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return &model.ListingDetailResponse{
		ListingSummary:   summary,
		Listing:          summary,
		Building:         bldg,
		SafetyReport:     sr,
		RealTransactions: txs,
	}, nil
}

func (p *PostgresStore) CreateListing(ctx context.Context, params CreateListingParams) (*CreateListingResult, error) {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// Ensure user exists for FK integrity
	_, err = tx.Exec(ctx, `
		INSERT INTO users (id, email, name, role, agency_license_no)
		VALUES ($1, $2, $3, $4, NULLIF($5, ''))
		ON CONFLICT (id) DO NOTHING
	`, params.UserID, params.UserID.String()+"@local.proptech", "User "+params.UserRole, params.UserRole, params.AgencyLicenseNo)
	if err != nil {
		return nil, err
	}

	lat, lng := params.Lat, params.Lng
	if lat == 0 && lng == 0 {
		lat, lng = 36.7128, 127.4342
	}
	sido := params.Sido
	if sido == "" {
		sido = "충청북도"
	}
	sigungu := params.Sigungu
	if sigungu == "" {
		sigungu = "청주시"
	}
	eup := params.Eupmyeondong
	if eup == "" {
		eup = "오창읍"
	}
	bName := params.BuildingName
	if bName == "" {
		bName = params.RoadAddress
	}

	var bldgID uuid.UUID
	err = tx.QueryRow(ctx, `
		INSERT INTO buildings (pnu, name, road_address, sido, sigungu, eupmyeondong, location, built_year, total_floors, is_illegal_building, official_price_krw)
		VALUES ($1, $2, $3, $4, $5, $6, ST_SetSRID(ST_MakePoint($7, $8), 4326), 2020, 20, $9, $10)
		ON CONFLICT (pnu) DO UPDATE SET
			is_illegal_building = buildings.is_illegal_building OR EXCLUDED.is_illegal_building,
			official_price_krw = CASE WHEN EXCLUDED.official_price_krw > 0 THEN EXCLUDED.official_price_krw ELSE buildings.official_price_krw END
		RETURNING id
	`, params.PNU, bName, params.RoadAddress, sido, sigungu, eup, lng, lat, params.IsIllegalBuilding, params.OfficialPriceKRW).Scan(&bldgID)
	if err != nil {
		return nil, err
	}

	floor := params.Floor
	if floor == 0 {
		floor = 1
	}
	var unitID uuid.UUID
	err = tx.QueryRow(ctx, `
		INSERT INTO property_units (building_id, dong_ho, exclusive_area_sqm, floor, avm_estimated_price_krw)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (building_id, dong_ho) DO UPDATE SET
			avm_estimated_price_krw = CASE WHEN EXCLUDED.avm_estimated_price_krw > 0 THEN EXCLUDED.avm_estimated_price_krw ELSE property_units.avm_estimated_price_krw END
		RETURNING id
	`, bldgID, params.DongHo, params.ExclusiveAreaSqm, floor, params.AVMEstimatedKRW).Scan(&unitID)
	if err != nil {
		return nil, err
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO registry_watches (unit_id, registry_unique_no, watch_status, encrypted_rights_snapshot, last_checked_at, updated_at)
		VALUES ($1, $2, 'ACTIVE', $3, NOW(), NOW())
		ON CONFLICT (unit_id) DO UPDATE SET
			watch_status = 'ACTIVE',
			encrypted_rights_snapshot = EXCLUDED.encrypted_rights_snapshot,
			last_checked_at = NOW(),
			updated_at = NOW()
	`, unitID, "REG-"+unitID.String()[:8], params.EncryptedSnapshot)
	if err != nil {
		return nil, err
	}

	title := params.Title
	if title == "" {
		title = bName + " " + params.DongHo
	}
	var listingID uuid.UUID
	err = tx.QueryRow(ctx, `
		INSERT INTO listings (unit_id, created_by, source_type, deal_type, deposit_krw, monthly_rent_krw, title, description, agency_license_no, owner_name, safety_grade, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NULLIF($9, ''), NULLIF($10, ''), $11, 'ACTIVE')
		RETURNING id
	`, unitID, params.UserID, string(params.SourceType), string(params.DealType), params.DepositKRW, params.MonthlyRentKRW, title, params.Description, params.AgencyLicenseNo, params.OwnerName, string(params.SafetyReport.SafetyGrade)).Scan(&listingID)
	if err != nil {
		return nil, err
	}

	sr := params.SafetyReport
	_, err = tx.Exec(ctx, `
		INSERT INTO safety_reports (listing_id, total_senior_debt_krw, jeonse_ratio, owner_matched, has_seizure_or_trust, is_illegal_building, hug_eligible, hug_max_deposit_krw, safety_grade, summary_reason)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`, listingID, sr.TotalSeniorDebtKRW, sr.RiskRatio, sr.OwnerMatched, sr.HasSeizureOrTrust, sr.IsIllegalBuilding, sr.HUGEligible, sr.HUGMaxDepositKRW, string(sr.SafetyGrade), sr.SummaryReason)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	// Best-effort refresh of materialized view for viewport zoom <= 11
	_, _ = p.pool.Exec(ctx, "REFRESH MATERIALIZED VIEW mv_region_listing_clusters")

	return &CreateListingResult{
		ListingID: listingID,
		UnitID:    unitID,
		Status:    model.StatusActive,
	}, nil
}

func (p *PostgresStore) GetListingCreatedBy(ctx context.Context, id uuid.UUID) (uuid.UUID, error) {
	var createdBy *uuid.UUID
	err := p.pool.QueryRow(ctx, `SELECT created_by FROM listings WHERE id = $1`, id).Scan(&createdBy)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return uuid.Nil, ErrNotFound
		}
		return uuid.Nil, err
	}
	if createdBy == nil {
		return uuid.Nil, nil
	}
	return *createdBy, nil
}

func (p *PostgresStore) UpdateListingStatus(ctx context.Context, id uuid.UUID, newStatus model.ListingStatus) (*UpdateStatusResult, error) {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var unitID uuid.UUID
	var prevStatus model.ListingStatus
	var pnu, dongHo string

	err = tx.QueryRow(ctx, `
		SELECT l.unit_id, l.status, b.pnu, u.dong_ho
		FROM listings l
		JOIN property_units u ON u.id = l.unit_id
		JOIN buildings b ON b.id = u.building_id
		WHERE l.id = $1
		FOR UPDATE
	`, id).Scan(&unitID, &prevStatus, &pnu, &dongHo)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	if !isAllowedTransition(prevStatus, newStatus) {
		return nil, ErrInvalidTransition
	}

	_, err = tx.Exec(ctx, `UPDATE listings SET status = $1, updated_at = NOW() WHERE id = $2`, string(newStatus), id)
	if err != nil {
		return nil, err
	}

	var activeCount int
	err = tx.QueryRow(ctx, `
		SELECT COUNT(*)::INT FROM listings
		WHERE unit_id = $1 AND status IN ('VERIFYING', 'ACTIVE', 'RESERVED')
	`, unitID).Scan(&activeCount)
	if err != nil {
		return nil, err
	}

	unsubscribed := false
	if activeCount == 0 {
		_, err = tx.Exec(ctx, `
			UPDATE registry_watches SET watch_status = 'CANCELED', updated_at = NOW()
			WHERE unit_id = $1
		`, unitID)
		if err != nil {
			return nil, err
		}
		unsubscribed = true
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	_, _ = p.pool.Exec(ctx, "REFRESH MATERIALIZED VIEW mv_region_listing_clusters")

	return &UpdateStatusResult{
		ListingID:            id,
		UnitID:               unitID,
		PNU:                  pnu,
		DongHo:               dongHo,
		PreviousStatus:       prevStatus,
		NewStatus:            newStatus,
		RegistryUnsubscribed: unsubscribed,
	}, nil
}

func (p *PostgresStore) GetUnitListingsForWebhook(ctx context.Context, pnu, dongHo string) (uuid.UUID, []UnitListingSnapshot, error) {
	var unitID uuid.UUID
	var avmKRW, officialKRW int64
	var isIllegal bool

	err := p.pool.QueryRow(ctx, `
		SELECT u.id, u.avm_estimated_price_krw, b.official_price_krw, b.is_illegal_building
		FROM property_units u
		JOIN buildings b ON b.id = u.building_id
		WHERE b.pnu = $1 AND u.dong_ho = $2
	`, pnu, dongHo).Scan(&unitID, &avmKRW, &officialKRW, &isIllegal)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return uuid.Nil, nil, ErrNotFound
		}
		return uuid.Nil, nil, err
	}

	rows, err := p.pool.Query(ctx, `
		SELECT id, deal_type, deposit_krw
		FROM listings
		WHERE unit_id = $1
	`, unitID)
	if err != nil {
		return uuid.Nil, nil, err
	}
	defer rows.Close()

	snaps := make([]UnitListingSnapshot, 0)
	for rows.Next() {
		var s UnitListingSnapshot
		if err := rows.Scan(&s.ListingID, &s.DealType, &s.DepositKRW); err != nil {
			return uuid.Nil, nil, err
		}
		s.AVMEstimatedKRW = avmKRW
		s.OfficialPriceKRW = officialKRW
		s.IsIllegalBuilding = isIllegal
		snaps = append(snaps, s)
	}
	return unitID, snaps, rows.Err()
}

func (p *PostgresStore) ApplyWebhookSafetyUpdate(ctx context.Context, unitID uuid.UUID, reports []model.SafetyReport, _ model.SafetyGrade, encryptedSnapshot []byte) (int, error) {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	updated := 0
	for _, r := range reports {
		_, err := tx.Exec(ctx, `
			UPDATE listings SET safety_grade = $1, updated_at = NOW() WHERE id = $2
		`, string(r.SafetyGrade), r.ListingID)
		if err != nil {
			return 0, err
		}
		_, err = tx.Exec(ctx, `
			UPDATE safety_reports
			SET total_senior_debt_krw = $1, jeonse_ratio = $2, owner_matched = $3,
			    has_seizure_or_trust = $4, is_illegal_building = $5, hug_eligible = $6,
			    hug_max_deposit_krw = $7, safety_grade = $8, summary_reason = $9, verified_at = $10
			WHERE listing_id = $11
		`, r.TotalSeniorDebtKRW, r.RiskRatio, r.OwnerMatched, r.HasSeizureOrTrust,
			r.IsIllegalBuilding, r.HUGEligible, r.HUGMaxDepositKRW, string(r.SafetyGrade),
			r.SummaryReason, time.Now().UTC(), r.ListingID)
		if err != nil {
			return 0, err
		}
		updated++
	}

	_, err = tx.Exec(ctx, `
		UPDATE registry_watches
		SET encrypted_rights_snapshot = $1, last_checked_at = NOW(), updated_at = NOW()
		WHERE unit_id = $2
	`, encryptedSnapshot, unitID)
	if err != nil {
		return 0, err
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return updated, nil
}
