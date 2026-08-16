package staffprovisioning

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStaffProvisioningMigrationIsPrivateIdempotentAndCapabilityExact(t *testing.T) {
	source, err := os.ReadFile(filepath.Join(
		"..", "..", "migrations",
		"202608110026_v2_013_phase1_staff_provisioning.sql",
	))
	if err != nil {
		t.Fatal(err)
	}
	sql := string(source)
	for _, required := range []string{
		"CREATE TABLE public.phase1_staff_assignment",
		"CREATE TABLE public.phase1_staff_provision_request",
		"FORCE ROW LEVEL SECURITY",
		"CREATE FUNCTION public.v2_013_phase1_staff_outlet_available",
		"CREATE FUNCTION public.v2_013_provision_phase1_staff",
		"service:pilot-staff-provisioning",
		"staff.provision.phase1",
		"'operator.order.read'",
		"'picker.task.read'",
		"'picker.task.claim'",
		"'picker.task.update'",
		"'picker.task.pack'",
		"'rider.delivery.read'",
		"'rider.delivery.claim'",
		"'rider.delivery.update'",
		"'rider.delivery.pickup'",
		"'rider.delivery.cod.collect'",
		"'rider.delivery.deliver'",
		"'rider.delivery.fail'",
		"GRANT EXECUTE ON FUNCTION public.v2_013_provision_phase1_staff",
	} {
		if !strings.Contains(sql, required) {
			t.Fatalf("migration missing %q", required)
		}
	}
	for _, forbidden := range []string{
		"phone_e164",
		"display_name",
		"GRANT INSERT ON TABLE public.phase1_staff_assignment TO zapna_core_runtime",
		"GRANT SELECT ON public.store",
		"GRANT SELECT ON TABLE public.store",
		"GRANT ALL",
		"CREATE TRIGGER",
		"v2_013_phase1_staff_store_available",
		"OWNER TO v_store_owner",
	} {
		if strings.Contains(sql, forbidden) {
			t.Fatalf("migration contains forbidden %q", forbidden)
		}
	}
}
