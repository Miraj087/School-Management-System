package utils

func GradeFromMarks(m float64) (string, float64) {
	switch {
	case m >= 80:
		return "A+", 5.0
	case m >= 70:
		return "A", 4.0
	case m >= 60:
		return "A-", 3.5
	case m >= 50:
		return "B", 3.0
	case m >= 40:
		return "C", 2.0
	case m >= 33:
		return "D", 1.0
	default:
		return "F", 0.0
	}
}
