package public

type SetTime struct {
	CurrentDate *int `json:"current_date" binding:"omitempty,gte=0"`
}
type SetMod struct {
	Moderation *bool `json:"moderation" binding:"required"`
}
type SetGen struct {
	Generation *bool `json:"generation" binding:"required"`
}
