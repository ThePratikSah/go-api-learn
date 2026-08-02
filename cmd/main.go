package main

import (
	"github.com/thepratiksah/go-api-learn/internal/app"
)

func main() {
	if err := app.NewApp(":3000").Start(); err != nil {
		panic(err)
	}
}
