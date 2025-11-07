package builder

import (
	"encoding/json"
	"realestate/internal/core"
	"sort"
)

type CatalogBuilder struct {
	core *coreBuilder
}

func NewCatalogBuilder(scope Scope) *CatalogBuilder {
	return &CatalogBuilder{core: newCore(scope)}
}

func (builder *CatalogBuilder) City(name string, configure func(*CityConfig)) ProjectBuilder {
	builder.core.City(name, configure)
	return builder
}
func (builder *CatalogBuilder) House(cityID string, configure func(*HouseConfig)) ProjectBuilder {
	builder.core.House(cityID, configure)
	return builder
}
func (builder *CatalogBuilder) Unit(houseID string, configure func(*UnitConfig)) ProjectBuilder {
	builder.core.Unit(houseID, configure)
	return builder
}
func (builder *CatalogBuilder) InScope(scope Scope, configure func(ProjectBuilder)) ProjectBuilder {
	builder.core.InScope(scope, func(_ *coreBuilder) {
		if configure != nil {
			configure(builder)
		}
	})
	return builder
}

type catDoc struct {
	Currency     string               `json:"currency"`
	Сity         string               `json:"Сity"`
	Cities       []catCity            `json:"cities"`
	Houses       []catHouse           `json:"houses"`
	UnitsByHouse map[string][]catUnit `json:"unitsByHouse"`
}
type catCity struct{ ID, Name, Country string }
type catHouse struct {
	ID, CityID, Street, Number string
	Attrs                      map[string]string
}
type catUnit struct {
	ID, HouseID  string
	Floor, Rooms int
	AreaM2       float64
}

func (builder *CatalogBuilder) Build() (Result, core.Problems) {
	problems := builder.core.validate()
	cities, houses, units := builder.core.freeze()

	// extra validation rules for this variant
	for _, house := range houses {
		if len(house.Attrs()) == 0 {
			problems.Add("", house.ID(), "attrs", "at least one attribute required")
		}
	}
	for _, unit := range units {
		if unit.AreaM2() < 15 {
			problems.Add("", unit.ID(), "areaM2", "must be >= 15 for catalog export")
		}
	}

	document := catDoc{
		Currency:     builder.core.scope.Currency,
		Сity:         builder.core.scope.City,
		UnitsByHouse: map[string][]catUnit{},
	}
	sort.Slice(cities, func(leftIndex, rightIndex int) bool { return cities[leftIndex].ID() < cities[rightIndex].ID() })
	for _, city := range cities {
		document.Cities = append(document.Cities, catCity{ID: city.ID(), Name: city.Name(), Country: city.Country()})
	}

	sort.Slice(houses, func(leftIndex, rightIndex int) bool { return houses[leftIndex].ID() < houses[rightIndex].ID() })
	for _, house := range houses {
		document.Houses = append(document.Houses, catHouse{ID: house.ID(), CityID: house.CityID(), Street: house.Address().Street(), Number: house.Address().Number(), Attrs: house.Attrs()})
	}

	sort.Slice(units, func(leftIndex, rightIndex int) bool { return units[leftIndex].ID() < units[rightIndex].ID() })
	for _, unit := range units {
		document.UnitsByHouse[unit.HouseID()] = append(document.UnitsByHouse[unit.HouseID()], catUnit{ID: unit.ID(), HouseID: unit.HouseID(), Floor: unit.Floor(), Rooms: unit.Rooms(), AreaM2: unit.AreaM2()})
	}

	output, _ := json.MarshalIndent(document, "", "  ")
	return string(output), problems
}
