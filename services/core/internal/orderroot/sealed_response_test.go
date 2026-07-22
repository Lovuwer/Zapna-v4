package orderroot

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestSealMutationResponseCopiesCanonicalJSONLine(t *testing.T) {
	t.Parallel()

	got, err := SealMutationResponse(201, map[string]any{"data": map[string]any{"order_id": "00000000-0000-4000-8000-000000000068"}})
	if err != nil {
		t.Fatal(err)
	}
	want := []byte("{\"data\":{\"order_id\":\"00000000-0000-4000-8000-000000000068\"}}\n")
	if got.StatusCode != 201 || !bytes.Equal(got.Body(), want) {
		t.Fatalf("got %#v", got)
	}
}

func TestSealMutationResponseCopiesQuoteStaleProblemGolden(t *testing.T) {
	t.Parallel()

	replacement := json.RawMessage(`{"quote_id":"00000000-0000-4000-8000-000000000075","version":3}`)
	envelope := map[string]any{
		"problem": map[string]any{
			"code":              ProblemQuoteStale,
			"current_facts":     map[string]any{"quote_version": 3},
			"replacement_quote": replacement,
		},
	}
	got, err := SealMutationResponse(409, envelope)
	if err != nil {
		t.Fatal(err)
	}
	want := []byte("{\"problem\":{\"code\":\"checkout.quote_stale\",\"current_facts\":{\"quote_version\":3},\"replacement_quote\":{\"quote_id\":\"00000000-0000-4000-8000-000000000075\",\"version\":3}}}\n")
	if got.StatusCode != 409 || !bytes.Equal(got.Body(), want) {
		t.Fatalf("got status=%d body=%q, want status=409 body=%q", got.StatusCode, got.Body(), want)
	}

	copyBeforeMutation := got.Body()
	for i := range replacement {
		replacement[i] = 'x'
	}
	if !bytes.Equal(got.Body(), copyBeforeMutation) {
		t.Fatal("sealed bytes changed after caller buffer mutation")
	}
	returnedBody := got.Body()
	returnedBody[0] = 'x'
	if !bytes.Equal(got.Body(), copyBeforeMutation) {
		t.Fatal("sealed bytes changed after returned body mutation")
	}
}

func TestSealMutationResponseRejectsInvalidStatusAndJSON(t *testing.T) {
	t.Parallel()

	for _, status := range []int{0, 99, 600} {
		if _, err := SealMutationResponse(status, map[string]any{"data": true}); err == nil {
			t.Errorf("SealMutationResponse(%d) accepted invalid status", status)
		}
	}
	if _, err := SealMutationResponse(200, make(chan int)); err == nil {
		t.Fatal("SealMutationResponse accepted an envelope that cannot encode as JSON")
	}
}
