package catalogimport

import "testing"

func TestPostgresApprovalPolicyDefaultsStrictAndAllowsExplicitOwnerMode(t *testing.T) {
	strict := ApprovalPolicy{}
	if strict.allowsApproval("owner-actor", "owner-actor") {
		t.Fatal("default catalog approval policy allowed creator approval")
	}
	if !strict.allowsApproval("creator-actor", "approver-actor") {
		t.Fatal("default catalog approval policy denied an independent approver")
	}
	owner := ApprovalPolicy{AllowCreatorApproval: true}
	if !owner.allowsApproval("owner-actor", "owner-actor") {
		t.Fatal("explicit owner catalog approval policy remained strict")
	}
}
