package builder

type Scope struct {
	Country  string
	Currency string
	City     string
}

func (scope Scope) WithCountry(country string) Scope   { scope.Country = country; return scope }
func (scope Scope) WithCurrency(currency string) Scope { scope.Currency = currency; return scope }
func (scope Scope) WithCity(city string) Scope         { scope.City = city; return scope }
