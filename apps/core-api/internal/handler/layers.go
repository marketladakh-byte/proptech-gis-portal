package handler

import (
	"encoding/json"
	"net/http"

	"github.com/proptech-gis/core-api/internal/model"
)

type layerFeatureItem struct {
	lat     float64
	lng     float64
	feature model.GeoJSONFeature
}

func (s *Server) handleSpatialLayer(w http.ResponseWriter, r *http.Request) {
	layer := r.PathValue("layer")
	items, ok := cheongjuLayerData[layer]
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid_layer", "supported layers: cadastral, price_h3, school_districts, poi")
		return
	}

	q := r.URL.Query()
	hasBBox := q.Get("sw_lat") != "" && q.Get("sw_lng") != "" && q.Get("ne_lat") != "" && q.Get("ne_lng") != ""
	var swLat, swLng, neLat, neLng float64
	if hasBBox {
		var ok1, ok2, ok3, ok4 bool
		swLat, ok1 = parseRequiredFloat(q.Get("sw_lat"))
		swLng, ok2 = parseRequiredFloat(q.Get("sw_lng"))
		neLat, ok3 = parseRequiredFloat(q.Get("ne_lat"))
		neLng, ok4 = parseRequiredFloat(q.Get("ne_lng"))
		if !ok1 || !ok2 || !ok3 || !ok4 || swLat > neLat || swLng > neLng {
			writeError(w, http.StatusBadRequest, "invalid_bbox", "invalid bounding box parameters")
			return
		}
	}

	features := make([]model.GeoJSONFeature, 0, len(items))
	for _, it := range items {
		if hasBBox {
			if it.lat < swLat || it.lat > neLat || it.lng < swLng || it.lng > neLng {
				continue
			}
		}
		features = append(features, it.feature)
	}

	w.Header().Set("Content-Type", "application/geo+json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(model.GeoJSONFeatureCollection{
		Type:     "FeatureCollection",
		Features: features,
	})
}

func polyFeature(lat, lng, delta float64, props map[string]any) layerFeatureItem {
	return layerFeatureItem{
		lat: lat,
		lng: lng,
		feature: model.GeoJSONFeature{
			Type: "Feature",
			Geometry: map[string]any{
				"type": "Polygon",
				"coordinates": [][][]float64{{
					{lng - delta, lat - delta},
					{lng + delta, lat - delta},
					{lng + delta, lat + delta},
					{lng - delta, lat + delta},
					{lng - delta, lat - delta},
				}},
			},
			Properties: props,
		},
	}
}

func pointFeature(lat, lng float64, props map[string]any) layerFeatureItem {
	return layerFeatureItem{
		lat: lat,
		lng: lng,
		feature: model.GeoJSONFeature{
			Type: "Feature",
			Geometry: map[string]any{
				"type":        "Point",
				"coordinates": []float64{lng, lat},
			},
			Properties: props,
		},
	}
}

var cheongjuLayerData = map[string][]layerFeatureItem{
	"cadastral": {
		polyFeature(36.7128, 127.4342, 0.0005, map[string]any{"pnu": "4311425321105210001", "jibun": "양청리 805-1", "jimok": "대", "area_sqm": 18420}),
		polyFeature(36.7155, 127.4395, 0.0005, map[string]any{"pnu": "4311425321105480002", "jibun": "각리 639-2", "jimok": "대", "area_sqm": 15210}),
		polyFeature(36.6422, 127.4278, 0.0005, map[string]any{"pnu": "4311310900108120003", "jibun": "복대동 288-14", "jimok": "대", "area_sqm": 24100}),
		polyFeature(36.6184, 127.5031, 0.0005, map[string]any{"pnu": "4311111200103150004", "jibun": "용암동 1612", "jimok": "대", "area_sqm": 11900}),
	},
	"price_h3": {
		polyFeature(36.7135, 127.4368, 0.0030, map[string]any{"h3_index": "8830e1d8b3fffff", "region": "오창읍", "avg_price_per_pyeong_krw": 13500000}),
		polyFeature(36.6422, 127.4278, 0.0030, map[string]any{"h3_index": "8830e1d9c1fffff", "region": "복대동", "avg_price_per_pyeong_krw": 16800000}),
		polyFeature(36.6184, 127.5031, 0.0030, map[string]any{"h3_index": "8830e1d9d5fffff", "region": "용암동", "avg_price_per_pyeong_krw": 11200000}),
	},
	"school_districts": {
		polyFeature(36.7140, 127.4350, 0.0040, map[string]any{"school_name": "각리초등학교", "district_code": "43114-E01", "tier": "초품아"}),
		polyFeature(36.6435, 127.4290, 0.0040, map[string]any{"school_name": "솔밭초등학교", "district_code": "43113-E04", "tier": "선호학군"}),
		polyFeature(36.6195, 127.5015, 0.0040, map[string]any{"school_name": "용암중학교", "district_code": "43111-M02", "tier": "일반학군"}),
	},
	"poi": {
		pointFeature(36.7118, 127.4325, map[string]any{"name": "오창호수공원", "category": "PARK"}),
		pointFeature(36.7190, 127.4410, map[string]any{"name": "오창과학산업단지", "category": "INDUSTRY"}),
		pointFeature(36.6429, 127.4265, map[string]any{"name": "현대백화점 충청점", "category": "RETAIL"}),
		pointFeature(36.6285, 127.4562, map[string]any{"name": "충북대학교", "category": "UNIVERSITY"}),
	},
}
