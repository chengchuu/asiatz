// Package asiatz converts fixed-offset Asian local times and date-times to UTC.
//
// Clock-time functions accept and return strict 24-hour HH:mm strings.
// Date-time functions accept and return strict YYYY-MM-DD HH:mm:ss strings and
// preserve calendar rollover. The named helpers use documented fixed UTC
// offsets; they do not apply daylight-saving transitions, historical offset
// changes, or IANA time-zone database rules.
package asiatz
