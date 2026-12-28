package billing

import (
	"math"
	"reflect"
	"testing"
)

func TestUsageWarningThresholds(t *testing.T) {
	for _, tc := range []struct {
		used, limit int64
		want        []int64
	}{
		{79, 100, nil},
		{80, 100, []int64{80}},
		{95, 100, []int64{80, 95}},
		{100, 100, []int64{80, 95, 100}},
		{1, 0, nil},
		{1, 1, []int64{80, 95, 100}},
		{math.MaxInt64, math.MaxInt64, []int64{80, 95, 100}},
	} {
		if got := crossedUsageThresholds(tc.used, tc.limit); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%d/%d: got %v, want %v", tc.used, tc.limit, got, tc.want)
		}
	}
}
