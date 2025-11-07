package immut

import (
	"encoding/json"
	"sort"

	"realestate/internal/core"
	citymodel "realestate/model/city"
	housemodel "realestate/model/house"
	unitmodel "realestate/model/unit"
)

type Builder struct {
	ids    core.IDGen
	cities []*citymodel.Builder
	houses []*housemodel.Builder
	units  []*unitmodel.Builder
}

func NewProject() Builder {
	return Builder{}
}

func (builder Builder) City(name, country string) Builder {
	nextBuilder := builder
	id := nextBuilder.ids.NextCity()
	cityBuilder := citymodel.NewBuilder(id, "")
	cityBuilder.Name(name)
	cityBuilder.Country(country)
	nextBuilder.cities = append(cloneCityList(nextBuilder.cities), cityBuilder)
	return nextBuilder
}

func (builder Builder) House(cityID, street, number string, attrs map[string]string) Builder {
	nextBuilder := builder
	id := nextBuilder.ids.NextHouse()
	houseBuilder := housemodel.NewBuilder(id, cityID, "")
	houseBuilder.Address(street, number)
	for key, value := range attrs {
		houseBuilder.Feature(key, value)
	}
	nextBuilder.houses = append(cloneHouseList(nextBuilder.houses), houseBuilder)
	return nextBuilder
}

func (builder Builder) Unit(houseID string, floor, rooms int, areaM2 float64) Builder {
	nextBuilder := builder
	id := nextBuilder.ids.NextUnit()
	unitBuilder := unitmodel.NewBuilder(id, houseID, "")
	unitBuilder.Floor(floor)
	unitBuilder.Rooms(rooms)
	unitBuilder.AreaM2(areaM2)
	nextBuilder.units = append(cloneUnitList(nextBuilder.units), unitBuilder)
	return nextBuilder
}

func cloneCityList(items []*citymodel.Builder) []*citymodel.Builder {
	cloned := make([]*citymodel.Builder, len(items))
	copy(cloned, items)
	return cloned
}

func cloneHouseList(items []*housemodel.Builder) []*housemodel.Builder {
	cloned := make([]*housemodel.Builder, len(items))
	copy(cloned, items)
	return cloned
}

func cloneUnitList(items []*unitmodel.Builder) []*unitmodel.Builder {
	cloned := make([]*unitmodel.Builder, len(items))
	copy(cloned, items)
	return cloned
}

func (builder Builder) validate() core.Problems {
	var problems core.Problems
	cityExists := map[string]bool{}
	for _, cityBuilder := range builder.cities {
		cityItem, cityProblems := cityBuilder.Build()
		problems = append(problems, cityProblems...)
		cityExists[cityItem.ID()] = true
	}
	houseExists := map[string]bool{}
	for _, houseBuilder := range builder.houses {
		if !cityExists[houseBuilder.CityID()] {
			problems.Add("", houseBuilder.ID(), "cityID", "unknown city id")
		}
		houseItem, houseProblems := houseBuilder.Build()
		problems = append(problems, houseProblems...)
		houseExists[houseItem.ID()] = true
	}
	for _, unitBuilder := range builder.units {
		if !houseExists[unitBuilder.HouseID()] {
			problems.Add("", unitBuilder.ID(), "houseID", "unknown house id")
		}
		_, unitProblems := unitBuilder.Build()
		problems = append(problems, unitProblems...)
	}
	return problems
}

func (builder Builder) freeze() (cities []citymodel.City, houses []housemodel.House, units []unitmodel.Unit) {
	for _, cityBuilder := range builder.cities {
		cityItem, _ := cityBuilder.Build()
		cities = append(cities, cityItem)
	}
	for _, houseBuilder := range builder.houses {
		houseItem, _ := houseBuilder.Build()
		houses = append(houses, houseItem)
	}
	for _, unitBuilder := range builder.units {
		unitItem, _ := unitBuilder.Build()
		units = append(units, unitItem)
	}
	return
}

type outputDoc struct {
	Cities []struct{ ID, Name, Country string } `json:"cities"`
	Houses []struct {
		ID, CityID, Street, Number string
		Attrs                      map[string]string
	} `json:"houses"`
	Units []struct {
		ID, HouseID  string
		Floor, Rooms int
		AreaM2       float64
	} `json:"units"`
}

func (builder Builder) BuildJSON() (string, core.Problems) {
	problems := builder.validate()

	cities, houses, units := builder.freeze()
	var document outputDoc
	sortedCities := append([]citymodel.City{}, cities...)
	sort.Slice(sortedCities, func(leftIndex, rightIndex int) bool {
		return sortedCities[leftIndex].ID() < sortedCities[rightIndex].ID()
	})
	for _, city := range sortedCities {
		document.Cities = append(document.Cities, struct{ ID, Name, Country string }{city.ID(), city.Name(), city.Country()})
	}

	sortedHouses := append([]housemodel.House{}, houses...)
	sort.Slice(sortedHouses, func(leftIndex, rightIndex int) bool {
		return sortedHouses[leftIndex].ID() < sortedHouses[rightIndex].ID()
	})
	for _, house := range sortedHouses {
		document.Houses = append(document.Houses, struct {
			ID, CityID, Street, Number string
			Attrs                      map[string]string
		}{house.ID(), house.CityID(), house.Address().Street(), house.Address().Number(), house.Attrs()})
	}

	sortedUnits := append([]unitmodel.Unit{}, units...)
	sort.Slice(sortedUnits, func(leftIndex, rightIndex int) bool {
		return sortedUnits[leftIndex].ID() < sortedUnits[rightIndex].ID()
	})
	for _, unit := range sortedUnits {
		document.Units = append(document.Units, struct {
			ID, HouseID  string
			Floor, Rooms int
			AreaM2       float64
		}{unit.ID(), unit.HouseID(), unit.Floor(), unit.Rooms(), unit.AreaM2()})
	}

	buffer, _ := json.MarshalIndent(document, "", "  ")
	return string(buffer), problems
}
