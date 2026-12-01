package service

import (
	"testing"

	"github.com/proptech-gis/core-api/internal/model"
)

func TestEvaluateSafetySixTierPrecedence(t *testing.T) {
	tests := []struct {
		name         string
		in           SafetyInput
		wantGrade    model.SafetyGrade
		wantHUGElig  bool
		wantHUGLimit int64
	}{
		{
			name: "1. illegal building overrides everything -> DANGER",
			in: SafetyInput{
				DealType: model.DealJeonse, DepositKRW: 100000000, SeniorDebtKRW: 0,
				AVMEstimatedKRW: 500000000, OfficialPriceKRW: 300000000,
				IsIllegalBuilding: true, OwnerMatched: true,
			},
			wantGrade: model.SafetyDanger, wantHUGElig: false, wantHUGLimit: 378000000,
		},
		{
			name: "2. seizure or trust -> DANGER",
			in: SafetyInput{
				DealType: model.DealJeonse, DepositKRW: 100000000, SeniorDebtKRW: 0,
				AVMEstimatedKRW: 500000000, OfficialPriceKRW: 300000000,
				HasSeizureOrTrust: true, OwnerMatched: true,
			},
			wantGrade: model.SafetyDanger, wantHUGElig: false, wantHUGLimit: 378000000,
		},
		{
			name: "3. owner mismatch -> DANGER",
			in: SafetyInput{
				DealType: model.DealJeonse, DepositKRW: 100000000, SeniorDebtKRW: 0,
				AVMEstimatedKRW: 500000000, OfficialPriceKRW: 300000000,
				OwnerMatched: false,
			},
			wantGrade: model.SafetyDanger, wantHUGElig: true, wantHUGLimit: 378000000,
		},
		{
			name: "4. risk_ratio > 0.80 -> DANGER",
			in: SafetyInput{
				DealType: model.DealJeonse, DepositKRW: 350000000, SeniorDebtKRW: 60000000,
				AVMEstimatedKRW: 500000000, OfficialPriceKRW: 300000000,
				OwnerMatched: true,
			},
			wantGrade: model.SafetyDanger, wantHUGElig: true, wantHUGLimit: 378000000,
		},
		{
			name: "5a. risk_ratio > 0.70 and <= 0.80 -> CAUTION",
			in: SafetyInput{
				DealType: model.DealJeonse, DepositKRW: 375000000, SeniorDebtKRW: 0,
				AVMEstimatedKRW: 500000000, OfficialPriceKRW: 300000000,
				OwnerMatched: true,
			},
			wantGrade: model.SafetyCaution, wantHUGElig: true, wantHUGLimit: 378000000,
		},
		{
			name: "5b. senior_debt > 0 even with low ratio -> CAUTION",
			in: SafetyInput{
				DealType: model.DealJeonse, DepositKRW: 200000000, SeniorDebtKRW: 40000000,
				AVMEstimatedKRW: 500000000, OfficialPriceKRW: 300000000,
				OwnerMatched: true,
			},
			wantGrade: model.SafetyCaution, wantHUGElig: true, wantHUGLimit: 378000000,
		},
		{
			name: "6. clean and ratio <= 0.70 -> SAFE",
			in: SafetyInput{
				DealType: model.DealJeonse, DepositKRW: 280000000, SeniorDebtKRW: 0,
				AVMEstimatedKRW: 450000000, OfficialPriceKRW: 310000000,
				OwnerMatched: true,
			},
			wantGrade: model.SafetySafe, wantHUGElig: true, wantHUGLimit: 390600000,
		},
		{
			name: "SALE uses senior_debt / avm only -> SAFE",
			in: SafetyInput{
				DealType: model.DealSale, DepositKRW: 620000000, SeniorDebtKRW: 0,
				AVMEstimatedKRW: 650000000, OfficialPriceKRW: 440000000,
				OwnerMatched: true,
			},
			wantGrade: model.SafetySafe, wantHUGElig: false, wantHUGLimit: 554400000,
		},
		{
			name: "HUG 126% exact boundary -> SAFE (hug_eligible=true)",
			in: SafetyInput{
				DealType: model.DealJeonse, DepositKRW: 126000000, SeniorDebtKRW: 0,
				AVMEstimatedKRW: 500000000, OfficialPriceKRW: 100000000,
				OwnerMatched: true,
			},
			wantGrade: model.SafetySafe, wantHUGElig: true, wantHUGLimit: 126000000,
		},
		{
			name: "HUG 126% + 1 KRW exceedance -> CAUTION (hug_eligible=false)",
			in: SafetyInput{
				DealType: model.DealJeonse, DepositKRW: 126000001, SeniorDebtKRW: 0,
				AVMEstimatedKRW: 500000000, OfficialPriceKRW: 100000000,
				OwnerMatched: true,
			},
			wantGrade: model.SafetyCaution, wantHUGElig: false, wantHUGLimit: 126000000,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := EvaluateSafety(tc.in)
			if got.SafetyGrade != tc.wantGrade {
				t.Errorf("SafetyGrade = %s, want %s (ratio=%.3f)", got.SafetyGrade, tc.wantGrade, got.RiskRatio)
			}
			if got.HUGEligible != tc.wantHUGElig {
				t.Errorf("HUGEligible = %v, want %v", got.HUGEligible, tc.wantHUGElig)
			}
			if got.HUGMaxDepositKRW != tc.wantHUGLimit {
				t.Errorf("HUGMaxDepositKRW = %d, want %d", got.HUGMaxDepositKRW, tc.wantHUGLimit)
			}
		})
	}
}
