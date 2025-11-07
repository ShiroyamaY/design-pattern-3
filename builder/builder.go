package builder

import "realestate/internal/core"

type Result any

type ProjectBuilder interface {
	City(name string, configure func(*CityConfig)) ProjectBuilder
	House(cityID string, configure func(*HouseConfig)) ProjectBuilder
	Unit(houseID string, configure func(*UnitConfig)) ProjectBuilder
	InScope(scope Scope, configure func(ProjectBuilder)) ProjectBuilder
	Build() (Result, core.Problems)
}
