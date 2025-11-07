package model

type Address struct{
    street string
    number string
}

func NewAddress(street, number string) Address { return Address{street: street, number: number} }
func (address Address) Street() string { return address.street }
func (address Address) Number() string { return address.number }
func (address Address) String() string { return address.street + " " + address.number }

type House struct{
    id      string
    cityID  string
    address Address
    attrs   map[string]string
}

func NewHouse(id, cityID string, addr Address, attrs map[string]string) House {
    var copied map[string]string
    if len(attrs) > 0 {
        copied = make(map[string]string, len(attrs))
        for key, value := range attrs { copied[key] = value }
    }
    return House{id: id, cityID: cityID, address: addr, attrs: copied}
}

func (house House) ID() string            { return house.id }
func (house House) CityID() string        { return house.cityID }
func (house House) Address() Address      { return house.address }
func (house House) Attrs() map[string]string {
    copied := make(map[string]string, len(house.attrs))
    for key, value := range house.attrs { copied[key] = value }
    return copied
}
