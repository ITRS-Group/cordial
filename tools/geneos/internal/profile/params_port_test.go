package profile

import "testing"

func TestParamsPort(t *testing.T) {
	for _, test := range []struct {
		name    string
		params  []string
		want    uint16
		wantErr bool
	}{
		{name: "none"},
		{name: "other params", params: []string{"licdhost=localhost", "config::profile=t"}},
		{name: "port", params: []string{"licdhost=localhost", "port=9036"}, want: 9036},
		{name: "spaces", params: []string{"port= 9041 "}, want: 9041},
		{name: "first wins", params: []string{"port=9038", "port=9039"}, want: 9038},
		{name: "similar key", params: []string{"portal=1", "port=9000"}, want: 9000},
		{name: "not a number", params: []string{"port=abc"}, wantErr: true},
		{name: "too large", params: []string{"port=70000"}, wantErr: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := ParamsPort(test.params)
			if (err != nil) != test.wantErr {
				t.Fatalf("ParamsPort(%q) error = %v, want error %v", test.params, err, test.wantErr)
			}
			if got != test.want {
				t.Errorf("ParamsPort(%q) = %d, want %d", test.params, got, test.want)
			}
		})
	}
}
