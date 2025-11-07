package core

import "fmt"

type IDGen struct{
    cityCounter int
    houseCounter int
    unitCounter int
}

func (generator *IDGen) NextCity() string { 
    generator.cityCounter++; 
    return fmt.Sprintf("C%d", generator.cityCounter) 
}
func (generator *IDGen) NextHouse() string { 
    generator.houseCounter++; 
    return fmt.Sprintf("H%d", generator.houseCounter) 
}
func (generator *IDGen) NextUnit() string { 
    generator.unitCounter++; 
    return fmt.Sprintf("U%d", generator.unitCounter) 
}
