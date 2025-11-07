package unit

import "realestate/internal/core"

type Unit struct {
	id      string
	houseID string
	floor   int
	rooms   int
	areaM2  float64
}

type Builder struct {
	where string
	unit  Unit
}

func NewBuilder(id, houseID, where string) *Builder {
	return &Builder{where: where, unit: Unit{id: id, houseID: houseID}}
}

func (builder *Builder) ID() string      { return builder.unit.id }
func (builder *Builder) HouseID() string { return builder.unit.houseID }
func (builder *Builder) Where() string   { return builder.where }

func (builder *Builder) Floor(value int) *Builder {
	builder.unit.floor = value
	return builder
}

func (builder *Builder) Rooms(value int) *Builder {
	builder.unit.rooms = value
	return builder
}

func (builder *Builder) AreaM2(value float64) *Builder {
	builder.unit.areaM2 = value
	return builder
}

func (builder *Builder) Build() (Unit, core.Problems) {
	var problems core.Problems
	if builder.unit.rooms <= 0 {
		problems.Add(builder.where, builder.unit.id, "rooms", "must be > 0")
	}
	if builder.unit.areaM2 <= 0 {
		problems.Add(builder.where, builder.unit.id, "areaM2", "must be > 0")
	}
	return builder.unit, problems
}

func (unit Unit) ID() string      { return unit.id }
func (unit Unit) HouseID() string { return unit.houseID }
func (unit Unit) Floor() int      { return unit.floor }
func (unit Unit) Rooms() int      { return unit.rooms }
func (unit Unit) AreaM2() float64 { return unit.areaM2 }

func (builder *Builder) Clone() *Builder {
	if builder == nil {
		return nil
	}
	cloned := *builder
	return &cloned
}
