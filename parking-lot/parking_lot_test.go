package parkinglot

import (
	"testing"

	"github.com/stretchr/testify/assert"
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
	assert.NoError(t, err)
	assert.Equal(t, 2, ticket.getSpotId())
}

func TestEnterFailsWhenTypeFull(t *testing.T) {
	pl := newTestLot()
	pl.enter(v_car)
	_, err := pl.enter(v_car)
	assert.Error(t, err)
}

func TestExitFreesSpot(t *testing.T) {
	pl := newTestLot()
	ticket, _ := pl.enter(v_car)
	_, err := pl.exit(ticket.getId())
	assert.NoError(t, err)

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
	ticket, _ := pl.enter(v_car)
	pl.exit(ticket.getId())

	_, err := pl.exit(ticket.getId())
	assert.Error(t, err)
}

func TestMinFeeIsOneHour(t *testing.T) {
	pl := newTestLot()
	ticket, _ := pl.enter(v_car)
	fee, _ := pl.exit(ticket.getId())

	assert.Equal(t, float32(1.0), fee)
}