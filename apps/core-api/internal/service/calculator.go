package service

import (
	"errors"
	"math"

	"github.com/proptech-gis/core-api/internal/model"
)

var ErrInvalidCalcInput = errors.New("invalid loan/fee calculation input")

func CalculateLoanAndFee(req model.LoanFeeCalcRequest) (*model.LoanFeeCalcResponse, error) {
	if !req.DealType.IsValid() {
		return nil, ErrInvalidCalcInput
	}
	if req.DepositKRW == nil || *req.DepositKRW < 0 || req.MonthlyRentKRW < 0 {
		return nil, ErrInvalidCalcInput
	}
	if req.TermYears < 1 || req.TermYears > 50 {
		return nil, ErrInvalidCalcInput
	}

	var annualRate float64
	switch {
	case req.AnnualRatePct != nil:
		annualRate = *req.AnnualRatePct
	case req.AnnualInterestRate != nil:
		annualRate = *req.AnnualInterestRate
		if annualRate >= 0 && annualRate <= 1.0 {
			annualRate = annualRate * 100.0
		}
	default:
		return nil, ErrInvalidCalcInput
	}
	if annualRate < 0 {
		return nil, ErrInvalidCalcInput
	}

	deposit := *req.DepositKRW
	var maxLoan int64
	if req.LTVRatio != nil {
		if *req.LTVRatio < 0 {
			return nil, ErrInvalidCalcInput
		}
		ratio := *req.LTVRatio
		if ratio > 1.0 {
			ratio = ratio / 100.0
		}
		maxLoan = int64(math.Round(float64(deposit) * ratio))
	} else {
		defaultLTV := 0.80
		if req.DealType == model.DealSale {
			defaultLTV = 0.70
		}
		maxLoan = int64(math.Round(float64(deposit) * defaultLTV))
	}

	var requiredLoan int64
	if req.EquityKRW != nil {
		if *req.EquityKRW < 0 {
			return nil, ErrInvalidCalcInput
		}
		requiredLoan = deposit - *req.EquityKRW
		if requiredLoan < 0 {
			requiredLoan = 0
		}
	} else {
		requiredLoan = maxLoan
	}

	var ltvPct float64
	if deposit > 0 {
		ltvPct = math.Round((float64(requiredLoan)/float64(deposit))*10000) / 100
	}

	monthlyInterest := int64(math.Round(float64(requiredLoan) * (annualRate / 100.0) / 12.0))
	var monthlyPayment int64
	if requiredLoan > 0 {
		n := float64(req.TermYears * 12)
		if annualRate == 0 {
			monthlyPayment = int64(math.Round(float64(requiredLoan) / n))
		} else {
			r := (annualRate / 100.0) / 12.0
			pow := math.Pow(1+r, n)
			monthlyPayment = int64(math.Round(float64(requiredLoan) * (r * pow) / (pow - 1)))
		}
	}

	feeKRW, ratePct := calculateBrokerageFee(req.DealType, deposit, req.MonthlyRentKRW)

	return &model.LoanFeeCalcResponse{
		RequiredLoanKRW:             requiredLoan,
		MaxLoanKRW:                  maxLoan,
		LTVPct:                      ltvPct,
		MonthlyPaymentKRW:           monthlyPayment,
		MonthlyInterestKRW:          monthlyInterest,
		EstimatedMonthlyInterestKRW: monthlyInterest,
		BrokerageFeeKRW:             feeKRW,
		BrokerageRatePct:            ratePct,
	}, nil
}

func calculateBrokerageFee(dealType model.DealType, deposit int64, monthlyRent int64) (int64, float64) {
	txAmt := deposit
	if dealType == model.DealMonthly {
		txAmt = deposit + monthlyRent*100
		if txAmt < 50_000_000 {
			txAmt = deposit + monthlyRent*70
		}
	}

	var ratePct float64
	var capKRW int64

	if dealType == model.DealSale {
		switch {
		case txAmt < 50_000_000:
			ratePct, capKRW = 0.6, 250_000
		case txAmt < 200_000_000:
			ratePct, capKRW = 0.5, 800_000
		case txAmt < 900_000_000:
			ratePct = 0.4
		case txAmt < 1_200_000_000:
			ratePct = 0.5
		case txAmt < 1_500_000_000:
			ratePct = 0.6
		default:
			ratePct = 0.7
		}
	} else {
		switch {
		case txAmt < 50_000_000:
			ratePct, capKRW = 0.5, 200_000
		case txAmt < 100_000_000:
			ratePct, capKRW = 0.4, 300_000
		case txAmt < 600_000_000:
			ratePct = 0.3
		case txAmt < 1_200_000_000:
			ratePct = 0.4
		case txAmt < 1_500_000_000:
			ratePct = 0.5
		default:
			ratePct = 0.6
		}
	}

	fee := int64(math.Round(float64(txAmt) * (ratePct / 100.0)))
	if capKRW > 0 && fee > capKRW {
		fee = capKRW
	}
	return fee, ratePct
}
