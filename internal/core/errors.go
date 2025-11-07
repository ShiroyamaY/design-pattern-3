package core

import (
    "fmt"
    "strings"
)

type Problem struct {
    Where  string
    Object string
    Field  string
    Msg    string
}

func (problem Problem) String() string {
    location := problem.Where
    if location == "" {
        location = "?"
    }
    target := problem.Object
    if problem.Field != "" {
        target += "." + problem.Field
    }
    return fmt.Sprintf("%s: %s - %s", location, target, problem.Msg)
}

type Problems []Problem

func (problems Problems) Error() string {
    if len(problems) == 0 {
        return ""
    }
    var builder strings.Builder
    for index, problem := range problems {
        if index > 0 {
            builder.WriteString("\n")
        }
        builder.WriteString(problem.String())
    }
    return builder.String()
}

func (problems *Problems) Add(where, object, field, msg string) {
    *problems = append(*problems, Problem{Where: where, Object: object, Field: field, Msg: msg})
}

func (problems Problems) HasErrors() bool { 
    return len(problems) > 0 
}

