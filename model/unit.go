package model

type Unit struct{
    id      string
    houseID string
    floor   int
    rooms   int
    areaM2  float64
}

func NewUnit(id, houseID string, floor, rooms int, areaM2 float64) Unit {
    return Unit{id: id, houseID: houseID, floor: floor, rooms: rooms, areaM2: areaM2}
}

func (unit Unit) ID() string       { return unit.id }
func (unit Unit) HouseID() string  { return unit.houseID }
func (unit Unit) Floor() int       { return unit.floor }
func (unit Unit) Rooms() int       { return unit.rooms }
func (unit Unit) AreaM2() float64  { return unit.areaM2 }
