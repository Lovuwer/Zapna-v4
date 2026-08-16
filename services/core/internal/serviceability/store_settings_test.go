package serviceability

import "testing"

func TestValidateStoreSettingsCommandAcceptsOnlyTheMinimalIndianPilotProfile(t *testing.T) {
	authorization := Authorization{
		TenantID:   "10000000-0000-4000-8000-000000000001",
		ActorID:    "10000000-0000-4000-8000-000000000002",
		ActorType:  "tenant_member",
		Capability: updateStoreSettingsCapability,
	}
	command := validStoreSettingsCommand()
	if err := validateStoreSettingsCommand(authorization, command); err != nil {
		t.Fatalf("valid command rejected: %v", err)
	}

	tests := map[string]func(*UpdateStoreSettingsCommand){
		"non Indian support phone": func(input *UpdateStoreSettingsCommand) {
			input.SupportPhoneE164 = "+14155552671"
		},
		"unstructured postal code": func(input *UpdateStoreSettingsCommand) {
			input.PostalCode = "686001-1"
		},
		"future timezone abstraction": func(input *UpdateStoreSettingsCommand) {
			input.TimeZone = "UTC"
		},
		"empty legal name": func(input *UpdateStoreSettingsCommand) {
			input.LegalName = " "
		},
		"equal opening and closing": func(input *UpdateStoreSettingsCommand) {
			input.ClosesAtLocal = input.OpensAtLocal
		},
	}
	for name, mutate := range tests {
		t.Run(name, func(t *testing.T) {
			input := validStoreSettingsCommand()
			mutate(&input)
			if err := validateStoreSettingsCommand(authorization, input); err != ErrInvalidRequest {
				t.Fatalf("error = %v, want %v", err, ErrInvalidRequest)
			}
		})
	}
}

func validStoreSettingsCommand() UpdateStoreSettingsCommand {
	return UpdateStoreSettingsCommand{
		ExpectedVersion:  0,
		LegalName:        "Pilot Supermarket Private Limited",
		SupportPhoneE164: "+919876543210",
		AddressLine1:     "12 Market Road",
		City:             "Kottayam",
		State:            "Kerala",
		PostalCode:       "686001",
		TimeZone:         "Asia/Kolkata",
		OpensAtLocal:     "08:00",
		ClosesAtLocal:    "22:00",
		IdempotencyKey:   "operator-store-settings-0001",
		RequestID:        "10000000-0000-4000-8000-000000000003",
	}
}
