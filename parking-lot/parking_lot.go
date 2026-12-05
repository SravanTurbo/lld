package parkinglot

import (
	"errors"
	"math"
	"sync"
	"time"
)

type ParkingLot struct {
	mu sync.Mutex

	spots []ParkingSpot
	occupiedSpots map[int]bool
	activeTickets map[int]Ticket
	hourlyRate float32

	now func() time.Time

	nextTicketId int
}

func NewParkingLot(spots []ParkingSpot, hourlyRate float32) *ParkingLot {
	return &ParkingLot{
		spots: spots,
		occupiedSpots: make(map[int]bool, len(spots)),
		activeTickets: make(map[int]Ticket, len(spots)),
		hourlyRate: hourlyRate,
		now: time.Now,
	}
}

func (this *ParkingLot) enter(vehicleType VehicleType) (Ticket, error) {
	entryTime := this.now()
	var ticket Ticket

	this.mu.Lock()
	defer this.mu.Unlock()

	//get a spot
	var spot ParkingSpot
	foundSpot := false
	for _, spot = range this.spots {
		if !this.occupiedSpots[spot.getId()] && spot.getSpotType() == SpotType(vehicleType) {
			foundSpot = true
			break
		}
	}

	if !foundSpot {
		return ticket, errors.New("no spot available")
	}

	//update state for spot occupancy
	this.occupiedSpots[spot.getId()] = true

	//genehourlyRate a ticket
	this.nextTicketId++
	ticketId := this.nextTicketId
	ticket = NewTicket(ticketId, spot.getId(), vehicleType, entryTime)

	//add ticket to activeTickets
	this.activeTickets[ticketId] = ticket
	
	return ticket, nil
}


func (this *ParkingLot) exit(ticketId int) (float32, error) {
	exitTime := this.now()
	var fee float32

	this.mu.Lock()
	defer this.mu.Unlock()

	//validate ticket
	ticket, found := this.activeTickets[ticketId]
	if !found {
		return fee, errors.New("invalid ticketId")
	}

	//compute fee
	durationInHours := math.Ceil(exitTime.Sub(ticket.getEntryTime()).Hours())
	if durationInHours < 1 {
		durationInHours = 1
	}

	fee = float32(durationInHours) * this.hourlyRate

	//mark ticket used
	delete(this.activeTickets, ticket.getId())

	//free up spot
	delete(this.occupiedSpots, ticket.getSpotId())

	return fee, nil
}