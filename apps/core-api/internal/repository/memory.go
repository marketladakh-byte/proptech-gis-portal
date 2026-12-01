package repository

import (
	"context"
	"math"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/proptech-gis/core-api/internal/model"
)

const earthRadiusM = 6371000.0

// HaversineDistanceM computes geodesic distance in meters between two WGS84 coordinates.
func HaversineDistanceM(lat1, lng1, lat2, lng2 float64) float64 {
	toRad := math.Pi / 180.0
	dLat := (lat2 - lat1) * toRad
	dLng := (lng2 - lng1) * toRad
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*toRad)*math.Cos(lat2*toRad)*math.Sin(dLng/2)*math.Sin(dLng/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return earthRadiusM * c
}

type memListing struct {
	id              uuid.UUID
	unitID          uuid.UUID
	createdBy       uuid.UUID
	sourceType      model.SourceType
	dealType        model.DealType
	depositKRW      int64
	monthlyRentKRW  int
	title           string
	description     string
	agencyLicenseNo string
	ownerName       string
	safetyGrade     model.SafetyGrade
	status          model.ListingStatus
	createdAt       time.Time
	updatedAt       time.Time
}

type StreamEvent struct {
	Stream  string
	Payload map[string]any
}

type cacheItem struct {
	entry     model.RegistryCacheEntry
	expiresAt time.Time
}

// MemoryStore is a thread-safe in-memory Store, CacheRepo, and StreamPublisher seeded with Cheongju/Ochang data.
type MemoryStore struct {
	mu           sync.RWMutex
	buildings    map[uuid.UUID]model.Building
	pnuToBldg    map[string]uuid.UUID
	units        map[uuid.UUID]model.PropertyUnit
	unitKeyToID  map[string]uuid.UUID // "{building_id}#{dong_ho}"
	watches      map[uuid.UUID]model.RegistryWatch
	listings     map[uuid.UUID]memListing
	safety       map[uuid.UUID]model.SafetyReport // listingID -> SafetyReport
	transactions []model.RealTransaction

	cacheMu        sync.RWMutex
	cache          map[string]cacheItem
	webhookReplays map[string]time.Time

	streamMu sync.Mutex
	events   []StreamEvent
}

func NewMemoryStore() *MemoryStore {
	s := &MemoryStore{
		buildings:      make(map[uuid.UUID]model.Building),
		pnuToBldg:      make(map[string]uuid.UUID),
		units:          make(map[uuid.UUID]model.PropertyUnit),
		unitKeyToID:    make(map[string]uuid.UUID),
		watches:        make(map[uuid.UUID]model.RegistryWatch),
		listings:       make(map[uuid.UUID]memListing),
		safety:         make(map[uuid.UUID]model.SafetyReport),
		cache:          make(map[string]cacheItem),
		webhookReplays: make(map[string]time.Time),
	}
	s.seed()
	return s
}

func (s *MemoryStore) seed() {
	now := time.Now().UTC()

	bldgs := []model.Building{
		{
			ID:                uuid.MustParse("22222222-2222-2222-2222-222222222201"),
			PNU:               "4311425321105210001",
			Name:              "오창 롯데캐슬 더하이스트",
			RoadAddress:       "충청북도 청주시 청원구 오창읍 중심상업로 42",
			Sido:              "충청북도",
			Sigungu:           "청주시 청원구",
			Eupmyeondong:      "오창읍",
			Lat:               36.7128,
			Lng:               127.4342,
			BuiltYear:         2018,
			TotalFloors:       39,
			IsIllegalBuilding: false,
			OfficialPriceKRW:  310000000,
		},
		{
			ID:                uuid.MustParse("22222222-2222-2222-2222-222222222202"),
			PNU:               "4311425321105480002",
			Name:              "오창 한신더휴 센트럴파크",
			RoadAddress:       "충청북도 청주시 청원구 오창읍 각리1길 25",
			Sido:              "충청북도",
			Sigungu:           "청주시 청원구",
			Eupmyeondong:      "오창읍",
			Lat:               36.7155,
			Lng:               127.4395,
			BuiltYear:         2021,
			TotalFloors:       29,
			IsIllegalBuilding: false,
			OfficialPriceKRW:  290000000,
		},
		{
			ID:                uuid.MustParse("22222222-2222-2222-2222-222222222203"),
			PNU:               "4311310900108120003",
			Name:              "복대 지웰시티 1차",
			RoadAddress:       "충청북도 청주시 흥덕구 대농로 17",
			Sido:              "충청북도",
			Sigungu:           "청주시 흥덕구",
			Eupmyeondong:      "복대동",
			Lat:               36.6422,
			Lng:               127.4278,
			BuiltYear:         2010,
			TotalFloors:       45,
			IsIllegalBuilding: false,
			OfficialPriceKRW:  440000000,
		},
		{
			ID:                uuid.MustParse("22222222-2222-2222-2222-222222222204"),
			PNU:               "4311111200103150004",
			Name:              "용암 현대아이파크",
			RoadAddress:       "충청북도 청주시 상당구 용암북로 120",
			Sido:              "충청북도",
			Sigungu:           "청주시 상당구",
			Eupmyeondong:      "용암동",
			Lat:               36.6184,
			Lng:               127.5031,
			BuiltYear:         2016,
			TotalFloors:       25,
			IsIllegalBuilding: false,
			OfficialPriceKRW:  250000000,
		},
		{
			ID:                uuid.MustParse("22222222-2222-2222-2222-222222222205"),
			PNU:               "4311210400106200005",
			Name:              "산남 리치빌라 (위반건축물 샘플)",
			RoadAddress:       "충청북도 청주시 서원구 산남로 64",
			Sido:              "충청북도",
			Sigungu:           "청주시 서원구",
			Eupmyeondong:      "산남동",
			Lat:               36.6119,
			Lng:               127.4682,
			BuiltYear:         2014,
			TotalFloors:       5,
			IsIllegalBuilding: true,
			OfficialPriceKRW:  120000000,
		},
		{
			ID:                uuid.MustParse("22222222-2222-2222-2222-222222222206"),
			PNU:               "4311110100101200006",
			Name:              "청주시청 센트럴 오피스텔",
			RoadAddress:       "충청북도 청주시 상당구 상당로 155",
			Sido:              "충청북도",
			Sigungu:           "청주시 상당구",
			Eupmyeondong:      "북문로1가",
			Lat:               36.6428,
			Lng:               127.4905,
			BuiltYear:         2022,
			TotalFloors:       18,
			IsIllegalBuilding: false,
			OfficialPriceKRW:  220000000,
		},
	}
	for _, b := range bldgs {
		s.buildings[b.ID] = b
		s.pnuToBldg[b.PNU] = b.ID
	}

	units := []model.PropertyUnit{
		{ID: uuid.MustParse("33333333-3333-3333-3333-333333333301"), BuildingID: uuid.MustParse("22222222-2222-2222-2222-222222222201"), DongHo: "103동 1502호", ExclusiveAreaSqm: 84.97, Floor: 15, AVMEstimatedPriceKRW: 450000000},
		{ID: uuid.MustParse("33333333-3333-3333-3333-333333333302"), BuildingID: uuid.MustParse("22222222-2222-2222-2222-222222222202"), DongHo: "201동 804호", ExclusiveAreaSqm: 74.82, Floor: 8, AVMEstimatedPriceKRW: 400000000},
		{ID: uuid.MustParse("33333333-3333-3333-3333-333333333303"), BuildingID: uuid.MustParse("22222222-2222-2222-2222-222222222203"), DongHo: "101동 2201호", ExclusiveAreaSqm: 99.45, Floor: 22, AVMEstimatedPriceKRW: 650000000},
		{ID: uuid.MustParse("33333333-3333-3333-3333-333333333304"), BuildingID: uuid.MustParse("22222222-2222-2222-2222-222222222204"), DongHo: "105동 603호", ExclusiveAreaSqm: 59.94, Floor: 6, AVMEstimatedPriceKRW: 330000000},
		{ID: uuid.MustParse("33333333-3333-3333-3333-333333333305"), BuildingID: uuid.MustParse("22222222-2222-2222-2222-222222222205"), DongHo: "1동 402호", ExclusiveAreaSqm: 48.50, Floor: 4, AVMEstimatedPriceKRW: 170000000},
		{ID: uuid.MustParse("33333333-3333-3333-3333-333333333306"), BuildingID: uuid.MustParse("22222222-2222-2222-2222-222222222206"), DongHo: "101동 1104호", ExclusiveAreaSqm: 54.80, Floor: 11, AVMEstimatedPriceKRW: 310000000},
	}
	for _, u := range units {
		s.units[u.ID] = u
		s.unitKeyToID[u.BuildingID.String()+"#"+u.DongHo] = u.ID
		s.watches[u.ID] = model.RegistryWatch{
			UnitID:           u.ID,
			RegistryUniqueNo: "REG-" + u.ID.String()[:8],
			WatchStatus:      model.WatchActive,
			LastCheckedAt:    now,
			UpdatedAt:        now,
		}
	}

	listings := []memListing{
		{
			id: uuid.MustParse("44444444-4444-4444-4444-444444444401"), unitID: uuid.MustParse("33333333-3333-3333-3333-333333333301"),
			createdBy: uuid.MustParse("11111111-1111-1111-1111-111111111103"), sourceType: model.SourceB2BAgent, dealType: model.DealJeonse,
			depositKRW: 280000000, monthlyRentKRW: 0, title: "오창 롯데캐슬 34평 남향 로열층 안전 전세",
			description: "선순위 채권 없음, HUG 전세보증보험 가입 가능, 오창 호수공원 도보 5분", agencyLicenseNo: "43114-2023-00102",
			safetyGrade: model.SafetySafe, status: model.StatusActive, createdAt: now, updatedAt: now,
		},
		{
			id: uuid.MustParse("44444444-4444-4444-4444-444444444402"), unitID: uuid.MustParse("33333333-3333-3333-3333-333333333302"),
			createdBy: uuid.MustParse("11111111-1111-1111-1111-111111111102"), sourceType: model.SourceC2COwner, dealType: model.DealJeonse,
			depositKRW: 260000000, monthlyRentKRW: 0, title: "오창 한신더휴 집주인 직거래 전세 (근저당 잔금말소 조건)",
			description: "소유자 본인 인증 완료, 선순위 근저당 4천만원 잔금일 동시 말소 특약 가능", ownerName: "이임대",
			safetyGrade: model.SafetyCaution, status: model.StatusActive, createdAt: now, updatedAt: now,
		},
		{
			id: uuid.MustParse("44444444-4444-4444-4444-444444444403"), unitID: uuid.MustParse("33333333-3333-3333-3333-333333333303"),
			createdBy: uuid.MustParse("11111111-1111-1111-1111-111111111103"), sourceType: model.SourceB2BAgent, dealType: model.DealSale,
			depositKRW: 620000000, monthlyRentKRW: 0, title: "복대 지웰시티 1차 39평 급매",
			description: "현대백화점·솔밭공원 인접, 등기부 깨끗한 정상 매물", agencyLicenseNo: "43114-2023-00102",
			safetyGrade: model.SafetySafe, status: model.StatusActive, createdAt: now, updatedAt: now,
		},
		{
			id: uuid.MustParse("44444444-4444-4444-4444-444444444404"), unitID: uuid.MustParse("33333333-3333-3333-3333-333333333304"),
			createdBy: uuid.MustParse("11111111-1111-1111-1111-111111111103"), sourceType: model.SourceB2BAgent, dealType: model.DealMonthly,
			depositKRW: 30000000, monthlyRentKRW: 750000, title: "용암 현대아이파크 24평 올수리 월세",
			description: "즉시 입주 가능, 학원가 및 버스정류장 도보 3분", agencyLicenseNo: "43114-2023-00102",
			safetyGrade: model.SafetySafe, status: model.StatusActive, createdAt: now, updatedAt: now,
		},
		{
			id: uuid.MustParse("44444444-4444-4444-4444-444444444405"), unitID: uuid.MustParse("33333333-3333-3333-3333-333333333305"),
			createdBy: uuid.MustParse("11111111-1111-1111-1111-111111111102"), sourceType: model.SourceC2COwner, dealType: model.DealJeonse,
			depositKRW: 145000000, monthlyRentKRW: 0, title: "산남동 빌라 전세 (위반건축물/압류 경보 샘플)",
			description: "건축물대장 위반건축물 등재 및 전세가율 85% 초과 주의 대상", ownerName: "이임대",
			safetyGrade: model.SafetyDanger, status: model.StatusActive, createdAt: now, updatedAt: now,
		},
		{
			id: uuid.MustParse("44444444-4444-4444-4444-444444444406"), unitID: uuid.MustParse("33333333-3333-3333-3333-333333333306"),
			createdBy: uuid.MustParse("11111111-1111-1111-1111-111111111103"), sourceType: model.SourceB2BAgent, dealType: model.DealJeonse,
			depositKRW: 195000000, monthlyRentKRW: 0, title: "청주시청 앞 센트럴 오피스텔 16평 안전 전세",
			description: "청주시청 도보 2분, 선순위 채권 없는 안전 전세 매물", agencyLicenseNo: "43114-2023-00102",
			safetyGrade: model.SafetySafe, status: model.StatusActive, createdAt: now, updatedAt: now,
		},
	}
	for _, l := range listings {
		s.listings[l.id] = l
	}

	reports := []model.SafetyReport{
		{ID: uuid.MustParse("55555555-5555-5555-5555-555555555501"), ListingID: uuid.MustParse("44444444-4444-4444-4444-444444444401"), TotalSeniorDebtKRW: 0, JeonseRatio: 0.622, RiskRatio: 0.622, OwnerMatched: true, HasSeizureOrTrust: false, IsIllegalBuilding: false, HUGEligible: true, HUGMaxDepositKRW: 390600000, SafetyGrade: model.SafetySafe, SummaryReason: "선순위 채권 없음, 공시가격 126% 한도 이내, 등기부 정상", VerifiedAt: now},
		{ID: uuid.MustParse("55555555-5555-5555-5555-555555555502"), ListingID: uuid.MustParse("44444444-4444-4444-4444-444444444402"), TotalSeniorDebtKRW: 40000000, JeonseRatio: 0.750, RiskRatio: 0.750, OwnerMatched: true, HasSeizureOrTrust: false, IsIllegalBuilding: false, HUGEligible: true, HUGMaxDepositKRW: 365400000, SafetyGrade: model.SafetyCaution, SummaryReason: "선순위 근저당 4,000만원 존재 (잔금 시 말소 특약 권장)", VerifiedAt: now},
		{ID: uuid.MustParse("55555555-5555-5555-5555-555555555503"), ListingID: uuid.MustParse("44444444-4444-4444-4444-444444444403"), TotalSeniorDebtKRW: 0, JeonseRatio: 0.000, RiskRatio: 0.000, OwnerMatched: true, HasSeizureOrTrust: false, IsIllegalBuilding: false, HUGEligible: false, HUGMaxDepositKRW: 554400000, SafetyGrade: model.SafetySafe, SummaryReason: "매매 물건 선순위 채권 없음, 등기 소유자 정상", VerifiedAt: now},
		{ID: uuid.MustParse("55555555-5555-5555-5555-555555555504"), ListingID: uuid.MustParse("44444444-4444-4444-4444-444444444404"), TotalSeniorDebtKRW: 0, JeonseRatio: 0.091, RiskRatio: 0.091, OwnerMatched: true, HasSeizureOrTrust: false, IsIllegalBuilding: false, HUGEligible: false, HUGMaxDepositKRW: 315000000, SafetyGrade: model.SafetySafe, SummaryReason: "소액 보증금 월세 물건, 선순위 채권 없음", VerifiedAt: now},
		{ID: uuid.MustParse("55555555-5555-5555-5555-555555555505"), ListingID: uuid.MustParse("44444444-4444-4444-4444-444444444405"), TotalSeniorDebtKRW: 30000000, JeonseRatio: 1.029, RiskRatio: 1.029, OwnerMatched: true, HasSeizureOrTrust: true, IsIllegalBuilding: true, HUGEligible: false, HUGMaxDepositKRW: 151200000, SafetyGrade: model.SafetyDanger, SummaryReason: "위반건축물 등재 및 가압류 이력 감지, 보증보험 가입 불가", VerifiedAt: now},
		{ID: uuid.MustParse("55555555-5555-5555-5555-555555555506"), ListingID: uuid.MustParse("44444444-4444-4444-4444-444444444406"), TotalSeniorDebtKRW: 0, JeonseRatio: 0.629, RiskRatio: 0.629, OwnerMatched: true, HasSeizureOrTrust: false, IsIllegalBuilding: false, HUGEligible: true, HUGMaxDepositKRW: 277200000, SafetyGrade: model.SafetySafe, SummaryReason: "선순위 채권 없음, 공시가격 126% 한도 이내, 등기부 정상", VerifiedAt: now},
	}
	for _, r := range reports {
		s.safety[r.ListingID] = r
	}

	s.transactions = []model.RealTransaction{
		{ID: 1, PNU: "4311425321105210001", DealType: model.DealSale, ExclusiveAreaSqm: 84.97, PriceKRW: 442000000, ContractDate: "2025-09-15"},
		{ID: 2, PNU: "4311425321105210001", DealType: model.DealJeonse, ExclusiveAreaSqm: 84.97, PriceKRW: 275000000, ContractDate: "2026-01-20"},
		{ID: 3, PNU: "4311425321105480002", DealType: model.DealSale, ExclusiveAreaSqm: 74.82, PriceKRW: 395000000, ContractDate: "2025-11-08"},
		{ID: 4, PNU: "4311310900108120003", DealType: model.DealSale, ExclusiveAreaSqm: 99.45, PriceKRW: 635000000, ContractDate: "2026-02-12"},
		{ID: 5, PNU: "4311111200103150004", DealType: model.DealSale, ExclusiveAreaSqm: 59.94, PriceKRW: 325000000, ContractDate: "2024-12-03"},
		{ID: 6, PNU: "4311110100101200006", DealType: model.DealJeonse, ExclusiveAreaSqm: 54.80, PriceKRW: 190000000, ContractDate: "2026-01-10"},
	}
}

func (s *MemoryStore) Ping(_ context.Context) error {
	return nil
}

func (s *MemoryStore) toSummaryLocked(l memListing, b model.Building, u model.PropertyUnit) model.ListingSummary {
	return model.ListingSummary{
		ID:               l.id,
		UnitID:           u.ID,
		PNU:              b.PNU,
		DongHo:           u.DongHo,
		BuildingName:     b.Name,
		RoadAddress:      b.RoadAddress,
		Eupmyeondong:     b.Eupmyeondong,
		Lat:              b.Lat,
		Lng:              b.Lng,
		SourceType:       l.sourceType,
		DealType:         l.dealType,
		DepositKRW:       l.depositKRW,
		MonthlyRentKRW:   l.monthlyRentKRW,
		ExclusiveAreaSqm: u.ExclusiveAreaSqm,
		Floor:            u.Floor,
		SafetyGrade:      l.safetyGrade,
		Status:           l.status,
		Title:            l.title,
		Description:      l.description,
		AgencyLicenseNo:  l.agencyLicenseNo,
		OwnerName:        l.ownerName,
	}
}

func matchesFilters(l memListing, b model.Building, dealType *model.DealType, maxDeposit *int64, safetyOnly bool, region string) bool {
	if l.status != model.StatusActive {
		return false
	}
	if dealType != nil && l.dealType != *dealType {
		return false
	}
	if maxDeposit != nil && l.depositKRW > *maxDeposit {
		return false
	}
	if safetyOnly && l.safetyGrade == model.SafetyDanger {
		return false
	}
	if region != "" {
		r := strings.TrimSpace(region)
		if !strings.Contains(b.Sido, r) && !strings.Contains(b.Sigungu, r) && !strings.Contains(b.Eupmyeondong, r) && !strings.Contains(b.RoadAddress, r) {
			return false
		}
	}
	return true
}

func (s *MemoryStore) GetViewportClusters(_ context.Context, q model.ViewportQuery) ([]model.RegionCluster, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	type agg struct {
		sido, sigungu, eup string
		count              int
		sumDeposit         int64
		sumLat, sumLng     float64
	}
	groups := make(map[string]*agg)

	for _, l := range s.listings {
		u := s.units[l.unitID]
		b := s.buildings[u.BuildingID]
		if !matchesFilters(l, b, q.DealType, q.MaxDeposit, q.SafetyOnly, q.Region) {
			continue
		}
		if b.Lat < q.SWLat || b.Lat > q.NELat || b.Lng < q.SWLng || b.Lng > q.NELng {
			continue
		}
		key := b.Sido + "|" + b.Sigungu + "|" + b.Eupmyeondong
		g, ok := groups[key]
		if !ok {
			g = &agg{sido: b.Sido, sigungu: b.Sigungu, eup: b.Eupmyeondong}
			groups[key] = g
		}
		g.count++
		g.sumDeposit += l.depositKRW
		g.sumLat += b.Lat
		g.sumLng += b.Lng
	}

	out := make([]model.RegionCluster, 0, len(groups))
	for _, g := range groups {
		out = append(out, model.RegionCluster{
			Sido:          g.sido,
			Sigungu:       g.sigungu,
			Eupmyeondong:  g.eup,
			ListingCount:  g.count,
			AvgDepositKRW: g.sumDeposit / int64(g.count),
			Lat:           g.sumLat / float64(g.count),
			Lng:           g.sumLng / float64(g.count),
		})
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Eupmyeondong < out[j].Eupmyeondong
	})
	return out, nil
}

func (s *MemoryStore) GetViewportListings(_ context.Context, q model.ViewportQuery, limit int) ([]model.ListingSummary, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]model.ListingSummary, 0)
	for _, l := range s.listings {
		u := s.units[l.unitID]
		b := s.buildings[u.BuildingID]
		if !matchesFilters(l, b, q.DealType, q.MaxDeposit, q.SafetyOnly, q.Region) {
			continue
		}
		if b.Lat < q.SWLat || b.Lat > q.NELat || b.Lng < q.SWLng || b.Lng > q.NELng {
			continue
		}
		out = append(out, s.toSummaryLocked(l, b, u))
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].ID.String() < out[j].ID.String()
	})
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func (s *MemoryStore) GetRadiusListings(_ context.Context, q model.RadiusQuery) ([]model.ListingSummary, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]model.ListingSummary, 0)
	for _, l := range s.listings {
		u := s.units[l.unitID]
		b := s.buildings[u.BuildingID]
		if !matchesFilters(l, b, q.DealType, q.MaxDeposit, q.SafetyOnly, q.Region) {
			continue
		}
		dist := HaversineDistanceM(q.Lat, q.Lng, b.Lat, b.Lng)
		if dist <= q.RadiusM {
			summary := s.toSummaryLocked(l, b, u)
			d := math.Round(dist*100) / 100
			summary.DistM = &d
			out = append(out, summary)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return *out[i].DistM < *out[j].DistM
	})
	return out, nil
}

func (s *MemoryStore) GetListingDetail(_ context.Context, id uuid.UUID) (*model.ListingDetailResponse, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	l, ok := s.listings[id]
	if !ok {
		return nil, ErrNotFound
	}
	u := s.units[l.unitID]
	b := s.buildings[u.BuildingID]
	summary := s.toSummaryLocked(l, b, u)
	sr := s.safety[l.id]

	txs := make([]model.RealTransaction, 0)
	for _, tx := range s.transactions {
		if tx.PNU == b.PNU {
			txs = append(txs, tx)
		}
	}

	return &model.ListingDetailResponse{
		ListingSummary: summary,
		Listing:        summary,
		Building: model.BuildingDetail{
			Name:                 b.Name,
			BuiltYear:            b.BuiltYear,
			TotalFloors:          b.TotalFloors,
			OfficialPriceKRW:     b.OfficialPriceKRW,
			AVMEstimatedPriceKRW: u.AVMEstimatedPriceKRW,
		},
		SafetyReport:     sr,
		RealTransactions: txs,
	}, nil
}

func (s *MemoryStore) CreateListing(_ context.Context, p CreateListingParams) (*CreateListingResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().UTC()

	// 1. Find or create building by PNU
	bldgID, ok := s.pnuToBldg[p.PNU]
	if !ok {
		bldgID = uuid.New()
		lat := p.Lat
		lng := p.Lng
		if lat == 0 && lng == 0 {
			lat = 36.7128
			lng = 127.4342
		}
		sido := p.Sido
		if sido == "" {
			sido = "충청북도"
		}
		sigungu := p.Sigungu
		if sigungu == "" {
			sigungu = "청주시"
		}
		eup := p.Eupmyeondong
		if eup == "" {
			eup = "오창읍"
		}
		bName := p.BuildingName
		if bName == "" {
			bName = p.RoadAddress
		}
		b := model.Building{
			ID:                bldgID,
			PNU:               p.PNU,
			Name:              bName,
			RoadAddress:       p.RoadAddress,
			Sido:              sido,
			Sigungu:           sigungu,
			Eupmyeondong:      eup,
			Lat:               lat,
			Lng:               lng,
			BuiltYear:         2020,
			TotalFloors:       20,
			IsIllegalBuilding: p.IsIllegalBuilding,
			OfficialPriceKRW:  p.OfficialPriceKRW,
		}
		s.buildings[bldgID] = b
		s.pnuToBldg[p.PNU] = bldgID
	} else if p.IsIllegalBuilding || p.OfficialPriceKRW > 0 {
		b := s.buildings[bldgID]
		if p.IsIllegalBuilding {
			b.IsIllegalBuilding = true
		}
		if p.OfficialPriceKRW > 0 {
			b.OfficialPriceKRW = p.OfficialPriceKRW
		}
		s.buildings[bldgID] = b
	}

	// 2. Find or create property_unit by (building_id, dong_ho)
	unitKey := bldgID.String() + "#" + p.DongHo
	unitID, ok := s.unitKeyToID[unitKey]
	if !ok {
		unitID = uuid.New()
		floor := p.Floor
		if floor == 0 {
			floor = 1
		}
		u := model.PropertyUnit{
			ID:                   unitID,
			BuildingID:           bldgID,
			DongHo:               p.DongHo,
			ExclusiveAreaSqm:     p.ExclusiveAreaSqm,
			Floor:                floor,
			AVMEstimatedPriceKRW: p.AVMEstimatedKRW,
		}
		s.units[unitID] = u
		s.unitKeyToID[unitKey] = unitID
	} else if p.AVMEstimatedKRW > 0 {
		u := s.units[unitID]
		u.AVMEstimatedPriceKRW = p.AVMEstimatedKRW
		s.units[unitID] = u
	}

	// 3. Upsert registry_watch
	s.watches[unitID] = model.RegistryWatch{
		UnitID:                  unitID,
		RegistryUniqueNo:        "REG-" + unitID.String()[:8],
		WatchStatus:             model.WatchActive,
		EncryptedRightsSnapshot: p.EncryptedSnapshot,
		LastCheckedAt:           now,
		UpdatedAt:               now,
	}

	// 4. Create listing in ACTIVE state (post-verification)
	listingID := uuid.New()
	title := p.Title
	if title == "" {
		title = s.buildings[bldgID].Name + " " + p.DongHo
	}
	l := memListing{
		id:              listingID,
		unitID:          unitID,
		createdBy:       p.UserID,
		sourceType:      p.SourceType,
		dealType:        p.DealType,
		depositKRW:      p.DepositKRW,
		monthlyRentKRW:  p.MonthlyRentKRW,
		title:           title,
		description:     p.Description,
		agencyLicenseNo: p.AgencyLicenseNo,
		ownerName:       p.OwnerName,
		safetyGrade:     p.SafetyReport.SafetyGrade,
		status:          model.StatusActive,
		createdAt:       now,
		updatedAt:       now,
	}
	s.listings[listingID] = l

	// 5. Save safety_report
	sr := p.SafetyReport
	if sr.ID == uuid.Nil {
		sr.ID = uuid.New()
	}
	sr.ListingID = listingID
	if sr.VerifiedAt.IsZero() {
		sr.VerifiedAt = now
	}
	s.safety[listingID] = sr

	return &CreateListingResult{
		ListingID: listingID,
		UnitID:    unitID,
		Status:    model.StatusActive,
	}, nil
}

func isAllowedTransition(prev, next model.ListingStatus) bool {
	if prev == model.StatusSold || prev == model.StatusExpired {
		return false
	}
	return next.IsValidTarget()
}

func (s *MemoryStore) GetListingCreatedBy(_ context.Context, id uuid.UUID) (uuid.UUID, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	l, ok := s.listings[id]
	if !ok {
		return uuid.Nil, ErrNotFound
	}
	return l.createdBy, nil
}

func (s *MemoryStore) UpdateListingStatus(_ context.Context, id uuid.UUID, newStatus model.ListingStatus) (*UpdateStatusResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	l, ok := s.listings[id]
	if !ok {
		return nil, ErrNotFound
	}
	if !isAllowedTransition(l.status, newStatus) {
		return nil, ErrInvalidTransition
	}

	prev := l.status
	l.status = newStatus
	l.updatedAt = time.Now().UTC()
	s.listings[id] = l

	activeCount := 0
	for _, item := range s.listings {
		if item.unitID == l.unitID && item.status.IsActiveForWatch() {
			activeCount++
		}
	}

	unsubscribed := false
	if activeCount == 0 {
		if w, exists := s.watches[l.unitID]; exists {
			w.WatchStatus = model.WatchCanceled
			w.UpdatedAt = time.Now().UTC()
			s.watches[l.unitID] = w
		}
		unsubscribed = true
	}

	u := s.units[l.unitID]
	b := s.buildings[u.BuildingID]

	return &UpdateStatusResult{
		ListingID:            id,
		UnitID:               l.unitID,
		PNU:                  b.PNU,
		DongHo:               u.DongHo,
		PreviousStatus:       prev,
		NewStatus:            newStatus,
		RegistryUnsubscribed: unsubscribed,
	}, nil
}

func (s *MemoryStore) GetUnitListingsForWebhook(_ context.Context, pnu, dongHo string) (uuid.UUID, []UnitListingSnapshot, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	bldgID, ok := s.pnuToBldg[pnu]
	if !ok {
		return uuid.Nil, nil, ErrNotFound
	}
	unitID, ok := s.unitKeyToID[bldgID.String()+"#"+dongHo]
	if !ok {
		return uuid.Nil, nil, ErrNotFound
	}

	b := s.buildings[bldgID]
	u := s.units[unitID]

	snaps := make([]UnitListingSnapshot, 0)
	for _, l := range s.listings {
		if l.unitID == unitID {
			snaps = append(snaps, UnitListingSnapshot{
				ListingID:         l.id,
				DealType:          l.dealType,
				DepositKRW:        l.depositKRW,
				AVMEstimatedKRW:   u.AVMEstimatedPriceKRW,
				OfficialPriceKRW:  b.OfficialPriceKRW,
				IsIllegalBuilding: b.IsIllegalBuilding,
			})
		}
	}
	return unitID, snaps, nil
}

func (s *MemoryStore) ApplyWebhookSafetyUpdate(_ context.Context, unitID uuid.UUID, reports []model.SafetyReport, _ model.SafetyGrade, encryptedSnapshot []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().UTC()
	updated := 0
	for _, r := range reports {
		if l, ok := s.listings[r.ListingID]; ok {
			l.safetyGrade = r.SafetyGrade
			l.updatedAt = now
			s.listings[r.ListingID] = l
			s.safety[r.ListingID] = r
			updated++
		}
	}

	if w, ok := s.watches[unitID]; ok {
		w.EncryptedRightsSnapshot = encryptedSnapshot
		w.LastCheckedAt = now
		w.UpdatedAt = now
		s.watches[unitID] = w
	}
	return updated, nil
}

// GetWatchStatus is a helper for tests to verify auto-unsubscribe behavior.
func (s *MemoryStore) GetWatchStatus(unitID uuid.UUID) (model.WatchStatus, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	w, ok := s.watches[unitID]
	return w.WatchStatus, ok
}

// CacheRepo implementation

func cacheKey(pnu, dongHo string) string {
	return "registry:pnu:" + pnu + ":" + dongHo
}

func (s *MemoryStore) GetRegistryCache(_ context.Context, pnu, dongHo string) (*model.RegistryCacheEntry, bool, error) {
	s.cacheMu.RLock()
	defer s.cacheMu.RUnlock()

	item, ok := s.cache[cacheKey(pnu, dongHo)]
	if !ok || time.Now().After(item.expiresAt) {
		return nil, false, nil
	}
	entryCopy := item.entry
	return &entryCopy, true, nil
}

func (s *MemoryStore) SetRegistryCache(_ context.Context, entry model.RegistryCacheEntry, ttl time.Duration) error {
	s.cacheMu.Lock()
	defer s.cacheMu.Unlock()

	s.cache[cacheKey(entry.PNU, entry.DongHo)] = cacheItem{
		entry:     entry,
		expiresAt: time.Now().Add(ttl),
	}
	return nil
}

func (s *MemoryStore) DeleteRegistryCache(_ context.Context, pnu, dongHo string) error {
	s.cacheMu.Lock()
	defer s.cacheMu.Unlock()

	delete(s.cache, cacheKey(pnu, dongHo))
	return nil
}

func (s *MemoryStore) ClaimWebhookReplay(_ context.Context, key string, ttl time.Duration) (bool, error) {
	s.cacheMu.Lock()
	defer s.cacheMu.Unlock()

	now := time.Now()
	for k, exp := range s.webhookReplays {
		if !now.Before(exp) {
			delete(s.webhookReplays, k)
		}
	}
	if exp, exists := s.webhookReplays[key]; exists && now.Before(exp) {
		return false, nil
	}
	s.webhookReplays[key] = now.Add(ttl)
	return true, nil
}

// StreamPublisher implementation

func (s *MemoryStore) Publish(_ context.Context, stream string, payload map[string]any) error {
	s.streamMu.Lock()
	defer s.streamMu.Unlock()

	s.events = append(s.events, StreamEvent{Stream: stream, Payload: payload})
	return nil
}

func (s *MemoryStore) Events() []StreamEvent {
	s.streamMu.Lock()
	defer s.streamMu.Unlock()
	cp := make([]StreamEvent, len(s.events))
	copy(cp, s.events)
	return cp
}
