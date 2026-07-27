package asiatz

import (
	"math"
	"strings"
	"testing"
)

func TestNamedConversions(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		convert func(string) (string, error)
		input   string
		want    string
	}{
		{name: "Shanghai", convert: ShanghaiToUTC, input: "08:00", want: "00:00"},
		{name: "Tokyo", convert: TokyoToUTC, input: "01:00", want: "16:00"},
		{name: "Hong Kong", convert: HongKongToUTC, input: "23:59", want: "15:59"},
		{name: "Singapore", convert: SingaporeToUTC, input: "12:00", want: "04:00"},
		{name: "Taipei", convert: TaipeiToUTC, input: "08:00", want: "00:00"},
		{name: "Seoul", convert: SeoulToUTC, input: "09:00", want: "00:00"},
		{name: "Beijing", convert: BeijingToUTC, input: "08:00", want: "00:00"},
		{name: "Dubai", convert: DubaiToUTC, input: "04:00", want: "00:00"},
		{name: "Delhi", convert: DelhiToUTC, input: "05:30", want: "00:00"},
		{name: "Jakarta", convert: JakartaToUTC, input: "07:00", want: "00:00"},
		{name: "Bangkok", convert: BangkokToUTC, input: "07:00", want: "00:00"},
		{name: "Pyongyang", convert: PyongyangToUTC, input: "09:00", want: "00:00"},
	}
	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			got, err := test.convert(test.input)
			if err != nil {
				t.Fatal(err)
			}
			if got != test.want {
				t.Fatalf("conversion = %q, want %q", got, test.want)
			}
		})
	}
}

func TestToUTCNormalizesAcrossMidnight(t *testing.T) {
	t.Parallel()
	tests := []struct {
		offset float64
		input  string
		want   string
	}{
		{offset: 8, input: "01:00", want: "17:00"},
		{offset: -5, input: "23:30", want: "04:30"},
		{offset: 5.5, input: "00:00", want: "18:30"},
		{offset: 5.75, input: "12:15", want: "06:30"},
		{offset: 31.0 / 60.0, input: "01:00", want: "00:29"},
		{offset: 24 * 1e12, input: "08:00", want: "08:00"},
	}
	for _, test := range tests {
		got, err := ToUTC(test.offset, test.input)
		if err != nil {
			t.Fatal(err)
		}
		if got != test.want {
			t.Errorf("ToUTC(%v, %q) = %q, want %q", test.offset, test.input, got, test.want)
		}
	}
}

func TestToUTCRejectsInvalidInput(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		offset float64
		input  string
		want   string
	}{
		{name: "empty", offset: 8, input: "", want: "HH:mm"},
		{name: "short", offset: 8, input: "8:00", want: "HH:mm"},
		{name: "separator", offset: 8, input: "08-00", want: "HH:mm"},
		{name: "hour text", offset: 8, input: "aa:00", want: "parse hour"},
		{name: "hour range", offset: 8, input: "24:00", want: "hour must"},
		{name: "minute text", offset: 8, input: "08:aa", want: "parse minute"},
		{name: "minute range", offset: 8, input: "08:60", want: "minute must"},
		{name: "fractional minute offset", offset: 5.501, input: "08:00", want: "whole minutes"},
		{name: "NaN offset", offset: math.NaN(), input: "08:00", want: "whole minutes"},
		{name: "infinite offset", offset: math.Inf(1), input: "08:00", want: "whole minutes"},
	}
	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			if _, err := ToUTC(test.offset, test.input); err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("ToUTC error = %v, want text %q", err, test.want)
			}
		})
	}
}
