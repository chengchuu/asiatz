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

func TestToUTCDateTime(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		offset float64
		input  string
		want   string
	}{
		{name: "same day", offset: 7, input: "2026-08-20 15:45:30", want: "2026-08-20 08:45:30"},
		{name: "previous day", offset: 9, input: "2026-06-15 03:30:00", want: "2026-06-14 18:30:00"},
		{name: "previous month", offset: 8, input: "2026-03-01 01:00:00", want: "2026-02-28 17:00:00"},
		{name: "previous year", offset: 8, input: "2026-01-01 01:01:01", want: "2025-12-31 17:01:01"},
		{name: "leap day", offset: 8, input: "2024-03-01 01:00:00", want: "2024-02-29 17:00:00"},
		{name: "half-hour offset", offset: 5.5, input: "2026-01-01 05:30:00", want: "2026-01-01 00:00:00"},
		{name: "quarter-hour offset", offset: 5.75, input: "2026-01-01 05:45:00", want: "2026-01-01 00:00:00"},
		{name: "negative offset next day", offset: -5, input: "2026-01-31 23:30:45", want: "2026-02-01 04:30:45"},
		{name: "zero offset", offset: 0, input: "2026-07-01 12:34:56", want: "2026-07-01 12:34:56"},
	}
	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			got, err := ToUTCDateTime(test.offset, test.input)
			if err != nil {
				t.Fatal(err)
			}
			if got != test.want {
				t.Fatalf("ToUTCDateTime(%v, %q) = %q, want %q", test.offset, test.input, got, test.want)
			}
		})
	}
}

func TestToUTCDateTimeRejectsInvalidInput(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		offset float64
		input  string
		want   string
	}{
		{name: "empty", offset: 8, input: "", want: "YYYY-MM-DD HH:mm:ss"},
		{name: "invalid date", offset: 8, input: "2026-02-30 01:01:01", want: "parse date-time"},
		{name: "invalid hour", offset: 8, input: "2026-01-01 24:00:00", want: "parse date-time"},
		{name: "invalid minute", offset: 8, input: "2026-01-01 01:60:00", want: "parse date-time"},
		{name: "invalid second", offset: 8, input: "2026-01-01 01:01:60", want: "parse date-time"},
		{name: "slash separators", offset: 8, input: "2026/01/01 01:01:01", want: "YYYY-MM-DD HH:mm:ss"},
		{name: "T separator", offset: 8, input: "2026-01-01T01:01:01", want: "YYYY-MM-DD HH:mm:ss"},
		{name: "non-padded date", offset: 8, input: "2026-1-1 01:01:01", want: "YYYY-MM-DD HH:mm:ss"},
		{name: "non-padded hour", offset: 8, input: "2026-01-01 1:01:01", want: "YYYY-MM-DD HH:mm:ss"},
		{name: "NaN offset", offset: math.NaN(), input: "2026-01-01 01:01:01", want: "whole minutes"},
		{name: "positive infinity", offset: math.Inf(1), input: "2026-01-01 01:01:01", want: "whole minutes"},
		{name: "negative infinity", offset: math.Inf(-1), input: "2026-01-01 01:01:01", want: "whole minutes"},
		{name: "fractional minute offset", offset: 5.501, input: "2026-01-01 01:01:01", want: "whole minutes"},
		{name: "unsupported finite offset", offset: 1e20, input: "2026-01-01 01:01:01", want: "supported range"},
		{name: "result outside four-digit years", offset: 8, input: "0000-01-01 01:01:01", want: "four-digit year"},
	}
	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			if _, err := ToUTCDateTime(test.offset, test.input); err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("ToUTCDateTime error = %v, want text %q", err, test.want)
			}
		})
	}
}

func TestNamedDateTimeConversions(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		convert func(string) (string, error)
		want    string
	}{
		{name: "Shanghai", convert: ShanghaiDateTimeToUTC, want: "2025-12-31 16:00:00"},
		{name: "Tokyo", convert: TokyoDateTimeToUTC, want: "2025-12-31 15:00:00"},
		{name: "Hong Kong", convert: HongKongDateTimeToUTC, want: "2025-12-31 16:00:00"},
		{name: "Singapore", convert: SingaporeDateTimeToUTC, want: "2025-12-31 16:00:00"},
		{name: "Taipei", convert: TaipeiDateTimeToUTC, want: "2025-12-31 16:00:00"},
		{name: "Seoul", convert: SeoulDateTimeToUTC, want: "2025-12-31 15:00:00"},
		{name: "Beijing", convert: BeijingDateTimeToUTC, want: "2025-12-31 16:00:00"},
		{name: "Dubai", convert: DubaiDateTimeToUTC, want: "2025-12-31 20:00:00"},
		{name: "Delhi", convert: DelhiDateTimeToUTC, want: "2025-12-31 18:30:00"},
		{name: "Jakarta", convert: JakartaDateTimeToUTC, want: "2025-12-31 17:00:00"},
		{name: "Bangkok", convert: BangkokDateTimeToUTC, want: "2025-12-31 17:00:00"},
		{name: "Pyongyang", convert: PyongyangDateTimeToUTC, want: "2025-12-31 15:00:00"},
	}
	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			got, err := test.convert("2026-01-01 00:00:00")
			if err != nil {
				t.Fatal(err)
			}
			if got != test.want {
				t.Fatalf("conversion = %q, want %q", got, test.want)
			}
		})
	}
}
