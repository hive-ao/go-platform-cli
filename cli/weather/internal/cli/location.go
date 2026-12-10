// @author Seok Kyun. Choi.
// @since 2026-12-10
package cli

import (
	"context"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/weather/internal/config"
	"github.com/hive-ao/go-platform-cli/pkg/openmeteo"
)

// addLocationFlags는 위치 지정 플래그를 단다. 셋 다 없으면 설정의 기본 위치다.
func addLocationFlags(cmd *cobra.Command) {
	f := cmd.Flags()
	f.Float64("lat", 0, "위도(-90~90). --lon과 함께")
	f.Float64("lon", 0, "경도(-180~180). --lat과 함께")
	f.String("place", "", "지명 — 지오코딩 첫 결과를 쓴다(영문 이름이나 행정구역 전체 이름이 잘 맞는다: Seoul·서울특별시)")
}

// location은 이번 호출의 위치다.
type location struct {
	Lat, Lon float64
	// FromConfig는 설정의 기본 위치를 썼는지다. 개인 정보라 결과에서 좌표를 뺀다.
	FromConfig bool
	// Place는 --place로 찾은 곳이다(아니면 nil).
	Place *openmeteo.Place
}

// placeInfo는 --place로 찾은 곳을 결과에 보이는 요약이다.
type placeInfo struct {
	Name      string  `json:"name" yaml:"name"`
	Country   string  `json:"country,omitempty" yaml:"country,omitempty"`
	Admin1    string  `json:"admin1,omitempty" yaml:"admin1,omitempty"`
	Latitude  float64 `json:"latitude" yaml:"latitude"`
	Longitude float64 `json:"longitude" yaml:"longitude"`
	Timezone  string  `json:"timezone,omitempty" yaml:"timezone,omitempty"`
}

func (l *location) info() *placeInfo {
	if l.Place == nil {
		return nil
	}
	p := l.Place
	return &placeInfo{Name: p.Name, Country: p.Country, Admin1: p.Admin1, Latitude: p.Latitude, Longitude: p.Longitude, Timezone: p.Timezone}
}

// notFoundPlace는 지오코딩이 빈 결과를 줄 때의 오류다. 한글 줄임 이름(「서울」)은 빈
// 결과가 오므로 다시 찾는 방법을 안내한다.
func notFoundPlace(name string) error {
	return &notFoundError{Msg: fmt.Sprintf("%q 이름으로 찾은 곳이 없습니다 — 영문 이름이나 행정구역 전체 이름(예: 서울특별시)으로 다시 찾아 보세요", name)}
}

// resolveLocation은 --lat/--lon, --place, 설정의 기본 위치 순으로 위치를 정한다.
func resolveLocation(ctx context.Context, cmd *cobra.Command, cfg *config.Config, c *openmeteo.Client) (*location, error) {
	f := cmd.Flags()
	latSet, lonSet := f.Changed("lat"), f.Changed("lon")
	place, _ := f.GetString("place")
	place = strings.TrimSpace(place)
	switch {
	case latSet != lonSet:
		return nil, argf("--lat과 --lon은 함께 줘야 합니다")
	case latSet && place != "":
		return nil, argf("--place와 --lat/--lon은 함께 쓸 수 없습니다")
	case latSet:
		lat, _ := f.GetFloat64("lat")
		lon, _ := f.GetFloat64("lon")
		return validLocation(&location{Lat: lat, Lon: lon})
	case f.Changed("place"):
		if place == "" {
			return nil, argf("--place가 비어 있습니다")
		}
		ps, err := c.Geocode(ctx, place, openmeteo.GeocodeOptions{Count: 1, Language: cfg.Language})
		if err != nil {
			return nil, err
		}
		if len(ps) == 0 {
			return nil, notFoundPlace(place)
		}
		return &location{Lat: ps[0].Latitude, Lon: ps[0].Longitude, Place: &ps[0]}, nil
	case cfg.Location.Set():
		return validLocation(&location{Lat: *cfg.Location.Latitude, Lon: *cfg.Location.Longitude, FromConfig: true})
	}
	return nil, argf("위치가 없습니다 — --lat/--lon 또는 --place를 주거나 설정의 location(latitude·longitude)을 채우세요")
}

func validLocation(l *location) (*location, error) {
	if l.Lat < -90 || l.Lat > 90 {
		return nil, argf("위도는 -90~90이어야 합니다: %v", l.Lat)
	}
	if l.Lon < -180 || l.Lon > 180 {
		return nil, argf("경도는 -180~180이어야 합니다: %v", l.Lon)
	}
	return l, nil
}
