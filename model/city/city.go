package city

import "realestate/internal/core"

type City struct {
	id      string
	name    string
	country string
}

type Builder struct {
	where string
	city  City
}

func NewBuilder(id, where string) *Builder {
	return &Builder{where: where, city: City{id: id}}
}

func (builder *Builder) ID() string    { return builder.city.id }
func (builder *Builder) Where() string { return builder.where }
func (builder *Builder) Name(value string) *Builder {
	builder.city.name = value
	return builder
}
func (builder *Builder) Country(value string) *Builder {
	builder.city.country = value
	return builder
}

func (builder *Builder) Build() (City, core.Problems) {
	result := builder.city
	var problems core.Problems
	if result.name == "" {
		problems.Add(builder.where, result.id, "name", "empty")
	}
	if result.country == "" {
		problems.Add(builder.where, result.id, "country", "empty")
	}
	return result, problems
}

func (city City) ID() string      { return city.id }
func (city City) Name() string    { return city.name }
func (city City) Country() string { return city.country }

func (builder *Builder) Clone() *Builder {
	if builder == nil {
		return nil
	}
	cloned := *builder
	return &cloned
}
