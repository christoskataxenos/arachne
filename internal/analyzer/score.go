package analyzer

func CalculateScore(findings []Finding) (float64, string) {
	score := 100.0

	for _, f := range findings {
		switch f.Severity {
		case SeverityCritical:
			score -= 15
		case SeverityHigh:
			score -= 8
		case SeverityMedium:
			score -= 3
		case SeverityLow:
			score -= 1
		}
	}

	if score < 0 {
		score = 0
	}

	grade := "F"
	switch {
	case score >= 95:
		grade = "A+"
	case score >= 90:
		grade = "A"
	case score >= 85:
		grade = "B+"
	case score >= 80:
		grade = "B"
	case score >= 75:
		grade = "C+"
	case score >= 70:
		grade = "C"
	case score >= 60:
		grade = "D"
	}

	return score, grade
}
