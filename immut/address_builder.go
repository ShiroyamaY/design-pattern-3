package immut

type AddressBuilder struct{ 
	address Address 
}

func NewAddress() AddressBuilder { 
	return AddressBuilder{} 
}

func (builder AddressBuilder) Street(value string) AddressBuilder { 
	nextBuilder := builder; 
	nextBuilder.address.street = value; 
	return nextBuilder 
}

func (builder AddressBuilder) Number(value string) AddressBuilder { 
	nextBuilder := builder; 
	nextBuilder.address.number = value; 
	return nextBuilder 
}

func (builder AddressBuilder) Build() Address { 
	return builder.address 
}
