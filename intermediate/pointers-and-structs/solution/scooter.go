package solution

import "strconv"

type Scooter struct {
	speed   int
	battery int
}

func NewScooter(speed, battery int) *Scooter {
	return &Scooter{speed: speed, battery: battery}
}

func GetSpeed(s *Scooter) int {
	return s.speed
}

func GetBattery(s *Scooter) int {
	return s.battery
}

func ChargeScooter(s *Scooter, minutes int) {
	if s == nil || minutes <= 0 {
		return
	}

	const maxBattery = 100
	battery := min(s.battery, maxBattery)
	s.battery = min(battery+minutes/2, maxBattery)
}

func TryRide(s *Scooter, distance int) string {
	if s == nil || s.speed <= 0 || distance < 0 {
		return ""
	}

	batteryCost := distance / 2
	if s.battery < batteryCost {
		s.battery = 0
		return ""
	}

	s.battery -= batteryCost
	duration := float64(distance) / float64(s.speed)
	return strconv.FormatFloat(duration, 'f', 2, 64)
}
