package bench

import "time"

type Result struct {
	Task           string        `json:"task"`
	Tier           int           `json:"tier"`
	Language       string        `json:"language"`
	Passed         bool          `json:"passed"`
	ReasonaitOK    bool          `json:"reasonait_ok"`
	VerifyOK       bool          `json:"verify_ok"`
	ReasonaitError string        `json:"reasonait_error,omitempty"`
	VerifyError    string        `json:"verify_error,omitempty"`
	WorkDir        string        `json:"work_dir"`
	Duration       time.Duration `json:"duration"`
}

func Summary(results []Result) (passed int, failed int) {
	for _, r := range results {
		if r.Passed {
			passed++
		} else {
			failed++
		}
	}
	return passed, failed
}
