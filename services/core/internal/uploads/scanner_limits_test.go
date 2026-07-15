package uploads

import "testing"

func TestUploadScanProductionLimitContractFailsClosed(t *testing.T) {
	valid := ClamdProductionLimits{
		MaxScanSizeBytes: RequiredClamdMaxScanSizeBytes,
		MaxFileSizeBytes: RequiredClamdMaxFileSizeBytes,
		MaxRecursion:     RequiredClamdMaxRecursion,
		MaxFiles:         RequiredClamdMaxFiles,
		AlertExceedsMax:  true,
	}
	if err := ValidateClamdProductionLimits(valid); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name   string
		mutate func(*ClamdProductionLimits)
	}{
		{"scan size", func(value *ClamdProductionLimits) { value.MaxScanSizeBytes-- }},
		{"file size", func(value *ClamdProductionLimits) { value.MaxFileSizeBytes-- }},
		{"recursion", func(value *ClamdProductionLimits) { value.MaxRecursion-- }},
		{"files", func(value *ClamdProductionLimits) { value.MaxFiles-- }},
		{"alert", func(value *ClamdProductionLimits) { value.AlertExceedsMax = false }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			candidate := valid
			test.mutate(&candidate)
			if err := ValidateClamdProductionLimits(candidate); err == nil {
				t.Fatal("undersized clamd contract accepted")
			}
		})
	}
}
