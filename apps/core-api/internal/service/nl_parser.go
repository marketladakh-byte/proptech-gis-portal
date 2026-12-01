package service

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/proptech-gis/core-api/internal/model"
)

var (
	reEokCheon = regexp.MustCompile(`(\d+)\s*억\s*(\d+)?\s*천?`)
	reMan      = regexp.MustCompile(`(\d+)\s*만`)
)

// ParseNaturalQuery proxies to Python AI/GIS service and falls back deterministically when unavailable.
func ParseNaturalQuery(ctx context.Context, aiAPIURL string, httpClient *http.Client, req model.NLSearchRequest) model.NLParsedQuery {
	if aiAPIURL != "" && httpClient != nil {
		if parsed, ok := tryRemoteNLParse(ctx, aiAPIURL, httpClient, req); ok {
			return parsed
		}
	}
	return DeterministicNLParse(req.Query, req.UserBudgetKRW)
}

func tryRemoteNLParse(ctx context.Context, aiAPIURL string, httpClient *http.Client, req model.NLSearchRequest) (model.NLParsedQuery, bool) {
	ctxTimeout, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	bodyBytes, err := json.Marshal(req)
	if err != nil {
		return model.NLParsedQuery{}, false
	}

	url := strings.TrimRight(aiAPIURL, "/") + "/api/v1/ai/nl-parse"
	httpReq, err := http.NewRequestWithContext(ctxTimeout, http.MethodPost, url, bytes.NewReader(bodyBytes))
	if err != nil {
		return model.NLParsedQuery{}, false
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := httpClient.Do(httpReq)
	if err != nil {
		return model.NLParsedQuery{}, false
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return model.NLParsedQuery{}, false
	}
	var parsed model.NLParsedQuery
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return model.NLParsedQuery{}, false
	}
	if parsed.CenterLat == 0 && parsed.CenterLng == 0 {
		parsed.CenterLat = 36.7135
		parsed.CenterLng = 127.4368
	}
	return parsed, true
}

// DeterministicNLParse extracts region, deal_type, budget, safety_only, and coordinates from Korean queries.
func DeterministicNLParse(query string, userBudgetKRW int64) model.NLParsedQuery {
	q := strings.TrimSpace(query)

	region := "청주시"
	centerLat, centerLng := 36.6424, 127.4890
	switch {
	case strings.Contains(q, "오창"):
		region = "오창읍"
		centerLat, centerLng = 36.7135, 127.4368
	case strings.Contains(q, "복대"):
		region = "복대동"
		centerLat, centerLng = 36.6422, 127.4278
	case strings.Contains(q, "용암"):
		region = "용암동"
		centerLat, centerLng = 36.6184, 127.5031
	case strings.Contains(q, "산남"):
		region = "산남동"
		centerLat, centerLng = 36.6119, 127.4682
	}

	dealType := ""
	switch {
	case strings.Contains(q, "월세"):
		dealType = "MONTHLY"
	case strings.Contains(q, "매매"):
		dealType = "SALE"
	case strings.Contains(q, "전세"):
		dealType = "JEONSE"
	}

	maxDeposit := extractKoreanBudgetKRW(q)
	if maxDeposit == 0 && userBudgetKRW > 0 {
		maxDeposit = userBudgetKRW
	}

	safetyOnly := strings.Contains(q, "안전") ||
		strings.Contains(q, "안심") ||
		strings.Contains(q, "전세사기") ||
		strings.Contains(q, "보증보험") ||
		strings.Contains(q, "깨끗")

	return model.NLParsedQuery{
		Region:        region,
		DealType:      dealType,
		MaxDepositKRW: maxDeposit,
		SafetyOnly:    safetyOnly,
		CenterLat:     centerLat,
		CenterLng:     centerLng,
		Engine:        "go-deterministic-fallback",
	}
}

func extractKoreanBudgetKRW(q string) int64 {
	if m := reEokCheon.FindStringSubmatch(q); len(m) >= 2 {
		eok, _ := strconv.ParseInt(m[1], 10, 64)
		total := eok * 100_000_000
		if len(m) >= 3 && m[2] != "" {
			sub, _ := strconv.ParseInt(m[2], 10, 64)
			if strings.Contains(m[0], "천") {
				total += sub * 10_000_000
			} else if sub < 10 {
				total += sub * 10_000_000
			} else {
				total += sub * 10_000
			}
		}
		return total
	}
	if m := reMan.FindStringSubmatch(q); len(m) == 2 {
		man, _ := strconv.ParseInt(m[1], 10, 64)
		return man * 10_000
	}
	return 0
}
