// Package numberofdaysbetweentwodates is LeetCode problem 1360, Number of Days Between Two Dates.
//
// Count the number of days between two dates.
//
// https://leetcode.com/problems/number-of-days-between-two-dates/
//
// Write a program to count the number of days between two dates.
//
// The two dates are given as strings, their format is YYYY-MM-DD as shown in the examples.
//
// Constraints:
//
// - The given dates are valid dates between the years 1971 and 2100.
package numberofdaysbetweentwodates

const numDaysInYear = 365

// The months, numbered from 1.
const (
	January = 1 + iota
	February
	March
	April
	May
	June
	July
	August
	September
	October
	November
	December
)

var daysInMonth = [...]int{
	January:   31,
	February:  28, // February has 29 days in leap years, handled separately
	March:     31,
	April:     30,
	May:       31,
	June:      30,
	July:      31,
	August:    31,
	September: 30,
	October:   31,
	November:  30,
	December:  31,
}

func daysBetweenDates(date1, date2 string) int {
	// Approach: Count each date's days since the start of the earlier year, adding leap days, and return the absolute difference.
	y1, m1, d1 := parseDate(date1)
	y2, m2, d2 := parseDate(date2)

	// calculate the number of days from the lower year of the two dates
	lowestYear := min(y1, y2)

	numDays1 := calcDays(y1, m1, d1, lowestYear)
	numDays2 := calcDays(y2, m2, d2, lowestYear)

	if numDays1 < numDays2 {
		return numDays2 - numDays1
	}

	return numDays1 - numDays2
}

// parseDate parses a date string in the format "YYYY-MM-DD" and returns the year, month, and day.
func parseDate(s string) (int, int, int) {
	date := [...]int{0, 0, 0}
	pos := 0

	for _, r := range s {
		if r == '-' {
			pos++
			continue
		}

		date[pos] *= 10
		date[pos] += int(r - '0')
	}

	return date[0], date[1], date[2]
}

// calcDays calculates the number of days from the start year to the given date (y, m, d).
func calcDays(year, month, day, startYear int) int {
	// Count the number of days in the years before the current year
	numDays := (year - startYear) * numDaysInYear
	for y := startYear; y < year; y++ {
		if isLeapYear(y) {
			numDays++ // Add an extra day for leap years
		}
	}

	// Count the number of days in the months before the current month in the current year
	for m := January; m < month; m++ {
		numDays += daysInMonth[m]
	}

	if month > February && isLeapYear(year) {
		numDays++ // Add an extra day for leap years in February
	}

	// Add the days in the current month
	numDays += day // -1 omitted because what matters is the difference in days

	return numDays
}

// isLeapYear checks if a given year is a leap year.
func isLeapYear(year int) bool {
	// To determine if a year is a leap year, check if it's divisible by 4. If it is, it's a leap year, unless it's also a century year (ends in 00). In that case, it must also be divisible by 400 to be a leap year.
	return year%4 == 0 && (year%100 != 0 || year%400 == 0)
}
