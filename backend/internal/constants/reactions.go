package constants

func ValidMessageReaction(reaction string) bool {
	switch reaction {
	case "like", "love", "laugh", "celebrate":
		return true
	default:
		return false
	}
}
