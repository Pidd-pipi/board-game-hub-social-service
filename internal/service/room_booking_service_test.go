package service

import (
	"testing"
	"time"
)

func TestCalculateBookingFee(t *testing.T) {
	tests := []struct {
		name         string
		start        time.Time
		end          time.Time
		pricePerHour float64
		want         float64
	}{
		{
			name:         "two hours",
			start:        time.Date(2026, 8, 16, 14, 0, 0, 0, time.UTC),
			end:          time.Date(2026, 8, 16, 16, 0, 0, 0, time.UTC),
			pricePerHour: 50,
			want:         90,
		},
		{
			name:         "zero length window",
			start:        time.Date(2026, 8, 16, 14, 0, 0, 0, time.UTC),
			end:          time.Date(2026, 8, 16, 14, 0, 0, 0, time.UTC),
			pricePerHour: 50,
			want:         0,
		},
		{
			name:         "negative window",
			start:        time.Date(2026, 8, 16, 16, 0, 0, 0, time.UTC),
			end:          time.Date(2026, 8, 16, 14, 0, 0, 0, time.UTC),
			pricePerHour: 50,
			want:         0,
		},
		{
			name:         "fractional hour",
			start:        time.Date(2026, 8, 16, 14, 0, 0, 0, time.UTC),
			end:          time.Date(2026, 8, 16, 15, 30, 0, 0, time.UTC),
			pricePerHour: 48,
			want:         64.8,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := calculateBookingFee(tt.start, tt.end, tt.pricePerHour)
			if diff := got - tt.want; diff > 0.000001 || diff < -0.000001 {
				t.Fatalf("calculateBookingFee() = %.4f, want %.4f", got, tt.want)
			}
		})
	}
}
