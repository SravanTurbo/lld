
Problem:

Design a parking lot system where different types of vehicles can park, and the system manages spot assignment and calculates fees upon exit.

Questions:

1. what are the different type of vehicles to be supported?
    motorcycle, car, large
2. how is fee computed, what is it based on?
    hourly basis
3. is the fee rate same for all types vehicles
    yes


Requirements:

1. system should allow spots for motorcycle, car and large vehicles
2. at entry, vehicle should be assigned a spot if available, should be given a ticket
3. spot match would be exact match w.r.t vehicle type
4. at exit, ticket should be validated, fee should be computed based on the time (rounded to nearest hour), slot should be freed
5. invalid or already used ticket should be rejected at exit

Out of Scope:

- concurrency
- payment processing
- multi-floor
- route to slot
- UI


Entities:

1. ParkingLot //orchestrator
2. ParkingSpot
3. Ticket
4. SpotType(enum)
5. VehicleType(enum) -> can be independent of spotType or ignored?
6. Vehicle -> can be a attribute in ticket like vehicle number

Relationships:

- ParkingLot.  -> []ParkingSpot, Tickets
- PartkingSpot -> spotType
- Ticket       -> SpotType, VehicleType, entryTime



Class-Design:


Class ParkingLot: //orchestrator
    - spots: []ParkingSpots
    - occupiedSpots: map[int]bool
    - tickets: map[int]Ticket
    - rate: long

    + NewParingLot(spots)
    + entry(vehicleType) (Ticket, err)
    + exit(ticketId) (long, err)
    + computeFee(ticketId) long

Class ParkingSpot:
    - id: int
    - spotType: SpotType

    + NewPartkingSpot(spotType) ParkingSpot
    + getId() int
    + getSpotType() SpotType

Class Ticket:
    - id: int
    - spotId: int
    - vehicleType: VehicleType
    - entryTime: int/long

    + NewTicket(id, spotId, vehicleType) Ticket
    + getSpotId() int
    + getEntryTime() long

enum VehicleType MOTORCYCLE CAR LARGE
enum SpotType MOTORCYCLE CAR LARGE

