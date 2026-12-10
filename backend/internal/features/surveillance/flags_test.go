package surveillance

import "testing"

func TestParseCents(t *testing.T) {
	for in, want := range map[string]cents{"0.00": 0, "12.5": 1250, "20.01": 2001, "7": 700, "355555550.00": 35555555000} {
		got, err := parseCents(in)
		if err != nil || got != want {
			t.Errorf("parseCents(%q) = %d, %v; want %d", in, got, err, want)
		}
	}
	if _, err := parseCents("1.234"); err == nil {
		t.Error("more than two decimals must be rejected")
	}
}

func TestFactFlagThresholds(t *testing.T) {
	type flag struct {
		subject  string
		severity int
	}
	for _, c := range []struct {
		disease, indicator string
		value              string
		want               flag
	}{
		{"Plague", "", "0.00", flag{}},
		{"Plague", "", "0.01", flag{"Plague", 4}},
		{"Dengue Fever", "", "1.00", flag{}},
		{"Dengue Fever", "", "1.01", flag{"Dengue Fever", 3}},
		{"Influenza new subtype", "", "0.00", flag{}},
		{"Influenza new subtype", "", "1.00", flag{"Influenza new subtype", 1}},
		{"Influenza new subtype", "", "1.50", flag{"Influenza new subtype", 2}},
		{"Influenza new subtype", "", "10.00", flag{"Influenza new subtype", 3}}, // Red is tested before Yellow
		{"Influenza new subtype", "", "20.00", flag{"Influenza new subtype", 3}},
		{"Influenza new subtype", "", "20.01", flag{"Influenza new subtype", 4}},
		{"Suspected Rabies", "", "1.00", flag{"Suspected Rabies", 1}},
		{"Suspected Rabies", "", "4.00", flag{"Suspected Rabies", 2}},
		{"Suspected Rabies", "", "4.50", flag{}}, // between the scripts' ranges
		{"Suspected Rabies", "", "5.00", flag{"Suspected Rabies", 3}},
		{"Anthrax", "", "0.99", flag{}},
		{"Anthrax", "", "1.00", flag{"Anthrax", 4}},
		{"Cholera", "", "0.00", flag{"Cholera", 3}}, // zero is still Red, as in the scripts
		{"Cholera", "", "10.00", flag{"Cholera", 4}},
		{"Measles", "", "0.00", flag{"Measles", 1}},
		{"Measles", "", "5.01", flag{"Measles", 2}},
		{"Measles", "", "10.00", flag{"Measles", 3}},
		{"Measles", "", "20.01", flag{"Measles", 4}},
		{"", "Maternal Deaths", "0.00", flag{"Maternal Deaths", 3}},
		{"", "Maternal Deaths", "5.00", flag{"Maternal Deaths", 4}},
		{"Malaria Diagnosed Deaths", "", "1.00", flag{"Malaria", 4}},
		{"Malaria Diagnosed Deaths", "", "0.00", flag{}},
		{"Viral Haemorrhagic Fever", "", "0.00", flag{}},
		{"Viral Haemorrhagic Fever", "", "1.00", flag{"Viral Haemorrhagic Fever", 4}},
		{"Mpox", "", "1.00", flag{"Mpox", 4}},
		{"Polio", "", "1.00", flag{"Polio", 4}},
		{"Meningococcal Meningitis", "", "0.99", flag{}},
		{"Meningococcal Meningitis", "", "1.00", flag{"Meningococcal Meningitis", 2}},
		{"Meningococcal Meningitis", "", "4.50", flag{"Meningococcal Meningitis", 3}},
		{"Meningococcal Meningitis", "", "5.00", flag{"Meningococcal Meningitis", 4}},
		{"Shigella", "", "0.99", flag{}},
		{"Shigella", "", "1.00", flag{"Shigella", 1}},
		{"Shigella", "", "4.50", flag{"Shigella", 2}},
		{"Shigella", "", "5.00", flag{"Shigella", 3}},
		{"", "Fresh Still Birth Deaths", "9.00", flag{}}, // flagged as summed perinatal deaths
		{"Ebola", "", "9.00", flag{}},
		{"", "Cases Tested with RDT", "9.00", flag{}},
	} {
		v, err := parseCents(c.value)
		if err != nil {
			t.Fatal(err)
		}
		subject, severity, _ := factFlag(c.disease, c.indicator, v)
		if got := (flag{subject, severity}); got != c.want {
			t.Errorf("%s%s %s = %+v, want %+v", c.disease, c.indicator, c.value, got, c.want)
		}
	}
}

func TestPositivitySeverityRoundsLikePostgres(t *testing.T) {
	for _, c := range []struct {
		tested, positives cents
		want              int
	}{
		{10000, 5005, 3}, // 50.05% rounds half up to 50.1: Red
		{10000, 5004, 2}, // 50.04% rounds to 50.0: not above 50, Yellow
		{10000, 3005, 2}, // 30.05% -> 30.1: Yellow
		{10000, 3004, 0}, // 30.04% -> 30.0: no flag
		{0, 500, 0},      // positives without tests: no rate
		{300, 300, 3},
	} {
		if got := positivitySeverity(c.tested, c.positives); got != c.want {
			t.Errorf("positivity(%d, %d) = %d, want %d", c.tested, c.positives, got, c.want)
		}
	}
}

func TestPerinatalDeathsSumPerFacilityWeek(t *testing.T) {
	agg := newStatusAggregator()
	agg.add("w1", "f1", "", "d1", "r1", "", "Early Neonatal Deaths 0-7 days", wholeCents(2))
	agg.add("w1", "f1", "", "d1", "r1", "", "Macerated Still Births", wholeCents(3))
	agg.add("w1", "f2", "", "d2", "r1", "", "Fresh Still Birth Deaths", wholeCents(1))
	agg.add("w1", "f3", "", "d3", "r1", "", "Fresh Still Birth Deaths", 0)
	worst := agg.finish()
	for k, want := range map[statusKey]int{
		{week: "w1", region: "r1", district: "d1", subject: "Perinatal Deaths"}: 4, // 2 + 3
		{week: "w1", region: "r1", district: "d2", subject: "Perinatal Deaths"}: 3,
		{week: "w1", region: "r1", district: "d3", subject: "Perinatal Deaths"}: 0, // no deaths, no flag
	} {
		if got := worst[k]; got != want {
			t.Errorf("%+v = %d, want %d", k, got, want)
		}
	}
	for _, c := range []struct {
		deaths cents
		want   int
	}{{0, 0}, {1, 3}, {wholeCents(4), 3}, {wholeCents(5), 4}} {
		if got := perinatalSeverity(c.deaths); got != c.want {
			t.Errorf("perinatalSeverity(%d) = %d, want %d", c.deaths, got, c.want)
		}
	}
}
