package model

type City struct{
    id      string
    name    string
    country string
}

func NewCity(id, name, country string) City {
    return City{id: id, name: name, country: country}
}

func (city City) ID() string {
    return city.id
}
func (city City) Name() string { 
    return city.name 
}
func (city City) Country() string { 
    return city.country 
}
