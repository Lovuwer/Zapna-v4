package catalogimport

import (
	"bytes"
	"errors"
	"fmt"
)

var ErrInvalidSealedResult = errors.New("catalog_import.invalid_sealed_apply_result")

type SealedApplyResult struct {
	statusCode int
	body       []byte
}

func NewSealedApplyResult(statusCode int, body []byte) (SealedApplyResult, error) {
	result := SealedApplyResult{
		statusCode: statusCode,
		body:       bytes.Clone(body),
	}
	if err := result.validate(); err != nil {
		return SealedApplyResult{}, err
	}
	return result, nil
}

func (result SealedApplyResult) validate() error {
	if result.statusCode < 100 || result.statusCode > 599 {
		return fmt.Errorf("%w: status code outside replayable range", ErrInvalidSealedResult)
	}
	noBody := result.statusCode >= 100 && result.statusCode < 200 ||
		result.statusCode == 204 ||
		result.statusCode == 205 ||
		result.statusCode == 304
	if noBody && len(result.body) != 0 {
		return fmt.Errorf("%w: body is forbidden for status", ErrInvalidSealedResult)
	}
	if !noBody && len(result.body) == 0 {
		return fmt.Errorf("%w: body is required for status", ErrInvalidSealedResult)
	}
	return nil
}

func (result SealedApplyResult) StatusCode() int {
	return result.statusCode
}

func (result SealedApplyResult) BodyBytes() []byte {
	return bytes.Clone(result.body)
}

func (result SealedApplyResult) Clone() SealedApplyResult {
	return SealedApplyResult{
		statusCode: result.statusCode,
		body:       result.BodyBytes(),
	}
}
