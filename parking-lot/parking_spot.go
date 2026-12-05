package parkinglot

type SpotType string

const (
	s_motorcycle SpotType = "MOTORCYCLE"
	s_car SpotType = "CAR"
	s_large SpotType = "LARGE"
)

type ParkingSpot struct {
	id int
	spotType SpotType
}

func NewParkingSpot(id int, spotType SpotType) ParkingSpot {
	return ParkingSpot{id, spotType}
}

func(this *ParkingSpot) getId() int {
	return this.id
}

func(this *ParkingSpot) getSpotType() SpotType {
	return this.spotType
}