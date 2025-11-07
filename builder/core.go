package builder

import (
	"fmt"
	"path/filepath"
	"runtime"

	"realestate/internal/core"
	"realestate/model"
)

type callInfo struct{ where string }

func capture() callInfo {
	if _, filePath, lineNumber, found := runtime.Caller(2); found {
		return callInfo{where: fmt.Sprintf("%s:%d", filepath.Base(filePath), lineNumber)}
	}
	return callInfo{where: ""}
}

type cityMut struct {
	call    callInfo
	id      string
	name    string
	country string
}

type houseMut struct {
	call   callInfo
	id     string
	cityID string
	street string
	number string
	attrs  map[string]string
}

type unitMut struct {
	call    callInfo
	id      string
	houseID string
	floor   int
	rooms   int
	areaM2  float64
}

type coreBuilder struct {
	scope  Scope
	ids    core.IDGen
	cities []cityMut
	houses []houseMut
	units  []unitMut
}

func newCore(scope Scope) *coreBuilder {
	return &coreBuilder{scope: scope}
}

func (builder *coreBuilder) City(name string, configure func(*CityConfig)) *coreBuilder {
	city := cityMut{call: capture(), id: builder.ids.NextCity(), name: name, country: builder.scope.Country}
	cityConfig := CityConfig{mutable: &city}
	if configure != nil {
		configure(&cityConfig)
	}
	builder.cities = append(builder.cities, city)
	return builder
}

func (builder *coreBuilder) House(cityID string, configure func(*HouseConfig)) *coreBuilder {
	house := houseMut{call: capture(), id: builder.ids.NextHouse(), cityID: cityID, attrs: map[string]string{}}
	houseConfig := HouseConfig{mutable: &house}
	if configure != nil {
		configure(&houseConfig)
	}
	builder.houses = append(builder.houses, house)
	return builder
}

func (builder *coreBuilder) Unit(houseID string, configure func(*UnitConfig)) *coreBuilder {
	unit := unitMut{call: capture(), id: builder.ids.NextUnit(), houseID: houseID}
	unitConfig := UnitConfig{mutable: &unit}
	if configure != nil {
		configure(&unitConfig)
	}
	builder.units = append(builder.units, unit)
	return builder
}

func (builder *coreBuilder) InScope(scope Scope, configure func(*coreBuilder)) *coreBuilder {
	if configure == nil {
		return builder
	}

	baseCities := len(builder.cities)
	baseHouses := len(builder.houses)
	baseUnits := len(builder.units)

	child := *builder
	child.scope = scope

	child.cities = append([]cityMut{}, builder.cities...)
	child.houses = append([]houseMut{}, builder.houses...)
	child.units = append([]unitMut{}, builder.units...)

	configure(&child)

	if len(child.cities) > baseCities {
		builder.cities = append(builder.cities, child.cities[baseCities:]...)
	}
	if len(child.houses) > baseHouses {
		builder.houses = append(builder.houses, child.houses[baseHouses:]...)
	}
	if len(child.units) > baseUnits {
		builder.units = append(builder.units, child.units[baseUnits:]...)
	}

	builder.ids = child.ids

	return builder
}

func (builder *coreBuilder) validate() core.Problems {
	var problems core.Problems
	cityExists := map[string]bool{}
	for _, city := range builder.cities {
		if city.name == "" {
			problems.Add(city.call.where, city.id, "name", "empty")
		}
		if city.country == "" {
			problems.Add(city.call.where, city.id, "country", "empty")
		}
		cityExists[city.id] = true
	}
	houseExists := map[string]bool{}
	for _, house := range builder.houses {
		if !cityExists[house.cityID] {
			problems.Add(house.call.where, house.id, "cityID", "unknown city id")
		}
		if house.street == "" || house.number == "" {
			problems.Add(house.call.where, house.id, "address", "street and number required")
		}
		houseExists[house.id] = true
	}
	for _, unit := range builder.units {
		if !houseExists[unit.houseID] {
			problems.Add(unit.call.where, unit.id, "houseID", "unknown house id")
		}
		if unit.rooms <= 0 {
			problems.Add(unit.call.where, unit.id, "rooms", "must be > 0")
		}
		if unit.areaM2 <= 0 {
			problems.Add(unit.call.where, unit.id, "areaM2", "must be > 0")
		}
	}
	return problems
}

func (builder *coreBuilder) freeze() (cities []model.City, houses []model.House, units []model.Unit) {
	for _, city := range builder.cities {
		cities = append(cities, model.NewCity(city.id, city.name, city.country))
	}
	for _, house := range builder.houses {
		address := model.NewAddress(house.street, house.number)
		houses = append(houses, model.NewHouse(house.id, house.cityID, address, house.attrs))
	}
	for _, unit := range builder.units {
		units = append(units, model.NewUnit(unit.id, unit.houseID, unit.floor, unit.rooms, unit.areaM2))
	}
	return
}

func (builder *coreBuilder) CopyHouseAttrs(fromHouseID, toHouseID string, keys ...string) *coreBuilder {
	sourceIndex := -1
	destinationIndex := -1
	for index := range builder.houses {
		if builder.houses[index].id == fromHouseID {
			sourceIndex = index
		}
	}
	for index := range builder.houses {
		if builder.houses[index].id == toHouseID {
			destinationIndex = index
		}
	}
	if sourceIndex >= 0 && destinationIndex >= 0 {
		if builder.houses[destinationIndex].attrs == nil {
			builder.houses[destinationIndex].attrs = map[string]string{}
		}
		if len(keys) == 0 {
			for key, value := range builder.houses[sourceIndex].attrs {
				builder.houses[destinationIndex].attrs[key] = value
			}
		} else {
			for _, key := range keys {
				if value, found := builder.houses[sourceIndex].attrs[key]; found {
					builder.houses[destinationIndex].attrs[key] = value
				}
			}
		}
	}
	return builder
}

type CityConfig struct{ mutable *cityMut }

func (config *CityConfig) Country(country string) { config.mutable.country = country }

type HouseConfig struct{ mutable *houseMut }

func (config *HouseConfig) Address(street, number string) {
	config.mutable.street, config.mutable.number = street, number
}
func (config *HouseConfig) Feature(key, value string) {
	if key == "" {
		return
	}
	if config.mutable.attrs == nil {
		config.mutable.attrs = map[string]string{}
	}
	config.mutable.attrs[key] = value
}

func (config *HouseConfig) SizeAndRooms(size, rooms int) {
	if size <= 0 || rooms <= 0 {
		return
	}
	config.Feature("size_m2", fmt.Sprintf("%d", size))
	config.Feature("rooms", fmt.Sprintf("%d", rooms))
}

type UnitConfig struct{ mutable *unitMut }

func (config *UnitConfig) Floor(value int) {
	config.mutable.floor = value
}
func (config *UnitConfig) Rooms(value int) {
	config.mutable.rooms = value
}
func (config *UnitConfig) AreaM2(value float64) {
	config.mutable.areaM2 = value
}
