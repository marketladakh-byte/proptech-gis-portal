-- PropTech GIS Portal DDS v1.0 Schema & Cheongju/Ochang Seed Data
CREATE EXTENSION IF NOT EXISTS postgis;
CREATE EXTENSION IF NOT EXISTS pgcrypto;

-- 1. Users (RBAC + Encrypted Phone PII)
CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email VARCHAR(255) UNIQUE NOT NULL,
    name VARCHAR(100) NOT NULL,
    role VARCHAR(20) NOT NULL CHECK (role IN ('BUYER', 'OWNER', 'AGENT', 'ADMIN')),
    phone_encrypted BYTEA,
    agency_license_no VARCHAR(64),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 2. Buildings (PNU 19-char Master + PostGIS Geometry)
CREATE TABLE IF NOT EXISTS buildings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    pnu VARCHAR(19) UNIQUE NOT NULL,
    name VARCHAR(200) NOT NULL,
    road_address VARCHAR(300) NOT NULL,
    sido VARCHAR(50) NOT NULL,
    sigungu VARCHAR(50) NOT NULL,
    eupmyeondong VARCHAR(50) NOT NULL,
    location GEOMETRY(Point, 4326) NOT NULL,
    parcel_poly GEOMETRY(Polygon, 4326),
    built_year INT NOT NULL,
    total_floors INT NOT NULL,
    is_illegal_building BOOLEAN NOT NULL DEFAULT FALSE,
    official_price_krw BIGINT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_buildings_location
    ON buildings USING GIST (location);
CREATE INDEX IF NOT EXISTS idx_buildings_parcel_poly
    ON buildings USING GIST (parcel_poly);
CREATE INDEX IF NOT EXISTS idx_buildings_region
    ON buildings (sido, sigungu, eupmyeondong);

-- 3. Property Units (Deduplication & Registry Watch Unit)
CREATE TABLE IF NOT EXISTS property_units (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    building_id UUID NOT NULL REFERENCES buildings(id) ON DELETE CASCADE,
    dong_ho VARCHAR(64) NOT NULL,
    exclusive_area_sqm DOUBLE PRECISION NOT NULL,
    floor INT NOT NULL,
    avm_estimated_price_krw BIGINT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (building_id, dong_ho)
);

CREATE INDEX IF NOT EXISTS idx_property_units_building_dong_ho
    ON property_units (building_id, dong_ho);

-- 4. Registry Watches (Continuous Registry Monitoring)
CREATE TABLE IF NOT EXISTS registry_watches (
    unit_id UUID PRIMARY KEY REFERENCES property_units(id) ON DELETE CASCADE,
    registry_unique_no VARCHAR(64) NOT NULL,
    watch_status VARCHAR(20) NOT NULL CHECK (watch_status IN ('ACTIVE', 'PAUSED', 'CANCELED')),
    encrypted_rights_snapshot BYTEA,
    last_checked_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_registry_watches_status
    ON registry_watches (watch_status, last_checked_at);

-- 5. Listings (Unified B2B_AGENT + C2C_OWNER)
CREATE TABLE IF NOT EXISTS listings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    unit_id UUID NOT NULL REFERENCES property_units(id) ON DELETE CASCADE,
    created_by UUID NOT NULL REFERENCES users(id),
    source_type VARCHAR(20) NOT NULL CHECK (source_type IN ('B2B_AGENT', 'C2C_OWNER')),
    deal_type VARCHAR(16) NOT NULL CHECK (deal_type IN ('SALE', 'JEONSE', 'MONTHLY')),
    deposit_krw BIGINT NOT NULL,
    monthly_rent_krw INT NOT NULL DEFAULT 0,
    title VARCHAR(200) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    agency_license_no VARCHAR(64),
    owner_name VARCHAR(100),
    safety_grade VARCHAR(16) NOT NULL CHECK (safety_grade IN ('SAFE', 'CAUTION', 'DANGER')),
    status VARCHAR(20) NOT NULL CHECK (status IN ('VERIFYING', 'ACTIVE', 'RESERVED', 'SOLD', 'EXPIRED', 'HIDDEN')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_listings_status_deal_safety
    ON listings (status, deal_type, safety_grade);
CREATE INDEX IF NOT EXISTS idx_listings_unit_id
    ON listings (unit_id);

-- 6. Safety Reports (Immutable Verification Snapshot per Listing)
CREATE TABLE IF NOT EXISTS safety_reports (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    listing_id UUID UNIQUE NOT NULL REFERENCES listings(id) ON DELETE CASCADE,
    total_senior_debt_krw BIGINT NOT NULL DEFAULT 0,
    jeonse_ratio DOUBLE PRECISION NOT NULL DEFAULT 0,
    owner_matched BOOLEAN NOT NULL DEFAULT TRUE,
    has_seizure_or_trust BOOLEAN NOT NULL DEFAULT FALSE,
    is_illegal_building BOOLEAN NOT NULL DEFAULT FALSE,
    hug_eligible BOOLEAN NOT NULL DEFAULT TRUE,
    hug_max_deposit_krw BIGINT NOT NULL DEFAULT 0,
    safety_grade VARCHAR(16) NOT NULL CHECK (safety_grade IN ('SAFE', 'CAUTION', 'DANGER')),
    summary_reason TEXT NOT NULL DEFAULT '',
    verified_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_safety_reports_listing_id
    ON safety_reports (listing_id);

-- 7. Partitioned Real Transactions (Yearly Range Partitions + Default)
CREATE TABLE IF NOT EXISTS real_transactions (
    id BIGSERIAL,
    pnu VARCHAR(19) NOT NULL,
    deal_type VARCHAR(16) NOT NULL CHECK (deal_type IN ('SALE', 'JEONSE', 'MONTHLY')),
    exclusive_area_sqm DOUBLE PRECISION NOT NULL,
    price_krw BIGINT NOT NULL,
    contract_date DATE NOT NULL,
    PRIMARY KEY (id, contract_date)
) PARTITION BY RANGE (contract_date);

CREATE TABLE IF NOT EXISTS real_transactions_2024
    PARTITION OF real_transactions
    FOR VALUES FROM ('2024-01-01') TO ('2025-01-01');

CREATE TABLE IF NOT EXISTS real_transactions_2025
    PARTITION OF real_transactions
    FOR VALUES FROM ('2025-01-01') TO ('2026-01-01');

CREATE TABLE IF NOT EXISTS real_transactions_2026
    PARTITION OF real_transactions
    FOR VALUES FROM ('2026-01-01') TO ('2027-01-01');

CREATE TABLE IF NOT EXISTS real_transactions_default
    PARTITION OF real_transactions
    DEFAULT;

CREATE INDEX IF NOT EXISTS idx_real_transactions_pnu_date
    ON real_transactions (pnu, contract_date DESC);

-- 8. Region Listing Clusters Materialized View (Zoom 1-11)
CREATE MATERIALIZED VIEW IF NOT EXISTS mv_region_listing_clusters AS
SELECT
    b.sido,
    b.sigungu,
    b.eupmyeondong,
    COUNT(l.id) AS listing_count,
    ROUND(AVG(l.deposit_krw))::BIGINT AS avg_deposit_krw,
    ST_Centroid(ST_Collect(b.location)) AS center_geom
FROM listings l
JOIN property_units u ON u.id = l.unit_id
JOIN buildings b ON b.id = u.building_id
WHERE l.status = 'ACTIVE'
GROUP BY b.sido, b.sigungu, b.eupmyeondong;

CREATE UNIQUE INDEX IF NOT EXISTS idx_mv_region_clusters_key
    ON mv_region_listing_clusters (sido, sigungu, eupmyeondong);

-- ============================================================================
-- Seed Data: Cheongju / Ochang (SAFE, CAUTION, DANGER & SALE, JEONSE, MONTHLY)
-- ============================================================================

INSERT INTO users (id, email, name, role, phone_encrypted, agency_license_no) VALUES
    ('11111111-1111-1111-1111-111111111101', 'buyer@cheongju.kr', '김실수', 'BUYER', decode('70686f6e655f6275796572', 'hex'), NULL),
    ('11111111-1111-1111-1111-111111111102', 'owner@cheongju.kr', '이임대', 'OWNER', decode('70686f6e655f6f776e6572', 'hex'), NULL),
    ('11111111-1111-1111-1111-111111111103', 'agent.ochang@cheongju.kr', '박중개', 'AGENT', decode('70686f6e655f6167656e74', 'hex'), '43114-2023-00102'),
    ('11111111-1111-1111-1111-111111111104', 'admin@proptech.kr', '최운영', 'ADMIN', decode('70686f6e655f61646d696e', 'hex'), NULL)
ON CONFLICT (id) DO NOTHING;

INSERT INTO buildings (id, pnu, name, road_address, sido, sigungu, eupmyeondong, location, parcel_poly, built_year, total_floors, is_illegal_building, official_price_krw) VALUES
    (
        '22222222-2222-2222-2222-222222222201',
        '4311425321105210001',
        '오창 롯데캐슬 더하이스트',
        '충청북도 청주시 청원구 오창읍 중심상업로 42',
        '충청북도', '청주시 청원구', '오창읍',
        ST_SetSRID(ST_MakePoint(127.4342, 36.7128), 4326),
        ST_GeomFromText('POLYGON((127.4337 36.7123, 127.4347 36.7123, 127.4347 36.7133, 127.4337 36.7133, 127.4337 36.7123))', 4326),
        2018, 39, FALSE, 310000000
    ),
    (
        '22222222-2222-2222-2222-222222222202',
        '4311425321105480002',
        '오창 한신더휴 센트럴파크',
        '충청북도 청주시 청원구 오창읍 각리1길 25',
        '충청북도', '청주시 청원구', '오창읍',
        ST_SetSRID(ST_MakePoint(127.4395, 36.7155), 4326),
        ST_GeomFromText('POLYGON((127.4390 36.7150, 127.4400 36.7150, 127.4400 36.7160, 127.4390 36.7160, 127.4390 36.7150))', 4326),
        2021, 29, FALSE, 290000000
    ),
    (
        '22222222-2222-2222-2222-222222222203',
        '4311310900108120003',
        '복대 지웰시티 1차',
        '충청북도 청주시 흥덕구 대농로 17',
        '충청북도', '청주시 흥덕구', '복대동',
        ST_SetSRID(ST_MakePoint(127.4278, 36.6422), 4326),
        ST_GeomFromText('POLYGON((127.4273 36.6417, 127.4283 36.6417, 127.4283 36.6427, 127.4273 36.6427, 127.4273 36.6417))', 4326),
        2010, 45, FALSE, 440000000
    ),
    (
        '22222222-2222-2222-2222-222222222204',
        '4311111200103150004',
        '용암 현대아이파크',
        '충청북도 청주시 상당구 용암북로 120',
        '충청북도', '청주시 상당구', '용암동',
        ST_SetSRID(ST_MakePoint(127.5031, 36.6184), 4326),
        ST_GeomFromText('POLYGON((127.5026 36.6179, 127.5036 36.6179, 127.5036 36.6189, 127.5026 36.6189, 127.5026 36.6179))', 4326),
        2016, 25, FALSE, 250000000
    ),
    (
        '22222222-2222-2222-2222-222222222205',
        '4311210400106200005',
        '산남 리치빌라 (위반건축물 샘플)',
        '충청북도 청주시 서원구 산남로 64',
        '충청북도', '청주시 서원구', '산남동',
        ST_SetSRID(ST_MakePoint(127.4682, 36.6119), 4326),
        ST_GeomFromText('POLYGON((127.4678 36.6115, 127.4686 36.6115, 127.4686 36.6123, 127.4678 36.6123, 127.4678 36.6115))', 4326),
        2014, 5, TRUE, 120000000
    ),
    (
        '22222222-2222-2222-2222-222222222206',
        '4311110100101200006',
        '청주시청 센트럴 오피스텔',
        '충청북도 청주시 상당구 상당로 155',
        '충청북도', '청주시 상당구', '북문로1가',
        ST_SetSRID(ST_MakePoint(127.4905, 36.6428), 4326),
        ST_GeomFromText('POLYGON((127.4900 36.6423, 127.4910 36.6423, 127.4910 36.6433, 127.4900 36.6433, 127.4900 36.6423))', 4326),
        2022, 18, FALSE, 220000000
    )
ON CONFLICT (id) DO NOTHING;

INSERT INTO property_units (id, building_id, dong_ho, exclusive_area_sqm, floor, avm_estimated_price_krw) VALUES
    ('33333333-3333-3333-3333-333333333301', '22222222-2222-2222-2222-222222222201', '103동 1502호', 84.97, 15, 450000000),
    ('33333333-3333-3333-3333-333333333302', '22222222-2222-2222-2222-222222222202', '201동 804호', 74.82, 8, 400000000),
    ('33333333-3333-3333-3333-333333333303', '22222222-2222-2222-2222-222222222203', '101동 2201호', 99.45, 22, 650000000),
    ('33333333-3333-3333-3333-333333333304', '22222222-2222-2222-2222-222222222204', '105동 603호', 59.94, 6, 330000000),
    ('33333333-3333-3333-3333-333333333305', '22222222-2222-2222-2222-222222222205', '1동 402호', 48.50, 4, 170000000),
    ('33333333-3333-3333-3333-333333333306', '22222222-2222-2222-2222-222222222206', '101동 1104호', 54.80, 11, 310000000)
ON CONFLICT (id) DO NOTHING;

INSERT INTO registry_watches (unit_id, registry_unique_no, watch_status, encrypted_rights_snapshot) VALUES
    ('33333333-3333-3333-3333-333333333301', '1601-2018-041101', 'ACTIVE', decode('7b22736e617073686f74223a22636c65616e227d', 'hex')),
    ('33333333-3333-3333-3333-333333333302', '1601-2021-082202', 'ACTIVE', decode('7b22736e617073686f74223a226d6f727467616765227d', 'hex')),
    ('33333333-3333-3333-3333-333333333303', '1601-2010-019303', 'ACTIVE', decode('7b22736e617073686f74223a22636c65616e227d', 'hex')),
    ('33333333-3333-3333-3333-333333333304', '1601-2016-051404', 'ACTIVE', decode('7b22736e617073686f74223a22636c65616e227d', 'hex')),
    ('33333333-3333-3333-3333-333333333305', '1601-2014-077505', 'ACTIVE', decode('7b22736e617073686f74223a227365697a757265227d', 'hex')),
    ('33333333-3333-3333-3333-333333333306', '1601-2022-091606', 'ACTIVE', decode('7b22736e617073686f74223a22636c65616e227d', 'hex'))
ON CONFLICT (unit_id) DO NOTHING;

INSERT INTO listings (id, unit_id, created_by, source_type, deal_type, deposit_krw, monthly_rent_krw, title, description, agency_license_no, owner_name, safety_grade, status) VALUES
    (
        '44444444-4444-4444-4444-444444444401',
        '33333333-3333-3333-3333-333333333301',
        '11111111-1111-1111-1111-111111111103',
        'B2B_AGENT', 'JEONSE', 280000000, 0,
        '오창 롯데캐슬 34평 남향 로열층 안전 전세',
        '선순위 채권 없음, HUG 전세보증보험 가입 가능, 오창 호수공원 도보 5분',
        '43114-2023-00102', NULL, 'SAFE', 'ACTIVE'
    ),
    (
        '44444444-4444-4444-4444-444444444402',
        '33333333-3333-3333-3333-333333333302',
        '11111111-1111-1111-1111-111111111102',
        'C2C_OWNER', 'JEONSE', 260000000, 0,
        '오창 한신더휴 집주인 직거래 전세 (근저당 잔금말소 조건)',
        '소유자 본인 인증 완료, 선순위 근저당 4천만원 잔금일 동시 말소 특약 가능',
        NULL, '이임대', 'CAUTION', 'ACTIVE'
    ),
    (
        '44444444-4444-4444-4444-444444444403',
        '33333333-3333-3333-3333-333333333303',
        '11111111-1111-1111-1111-111111111103',
        'B2B_AGENT', 'SALE', 620000000, 0,
        '복대 지웰시티 1차 39평 급매',
        '현대백화점·솔밭공원 인접, 등기부 깨끗한 정상 매물',
        '43114-2023-00102', NULL, 'SAFE', 'ACTIVE'
    ),
    (
        '44444444-4444-4444-4444-444444444404',
        '33333333-3333-3333-3333-333333333304',
        '11111111-1111-1111-1111-111111111103',
        'B2B_AGENT', 'MONTHLY', 30000000, 750000,
        '용암 현대아이파크 24평 올수리 월세',
        '즉시 입주 가능, 학원가 및 버스정류장 도보 3분',
        '43114-2023-00102', NULL, 'SAFE', 'ACTIVE'
    ),
    (
        '44444444-4444-4444-4444-444444444405',
        '33333333-3333-3333-3333-333333333305',
        '11111111-1111-1111-1111-111111111102',
        'C2C_OWNER', 'JEONSE', 145000000, 0,
        '산남동 빌라 전세 (위반건축물/압류 경보 샘플)',
        '건축물대장 위반건축물 등재 및 전세가율 85% 초과 주의 대상',
        NULL, '이임대', 'DANGER', 'ACTIVE'
    ),
    (
        '44444444-4444-4444-4444-444444444406',
        '33333333-3333-3333-3333-333333333306',
        '11111111-1111-1111-1111-111111111103',
        'B2B_AGENT', 'JEONSE', 195000000, 0,
        '청주시청 앞 센트럴 오피스텔 16평 안전 전세',
        '청주시청 도보 2분, 선순위 채권 없는 안전 전세 매물',
        '43114-2023-00102', NULL, 'SAFE', 'ACTIVE'
    )
ON CONFLICT (id) DO NOTHING;

INSERT INTO safety_reports (id, listing_id, total_senior_debt_krw, jeonse_ratio, owner_matched, has_seizure_or_trust, is_illegal_building, hug_eligible, hug_max_deposit_krw, safety_grade, summary_reason) VALUES
    ('55555555-5555-5555-5555-555555555501', '44444444-4444-4444-4444-444444444401', 0, 0.622, TRUE, FALSE, FALSE, TRUE, 390600000, 'SAFE', '선순위 채권 없음, 공시가격 126% 한도 이내, 등기부 정상'),
    ('55555555-5555-5555-5555-555555555502', '44444444-4444-4444-4444-444444444402', 40000000, 0.750, TRUE, FALSE, FALSE, TRUE, 365400000, 'CAUTION', '선순위 근저당 4,000만원 존재 (잔금 시 말소 특약 권장)'),
    ('55555555-5555-5555-5555-555555555503', '44444444-4444-4444-4444-444444444403', 0, 0.000, TRUE, FALSE, FALSE, TRUE, 554400000, 'SAFE', '매매 물건 선순위 채권 없음, 등기 소유자 정상'),
    ('55555555-5555-5555-5555-555555555504', '44444444-4444-4444-4444-444444444404', 0, 0.091, TRUE, FALSE, FALSE, TRUE, 315000000, 'SAFE', '소액 보증금 월세 물건, 선순위 채권 없음'),
    ('55555555-5555-5555-5555-555555555505', '44444444-4444-4444-4444-444444444405', 30000000, 1.029, TRUE, TRUE, TRUE, FALSE, 151200000, 'DANGER', '위반건축물 등재 및 가압류 이력 감지, 보증보험 가입 불가'),
    ('55555555-5555-5555-5555-555555555506', '44444444-4444-4444-4444-444444444406', 0, 0.629, TRUE, FALSE, FALSE, TRUE, 277200000, 'SAFE', '선순위 채권 없음, 공시가격 126% 한도 이내, 등기부 정상')
ON CONFLICT (id) DO NOTHING;

INSERT INTO real_transactions (pnu, deal_type, exclusive_area_sqm, price_krw, contract_date) VALUES
    ('4311425321105210001', 'SALE', 84.97, 442000000, '2025-09-15'),
    ('4311425321105210001', 'JEONSE', 84.97, 275000000, '2026-01-20'),
    ('4311425321105480002', 'SALE', 74.82, 395000000, '2025-11-08'),
    ('4311310900108120003', 'SALE', 99.45, 635000000, '2026-02-12'),
    ('4311111200103150004', 'SALE', 59.94, 325000000, '2024-12-03'),
    ('4311110100101200006', 'JEONSE', 54.80, 190000000, '2026-01-10');

REFRESH MATERIALIZED VIEW mv_region_listing_clusters;
