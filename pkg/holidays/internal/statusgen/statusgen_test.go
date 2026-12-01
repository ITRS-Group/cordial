package statusgen

import (
	"strings"
	"testing"
)

const sample = `<?xml version="1.0" encoding="ISO-8859-1"?>
<gateway compatibility="1">
	<activeTimes>
		<activeTimeGroup name="Layer 0 - Holidays">
			<activeTimeGroup name="Layer 0 - Testland - Testland">
				<activeTime name="Holidays - TL - Public">
                    <!-- Gathered: 2026-12-01

Confidence: Medium - official page.

Sources:
- https://example.org/holidays (Example's holiday page)

Notes:
Timezone: UTC. -->
					<scheduledPeriod><date>25/12</date><override>true</override></scheduledPeriod>
					<scheduledPeriod><date>01/01/2027</date><override>true</override></scheduledPeriod>
				</activeTime>
				<activeTime disabled="true" name="Holidays - TL Old - Exchange">
                    <!-- Gathered: 2026-12-01

Confidence: Low - past dates only.

Sources:
- https://example.org/old

Notes:
Timezone: UTC. -->
					<scheduledPeriod><date>01/10/2026</date><override>true</override></scheduledPeriod>
				</activeTime>
			</activeTimeGroup>
		</activeTimeGroup>
	</activeTimes>
</gateway>
`

func TestUpdate(t *testing.T) {
	statuses := map[string]Status{"Holidays - Elsewhere - Public": {Refresh: "stale", Note: "other include"}}
	out, err := Update([]byte(sample), statuses)
	if err != nil {
		t.Fatal(err)
	}
	text := string(out)
	for _, want := range []string{
		"CREATE TABLE holiday_calendars_testland",
		"&apos;Holidays - TL - Public&apos;, &apos;Public&apos;, &apos;Medium&apos;, &apos;2026-12-01&apos;, &apos;ok&apos;, &apos;2027-01-01&apos;",
		"&apos;12-25&apos;, &apos;2027-01-01&apos;)",
		"&apos;Holidays - TL Old - Exchange&apos;, &apos;Exchange&apos;, &apos;Low&apos;, &apos;2026-12-01&apos;, &apos;expired&apos;, &apos;2026-10-01&apos;",
		"<label>Source: Example's holiday page</label>",
		"<label>Source: example.org</label>",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("output lacks %q", want)
		}
	}
	again, err := Update(out, statuses)
	if err != nil {
		t.Fatal(err)
	}
	if string(again) != text {
		t.Error("Update is not idempotent")
	}
}

func TestUpdateRejectsInconsistentStatus(t *testing.T) {
	for name, statuses := range map[string]map[string]Status{
		"expired calendar marked stale":   {"Holidays - TL Old - Exchange": {Refresh: "stale", Note: "x"}},
		"current calendar marked expired": {"Holidays - TL - Public": {Refresh: "expired", Note: "x"}},
	} {
		if _, err := Update([]byte(sample), statuses); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}

func TestLoadStatuses(t *testing.T) {
	good := "calendar,refresh,note\nA,stale,\"a, b\"\n"
	if s, err := LoadStatuses(strings.NewReader(good)); err != nil || s["A"].Note != "a, b" {
		t.Fatalf("good table: %v %v", s, err)
	}
	for name, bad := range map[string]string{
		"header":  "name,refresh,note\n",
		"refresh": "calendar,refresh,note\nA,ok,x\n",
		"note":    "calendar,refresh,note\nA,partial,\n",
		"dup":     "calendar,refresh,note\nA,stale,x\nA,partial,y\n",
	} {
		if _, err := LoadStatuses(strings.NewReader(bad)); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}
