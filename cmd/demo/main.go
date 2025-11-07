package main

import (
	"fmt"

	"realestate/builder"
	"realestate/immut"
)

func main() {
	overview()
	demoFluentAndScope()
	demoHighLevelOps()
	demoAbstractBuilders()
	demoValidationAggregation()
	demoImmutableOnly()
}

func overview() {
	fmt.Println("== Overview")
	fmt.Println("- Fluent builder: chain City/House/Unit with delegate configuration")
	fmt.Println("- Scope pattern: shared settings (country/currency/default city)")
	fmt.Println("- Encapsulation: access via *Config types; coupled rule SizeAndRooms")
	fmt.Println("- Abstract builders: ProjectBuilder interface with multiple implementations")
	fmt.Println("- Validation: aggregated errors with call-site (file:line)")
	fmt.Println("- Identifiers: only by ids, no direct object references")
	fmt.Println("- Immutable-only builder: each change returns a new copy")
	fmt.Println()
}

func demoFluentAndScope() {
	fmt.Println("== Fluent + Scope + Delegate configuration")
	scope := builder.Scope{}.WithCountry("UA").WithCurrency("UAH").WithCity("Kyiv")
	jsonBuilder := builder.NewJSONBuilder(scope)

	jsonBuilder.City("Kyiv", func(cityConfig *builder.CityConfig) {
		cityConfig.Country("UA")
	})

	jsonBuilder.House("C1", func(houseConfig *builder.HouseConfig) {
		houseConfig.Address("Main", "1A")
		houseConfig.Feature("type", "brick")
		houseConfig.SizeAndRooms(120, 4) // coupled rule: size and rooms set together
	})

	jsonBuilder.Unit("H1", func(unitConfig *builder.UnitConfig) {
		unitConfig.Floor(5)
		unitConfig.Rooms(2)
		unitConfig.AreaM2(52.25)
	})

	jsonBuilder.InScope(scope.WithCountry("PL").WithCurrency("PLN"), func(projectBuilder builder.ProjectBuilder) {
		projectBuilder.City("Warsaw", nil)
		projectBuilder.House("C2", func(houseConfig *builder.HouseConfig) { houseConfig.Address("Nowy Swiat", "10") })
	})

	result, problems := jsonBuilder.Build()
	if problems.HasErrors() {
		fmt.Println("Validation errors:")
		for _, problem := range problems {
			fmt.Println("-", problem)
		}
	} else if s, isString := result.(string); isString {
		fmt.Println("JSON output:")
		fmt.Println(s)
	}
	fmt.Println()
}

func demoHighLevelOps() {
	fmt.Println("== High-level operations (copy attributes)")
	scope := builder.Scope{}.WithCountry("UA")
	jsonBuilder := builder.NewJSONBuilder(scope)

	jsonBuilder.City("Kyiv", nil)                                    // C1
	jsonBuilder.House("C1", func(houseConfig *builder.HouseConfig) { // H1
		houseConfig.Address("Main", "1A")
		houseConfig.Feature("insulation", "A+")
		houseConfig.Feature("heating", "gas")
	})
	jsonBuilder.House("C1", func(houseConfig *builder.HouseConfig) { // H2
		houseConfig.Address("Main", "2B")
	})

	jsonBuilder.CopyHouseAttrs("H1", "H2", "insulation")

	result, problems := jsonBuilder.Build()
	if problems.HasErrors() {
		fmt.Println("Validation errors:")
		for _, problem := range problems {
			fmt.Println("-", problem)
		}
	} else if s, isString := result.(string); isString {
		fmt.Println("JSON with inherited attributes:")
		fmt.Println(s)
	}
	fmt.Println()
}

func demoAbstractBuilders() {
	fmt.Println("== Abstract builders (ProjectBuilder interface)")
	buildProject := func(projectBuilder builder.ProjectBuilder) {
		projectBuilder.City("CityA", nil)
		projectBuilder.House("C1", func(houseConfig *builder.HouseConfig) {
			houseConfig.Address("Alpha", "1")
			houseConfig.Feature("type", "panel")
		})
		projectBuilder.Unit("H1", func(unitConfig *builder.UnitConfig) { unitConfig.Floor(2); unitConfig.Rooms(1); unitConfig.AreaM2(28) })
		output, problems := projectBuilder.Build()
		if problems.HasErrors() {
			fmt.Println("- errors:")
			for _, problem := range problems {
				fmt.Println("  ", problem)
			}
		} else if s, isString := output.(string); isString {
			fmt.Println(s)
		}
	}

	fmt.Println("-- JSONBuilder")
	buildProject(builder.NewJSONBuilder(builder.Scope{}.WithCountry("UA")))

	fmt.Println("-- CatalogBuilder (different grouping + stricter rules)")
	buildProject(builder.NewCatalogBuilder(builder.Scope{}.WithCountry("UA").WithCurrency("UAH")))
	fmt.Println()
}

func demoValidationAggregation() {
	fmt.Println("== Aggregated validation with call-site")
	catalogBuilder := builder.NewCatalogBuilder(builder.Scope{})
	catalogBuilder.City("", nil) // empty name
	catalogBuilder.House("C999", func(houseConfig *builder.HouseConfig) { /* missing address */ })
	catalogBuilder.Unit("H999", func(unitConfig *builder.UnitConfig) {
		unitConfig.Rooms(0)
		unitConfig.AreaM2(10) /* < 15 for CatalogBuilder */
	})

	_, problems := catalogBuilder.Build()
	for _, problem := range problems {
		fmt.Println("-", problem)
	}
	fmt.Println()
}

func demoImmutableOnly() {
	fmt.Println("== Immutable-only builder")
	project := immut.NewProject().
		City("Kyiv", "UA").
		House("C1", "Main", "1A", map[string]string{"type": "brick"}).
		Unit("H1", 5, 2, 52.25)

	output, problems := project.BuildJSON()
	if problems.HasErrors() {
		fmt.Println("Errors:")
		for _, problem := range problems {
			fmt.Println("-", problem)
		}
	} else {
		fmt.Println("JSON (immutable):")
		fmt.Println(output)
	}
	fmt.Println()
}
