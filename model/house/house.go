package house

import (
	"fmt"

	"realestate/internal/core"
)

type Address struct {
	street string
	number string
}

func (address Address) Street() string { return address.street }
func (address Address) Number() string { return address.number }
func (address Address) String() string { return address.street + " " + address.number }

type House struct {
	id      string
	cityID  string
	address Address
	attrs   map[string]string
}

type Builder struct {
	where string
	house House
}

func NewBuilder(id, cityID, where string) *Builder {
	return &Builder{
		where: where,
		house: House{
			id:     id,
			cityID: cityID,
			attrs:  map[string]string{},
		},
	}
}

func (builder *Builder) ID() string     { return builder.house.id }
func (builder *Builder) CityID() string { return builder.house.cityID }
func (builder *Builder) Where() string  { return builder.where }

func (builder *Builder) Address(street, number string) *Builder {
	builder.house.address = Address{street: street, number: number}
	return builder
}

func (builder *Builder) Feature(key, value string) *Builder {
	if key == "" {
		return builder
	}
	if builder.house.attrs == nil {
		builder.house.attrs = map[string]string{}
	}
	builder.house.attrs[key] = value
	return builder
}

func (builder *Builder) SizeAndRooms(size, rooms int) *Builder {
	if size <= 0 || rooms <= 0 {
		return builder
	}
	builder.Feature("size_m2", fmt.Sprintf("%d", size))
	builder.Feature("rooms", fmt.Sprintf("%d", rooms))
	return builder
}

func (builder *Builder) Attrs() map[string]string {
	copied := make(map[string]string, len(builder.house.attrs))
	for key, value := range builder.house.attrs {
		copied[key] = value
	}
	return copied
}

func (builder *Builder) Build() (House, core.Problems) {
	var problems core.Problems
	if builder.house.address.street == "" || builder.house.address.number == "" {
		problems.Add(builder.where, builder.house.id, "address", "street and number required")
	}
	result := builder.house
	if len(result.attrs) > 0 {
		copied := make(map[string]string, len(result.attrs))
		for key, value := range result.attrs {
			copied[key] = value
		}
		result.attrs = copied
	}
	return result, problems
}

func (house House) ID() string       { return house.id }
func (house House) CityID() string   { return house.cityID }
func (house House) Address() Address { return house.address }
func (house House) Attrs() map[string]string {
	copied := make(map[string]string, len(house.attrs))
	for key, value := range house.attrs {
		copied[key] = value
	}
	return copied
}

func (builder *Builder) Clone() *Builder {
	if builder == nil {
		return nil
	}
	cloned := *builder
	if builder.house.attrs != nil {
		copied := make(map[string]string, len(builder.house.attrs))
		for key, value := range builder.house.attrs {
			copied[key] = value
		}
		cloned.house.attrs = copied
	}
	return &cloned
}
