package main

import "github.com/aimmetal-tech/1ztrip/server/internal/app"

// @title 1zTrip API
// @version 1.0.0
// @description API documentation for JianTrip, the 1zTrip travel backend.
// @BasePath /
// @schemes http https
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Enter a JWT token with the Bearer prefix, for example: Bearer eyJhbGciOi...
func main() {
	app.Main()
}
