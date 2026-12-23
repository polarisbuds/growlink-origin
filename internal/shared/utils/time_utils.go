package utils

import (
	"strconv"
	"strings"
	"time"
)

func GetStartOfDay(day time.Time) time.Time {
	return time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, day.Location()) // 指定日の 00:00:00.00....
}

func GetEndOfDay(day time.Time) time.Time {
	return time.Date(day.Year(), day.Month(), day.Day(), 23, 59, 59, 999999999, day.Location()) // 指定日の23:59:59.99....
}

// MonthStart は指定時刻の年月の1日 00:00 を返す。
func MonthStart(day time.Time) time.Time {
	loc := day.Location()
	if loc == nil {
		loc = time.Local
	}
	in := day.In(loc)
	return time.Date(in.Year(), in.Month(), 1, 0, 0, 0, 0, loc)
}

// NormalizeScheduledAt は予定日を Asia/Tokyo の日付 00:00 に揃える。
func NormalizeScheduledAt(day time.Time) time.Time {
	in := day.In(time.Local)
	return time.Date(in.Year(), in.Month(), in.Day(), 0, 0, 0, 0, time.Local)
}

// IsMonthOnlySchedule は YYYY/MM/01 00:00:00 の年月のみ予定かを返す。
func IsMonthOnlySchedule(day time.Time) bool {
	if day.IsZero() {
		return false
	}
	n := NormalizeScheduledAt(day)
	return n.Day() == 1
}

// FormatScheduledAt は予定日の表示文字列を返す。年月のみなら YYYY年MM月。
func FormatScheduledAt(day time.Time) string {
	if day.IsZero() {
		return ""
	}
	n := NormalizeScheduledAt(day)
	if IsMonthOnlySchedule(n) {
		return n.Format("2006年01月")
	}
	return n.Format(time.DateOnly)
}

// 指定した基準日のある年月の、週目と曜日を指定して日付を返す。
// その週が月内に存在しない場合は ok が false になる。
func GetSpecificWeekday(base time.Time, weekNum int, weekday time.Weekday) (time.Time, bool) {
	firstOfMonth := time.Date(base.Year(), base.Month(), 1, 0, 0, 0, 0, base.Location())
	offset := (int(weekday) - int(firstOfMonth.Weekday()) + 7) % 7
	targetDay := 1 + offset + (weekNum-1)*7
	result := time.Date(base.Year(), base.Month(), targetDay, 0, 0, 0, 0, base.Location())
	if result.Month() != base.Month() || result.Year() != base.Year() {
		return time.Time{}, false
	}
	return result, true
}

// ListSpecificWeekdays は from から to まで（各月の1日基準・両端の月を含む）の各月について
// 第 weekNum 曜日を求め、月内に存在する月だけ日付を返す。
func ListSpecificWeekdays(from, to time.Time, weekNum int, weekday time.Weekday) []time.Time {
	loc := from.Location()
	cursor := time.Date(from.Year(), from.Month(), 1, 0, 0, 0, 0, loc)
	end := time.Date(to.Year(), to.Month(), 1, 0, 0, 0, 0, loc)
	out := []time.Time{}
	for !cursor.After(end) {
		if d, ok := GetSpecificWeekday(cursor, weekNum, weekday); ok {
			out = append(out, d)
		}
		cursor = cursor.AddDate(0, 1, 0)
	}
	return out
}

func ListSpecificMonth(from, to time.Time) []time.Time {
	loc := from.Location()
	cursor := time.Date(from.Year(), from.Month(), 1, 0, 0, 0, 0, loc)
	end := time.Date(to.Year(), to.Month(), 1, 0, 0, 0, 0, loc)
	months := (end.Year()-cursor.Year())*12 + int(end.Month()-cursor.Month()) + 1
	if months < 1 {
		return []time.Time{}
	}
	out := make([]time.Time, months)
	for idx := 0; idx < months; idx++ {
		out[idx] = cursor
		cursor = cursor.AddDate(0, 1, 0)
	}
	return out
}

// LastWeekdayOfMonth は base と同じ月の、指定曜日の最終日（00:00）を返す。
func LastWeekdayOfMonth(base time.Time, weekday time.Weekday) time.Time {
	loc := base.Location()
	y, m := base.Year(), base.Month()
	last := time.Date(y, m+1, 0, 0, 0, 0, 0, loc)
	for last.Weekday() != weekday {
		last = last.AddDate(0, 0, -1)
	}
	return last
}

// NotifyStartDate は当月のリマインド送信開始日（第 startWeek 月曜、5 は最終月曜）を返す。
func NotifyStartDate(day time.Time, startWeek int) time.Time {
	if startWeek >= 5 {
		return GetStartOfDay(LastWeekdayOfMonth(day, time.Monday))
	}
	if monday, ok := GetSpecificWeekday(day, startWeek, time.Monday); ok {
		return GetStartOfDay(monday)
	}
	return GetStartOfDay(LastWeekdayOfMonth(day, time.Monday))
}

func isScheduledRemindWeekday(day time.Time, startWeek int, notifyEnabledWeekday map[time.Weekday]bool) bool {
	today := GetStartOfDay(day)
	if today.Before(NotifyStartDate(today, startWeek)) {
		return false
	}
	return notifyEnabledWeekday[today.Weekday()]
}

func hasDeferredRemindFromRestDays(day time.Time, startWeek int, notifyEnabledWeekday map[time.Weekday]bool) bool {
	cursor := GetStartOfDay(day).AddDate(0, 0, -1)
	for IsRestDay(cursor) {
		if isScheduledRemindWeekday(cursor, startWeek, notifyEnabledWeekday) {
			return true
		}
		cursor = cursor.AddDate(0, 0, -1)
	}
	return false
}

// MatchesRemind は開始週以降の選択曜日、または連続休日明けの繰り越し送信日かを返す。
func MatchesRemind(day time.Time, startWeek int, notifyEnabledWeekday map[time.Weekday]bool) bool {
	today := GetStartOfDay(day)
	if IsRestDay(today) {
		return false
	}
	if isScheduledRemindWeekday(today, startWeek, notifyEnabledWeekday) {
		return true
	}
	return hasDeferredRemindFromRestDays(today, startWeek, notifyEnabledWeekday)
}

// ParseNotifyClock は "HH:MM" 形式の時刻をパースする。
func ParseNotifyClock(notifyTime string) (hour, minute int, ok bool) {
	parts := strings.Split(strings.TrimSpace(notifyTime), ":")
	if len(parts) != 2 {
		return 0, 0, false
	}
	h, err := strconv.Atoi(parts[0])
	if err != nil || h < 0 || h > 23 {
		return 0, 0, false
	}
	m, err := strconv.Atoi(parts[1])
	if err != nil || m < 0 || m > 59 {
		return 0, 0, false
	}
	return h, m, true
}

// NextMonthFirstAt は now より後の、当月または翌月の1日 hour:minute を返す。
func NextMonthFirstAt(now time.Time, hour, minute int) time.Time {
	loc := now.Location()
	next := time.Date(now.Year(), now.Month(), 1, hour, minute, 0, 0, loc)
	if !next.After(now) {
		next = time.Date(now.Year(), now.Month()+1, 1, hour, minute, 0, 0, loc)
	}
	return next
}

// NextRemindNotifyAt は now より後の、notifyTime の次回実行時刻を返す。
func NextRemindNotifyAt(now time.Time, notifyTime string) time.Time {
	hour, minute := 9, 0
	if h, m, parsed := ParseNotifyClock(notifyTime); parsed {
		hour, minute = h, m
	}
	loc := now.Location()
	next := time.Date(now.Year(), now.Month(), now.Day(), hour, minute, 0, 0, loc)
	if !next.After(now) {
		next = next.Add(24 * time.Hour)
	}
	return next
}
