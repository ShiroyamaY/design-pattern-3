package immut

type Address struct{
    street string
    number string
}

func (address Address) Street() string { 
    return address.street 
}

func (address Address) Number() string { 
    return address.number 
}
