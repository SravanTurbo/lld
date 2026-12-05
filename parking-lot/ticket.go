package parkinglot

import "time"

type Ticket struct {
	id int
	spotId int
	VehicleType VehicleType
	entrytime time.Time
}

func NewTicket(id, spotId int, vehicleType VehicleType, entryTime time.Time) Ticket {
	return Ticket{
		id: id,
		spotId: spotId,
		VehicleType: vehicleType,
		entrytime: entryTime,
	}
}

func (this *Ticket) getId() int {
	return this.id
}

func (this *Ticket) getSpotId() int {
	return this.spotId
}

func (this *Ticket) getEntryTime() time.Time {
	return this.entrytime
}