package animals

// FoodLandedEventType is the event type published when thrown food lands.
const FoodLandedEventType = "animal.food_landed"

// FoodLandedEvent reports the world-pixel landing point of thrown food.
type FoodLandedEvent struct {
	X int
	Y int
}

// Type implements the engine event interface.
func (e FoodLandedEvent) Type() string {
	return FoodLandedEventType
}
