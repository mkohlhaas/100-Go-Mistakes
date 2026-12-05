package main

import (
	"fmt"
	"log"
)

type Route struct{}

// --------------------------------------------------- //
// Version 1: ⚠️ logging the same error multiple times //
// --------------------------------------------------- //

func GetRoute1(srcLat, srcLng, dstLat, dstLng float32) (Route, error) {
	err := validateCoordinates1(srcLat, srcLng)
	// 2nd logging
	if err != nil {
		log.Println("failed to validate source coordinates")
		return Route{}, err
	}

	err = validateCoordinates1(dstLat, dstLng)
	if err != nil {
		log.Println("failed to validate target coordinates")
		return Route{}, err
	}

	return getRoute(srcLat, srcLng, dstLat, dstLng)
}

// 1st logging
func validateCoordinates1(lat, lng float32) error {
	if lat > 90.0 || lat < -90.0 {
		log.Printf("invalid latitude: %f", lat)
		return fmt.Errorf("invalid latitude: %f", lat) // ⚠️ no error wrapping
	}
	if lng > 180.0 || lng < -180.0 {
		log.Printf("invalid longitude: %f", lng)
		return fmt.Errorf("invalid longitude: %f", lng) // ⚠️ no error wrapping
	}
	return nil
}

// ------------------------------------------------------ //
// Version 2: ⚠️ logs once (in main) but no added context //
// ------------------------------------------------------ //

func GetRoute2(srcLat, srcLng, dstLat, dstLng float32) (Route, error) {
	err := validateCoordinates2(srcLat, srcLng)
	if err != nil {
		return Route{}, err
	}

	err = validateCoordinates2(dstLat, dstLng)
	if err != nil {
		return Route{}, err
	}

	return getRoute(srcLat, srcLng, dstLat, dstLng)
}

func validateCoordinates2(lat, lng float32) error {
	if lat > 90.0 || lat < -90.0 {
		return fmt.Errorf("invalid latitude: %f", lat)
	}
	if lng > 180.0 || lng < -180.0 {
		return fmt.Errorf("invalid longitude: %f", lng)
	}
	return nil
}

// ------------------------------------------------------------------- //
// Version 3: 👍 handles error once (wraps with %w), logged once in main() //
// ------------------------------------------------------------------- //

// same validation code as in Version 2, but uses error wrapping

func GetRoute3(srcLat, srcLng, dstLat, dstLng float32) (Route, error) {
	err := validateCoordinates2(srcLat, srcLng)
	if err != nil {
		return Route{},
			fmt.Errorf("failed to validate source coordinates: %w", err)
	}

	err = validateCoordinates2(dstLat, dstLng)
	if err != nil {
		return Route{},
			fmt.Errorf("failed to validate target coordinates: %w", err)
	}

	return getRoute(srcLat, srcLng, dstLat, dstLng)
}

// getRoute is a stub for the example; it ignores inputs and always succeeds.
func getRoute(lat, lng, lat2, lng2 float32) (Route, error) {
	_ = lat
	_ = lng
	_ = lat2
	_ = lng2
	return Route{}, nil
}

// ---- //
// Main //
// ---- //

func main() {
	valid := func(name string, f func(float32, float32, float32, float32) (Route, error)) {
		if _, err := f(48.8566, 2.3522, 52.5200, 13.4050); err != nil {
			fmt.Printf("%s\nunexpected error: %v\n", name, err)
		} else {
			fmt.Printf("%s\nsuccess\n", name)
		}
	}

	invalid := func(f func(float32, float32, float32, float32) (Route, error)) {
		_, err := f(200.0, 2.3522, 52.5200, 13.4050)
		log.Printf("logging in main: %v", err)
	}

	valid("=== GetRoute1 ===", GetRoute1)
	fmt.Println("--------------------------------------------------------------------------------------------------------")
	invalid(GetRoute1)

	fmt.Println("--------------------------------------------------------------------------------------------------------")
	fmt.Println()

	valid("=== GetRoute2 ===", GetRoute2)
	fmt.Println("--------------------------------------------------------------------------------------------------------")
	invalid(GetRoute2)

	fmt.Println("--------------------------------------------------------------------------------------------------------")
	fmt.Println()

	valid("=== GetRoute3 ===", GetRoute3)
	fmt.Println("--------------------------------------------------------------------------------------------------------")
	invalid(GetRoute3)
}
