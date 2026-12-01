package service

import (
	"bytes"
	"context"
	"errors"
	"math"
	"testing"

	"github.com/google/uuid"
	"github.com/proptech-gis/core-api/internal/auth"
	"github.com/proptech-gis/core-api/internal/model"
	"github.com/proptech-gis/core-api/internal/repository"
)

func TestCalculateLoanAndFee(t *testing.T) {
	dep := int64(280_000_000)
	eq := int64(80_000_000)
	rate := 3.5

	res, err := CalculateLoanAndFee(model.LoanFeeCalcRequest{
		DealType:      model.DealJeonse,
		DepositKRW:    &dep,
		EquityKRW:     &eq,
		AnnualRatePct: &rate,
		TermYears:     30,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.RequiredLoanKRW != 200_000_000 {
		t.Fatalf("RequiredLoanKRW = %d, want 200000000", res.RequiredLoanKRW)
	}
	if res.BrokerageRatePct != 0.3 || res.BrokerageFeeKRW != 840_000 {
		t.Fatalf("Brokerage = (%d, %.2f), want (840000, 0.30)", res.BrokerageFeeKRW, res.BrokerageRatePct)
	}
	if res.MonthlyInterestKRW != res.EstimatedMonthlyInterestKRW || res.MonthlyInterestKRW <= 0 {
		t.Fatalf("invalid monthly interest: %d", res.MonthlyInterestKRW)
	}

	// Alternate field format (ltv_ratio + annual_interest_rate)
	ltv := 0.7
	res2, err := CalculateLoanAndFee(model.LoanFeeCalcRequest{
		DealType:           model.DealSale,
		DepositKRW:         &dep,
		LTVRatio:           &ltv,
		AnnualInterestRate: &rate,
		TermYears:          30,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res2.MaxLoanKRW != 196_000_000 {
		t.Fatalf("MaxLoanKRW = %d, want 196000000", res2.MaxLoanKRW)
	}

	// Decimal annual_interest_rate (0.038 == 3.8%)
	dep3 := int64(200_000_000)
	ltv3 := 0.80
	decRate := 0.038
	pctRate := 3.8
	resDec, err := CalculateLoanAndFee(model.LoanFeeCalcRequest{
		DealType:           model.DealJeonse,
		DepositKRW:         &dep3,
		LTVRatio:           &ltv3,
		AnnualInterestRate: &decRate,
		TermYears:          2,
	})
	if err != nil {
		t.Fatalf("unexpected error for decimal rate: %v", err)
	}
	if resDec.MaxLoanKRW != 160_000_000 {
		t.Fatalf("MaxLoanKRW = %d, want 160000000", resDec.MaxLoanKRW)
	}
	if resDec.MonthlyInterestKRW != 506667 || resDec.EstimatedMonthlyInterestKRW != 506667 {
		t.Fatalf("MonthlyInterestKRW = %d, EstimatedMonthlyInterestKRW = %d, want 506667", resDec.MonthlyInterestKRW, resDec.EstimatedMonthlyInterestKRW)
	}
	resPct, err := CalculateLoanAndFee(model.LoanFeeCalcRequest{
		DealType:      model.DealJeonse,
		DepositKRW:    &dep3,
		LTVRatio:      &ltv3,
		AnnualRatePct: &pctRate,
		TermYears:     2,
	})
	if err != nil {
		t.Fatalf("unexpected error for pct rate: %v", err)
	}
	if resDec.MonthlyInterestKRW != resPct.MonthlyInterestKRW || resDec.MonthlyPaymentKRW != resPct.MonthlyPaymentKRW {
		t.Fatalf("decimal rate result %+v does not match pct rate result %+v", resDec, resPct)
	}
}

func TestDeterministicNLParse(t *testing.T) {
	parsed := DeterministicNLParse("오창 전세 3억 이하 안전한 집", 0)
	if parsed.Region != "오창읍" {
		t.Errorf("Region = %s, want 오창읍", parsed.Region)
	}
	if parsed.DealType != "JEONSE" {
		t.Errorf("DealType = %s, want JEONSE", parsed.DealType)
	}
	if parsed.MaxDepositKRW != 300_000_000 {
		t.Errorf("MaxDepositKRW = %d, want 300000000", parsed.MaxDepositKRW)
	}
	if !parsed.SafetyOnly {
		t.Errorf("expected SafetyOnly = true")
	}

	parsed2 := DeterministicNLParse("복대동 매매 2억5천", 0)
	if parsed2.Region != "복대동" || parsed2.DealType != "SALE" || parsed2.MaxDepositKRW != 250_000_000 {
		t.Errorf("unexpected parse2: %+v", parsed2)
	}
}

func TestCreateListingDeduplicationCacheAndLifecycle(t *testing.T) {
	ctx := context.Background()
	mem := repository.NewMemoryStore()
	piiKey := bytes.Repeat([]byte("a"), 32)
	svc := NewCoreService(mem, mem, mem, piiKey, "")

	principal := auth.Principal{
		UserID: uuid.MustParse("11111111-1111-1111-1111-111111111103"),
		Role:   auth.RoleAgent,
	}
	dep := int64(250_000_000)

	// First creation -> cache miss
	res1, err := svc.CreateListing(ctx, principal, model.CreateListingRequest{
		PNU:              "4311425321105990001",
		DongHo:           "101동 501호",
		RoadAddress:      "충청북도 청주시 청원구 오창읍 과학산업2로 100",
		SourceType:       model.SourceB2BAgent,
		DealType:         model.DealJeonse,
		DepositKRW:       &dep,
		ExclusiveAreaSqm: 84.5,
		AgencyLicenseNo:  "43114-2023-00102",
	})
	if err != nil {
		t.Fatalf("CreateListing 1 failed: %v", err)
	}
	if res1.CacheHit {
		t.Fatalf("expected cache miss on first creation")
	}
	if res1.DedupKey != "4311425321105990001#101동 501호#JEONSE" {
		t.Fatalf("unexpected dedup_key: %s", res1.DedupKey)
	}

	// Second creation on same PNU + dong_ho -> cache hit & same unit_id
	res2, err := svc.CreateListing(ctx, principal, model.CreateListingRequest{
		PNU:              "4311425321105990001",
		DongHo:           "101동 501호",
		RoadAddress:      "충청북도 청주시 청원구 오창읍 과학산업2로 100",
		SourceType:       model.SourceC2COwner,
		DealType:         model.DealJeonse,
		DepositKRW:       &dep,
		ExclusiveAreaSqm: 84.5,
	})
	if err != nil {
		t.Fatalf("CreateListing 2 failed: %v", err)
	}
	if !res2.CacheHit {
		t.Fatalf("expected cache hit on second creation")
	}
	if res2.UnitID != res1.UnitID {
		t.Fatalf("expected same unit_id for deduplication, got %s vs %s", res2.UnitID, res1.UnitID)
	}

	// Move first listing to SOLD -> 1 active remains, so watch stays ACTIVE
	upd1, err := svc.UpdateListingStatus(ctx, principal, res1.ID, model.StatusSold)
	if err != nil {
		t.Fatalf("UpdateListingStatus 1 failed: %v", err)
	}
	if upd1.RegistryUnsubscribed {
		t.Fatalf("expected watch to stay active while 1 listing remains")
	}

	// Move second listing to SOLD -> 0 active remain, watch auto-cancels
	upd2, err := svc.UpdateListingStatus(ctx, principal, res2.ID, model.StatusSold)
	if err != nil {
		t.Fatalf("UpdateListingStatus 2 failed: %v", err)
	}
	if !upd2.RegistryUnsubscribed {
		t.Fatalf("expected registry_unsubscribed=true when 0 active listings remain")
	}
	if st, ok := mem.GetWatchStatus(res1.UnitID); !ok || st != model.WatchCanceled {
		t.Fatalf("expected watch status CANCELED, got %s (ok=%v)", st, ok)
	}

	// Invalid transition SOLD -> ACTIVE must fail
	if _, err := svc.UpdateListingStatus(ctx, principal, res2.ID, model.StatusActive); err != repository.ErrInvalidTransition {
		t.Fatalf("expected ErrInvalidTransition, got %v", err)
	}
}

func TestWebhookRecalculatesAndEmitsAlert(t *testing.T) {
	ctx := context.Background()
	mem := repository.NewMemoryStore()
	piiKey := bytes.Repeat([]byte("a"), 32)
	svc := NewCoreService(mem, mem, mem, piiKey, "")

	res, err := svc.ProcessRegistryWebhook(ctx, model.RegistryChangeWebhookRequest{
		PNU:               "4311425321105210001",
		DongHo:            "103동 1502호",
		ChangeType:        "SEIZURE_REGISTERED",
		NewSeniorDebtKRW:  50_000_000,
		HasSeizureOrTrust: true,
	})
	if err != nil {
		t.Fatalf("ProcessRegistryWebhook failed: %v", err)
	}
	if res.NewSafetyGrade != model.SafetyDanger || !res.AlertEmitted || res.UpdatedListings != 1 {
		t.Fatalf("unexpected webhook result: %+v", res)
	}
}

func TestUpdateListingStatusIDOR(t *testing.T) {
	ctx := context.Background()
	mem := repository.NewMemoryStore()
	piiKey := bytes.Repeat([]byte("a"), 32)
	svc := NewCoreService(mem, mem, mem, piiKey, "")

	victim := auth.Principal{
		UserID: auth.ResolveUserUUID("agent-victim", auth.RoleAgent),
		Role:   auth.RoleAgent,
	}
	attacker := auth.Principal{
		UserID: auth.ResolveUserUUID("agent-attacker", auth.RoleAgent),
		Role:   auth.RoleAgent,
	}
	admin := auth.Principal{
		UserID: auth.ResolveUserUUID("admin-1", auth.RoleAdmin),
		Role:   auth.RoleAdmin,
	}

	dep := int64(250_000_000)
	created, err := svc.CreateListing(ctx, victim, model.CreateListingRequest{
		PNU:              "4311425321105990002",
		DongHo:           "101동 801호",
		RoadAddress:      "충청북도 청주시 청원구 오창읍 과학산업2로 101",
		SourceType:       model.SourceB2BAgent,
		DealType:         model.DealJeonse,
		DepositKRW:       &dep,
		ExclusiveAreaSqm: 84.5,
		AgencyLicenseNo:  "43114-2023-00103",
	})
	if err != nil {
		t.Fatalf("CreateListing failed: %v", err)
	}

	// Cross-agent attempt -> ErrForbidden
	if _, err := svc.UpdateListingStatus(ctx, attacker, created.ID, model.StatusSold); !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected ErrForbidden for cross-agent IDOR, got %v", err)
	}

	// Owner can transition ACTIVE -> RESERVED
	resOwner, err := svc.UpdateListingStatus(ctx, victim, created.ID, model.StatusReserved)
	if err != nil || resOwner.Status != model.StatusReserved {
		t.Fatalf("expected owner update to succeed, got res=%+v err=%v", resOwner, err)
	}

	// ADMIN can transition RESERVED -> SOLD
	resAdmin, err := svc.UpdateListingStatus(ctx, admin, created.ID, model.StatusSold)
	if err != nil || resAdmin.Status != model.StatusSold {
		t.Fatalf("expected ADMIN update to succeed, got res=%+v err=%v", resAdmin, err)
	}
}

func TestCreateListingCoordinateAndSeniorDebtValidation(t *testing.T) {
	ctx := context.Background()
	mem := repository.NewMemoryStore()
	piiKey := bytes.Repeat([]byte("a"), 32)
	svc := NewCoreService(mem, mem, mem, piiKey, "")

	principal := auth.Principal{
		UserID: auth.ResolveUserUUID("agent-val", auth.RoleAgent),
		Role:   auth.RoleAgent,
	}
	dep := int64(200_000_000)

	cases := []struct {
		name string
		lat  float64
		lng  float64
		debt int64
	}{
		{"lat_too_high", 91.0, 127.4, 0},
		{"lat_too_low", -91.0, 127.4, 0},
		{"lat_nan", math.NaN(), 127.4, 0},
		{"lng_too_high", 36.7, 181.0, 0},
		{"lng_inf", 36.7, math.Inf(-1), 0},
		{"negative_senior_debt", 36.7, 127.4, -1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := svc.CreateListing(ctx, principal, model.CreateListingRequest{
				PNU:              "4311425321105990003",
				DongHo:           "101동 901호",
				RoadAddress:      "충청북도 청주시 청원구 오창읍 과학산업2로 102",
				Lat:              tc.lat,
				Lng:              tc.lng,
				SourceType:       model.SourceB2BAgent,
				DealType:         model.DealJeonse,
				DepositKRW:       &dep,
				SeniorDebtKRW:    tc.debt,
				ExclusiveAreaSqm: 84.5,
				AgencyLicenseNo:  "43114-2023-00104",
			})
			if !errors.Is(err, ErrValidation) {
				t.Fatalf("expected ErrValidation for %s, got %v", tc.name, err)
			}
		})
	}
}
