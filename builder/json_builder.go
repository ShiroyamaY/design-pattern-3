package builder

import (
	"encoding/json"
	"sort"

	"realestate/internal/core"
)

type JSONBuilder struct{ core *coreBuilder }

func NewJSONBuilder(scope Scope) *JSONBuilder { return &JSONBuilder{core: newCore(scope)} }

func (builder *JSONBuilder) City(name string, configure func(*CityConfig)) ProjectBuilder {
	builder.core.City(name, configure)
	return builder
}
func (builder *JSONBuilder) House(cityID string, configure func(*HouseConfig)) ProjectBuilder {
	builder.core.House(cityID, configure)
	return builder
}
func (builder *JSONBuilder) Unit(houseID string, configure func(*UnitConfig)) ProjectBuilder {
	builder.core.Unit(houseID, configure)
	return builder
}
func (builder *JSONBuilder) InScope(scope Scope, configure func(ProjectBuilder)) ProjectBuilder {
	builder.core.InScope(scope, func(_ *coreBuilder) {
		if configure != nil {
			configure(builder)
		}
	})
	return builder
}

func (builder *JSONBuilder) CopyHouseAttrs(fromHouseID, toHouseID string, keys ...string) *JSONBuilder {
	builder.core.CopyHouseAttrs(fromHouseID, toHouseID, keys...)
	return builder
}

type doc struct {
	Country         string              `json:"country"`
	Cities          []docCity           `json:"cities"`
	HousesByAddress map[string]docHouse `json:"housesByAddress"`
}
type docCity struct{ ID, Name, Country string }
type docHouse struct {
	ID     string            `json:"id"`
	CityID string            `json:"cityId"`
	Street string            `json:"street"`
	Number string            `json:"number"`
	Attrs  map[string]string `json:"attrs"`
	Units  []docUnit         `json:"units"`
}
type docUnit struct {
	ID, HouseID  string
	Floor, Rooms int
	AreaM2       float64
}

func (builder *JSONBuilder) Build() (Result, core.Problems) {
	problems := builder.core.validate()
	cities, houses, units := builder.core.freeze()
	document := doc{Country: builder.core.scope.Country, HousesByAddress: map[string]docHouse{}}
	sort.Slice(cities, func(leftIndex, rightIndex int) bool { return cities[leftIndex].ID() < cities[rightIndex].ID() })
	for _, city := range cities {
		document.Cities = append(document.Cities, docCity{ID: city.ID(), Name: city.Name(), Country: city.Country()})
	}
	sort.Slice(houses, func(leftIndex, rightIndex int) bool { return houses[leftIndex].ID() < houses[rightIndex].ID() })
	for _, house := range houses {
		addressKey := house.Address().String()
		document.HousesByAddress[addressKey] = docHouse{ID: house.ID(), CityID: house.CityID(), Street: house.Address().Street(), Number: house.Address().Number(), Attrs: house.Attrs()}
	}
	sort.Slice(units, func(leftIndex, rightIndex int) bool { return units[leftIndex].ID() < units[rightIndex].ID() })
	for _, unit := range units {
		for addressKey, houseItem := range document.HousesByAddress {
			if houseItem.ID == unit.HouseID() {
				houseItem.Units = append(houseItem.Units, docUnit{ID: unit.ID(), HouseID: unit.HouseID(), Floor: unit.Floor(), Rooms: unit.Rooms(), AreaM2: unit.AreaM2()})
				document.HousesByAddress[addressKey] = houseItem
				break
			}
		}
	}
	output, _ := json.MarshalIndent(document, "", "  ")
	return string(output), problems
}
