package asiatz

import (
	"fmt"
	"math"
	"strconv"
	"time"
)

// DateTimeLayout is the strict layout accepted and returned by date-time
// conversion functions.
const DateTimeLayout = "2006-01-02 15:04:05"

const (
	shanghaiOffset  = 8.0
	tokyoOffset     = 9.0
	hongKongOffset  = 8.0
	singaporeOffset = 8.0
	taipeiOffset    = 8.0
	seoulOffset     = 9.0
	beijingOffset   = 8.0
	dubaiOffset     = 4.0
	delhiOffset     = 5.5
	jakartaOffset   = 7.0
	bangkokOffset   = 7.0
	pyongyangOffset = 9.0
)

// ToUTC converts an HH:mm clock time at timezoneOffset hours east of UTC to
// an HH:mm UTC clock time. The offset must resolve to a whole number of minutes.
func ToUTC(timezoneOffset float64, timeString string) (string, error) {
	if len(timeString) != 5 || timeString[2] != ':' {
		return "", fmt.Errorf("time must use HH:mm format")
	}
	roundedOffsetMinutes, err := wholeOffsetMinutes(timezoneOffset)
	if err != nil {
		return "", err
	}
	hour, err := strconv.Atoi(timeString[:2])
	if err != nil {
		return "", fmt.Errorf("parse hour: %w", err)
	}
	if hour < 0 || hour > 23 {
		return "", fmt.Errorf("hour must be between 0 and 23")
	}
	minute, err := strconv.Atoi(timeString[3:])
	if err != nil {
		return "", fmt.Errorf("parse minute: %w", err)
	}
	if minute < 0 || minute > 59 {
		return "", fmt.Errorf("minute must be between 0 and 59")
	}
	totalMinutes := hour*60 + minute
	normalizedOffsetMinutes := int(math.Mod(roundedOffsetMinutes, 1440))
	utcTotalMinutes := ((totalMinutes-normalizedOffsetMinutes)%1440 + 1440) % 1440
	utcHour := utcTotalMinutes / 60
	utcMinute := utcTotalMinutes % 60
	utcTime := fmt.Sprintf("%02d:%02d", utcHour, utcMinute)
	return utcTime, nil
}

// ToUTCDateTime converts a local date-time at timezoneOffset hours east of UTC
// to a UTC date-time. Input and output use DateTimeLayout. The offset must
// resolve to a whole number of minutes.
//
// This function applies a fixed offset only. It does not use daylight-saving
// transitions, historical offset changes, or the IANA time-zone database.
func ToUTCDateTime(timezoneOffset float64, dateTimeString string) (string, error) {
	if len(dateTimeString) != len(DateTimeLayout) ||
		dateTimeString[4] != '-' || dateTimeString[7] != '-' ||
		dateTimeString[10] != ' ' || dateTimeString[13] != ':' || dateTimeString[16] != ':' {
		return "", fmt.Errorf("date-time must use YYYY-MM-DD HH:mm:ss format")
	}

	roundedOffsetMinutes, err := wholeOffsetMinutes(timezoneOffset)
	if err != nil {
		return "", err
	}
	if math.Abs(roundedOffsetMinutes) > float64(math.MaxInt64/int64(time.Minute)) {
		return "", fmt.Errorf("timezone offset is out of supported range")
	}

	localDateTime, err := time.ParseInLocation(DateTimeLayout, dateTimeString, time.UTC)
	if err != nil || localDateTime.Format(DateTimeLayout) != dateTimeString {
		if err != nil {
			return "", fmt.Errorf("parse date-time in YYYY-MM-DD HH:mm:ss format: %w", err)
		}
		return "", fmt.Errorf("date-time must use YYYY-MM-DD HH:mm:ss format")
	}

	offset := time.Duration(int64(roundedOffsetMinutes)) * time.Minute
	utcDateTime := localDateTime.Add(-offset)
	if utcDateTime.Year() < 0 || utcDateTime.Year() > 9999 {
		return "", fmt.Errorf("UTC date-time is outside the supported four-digit year range")
	}
	return utcDateTime.Format(DateTimeLayout), nil
}

func wholeOffsetMinutes(timezoneOffset float64) (float64, error) {
	offsetMinutes := timezoneOffset * 60
	roundedOffsetMinutes := math.Round(offsetMinutes)
	if math.IsNaN(offsetMinutes) || math.IsInf(offsetMinutes, 0) || math.Abs(offsetMinutes-roundedOffsetMinutes) > 1e-9 {
		return 0, fmt.Errorf("timezone offset must resolve to whole minutes")
	}
	return roundedOffsetMinutes, nil
}

// ShanghaiToUTC converts a Shanghai time string (HH:mm) to UTC time string (HH:mm).
// For example, "08:00" in Shanghai is equivalent to "00:00" in UTC.
func ShanghaiToUTC(shanghaiTime string) (string, error) {
	return ToUTC(shanghaiOffset, shanghaiTime)
}

// ShanghaiDateTimeToUTC converts a Shanghai fixed-offset date-time in
// DateTimeLayout format to UTC in the same format.
func ShanghaiDateTimeToUTC(shanghaiDateTime string) (string, error) {
	return ToUTCDateTime(shanghaiOffset, shanghaiDateTime)
}

// TokyoToUTC converts a Tokyo time string (HH:mm) to UTC time string (HH:mm).
// For example, "09:00" in Tokyo is equivalent to "00:00" in UTC.
func TokyoToUTC(tokyoTime string) (string, error) {
	return ToUTC(tokyoOffset, tokyoTime)
}

// TokyoDateTimeToUTC converts a Tokyo fixed-offset date-time in DateTimeLayout
// format to UTC in the same format.
func TokyoDateTimeToUTC(tokyoDateTime string) (string, error) {
	return ToUTCDateTime(tokyoOffset, tokyoDateTime)
}

// HongKongToUTC converts a Hong Kong time string (HH:mm) to UTC time string (HH:mm).
// For example, "08:00" in Hong Kong is equivalent to "00:00" in UTC.
func HongKongToUTC(hongKongTime string) (string, error) {
	return ToUTC(hongKongOffset, hongKongTime)
}

// HongKongDateTimeToUTC converts a Hong Kong fixed-offset date-time in
// DateTimeLayout format to UTC in the same format.
func HongKongDateTimeToUTC(hongKongDateTime string) (string, error) {
	return ToUTCDateTime(hongKongOffset, hongKongDateTime)
}

// SingaporeToUTC converts a Singapore time string (HH:mm) to UTC time string (HH:mm).
// For example, "08:00" in Singapore is equivalent to "00:00" in UTC.
func SingaporeToUTC(singaporeTime string) (string, error) {
	return ToUTC(singaporeOffset, singaporeTime)
}

// SingaporeDateTimeToUTC converts a Singapore fixed-offset date-time in
// DateTimeLayout format to UTC in the same format.
func SingaporeDateTimeToUTC(singaporeDateTime string) (string, error) {
	return ToUTCDateTime(singaporeOffset, singaporeDateTime)
}

// TaipeiToUTC converts a Taipei time string (HH:mm) to UTC time string (HH:mm).
// For example, "08:00" in Taipei is equivalent to "00:00" in UTC.
func TaipeiToUTC(taipeiTime string) (string, error) {
	return ToUTC(taipeiOffset, taipeiTime)
}

// TaipeiDateTimeToUTC converts a Taipei fixed-offset date-time in DateTimeLayout
// format to UTC in the same format.
func TaipeiDateTimeToUTC(taipeiDateTime string) (string, error) {
	return ToUTCDateTime(taipeiOffset, taipeiDateTime)
}

// SeoulToUTC converts a Seoul time string (HH:mm) to UTC time string (HH:mm).
// For example, "09:00" in Seoul is equivalent to "00:00" in UTC.
func SeoulToUTC(seoulTime string) (string, error) {
	return ToUTC(seoulOffset, seoulTime)
}

// SeoulDateTimeToUTC converts a Seoul fixed-offset date-time in DateTimeLayout
// format to UTC in the same format.
func SeoulDateTimeToUTC(seoulDateTime string) (string, error) {
	return ToUTCDateTime(seoulOffset, seoulDateTime)
}

// BeijingToUTC converts a Beijing time string (HH:mm) to UTC time string (HH:mm).
// For example, "08:00" in Beijing is equivalent to "00:00" in UTC.
func BeijingToUTC(beijingTime string) (string, error) {
	return ToUTC(beijingOffset, beijingTime)
}

// BeijingDateTimeToUTC converts a Beijing fixed-offset date-time in
// DateTimeLayout format to UTC in the same format.
func BeijingDateTimeToUTC(beijingDateTime string) (string, error) {
	return ToUTCDateTime(beijingOffset, beijingDateTime)
}

// DubaiToUTC converts a Dubai time string (HH:mm) to UTC time string (HH:mm).
// For example, "04:00" in Dubai is equivalent to "00:00" in UTC.
func DubaiToUTC(dubaiTime string) (string, error) {
	return ToUTC(dubaiOffset, dubaiTime)
}

// DubaiDateTimeToUTC converts a Dubai fixed-offset date-time in DateTimeLayout
// format to UTC in the same format.
func DubaiDateTimeToUTC(dubaiDateTime string) (string, error) {
	return ToUTCDateTime(dubaiOffset, dubaiDateTime)
}

// DelhiToUTC converts a Delhi time string (HH:mm) to UTC time string (HH:mm).
// For example, "05:30" in Delhi is equivalent to "00:00" in UTC.
func DelhiToUTC(delhiTime string) (string, error) {
	return ToUTC(delhiOffset, delhiTime)
}

// DelhiDateTimeToUTC converts a Delhi fixed-offset date-time in DateTimeLayout
// format to UTC in the same format.
func DelhiDateTimeToUTC(delhiDateTime string) (string, error) {
	return ToUTCDateTime(delhiOffset, delhiDateTime)
}

// JakartaToUTC converts a Jakarta time string (HH:mm) to UTC time string (HH:mm).
// For example, "07:00" in Jakarta is equivalent to "00:00" in UTC.
func JakartaToUTC(jakartaTime string) (string, error) {
	return ToUTC(jakartaOffset, jakartaTime)
}

// JakartaDateTimeToUTC converts a Jakarta fixed-offset date-time in
// DateTimeLayout format to UTC in the same format.
func JakartaDateTimeToUTC(jakartaDateTime string) (string, error) {
	return ToUTCDateTime(jakartaOffset, jakartaDateTime)
}

// BangkokToUTC converts a Bangkok time string (HH:mm) to UTC time string (HH:mm).
// For example, "07:00" in Bangkok is equivalent to "00:00" in UTC.
func BangkokToUTC(bangkokTime string) (string, error) {
	return ToUTC(bangkokOffset, bangkokTime)
}

// BangkokDateTimeToUTC converts a Bangkok fixed-offset date-time in
// DateTimeLayout format to UTC in the same format.
func BangkokDateTimeToUTC(bangkokDateTime string) (string, error) {
	return ToUTCDateTime(bangkokOffset, bangkokDateTime)
}

// PyongyangToUTC converts a Pyongyang time string (HH:mm) to UTC time string (HH:mm).
// For example, "09:00" in Pyongyang is equivalent to "00:00" in UTC.
func PyongyangToUTC(pyongyangTime string) (string, error) {
	return ToUTC(pyongyangOffset, pyongyangTime)
}

// PyongyangDateTimeToUTC converts a Pyongyang fixed-offset date-time in
// DateTimeLayout format to UTC in the same format.
func PyongyangDateTimeToUTC(pyongyangDateTime string) (string, error) {
	return ToUTCDateTime(pyongyangOffset, pyongyangDateTime)
}
