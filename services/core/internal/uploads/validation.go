package uploads

import (
	"crypto/subtle"
	"encoding/hex"
	"path"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

var lowercaseSHA256Pattern = regexp.MustCompile(`^[0-9a-f]{64}$`)

// ValidateScope compares caller-resolved scope with the authoritative object
// lineage. It never normalizes or partially matches tenant/store/outlet IDs.
func ValidateScope(expected Scope, actual Scope) ValidationResult {
	if !expected.Matches(actual) {
		return invalid(ProblemWrongStoreOrOutlet, "scope", "scope_mismatch")
	}
	return validResult()
}

func ValidateCreationInput(input CreationInput) ValidationResult {
	if !input.Scope.Complete() {
		return invalid(ProblemWrongStoreOrOutlet, "scope", "incomplete_scope")
	}
	policy, ok := policyForKind(input.Kind)
	if !ok {
		return invalid(ProblemKindNotAllowed, "kind", "unsupported_kind")
	}
	if !containsExact(policy.contentTypes, input.ContentType) {
		return invalid(ProblemContentTypeNotAllowed, "content_type", "unsupported_content_type")
	}
	if _, result := SanitizeDisplayFilename(input.OriginalFilename); !result.OK() {
		return result
	}
	if input.SizeBytes <= 0 {
		return invalid(ProblemSizeLimitExceeded, "size_bytes", "invalid_size")
	}
	if input.SizeBytes > policy.maxBytes {
		return invalid(ProblemSizeLimitExceeded, "size_bytes", "size_limit_exceeded")
	}
	if !validLowercaseSHA256(input.SHA256) {
		return invalid(ProblemChecksumMismatch, "sha256", "invalid_sha256")
	}
	return validResult()
}

func ValidateFinalizeInput(input FinalizeInput) ValidationResult {
	if result := ValidateCreationInput(input.Creation); !result.OK() {
		return result
	}
	policy, _ := policyForKind(input.Creation.Kind)
	if !containsExact(policy.contentTypes, input.DetectedContentType) {
		return invalid(ProblemContentTypeNotAllowed, "detected_content_type", "unsupported_detected_content_type")
	}
	if input.Creation.ContentType != input.DetectedContentType {
		return invalid(ProblemContentTypeNotAllowed, "detected_content_type", "declared_detected_mismatch")
	}
	if input.FinalSizeBytes <= 0 {
		return invalid(ProblemSizeLimitExceeded, "final_size_bytes", "invalid_size")
	}
	if input.FinalSizeBytes > policy.maxBytes {
		return invalid(ProblemSizeLimitExceeded, "final_size_bytes", "size_limit_exceeded")
	}
	if input.Creation.SizeBytes != input.FinalSizeBytes {
		return invalid(ProblemSizeLimitExceeded, "final_size_bytes", "declared_size_mismatch")
	}
	if !validLowercaseSHA256(input.ContentSHA256) {
		return invalid(ProblemChecksumMismatch, "sha256", "invalid_sha256")
	}
	if !sameSHA256(input.Creation.SHA256, input.ContentSHA256) {
		return invalid(ProblemChecksumMismatch, "sha256", "checksum_mismatch")
	}
	return validResult()
}

func SanitizeDisplayFilename(value string) (string, ValidationResult) {
	if !utf8.ValidString(value) {
		return "", invalid(ProblemRequestValidationFailed, "original_filename", "invalid_utf8")
	}
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return "", invalid(ProblemRequestValidationFailed, "original_filename", "filename_required")
	}
	for _, r := range trimmed {
		if unicode.IsControl(r) {
			return "", invalid(ProblemRequestValidationFailed, "original_filename", "control_character")
		}
	}
	base := path.Base(strings.ReplaceAll(trimmed, `\`, "/"))
	if base == "" || base == "." || base == ".." {
		return "", invalid(ProblemRequestValidationFailed, "original_filename", "filename_required")
	}
	if len(base) > MaxDisplayFilenameBytes {
		return "", invalid(ProblemRequestValidationFailed, "original_filename", "filename_too_long")
	}
	return base, validResult()
}

func ValidateImageDimensions(width int, height int) ValidationResult {
	if width <= 0 || height <= 0 {
		return invalid(ProblemSizeLimitExceeded, "dimensions", "invalid_image_dimensions")
	}
	if width > MaxImageDimension || height > MaxImageDimension {
		return invalid(ProblemSizeLimitExceeded, "dimensions", "image_dimension_limit")
	}
	if width > MaxImagePixels/height {
		return invalid(ProblemSizeLimitExceeded, "dimensions", "image_pixel_limit")
	}
	return validResult()
}

func PlanImageVariant(width int, height int, name VariantName, hasAlpha bool) (ImageVariantPlan, ValidationResult) {
	if result := ValidateImageDimensions(width, height); !result.OK() {
		return ImageVariantPlan{}, result
	}
	spec, ok := imageVariantSpec(name)
	if !ok {
		return ImageVariantPlan{}, invalid(ProblemRequestValidationFailed, "variant_name", "unknown_variant")
	}
	plannedWidth, plannedHeight := boundedDimensions(width, height, spec.MaxLongEdge)
	plan := ImageVariantPlan{
		Name:        name,
		Width:       plannedWidth,
		Height:      plannedHeight,
		ContentType: MIMEImageJPEG,
		JPEGQuality: DefaultJPEGQuality,
	}
	if hasAlpha {
		plan.ContentType = MIMEImagePNG
		plan.JPEGQuality = 0
	}
	return plan, validResult()
}

func ShapeSafeMetadata(source MetadataSource) (SafeMetadata, ValidationResult) {
	if !source.Scope.Complete() {
		return SafeMetadata{}, invalid(ProblemWrongStoreOrOutlet, "scope", "incomplete_scope")
	}
	if strings.TrimSpace(source.UploadID) == "" {
		return SafeMetadata{}, invalid(ProblemObjectNotFound, "upload_id", "upload_id_required")
	}
	if _, ok := policyForKind(source.Kind); !ok {
		return SafeMetadata{}, invalid(ProblemKindNotAllowed, "kind", "unsupported_kind")
	}
	if !knownLifecycleState(source.State) || !knownScanState(source.ScanState) || !knownProcessingState(source.ProcessingState) {
		return SafeMetadata{}, invalid(ProblemInternal, "state", "invalid_persisted_state")
	}
	filename, result := SanitizeDisplayFilename(source.OriginalFilename)
	if !result.OK() {
		return SafeMetadata{}, result
	}
	if source.FinalSizeBytes < 0 {
		return SafeMetadata{}, invalid(ProblemInternal, "final_size_bytes", "invalid_persisted_size")
	}
	if source.ContentSHA256 != "" && !validLowercaseSHA256(source.ContentSHA256) {
		return SafeMetadata{}, invalid(ProblemInternal, "sha256", "invalid_persisted_sha256")
	}
	return SafeMetadata{
		Scope:               source.Scope,
		UploadID:            source.UploadID,
		Kind:                source.Kind,
		State:               source.State,
		OriginalFilename:    filename,
		DeclaredContentType: source.DeclaredContentType,
		DetectedContentType: source.DetectedContentType,
		FinalSizeBytes:      source.FinalSizeBytes,
		ContentSHA256:       source.ContentSHA256,
		ScanState:           source.ScanState,
		ProcessingState:     source.ProcessingState,
		UploadedByActorID:   source.UploadedByActorID,
		CreatedAt:           source.CreatedAt,
		UpdatedAt:           source.UpdatedAt,
		ReadyAt:             source.ReadyAt,
	}, validResult()
}

func validLowercaseSHA256(value string) bool {
	return lowercaseSHA256Pattern.MatchString(value)
}

func sameSHA256(left string, right string) bool {
	leftBytes, leftErr := hex.DecodeString(left)
	rightBytes, rightErr := hex.DecodeString(right)
	return leftErr == nil && rightErr == nil && len(leftBytes) == 32 && len(rightBytes) == 32 && subtle.ConstantTimeCompare(leftBytes, rightBytes) == 1
}

func containsExact(values []string, value string) bool {
	for _, candidate := range values {
		if candidate == value {
			return true
		}
	}
	return false
}

func imageVariantSpec(name VariantName) (ImageVariantSpec, bool) {
	for _, spec := range imageVariantSpecs {
		if spec.Name == name {
			return spec, true
		}
	}
	return ImageVariantSpec{}, false
}

func boundedDimensions(width int, height int, maxLongEdge int) (int, int) {
	if width <= maxLongEdge && height <= maxLongEdge {
		return width, height
	}
	if width >= height {
		return maxLongEdge, maxInt(1, (height*maxLongEdge+width/2)/width)
	}
	return maxInt(1, (width*maxLongEdge+height/2)/height), maxLongEdge
}

func maxInt(left int, right int) int {
	if left > right {
		return left
	}
	return right
}

func knownLifecycleState(value LifecycleState) bool {
	for _, candidate := range lifecycleStates {
		if candidate == value {
			return true
		}
	}
	return false
}

func knownScanState(value ScanState) bool {
	for _, candidate := range scanStates {
		if candidate == value {
			return true
		}
	}
	return false
}

func knownProcessingState(value ProcessingState) bool {
	for _, candidate := range processingStates {
		if candidate == value {
			return true
		}
	}
	return false
}
