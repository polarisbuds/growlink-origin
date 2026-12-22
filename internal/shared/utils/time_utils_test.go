package utils

import (
	"reflect"
	"testing"
	"time"
)

func TestGetStartOfDay(t *testing.T) {
	type args struct {
		day time.Time
	}
	tests := []struct {
		name string
		args args
		want time.Time
	}{
		{
			name: "通常系: 2006-01-02 15:04:05 が当日 00:00:00 になる",
			args: args{day: time.Date(2006, time.January, 2, 15, 4, 5, 0, time.UTC)},
			want: time.Date(2006, time.January, 2, 0, 0, 0, 0, time.UTC),
		},
		{
			name: "異常系: ゼロ値（nil相当）は year 1 の 00:00:00 になる",
			args: args{day: time.Time{}},
			want: time.Date(1, time.January, 1, 0, 0, 0, 0, time.UTC),
		},
		{
			name: "異常系: マイナスの年月日は正規化後の日付の 00:00:00 になる",
			args: args{day: time.Date(-1, -1, -1, 15, 4, 5, 0, time.UTC)},
			want: time.Date(-2, time.October, 30, 0, 0, 0, 0, time.UTC),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := GetStartOfDay(tt.args.day); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("GetStartOfDay() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetEndOfDay(t *testing.T) {
	type args struct {
		day time.Time
	}
	tests := []struct {
		name string
		args args
		want time.Time
	}{
		{
			name: "通常系: 2006-01-02 15:04:05 が当日 23:59:59.999999999 になる",
			args: args{day: time.Date(2006, time.January, 2, 15, 4, 5, 0, time.UTC)},
			want: time.Date(2006, time.January, 2, 23, 59, 59, 999999999, time.UTC),
		},
		{
			name: "異常系: ゼロ値（nil相当）は year 1 の 23:59:59.999999999 になる",
			args: args{day: time.Time{}},
			want: time.Date(1, time.January, 1, 23, 59, 59, 999999999, time.UTC),
		},
		{
			name: "異常系: マイナスの年月日は正規化後の日付の 23:59:59.999999999 になる",
			args: args{day: time.Date(-1, -1, -1, 15, 4, 5, 0, time.UTC)},
			want: time.Date(-2, time.October, 30, 23, 59, 59, 999999999, time.UTC),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := GetEndOfDay(tt.args.day); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("GetEndOfDay() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetSpecificWeekday(t *testing.T) {
	jst := time.FixedZone("JST", 9*60*60)

	type args struct {
		base    time.Time
		weekNum int
		weekday time.Weekday
	}
	tests := []struct {
		name   string
		args   args
		want   time.Time
		wantOK bool
	}{
		{
			name: "通常系: 2006年1月第2月曜日",
			args: args{
				base:    time.Date(2006, time.January, 15, 15, 4, 5, 0, time.UTC),
				weekNum: 2,
				weekday: time.Monday,
			},
			want:   time.Date(2006, time.January, 9, 0, 0, 0, 0, time.UTC),
			wantOK: true,
		},
		{
			name: "通常系: 月初が対象曜日なら第1週はその1日",
			args: args{
				base:    time.Date(2026, time.September, 20, 12, 0, 0, 0, time.UTC),
				weekNum: 1,
				weekday: time.Tuesday,
			},
			want:   time.Date(2026, time.September, 1, 0, 0, 0, 0, time.UTC),
			wantOK: true,
		},
		{
			name: "通常系: タイムゾーンは基準日の Location を維持する",
			args: args{
				base:    time.Date(2026, time.September, 10, 12, 0, 0, 0, jst),
				weekNum: 1,
				weekday: time.Wednesday,
			},
			want:   time.Date(2026, time.September, 2, 0, 0, 0, 0, jst),
			wantOK: true,
		},
		{
			name: "異常系: 第5週が月内に無い場合は false",
			args: args{
				base:    time.Date(2026, time.September, 1, 0, 0, 0, 0, time.UTC),
				weekNum: 5,
				weekday: time.Thursday,
			},
			wantOK: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := GetSpecificWeekday(tt.args.base, tt.args.weekNum, tt.args.weekday)
			if ok != tt.wantOK {
				t.Errorf("GetSpecificWeekday() ok = %v, want %v", ok, tt.wantOK)
			}
			if tt.wantOK && (!got.Equal(tt.want) || got.Location() != tt.want.Location()) {
				t.Errorf("GetSpecificWeekday() = %v (%s), want %v (%s)", got, got.Location(), tt.want, tt.want.Location())
			}
		})
	}
}

func TestListSpecificWeekdays(t *testing.T) {
	from := time.Date(2026, time.September, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, time.November, 1, 0, 0, 0, 0, time.UTC)

	t.Run("両端の月を含む", func(t *testing.T) {
		got := ListSpecificWeekdays(from, to, 2, time.Monday)
		requireLen := 3
		if len(got) != requireLen {
			t.Fatalf("len = %d, want %d", len(got), requireLen)
		}
		wantSep, ok := GetSpecificWeekday(from, 2, time.Monday)
		if !ok {
			t.Fatal("September 2nd Monday should exist")
		}
		if !got[0].Equal(wantSep) {
			t.Errorf("got[0] = %v, want %v", got[0], wantSep)
		}
	})

	t.Run("第5週が無い月だけ欠ける", func(t *testing.T) {
		// 2026-09 から 2026-10: 第5木曜は9月のみ存在しない想定で件数を確認
		got := ListSpecificWeekdays(
			time.Date(2026, time.September, 1, 0, 0, 0, 0, time.UTC),
			time.Date(2026, time.October, 1, 0, 0, 0, 0, time.UTC),
			5,
			time.Thursday,
		)
		sep, sepOK := GetSpecificWeekday(time.Date(2026, time.September, 1, 0, 0, 0, 0, time.UTC), 5, time.Thursday)
		oct, octOK := GetSpecificWeekday(time.Date(2026, time.October, 1, 0, 0, 0, 0, time.UTC), 5, time.Thursday)
		_ = sep
		wantLen := 0
		if octOK {
			wantLen++
		}
		if !sepOK && wantLen == 1 && len(got) == 1 && got[0].Equal(oct) {
			return
		}
		if len(got) != wantLen {
			t.Errorf("len = %d, want %d (sepOK=%v octOK=%v)", len(got), wantLen, sepOK, octOK)
		}
	})
}

func TestListSpecificMonth(t *testing.T) {
	jst := time.FixedZone("JST", 9*60*60)
	from := time.Date(2026, time.January, 15, 15, 4, 5, 0, jst)
	to := time.Date(2026, time.March, 20, 8, 0, 0, 0, jst)

	got := ListSpecificMonth(from, to)
	want := []time.Time{
		time.Date(2026, time.January, 1, 0, 0, 0, 0, jst),
		time.Date(2026, time.February, 1, 0, 0, 0, 0, jst),
		time.Date(2026, time.March, 1, 0, 0, 0, 0, jst),
	}
	if len(got) != len(want) {
		t.Fatalf("len = %d, want %d", len(got), len(want))
	}
	for idx := range want {
		if !got[idx].Equal(want[idx]) || got[idx].Location() != want[idx].Location() {
			t.Errorf("got[%d] = %v (%s), want %v (%s)", idx, got[idx], got[idx].Location(), want[idx], want[idx].Location())
		}
	}
}

func TestMatchesRemind(t *testing.T) {
	loc := time.FixedZone("JST", 9*60*60)
	// 2026年12月: 第2水曜は 12/9、第1水曜は 12/2、第3水曜は 12/16
	secondWed := time.Date(2026, time.December, 9, 9, 0, 0, 0, loc)
	firstWed := time.Date(2026, time.December, 2, 9, 0, 0, 0, loc)
	thirdWed := time.Date(2026, time.December, 16, 9, 0, 0, 0, loc)
	secondMon := time.Date(2026, time.December, 14, 9, 0, 0, 0, loc)
	secondTue := time.Date(2026, time.December, 8, 9, 0, 0, 0, loc)

	weekdaysWedOnly := map[time.Weekday]bool{
		time.Wednesday: true,
	}
	weekdaysMonWed := map[time.Weekday]bool{
		time.Monday: true, time.Wednesday: true,
	}
	weekdaysMonOnly := map[time.Weekday]bool{
		time.Monday: true,
	}

	t.Run("第2週＋水のみは第2水曜だけ一致", func(t *testing.T) {
		if !MatchesRemind(secondWed, 2, weekdaysWedOnly) {
			t.Fatal("2nd Wednesday should match")
		}
		if MatchesRemind(firstWed, 2, weekdaysWedOnly) {
			t.Fatal("1st Wednesday should not match")
		}
		if MatchesRemind(thirdWed, 2, weekdaysWedOnly) {
			t.Fatal("3rd Wednesday should not match")
		}
	})
	t.Run("第2週＋月水は第2月曜と第2水曜のみ", func(t *testing.T) {
		if !MatchesRemind(secondMon, 2, weekdaysMonWed) {
			t.Fatal("2nd Monday should match")
		}
		if !MatchesRemind(secondWed, 2, weekdaysMonWed) {
			t.Fatal("2nd Wednesday should match")
		}
		if MatchesRemind(secondTue, 2, weekdaysMonWed) {
			t.Fatal("Tuesday should not match")
		}
	})
	t.Run("選択していない曜日は不一致", func(t *testing.T) {
		if MatchesRemind(secondWed, 2, weekdaysMonOnly) {
			t.Fatal("Wednesday should not match when only Monday is enabled")
		}
	})
	t.Run("第5週で第5回目が無い月は最終曜日", func(t *testing.T) {
		month := time.Date(2026, time.December, 1, 0, 0, 0, 0, loc)
		if _, ok := GetSpecificWeekday(month, 5, time.Monday); ok {
			t.Fatal("fixture must have no 5th Monday in December 2026")
		}
		lastMon := LastWeekdayOfMonth(month, time.Monday)
		if lastMon.Day() != 28 {
			t.Fatalf("last Monday = %v, want Dec 28", lastMon)
		}
		if !MatchesRemind(lastMon, 5, weekdaysMonOnly) {
			t.Fatal("last Monday should match when week 5 has no 5th Monday")
		}
		if MatchesRemind(time.Date(2026, time.December, 21, 9, 0, 0, 0, loc), 5, weekdaysMonOnly) {
			t.Fatal("3rd Monday should not match under week 5 without a 5th Monday")
		}
	})
	t.Run("第5週で第5回目がある月は第5木曜のみ", func(t *testing.T) {
		month := time.Date(2026, time.October, 1, 0, 0, 0, 0, loc)
		fifthThu, ok := GetSpecificWeekday(month, 5, time.Thursday)
		if !ok {
			t.Fatal("October 2026 should have a 5th Thursday")
		}
		fourthThu, ok := GetSpecificWeekday(month, 4, time.Thursday)
		if !ok {
			t.Fatal("October 2026 should have a 4th Thursday")
		}
		enabled := map[time.Weekday]bool{time.Thursday: true}
		if !MatchesRemind(fifthThu, 5, enabled) {
			t.Fatal("5th Thursday should match")
		}
		if MatchesRemind(fourthThu, 5, enabled) {
			t.Fatal("4th Thursday should not match under week 5 when 5th exists")
		}
	})
}

func TestNextMonthFirstAt(t *testing.T) {
	loc := time.FixedZone("JST", 9*60*60)
	t.Run("当月1日10時前は当月1日10時", func(t *testing.T) {
		now := time.Date(2026, time.November, 1, 9, 0, 0, 0, loc)
		next := NextMonthFirstAt(now, 10, 0)
		want := time.Date(2026, time.November, 1, 10, 0, 0, 0, loc)
		if !next.Equal(want) {
			t.Fatalf("got %v, want %v", next, want)
		}
	})
	t.Run("当月1日10時過ぎは翌月1日10時", func(t *testing.T) {
		now := time.Date(2026, time.November, 1, 10, 1, 0, 0, loc)
		next := NextMonthFirstAt(now, 10, 0)
		want := time.Date(2026, time.December, 1, 10, 0, 0, 0, loc)
		if !next.Equal(want) {
			t.Fatalf("got %v, want %v", next, want)
		}
	})
}

func TestNextRemindNotifyAt(t *testing.T) {
	loc := time.FixedZone("JST", 9*60*60)
	now := time.Date(2026, time.November, 25, 8, 30, 0, 0, loc)
	next := NextRemindNotifyAt(now, "09:00")
	want := time.Date(2026, time.November, 25, 9, 0, 0, 0, loc)
	if !next.Equal(want) {
		t.Fatalf("got %v, want %v", next, want)
	}
	after := time.Date(2026, time.November, 25, 9, 5, 0, 0, loc)
	next = NextRemindNotifyAt(after, "09:00")
	want = time.Date(2026, time.November, 26, 9, 0, 0, 0, loc)
	if !next.Equal(want) {
		t.Fatalf("got %v, want %v", next, want)
	}
}
