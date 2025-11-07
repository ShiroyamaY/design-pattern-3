package immut

import (
	"encoding/json"
	"sort"

	"realestate/internal/core"
	"realestate/model"
)

type Builder struct {
    ids    core.IDGen
    cities []model.City
    houses []model.House
    units  []model.Unit
}

func NewProject() Builder { 
    return Builder{} 
}

func (builder Builder) City(name, country string) Builder {
    nextBuilder := builder
    id := nextBuilder.ids.NextCity()
    nextBuilder.cities = append(append([]model.City{}, nextBuilder.cities...), model.NewCity(id, name, country))
    return nextBuilder
}

func (builder Builder) House(cityID, street, number string, attrs map[string]string) Builder {
    nextBuilder := builder
    id := nextBuilder.ids.NextHouse()
    address := model.NewAddress(street, number)
    nextBuilder.houses = append(append([]model.House{}, nextBuilder.houses...), model.NewHouse(id, cityID, address, attrs))
    return nextBuilder
}

func (builder Builder) Unit(houseID string, floor, rooms int, areaM2 float64) Builder {
    nextBuilder := builder
    id := nextBuilder.ids.NextUnit()
    nextBuilder.units = append(append([]model.Unit{}, nextBuilder.units...), model.NewUnit(id, houseID, floor, rooms, areaM2))
    return nextBuilder
}

// Basic validation mirroring core rules, aggregated
func (builder Builder) validate() core.Problems {
    var problems core.Problems
    cityExists := map[string]bool{}
    for _, city := range builder.cities {
        if city.Name() == "" {
            problems.Add("", city.ID(), "name", "empty")
        }
        if city.Country() == "" {
            problems.Add("", city.ID(), "country", "empty")
        }
        cityExists[city.ID()] = true
    }
    houseExists := map[string]bool{}
    for _, house := range builder.houses {
        if !cityExists[house.CityID()] {
            problems.Add("", house.ID(), "cityID", "unknown city id")
        }
        if house.Address().Street() == "" || house.Address().Number() == "" {
            problems.Add("", house.ID(), "address", "street and number required")
        }
        houseExists[house.ID()] = true
    }
    for _, unit := range builder.units {
        if !houseExists[unit.HouseID()] {
            problems.Add("", unit.ID(), "houseID", "unknown house id")
        }
        if unit.Rooms() <= 0 {
            problems.Add("", unit.ID(), "rooms", "must be > 0")
        }
        if unit.AreaM2() <= 0 {
            problems.Add("", unit.ID(), "areaM2", "must be > 0")
        }
    }
    return problems
}

// Build returns a stable JSON document for snapshot-like use
func (builder Builder) BuildJSON() (string, core.Problems) {
    problems := builder.validate()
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
    var document outputDoc
    sortedCities := append([]model.City{}, builder.cities...)
    sort.Slice(sortedCities, func(leftIndex, rightIndex int) bool { return sortedCities[leftIndex].ID() < sortedCities[rightIndex].ID() })
    for _, city := range sortedCities {
        document.Cities = append(document.Cities, struct{ ID, Name, Country string }{city.ID(), city.Name(), city.Country()})
    }

    sortedHouses := append([]model.House{}, builder.houses...)
    sort.Slice(sortedHouses, func(leftIndex, rightIndex int) bool { return sortedHouses[leftIndex].ID() < sortedHouses[rightIndex].ID() })
    for _, house := range sortedHouses {
        document.Houses = append(document.Houses, struct {
            ID, CityID, Street, Number string
            Attrs                      map[string]string
        }{house.ID(), house.CityID(), house.Address().Street(), house.Address().Number(), house.Attrs()})
    }

    sortedUnits := append([]model.Unit{}, builder.units...)
    sort.Slice(sortedUnits, func(leftIndex, rightIndex int) bool { return sortedUnits[leftIndex].ID() < sortedUnits[rightIndex].ID() })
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
