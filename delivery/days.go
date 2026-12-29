// Package delivery says when a parcel arrives.
package delivery

import "time"

// Days is the number of days until a parcel arrives. A parcel leaves on the same day until 14:00.
func Days(day time.Weekday, hour int, zone int) int {
	days := 1
	if hour > 14 {
		days += 1
	}
	if zone == 2 {
		days += 1
	}
	if zone == 3 {
		days += 4
	}
	if day == time.Saturday {
		days += 2
	}
	if day == time.Sunday {
		days += 1
	}
	return days
}
