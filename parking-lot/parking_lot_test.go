package parkinglot

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestLot() *ParkingLot {
	spots := []ParkingSpot{
		NewParkingSpot(1, s_motorcycle),
		NewParkingSpot(2, s_car),
		NewParkingSpot(3, s_large),
	}
	return NewParkingLot(spots, 1.0)
}

func TestEnterAssignsMatchingSpot(t *testing.T) {
	pl := newTestLot()
	ticket, err := pl.enter(v_car)
	require.NoError(t, err)

	assert.Equal(t, 2, ticket.getSpotId())
}

func TestEnterFailsWhenTypeFull(t *testing.T) {
	pl := newTestLot()
	_, err := pl.enter(v_car)
	require.NoError(t, err)

	_, err = pl.enter(v_car)
	assert.Error(t, err)
}

func TestExitFreesSpot(t *testing.T) {
	pl := newTestLot()
	ticket, err := pl.enter(v_car)
	require.NoError(t, err)
	_, err = pl.exit(ticket.getId())
	require.NoError(t, err)

	_, err = pl.enter(v_car)
	assert.NoError(t, err)
}

func TestExitInvalidTicket(t *testing.T) {
	pl := newTestLot()
	_, err := pl.exit(999)
	assert.Error(t, err)
}

func TestExitTwiceFails(t *testing.T) {
	pl := newTestLot()
	ticket, err := pl.enter(v_car)
	require.NoError(t, err)
	_, err = pl.exit(ticket.getId())
	require.NoError(t, err)

	_, err = pl.exit(ticket.getId())
	assert.Error(t, err)
}

func TestFeeComputation(t *testing.T) {
	const rate = 10.0
	tests := []struct{
		name     string
		stay     time.Duration
		expected float32
	}{
		{"zero stay charges minimum", 0, 1 * rate},
		{"under one hour", 59 * time.Minute, 1 * rate},
		{"exactly one hour", 1 * time.Hour, 1 * rate},
		{"just over one hour", 61 * time.Minute, 2 * rate},
		{"exactly two hours", 2 * time.Hour, 2* rate},
		{"partial hour rounds up", 2*time.Hour + 30*time.Minute, 3*rate},
	}
	
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			pl := NewParkingLot([]ParkingSpot{NewParkingSpot(1, s_car)}, rate)
			current := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
			pl.now = func() time.Time { return current }

			ticket, err := pl.enter(v_car)
			require.NoError(t, err)

			current = current.Add(tc.stay)
			fee, err := pl.exit(ticket.getId())
			require.NoError(t, err)

			assert.Equal(t, tc.expected, fee)
		})
	}
}