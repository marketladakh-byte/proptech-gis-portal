package service

import (
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"
	"github.com/proptech-gis/core-api/internal/model"
)

type SafetyInput struct {
	DealType          model.DealType
	DepositKRW        int64
	SeniorDebtKRW     int64
	AVMEstimatedKRW   int64
	OfficialPriceKRW  int64
	IsIllegalBuilding bool
	HasSeizureOrTrust bool
	OwnerMatched      bool
}

// EvaluateSafety implements the 6-tier Safety Traffic Light matrix.
func EvaluateSafety(in SafetyInput) model.SafetyReport {
	var riskRatio float64
	if in.AVMEstimatedKRW > 0 {
		if in.DealType == model.DealSale {
			riskRatio = float64(in.SeniorDebtKRW) / float64(in.AVMEstimatedKRW)
		} else {
			riskRatio = float64(in.SeniorDebtKRW+in.DepositKRW) / float64(in.AVMEstimatedKRW)
		}
	} else {
		if in.DealType == model.DealSale {
			if in.SeniorDebtKRW > 0 {
				riskRatio = 1.0
			}
		} else if in.SeniorDebtKRW+in.DepositKRW > 0 {
			riskRatio = 1.0
		}
	}
	riskRatio = math.Round(riskRatio*1000) / 1000

	hugMaxDeposit := int64(math.Round(float64(in.OfficialPriceKRW) * 1.26))
	hugEligible := in.DealType == model.DealJeonse &&
		in.DepositKRW <= hugMaxDeposit &&
		!in.IsIllegalBuilding &&
		!in.HasSeizureOrTrust

	var grade model.SafetyGrade
	var reason string

	switch {
	case in.IsIllegalBuilding:
		grade = model.SafetyDanger
		reason = "건축물대장 위반건축물 등재로 보증보험 가입 불가"
	case in.HasSeizureOrTrust:
		grade = model.SafetyDanger
		reason = "등기부 압류/가압류/신탁 권리침해 이력 감지"
	case !in.OwnerMatched:
		grade = model.SafetyDanger
		reason = "등기부 소유자와 임대인/매도인 불일치"
	case riskRatio > 0.80:
		grade = model.SafetyDanger
		reason = fmt.Sprintf("위험비율(%.1f%%) 80%% 초과로 깡통전세 위험", riskRatio*100)
	case riskRatio > 0.70 || in.SeniorDebtKRW > 0:
		grade = model.SafetyCaution
		if in.SeniorDebtKRW > 0 {
			reason = fmt.Sprintf("선순위 채권(%d원) 존재 또는 위험비율(%.1f%%) 70%% 초과로 말소/감액 특약 권장", in.SeniorDebtKRW, riskRatio*100)
		} else {
			reason = fmt.Sprintf("위험비율(%.1f%%) 70%% 초과로 주의 필요", riskRatio*100)
		}
	case in.DealType == model.DealJeonse && in.OfficialPriceKRW > 0 && in.DepositKRW > hugMaxDeposit:
		grade = model.SafetyCaution
		reason = fmt.Sprintf("전세보증금이 공시가격 126%% 한도(%d원)를 초과하여 HUG 보증보험 가입 불가", hugMaxDeposit)
	default:
		grade = model.SafetySafe
		reason = "선순위 채권 없음, 등기부 권리침해 없음, 안전 기준 충족"
	}

	return model.SafetyReport{
		ID:                 uuid.New(),
		TotalSeniorDebtKRW: in.SeniorDebtKRW,
		JeonseRatio:        riskRatio,
		RiskRatio:          riskRatio,
		OwnerMatched:       in.OwnerMatched,
		HasSeizureOrTrust:  in.HasSeizureOrTrust,
		IsIllegalBuilding:  in.IsIllegalBuilding,
		HUGEligible:        hugEligible,
		HUGMaxDepositKRW:   hugMaxDeposit,
		SafetyGrade:        grade,
		SummaryReason:      reason,
		VerifiedAt:         time.Now().UTC(),
	}
}
