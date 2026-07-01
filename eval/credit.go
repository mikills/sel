package eval

func RiskGrade(score int64) string {
	switch {
	case score >= 760:
		return "A"
	case score >= 720:
		return "B"
	case score >= 680:
		return "C"
	case score >= 640:
		return "D"
	case score >= 600:
		return "E"
	default:
		return "F"
	}
}
