package builder

import (
	"fmt"
	"path/filepath"
	"runtime"

	"realestate/internal/core"
	citymodel "realestate/model/city"
	housemodel "realestate/model/house"
	unitmodel "realestate/model/unit"
)

type callInfo struct{ where string }

func capture() callInfo {
	if _, filePath, lineNumber, found := runtime.Caller(2); found {
		return callInfo{where: fmt.Sprintf("%s:%d", filepath.Base(filePath), lineNumber)}
	}
	return callInfo{where: ""}
}

type builderData struct {
	ids    core.IDGen
	cities []*citymodel.Builder
	houses []*housemodel.Builder
	units  []*unitmodel.Builder
}
type coreBuilder struct {
	scope Scope
	data  *builderData
}

func newCore(scope Scope) *coreBuilder {
	return &coreBuilder{scope: scope, data: &builderData{}}
}

func (builder *coreBuilder) City(name string, configure func(*CityConfig)) *coreBuilder {
	call := capture()
	cityBuilder := citymodel.NewBuilder(builder.data.ids.NextCity(), call.where)
	cityBuilder.Name(name)
	cityBuilder.Country(builder.scope.Country)
	cityConfig := CityConfig{builder: cityBuilder}
	if configure != nil {
		configure(&cityConfig)
	}
	builder.data.cities = append(builder.data.cities, cityBuilder)
	return builder
}

func (builder *coreBuilder) House(cityID string, configure func(*HouseConfig)) *coreBuilder {
	call := capture()
	houseBuilder := housemodel.NewBuilder(builder.data.ids.NextHouse(), cityID, call.where)
	houseConfig := HouseConfig{builder: houseBuilder}
	if configure != nil {
		configure(&houseConfig)
	}
	builder.data.houses = append(builder.data.houses, houseBuilder)
	return builder
}

func (builder *coreBuilder) Unit(houseID string, configure func(*UnitConfig)) *coreBuilder {
	call := capture()
	unitBuilder := unitmodel.NewBuilder(builder.data.ids.NextUnit(), houseID, call.where)
	unitConfig := UnitConfig{builder: unitBuilder}
	if configure != nil {
		configure(&unitConfig)
	}
	builder.data.units = append(builder.data.units, unitBuilder)
	return builder
}

func (builder *coreBuilder) InScope(scope Scope, configure func(*coreBuilder)) *coreBuilder {
	if configure == nil {
		return builder
	}

	child := *builder
	child.scope = scope

	return builder
}

func (builder *coreBuilder) validate() core.Problems {
	var problems core.Problems
	cityExists := map[string]bool{}
	for _, cityBuilder := range builder.data.cities {
		cityItem, cityProblems := cityBuilder.Build()
		problems = append(problems, cityProblems...)
		cityExists[cityItem.ID()] = true
	}
	houseExists := map[string]bool{}
	for _, houseBuilder := range builder.data.houses {
		if !cityExists[houseBuilder.CityID()] {
			problems.Add(houseBuilder.Where(), houseBuilder.ID(), "cityID", "unknown city id")
		}
		houseItem, houseProblems := houseBuilder.Build()
		problems = append(problems, houseProblems...)
		houseExists[houseItem.ID()] = true
	}
	for _, unitBuilder := range builder.data.units {
		if !houseExists[unitBuilder.HouseID()] {
			problems.Add(unitBuilder.Where(), unitBuilder.ID(), "houseID", "unknown house id")
		}
		_, unitProblems := unitBuilder.Build()
		problems = append(problems, unitProblems...)
	}
	return problems
}

func (builder *coreBuilder) freeze() (cities []citymodel.City, houses []housemodel.House, units []unitmodel.Unit) {
	for _, cityBuilder := range builder.data.cities {
		cityItem, _ := cityBuilder.Build()
		cities = append(cities, cityItem)
	}
	for _, houseBuilder := range builder.data.houses {
		houseItem, _ := houseBuilder.Build()
		houses = append(houses, houseItem)
	}
	for _, unitBuilder := range builder.data.units {
		unitItem, _ := unitBuilder.Build()
		units = append(units, unitItem)
	}
	return
}

func (builder *coreBuilder) CopyHouseAttrs(fromHouseID, toHouseID string, keys ...string) *coreBuilder {
	var source, destination *housemodel.Builder
	for _, item := range builder.data.houses {
		if item.ID() == fromHouseID {
			source = item
		} else if item.ID() == toHouseID {
			destination = item
		}
		if source != nil && destination != nil {
			break
		}
	}
	if source != nil && destination != nil {
		values := source.Attrs()
		if len(keys) == 0 {
			for key, value := range values {
				destination.Feature(key, value)
			}
			return builder
		}
		for _, key := range keys {
			if value, found := values[key]; found {
				destination.Feature(key, value)
			}
		}
	}
	return builder
}

type CityConfig struct{ builder *citymodel.Builder }

func (config *CityConfig) Country(country string) { config.builder.Country(country) }

type HouseConfig struct{ builder *housemodel.Builder }

func (config *HouseConfig) Address(street, number string) { config.builder.Address(street, number) }
func (config *HouseConfig) Feature(key, value string)     { config.builder.Feature(key, value) }
func (config *HouseConfig) SizeAndRooms(size, rooms int)  { config.builder.SizeAndRooms(size, rooms) }

type UnitConfig struct{ builder *unitmodel.Builder }

func (config *UnitConfig) Floor(value int) { config.builder.Floor(value) }
func (config *UnitConfig) Rooms(value int) { config.builder.Rooms(value) }
func (config *UnitConfig) AreaM2(value float64) {
	config.builder.AreaM2(value)
}
