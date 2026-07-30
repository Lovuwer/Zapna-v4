package mapping

import (
	"context"
	"errors"
	"time"
)

type FakeProviderMode string

const (
	FakeProviderSuccess     FakeProviderMode = "success"
	FakeProviderTimeout     FakeProviderMode = "timeout"
	FakeProviderUnavailable FakeProviderMode = "unavailable"
	FakeProviderMalformed   FakeProviderMode = "malformed"
	FakeProviderSchemaDrift FakeProviderMode = "schema_drift"
)

type FakeProvider struct {
	Mode FakeProviderMode
	Raw  []byte
}

func (FakeProvider) Key() ProviderKey { return ProviderFake }

func (provider FakeProvider) Suggest(ctx context.Context, input ProviderInput) ([]Suggestion, error) {
	if err := ValidatePromptInput(input); err != nil {
		return nil, err
	}
	switch provider.Mode {
	case FakeProviderTimeout:
		select {
		case <-ctx.Done():
			return nil, ErrProviderTimeout
		case <-time.After(time.Millisecond):
			return nil, ErrProviderTimeout
		}
	case FakeProviderUnavailable:
		return nil, ErrProviderUnavailable
	case FakeProviderMalformed:
		return DecodeStructuredOutput([]byte(`{"schema_version":`), input)
	case FakeProviderSchemaDrift:
		return DecodeStructuredOutput([]byte(`{"schema_version":"v-next","suggestions":[]}`), input)
	case FakeProviderSuccess, "":
		if len(provider.Raw) == 0 {
			return nil, errors.New("mapping.fake_provider_fixture_missing")
		}
		return DecodeStructuredOutput(provider.Raw, input)
	default:
		return nil, ErrProviderConfiguration
	}
}
