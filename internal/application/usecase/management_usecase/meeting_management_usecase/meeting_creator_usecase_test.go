package meeting_mng_usecase_test

import (
	"sort"
	"sync"
	"testing"
	"time"

	outputmodel "growlink/internal/application/model/output_model"
	meeting_mng_usecase "growlink/internal/application/usecase/management_usecase/meeting_management_usecase"
	"growlink/internal/domain/entity"
	repomock "growlink/internal/domain/interface/repository/mock"
	"growlink/internal/domain/valueobject"
	"growlink/internal/shared/utils"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

type meetingCreatorCaptures struct {
	createdMeetings       []entity.Meeting
	expectedImplementDate time.Time
}

func newMeetingCreator(t *testing.T) (
	*meeting_mng_usecase.MeetingCreator,
	*repomock.MockMeetingRepository,
	*repomock.MockPairingRepository,
) {
	t.Helper()
	ctrl := gomock.NewController(t)
	meetingRepo := repomock.NewMockMeetingRepository(ctrl)
	pairingRepo := repomock.NewMockPairingRepository(ctrl)
	userRepo := repomock.NewMockUserRepository(ctrl)
	templateRepo := repomock.NewMockTemplateRepository(ctrl)
	return meeting_mng_usecase.NewMeetingCreator(meetingRepo, pairingRepo, userRepo, templateRepo), meetingRepo, pairingRepo
}

func TestMeetingCreator_CreateMeeting(t *testing.T) {
	weekday := time.Date(2026, time.January, 2, 9, 0, 0, 0, time.UTC)
	holiday := time.Date(2026, time.January, 12, 9, 0, 0, 0, time.UTC)
	expectedAfterHoliday := utils.NormalizeScheduledAt(time.Date(2026, time.January, 13, 9, 0, 0, 0, time.UTC))

	tests := []struct {
		name          string
		pairingID     uint
		templateID    uint
		implementDate time.Time
		wantErr       bool
		errContains   string
		setup         func(meeting *repomock.MockMeetingRepository, cap *meetingCreatorCaptures)
		assertFn      func(t *testing.T, got *outputmodel.MeetingOutput, cap *meetingCreatorCaptures)
	}{
		{
			name:          "通常系_平日の実施日",
			pairingID:     pairingID1,
			templateID:    validTemplateID,
			implementDate: weekday,
			wantErr:       false,
			setup: func(meeting *repomock.MockMeetingRepository, cap *meetingCreatorCaptures) {
				var mux = sync.Mutex{}
				meeting.EXPECT().Create(gomock.Any()).DoAndReturn(func(m *entity.Meeting) (*entity.Meeting, error) {
					mux.Lock()
					cap.createdMeetings = append(cap.createdMeetings, *m)
					mux.Unlock()
					created := *m
					created.ID = meetingID1
					return &created, nil
				})
			},
			assertFn: func(t *testing.T, got *outputmodel.MeetingOutput, cap *meetingCreatorCaptures) {
				t.Helper()
				require.NotNil(t, got)
				require.Len(t, cap.createdMeetings, 1)
				assert.Equal(t, pairingID1, cap.createdMeetings[0].PairingID)
				assert.Equal(t, validTemplateID, cap.createdMeetings[0].TemplateID)
				assert.Equal(t, valueobject.MeetingStatusPending, cap.createdMeetings[0].Status)
				assert.Nil(t, cap.createdMeetings[0].ImplementedAt)
				assert.True(t, cap.createdMeetings[0].ScheduledAt.Equal(utils.NormalizeScheduledAt(weekday)))
				assert.Equal(t, meetingID1, got.ID)
			},
		},
		{
			name:          "通常系_祝日は翌平日に繰り越す",
			pairingID:     pairingID1,
			templateID:    validTemplateID,
			implementDate: holiday,
			wantErr:       false,
			setup: func(meeting *repomock.MockMeetingRepository, cap *meetingCreatorCaptures) {
				var mux = sync.Mutex{}
				meeting.EXPECT().Create(gomock.Any()).DoAndReturn(func(m *entity.Meeting) (*entity.Meeting, error) {
					mux.Lock()
					cap.createdMeetings = append(cap.createdMeetings, *m)
					mux.Unlock()
					created := *m
					created.ID = meetingID1
					return &created, nil
				})
			},
			assertFn: func(t *testing.T, got *outputmodel.MeetingOutput, cap *meetingCreatorCaptures) {
				t.Helper()
				require.Len(t, cap.createdMeetings, 1)
				assert.Nil(t, cap.createdMeetings[0].ImplementedAt)
				assert.True(t, cap.createdMeetings[0].ScheduledAt.Equal(expectedAfterHoliday))
			},
		},
		{
			name:          "異常系_Create失敗",
			pairingID:     pairingID1,
			templateID:    validTemplateID,
			implementDate: weekday,
			wantErr:       true,
			errContains:   "ミーティングの作成に失敗しました",
			setup: func(meeting *repomock.MockMeetingRepository, _ *meetingCreatorCaptures) {
				meeting.EXPECT().Create(gomock.Any()).Return(nil, errCreateMeetingFailed)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			uc, meetingRepo, _ := newMeetingCreator(t)
			cap := &meetingCreatorCaptures{}
			if tt.setup != nil {
				tt.setup(meetingRepo, cap)
			}

			got, gotErr := uc.CreateMeeting(tt.pairingID, tt.templateID, tt.implementDate, 0, nil)
			assertUsecaseErr(t, gotErr, tt.wantErr, tt.errContains, "CreateMeeting")
			if t.Failed() {
				return
			}
			if tt.assertFn != nil {
				tt.assertFn(t, got, cap)
			}
		})
	}
}

func TestMeetingCreator_CreatePlannedMeetings(t *testing.T) {
	implementDate := time.Date(2026, time.March, 15, 0, 0, 0, 0, time.UTC)
	mentorID := validMentorID
	menteeIDs := []uint{validMenteeID, validMemberID}

	t.Run("正常系_メンティ人数分の一時ペアと面談", func(t *testing.T) {
		uc, meetingRepo, pairingRepo := newMeetingCreator(t)
		cap := &meetingCreatorCaptures{}
		pairingRepo.EXPECT().CreateTemporaryPairing(validMenteeID, mentorID, uint(1)).DoAndReturn(func(menteeID, mentorID, createdBy uint) (*entity.Pairing, error) {
			p := newTestPairing(pairingID1, menteeID, mentorID)
			p.IsTemporary = true
			return p, nil
		})
		pairingRepo.EXPECT().CreateTemporaryPairing(validMemberID, mentorID, uint(1)).DoAndReturn(func(menteeID, mentorID, createdBy uint) (*entity.Pairing, error) {
			p := newTestPairing(pairingID2, menteeID, mentorID)
			p.IsTemporary = true
			return p, nil
		})
		meetingRepo.EXPECT().Create(gomock.Any()).DoAndReturn(func(m *entity.Meeting) (*entity.Meeting, error) {
			created := *m
			if len(cap.createdMeetings) == 0 {
				created.ID = meetingID1
			} else {
				created.ID = meetingID2
			}
			cap.createdMeetings = append(cap.createdMeetings, created)
			return &created, nil
		}).Times(2)

		got, err := uc.CreatePlannedMeetings(mentorID, validTemplateID, menteeIDs, implementDate, 1, nil)
		require.NoError(t, err)
		require.Len(t, got, 2)
		require.Len(t, cap.createdMeetings, 2)
		assert.Equal(t, pairingID1, cap.createdMeetings[0].PairingID)
		assert.Equal(t, pairingID2, cap.createdMeetings[1].PairingID)
	})

	t.Run("異常系_メンターと同じメンティ", func(t *testing.T) {
		uc, _, _ := newMeetingCreator(t)
		_, err := uc.CreatePlannedMeetings(mentorID, validTemplateID, []uint{mentorID}, implementDate, 1, nil)
		require.Error(t, err)
	})
}

func TestMeetingCreator_CreateMeetingEveryMonthKeepsFirstOfMonth(t *testing.T) {
	jst := time.FixedZone("JST", 9*60*60)
	from := time.Date(2026, time.January, 15, 10, 0, 0, 0, jst)
	to := time.Date(2026, time.March, 2, 0, 0, 0, 0, jst)
	monthBases := []time.Time{
		time.Date(2026, time.January, 1, 0, 0, 0, 0, jst),
		time.Date(2026, time.February, 1, 0, 0, 0, 0, jst),
		time.Date(2026, time.March, 1, 0, 0, 0, 0, jst),
	}
	want := make([]time.Time, len(monthBases))
	for idx, base := range monthBases {
		want[idx] = utils.MonthStart(utils.NormalizeScheduledAt(base))
	}

	uc, meetingRepo, pairingRepo := newMeetingCreator(t)
	var (
		mux      sync.Mutex
		captured []time.Time
	)
	pairingRepo.EXPECT().CreateTemporaryPairing(validMenteeID, validMentorID, uint(1)).Return(newTestPairing(pairingID1, validMenteeID, validMentorID), nil)
	meetingRepo.EXPECT().Create(gomock.Any()).DoAndReturn(func(m *entity.Meeting) (*entity.Meeting, error) {
		if m.ScheduledAt.IsZero() {
			return nil, errCreateMeetingFailed
		}
		mux.Lock()
		captured = append(captured, m.ScheduledAt)
		mux.Unlock()
		created := *m
		created.ID = meetingID1
		return &created, nil
	}).Times(len(want))

	got, err := uc.CreateMeetingEveryMonth(validMentorID, validTemplateID, []uint{validMenteeID}, from, to, 1, nil)
	require.NoError(t, err)
	require.Len(t, got, len(want))
	require.Len(t, captured, len(want))
	sort.Slice(captured, func(i, j int) bool { return captured[i].Before(captured[j]) })
	for idx := range want {
		assert.True(t, captured[idx].Equal(want[idx]), "got %v, want %v", captured[idx], want[idx])
	}
}

func TestMeetingCreator_CreateMeetingEveryMonth(t *testing.T) {
	from := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	to := from
	mentorID := validMentorID
	twoMentees := []uint{validMenteeID, validMemberID}
	expectedImplementDate, ok := utils.GetSpecificWeekday(from, 2, time.Wednesday)
	require.True(t, ok)

	tests := []struct {
		name        string
		mentorID    uint
		templateID  uint
		menteeIDs   []uint
		from        time.Time
		to          time.Time
		week        int
		weekday     time.Weekday
		wantErr     bool
		errContains string
		setup       func(meeting *repomock.MockMeetingRepository, pairing *repomock.MockPairingRepository, cap *meetingCreatorCaptures)
		assertFn    func(t *testing.T, got []outputmodel.MeetingOutput, cap *meetingCreatorCaptures)
	}{
		{
			name:       "通常系_メンティ人数分の定期ミーティング作成",
			mentorID:   mentorID,
			templateID: validTemplateID,
			menteeIDs:  twoMentees,
			from:       from,
			to:         to,
			week:       2,
			weekday:    time.Wednesday,
			wantErr:    false,
			setup: func(meeting *repomock.MockMeetingRepository, pairing *repomock.MockPairingRepository, cap *meetingCreatorCaptures) {
				pairing.EXPECT().CreateTemporaryPairing(validMenteeID, mentorID, uint(1)).Return(newTestPairing(pairingID1, validMenteeID, mentorID), nil)
				pairing.EXPECT().CreateTemporaryPairing(validMemberID, mentorID, uint(1)).Return(newTestPairing(pairingID2, validMemberID, mentorID), nil)
				var mux = sync.Mutex{}
				meeting.EXPECT().Create(gomock.Any()).DoAndReturn(func(m *entity.Meeting) (*entity.Meeting, error) {
					mux.Lock()
					cap.createdMeetings = append(cap.createdMeetings, *m)
					mux.Unlock()
					created := *m
					if m.PairingID == pairingID1 {
						created.ID = meetingID1
					} else {
						created.ID = meetingID2
					}
					return &created, nil
				}).Times(2)
			},
			assertFn: func(t *testing.T, got []outputmodel.MeetingOutput, cap *meetingCreatorCaptures) {
				assertMeetingOutputIDSet(t, []uint{meetingID1, meetingID2}, got)
				require.Len(t, cap.createdMeetings, 2)
				for _, m := range cap.createdMeetings {
					assert.Equal(t, validTemplateID, m.TemplateID)
					assert.Equal(t, valueobject.MeetingStatusPending, m.Status)
					assert.Nil(t, m.ImplementedAt)
					assert.True(t, m.ScheduledAt.Equal(utils.NormalizeScheduledAt(expectedImplementDate)))
				}
				pairingIDs := map[uint]struct{}{cap.createdMeetings[0].PairingID: {}, cap.createdMeetings[1].PairingID: {}}
				_, ok1 := pairingIDs[pairingID1]
				_, ok2 := pairingIDs[pairingID2]
				assert.True(t, ok1 && ok2)
			},
		},
		{
			name:       "通常系_第1金曜を指定",
			mentorID:   mentorID,
			templateID: validTemplateID,
			menteeIDs:  []uint{validMenteeID},
			from:       from,
			to:         to,
			week:       1,
			weekday:    time.Friday,
			wantErr:    false,
			setup: func(meeting *repomock.MockMeetingRepository, pairing *repomock.MockPairingRepository, cap *meetingCreatorCaptures) {
				expected, ok := utils.GetSpecificWeekday(from, 1, time.Friday)
				require.True(t, ok)
				pairing.EXPECT().CreateTemporaryPairing(validMenteeID, mentorID, uint(1)).Return(newTestPairing(pairingID1, validMenteeID, mentorID), nil)
				meeting.EXPECT().Create(gomock.Any()).DoAndReturn(func(m *entity.Meeting) (*entity.Meeting, error) {
					cap.createdMeetings = append(cap.createdMeetings, *m)
					created := *m
					created.ID = meetingID1
					return &created, nil
				})
				cap.expectedImplementDate = expected
			},
			assertFn: func(t *testing.T, got []outputmodel.MeetingOutput, cap *meetingCreatorCaptures) {
				require.Len(t, cap.createdMeetings, 1)
				assert.Nil(t, cap.createdMeetings[0].ImplementedAt)
				assert.True(t, cap.createdMeetings[0].ScheduledAt.Equal(utils.NormalizeScheduledAt(cap.expectedImplementDate)))
			},
		},
		{
			name:       "通常系_複数月はメンティ数×月数",
			mentorID:   mentorID,
			templateID: validTemplateID,
			menteeIDs:  []uint{validMenteeID},
			from:       time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC),
			to:         time.Date(2026, time.March, 1, 0, 0, 0, 0, time.UTC),
			week:       2,
			weekday:    time.Wednesday,
			wantErr:    false,
			setup: func(meeting *repomock.MockMeetingRepository, pairing *repomock.MockPairingRepository, _ *meetingCreatorCaptures) {
				pairing.EXPECT().CreateTemporaryPairing(validMenteeID, mentorID, uint(1)).Return(newTestPairing(pairingID1, validMenteeID, mentorID), nil)
				meeting.EXPECT().Create(gomock.Any()).DoAndReturn(func(m *entity.Meeting) (*entity.Meeting, error) {
					created := *m
					created.ID = meetingID1
					return &created, nil
				}).Times(3)
			},
			assertFn: func(t *testing.T, got []outputmodel.MeetingOutput, _ *meetingCreatorCaptures) {
				require.Len(t, got, 3)
			},
		},
		{
			name:       "通常系_実施日が0件",
			mentorID:   mentorID,
			templateID: validTemplateID,
			menteeIDs:  []uint{validMenteeID},
			from:       time.Date(2026, time.February, 1, 0, 0, 0, 0, time.UTC),
			to:         time.Date(2026, time.February, 1, 0, 0, 0, 0, time.UTC),
			week:       5,
			weekday:    time.Monday,
			wantErr:    false,
			assertFn: func(t *testing.T, got []outputmodel.MeetingOutput, _ *meetingCreatorCaptures) {
				assertMeetingOutputIDSet(t, nil, got)
			},
		},
		{
			name:        "異常系_メンティ未指定",
			mentorID:    mentorID,
			templateID:  validTemplateID,
			menteeIDs:   nil,
			from:        from,
			to:          to,
			week:        2,
			weekday:     time.Wednesday,
			wantErr:     true,
			errContains: "メンティが指定されていません",
		},
		{
			name:        "異常系_メンターと同じメンティ",
			mentorID:    mentorID,
			templateID:  validTemplateID,
			menteeIDs:   []uint{mentorID},
			from:        from,
			to:          to,
			week:        2,
			weekday:     time.Wednesday,
			wantErr:     true,
			errContains: "メンターと同じユーザをメンティに指定できません",
		},
		{
			name:       "異常系_一時ペア作成失敗",
			mentorID:   mentorID,
			templateID: validTemplateID,
			menteeIDs:  []uint{validMenteeID},
			from:       from,
			to:         to,
			week:       2,
			weekday:    time.Wednesday,
			wantErr:    true,
			setup: func(_ *repomock.MockMeetingRepository, pairing *repomock.MockPairingRepository, _ *meetingCreatorCaptures) {
				pairing.EXPECT().CreateTemporaryPairing(validMenteeID, mentorID, uint(1)).Return(nil, errGetPairingsFailed)
			},
		},
		{
			name:        "異常系_Create失敗",
			mentorID:    mentorID,
			templateID:  validTemplateID,
			menteeIDs:   []uint{validMenteeID},
			from:        from,
			to:          to,
			week:        2,
			weekday:     time.Wednesday,
			wantErr:     true,
			errContains: "定期ミーティングのペアリングのミーティング作成に失敗しました",
			setup: func(meeting *repomock.MockMeetingRepository, pairing *repomock.MockPairingRepository, _ *meetingCreatorCaptures) {
				pairing.EXPECT().CreateTemporaryPairing(validMenteeID, mentorID, uint(1)).Return(newTestPairing(pairingID1, validMenteeID, mentorID), nil)
				meeting.EXPECT().Create(gomock.Any()).Return(nil, errCreateMeetingFailed)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			uc, meetingRepo, pairingRepo := newMeetingCreator(t)
			cap := &meetingCreatorCaptures{}
			if tt.setup != nil {
				tt.setup(meetingRepo, pairingRepo, cap)
			}

			got, gotErr := uc.CreateMeetingEveryMonthWeekday(tt.mentorID, tt.templateID, tt.menteeIDs, tt.from, tt.to, tt.week, tt.weekday, 1, nil)
			assertUsecaseErr(t, gotErr, tt.wantErr, tt.errContains, "CreateMeetingEveryMonth")
			if t.Failed() {
				return
			}
			if tt.assertFn != nil {
				tt.assertFn(t, got, cap)
			}
		})
	}
}

func TestMeetingCreator_CreateMeetingByAll(t *testing.T) {
	implementDate := time.Date(2026, time.January, 2, 9, 0, 0, 0, time.UTC)

	tests := []struct {
		name          string
		templateID    uint
		implementDate time.Time
		wantErr       bool
		errContains   string
		setup         func(meeting *repomock.MockMeetingRepository, pairing *repomock.MockPairingRepository, cap *meetingCreatorCaptures)
		assertFn      func(t *testing.T, got []outputmodel.MeetingOutput, cap *meetingCreatorCaptures)
	}{
		{
			name:          "通常系_全ペアリング分作成",
			templateID:    validTemplateID,
			implementDate: implementDate,
			wantErr:       false,
			setup: func(meeting *repomock.MockMeetingRepository, pairing *repomock.MockPairingRepository, cap *meetingCreatorCaptures) {
				pairing.EXPECT().GetAll().Return([]entity.Pairing{
					*newTestPairing(pairingID1, validMenteeID, validMentorID),
					*newTestPairing(pairingID2, validMemberID, validMentorID),
				}, nil)
				var mux = sync.Mutex{}
				meeting.EXPECT().Create(gomock.Any()).DoAndReturn(func(m *entity.Meeting) (*entity.Meeting, error) {
					mux.Lock()
					cap.createdMeetings = append(cap.createdMeetings, *m)
					mux.Unlock()
					created := *m
					if m.PairingID == pairingID1 {
						created.ID = meetingID1
					} else {
						created.ID = meetingID2
					}
					return &created, nil
				}).Times(2)
			},
			assertFn: func(t *testing.T, got []outputmodel.MeetingOutput, cap *meetingCreatorCaptures) {
				assertMeetingOutputIDSet(t, []uint{meetingID1, meetingID2}, got)
				require.Len(t, cap.createdMeetings, 2)
				pairingIDs := map[uint]struct{}{cap.createdMeetings[0].PairingID: {}, cap.createdMeetings[1].PairingID: {}}
				_, ok1 := pairingIDs[pairingID1]
				_, ok2 := pairingIDs[pairingID2]
				assert.True(t, ok1 && ok2)
			},
		},
		{
			name:          "通常系_ペアリングが空",
			templateID:    validTemplateID,
			implementDate: implementDate,
			wantErr:       false,
			setup: func(_ *repomock.MockMeetingRepository, pairing *repomock.MockPairingRepository, _ *meetingCreatorCaptures) {
				pairing.EXPECT().GetAll().Return([]entity.Pairing{}, nil)
			},
			assertFn: func(t *testing.T, got []outputmodel.MeetingOutput, _ *meetingCreatorCaptures) {
				assertMeetingOutputIDSet(t, nil, got)
			},
		},
		{
			name:          "異常系_GetAll失敗",
			templateID:    validTemplateID,
			implementDate: implementDate,
			wantErr:       true,
			errContains:   "ミーティング作成時に全てのペアリング情報の取得に失敗しました",
			setup: func(_ *repomock.MockMeetingRepository, pairing *repomock.MockPairingRepository, _ *meetingCreatorCaptures) {
				pairing.EXPECT().GetAll().Return(nil, errGetPairingsFailed)
			},
		},
		{
			name:          "異常系_Create失敗",
			templateID:    validTemplateID,
			implementDate: implementDate,
			wantErr:       true,
			errContains:   "全ペアリングのミーティング作成に失敗しました",
			setup: func(meeting *repomock.MockMeetingRepository, pairing *repomock.MockPairingRepository, _ *meetingCreatorCaptures) {
				pairing.EXPECT().GetAll().Return([]entity.Pairing{
					*newTestPairing(pairingID1, validMenteeID, validMentorID),
				}, nil)
				meeting.EXPECT().Create(gomock.Any()).Return(nil, errCreateMeetingFailed)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			uc, meetingRepo, pairingRepo := newMeetingCreator(t)
			cap := &meetingCreatorCaptures{}
			if tt.setup != nil {
				tt.setup(meetingRepo, pairingRepo, cap)
			}

			got, gotErr := uc.CreateMeetingByAll(tt.templateID, tt.implementDate, 0, nil, nil)
			assertUsecaseErr(t, gotErr, tt.wantErr, tt.errContains, "CreateMeetingByAll")
			if t.Failed() {
				return
			}
			if tt.assertFn != nil {
				tt.assertFn(t, got, cap)
			}
		})
	}
}

func TestMeetingCreator_CreateMeetingEveryMonthByPairings(t *testing.T) {
	from := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	to := from
	expectedImplementDate, ok := utils.GetSpecificWeekday(from, 2, time.Wednesday)
	require.True(t, ok)

	tests := []struct {
		name        string
		templateID  uint
		from        time.Time
		to          time.Time
		week        int
		weekday     time.Weekday
		pairingIDs  []uint
		wantErr     bool
		errContains string
		setup       func(meeting *repomock.MockMeetingRepository, pairing *repomock.MockPairingRepository, cap *meetingCreatorCaptures)
		assertFn    func(t *testing.T, got []outputmodel.MeetingOutput, cap *meetingCreatorCaptures)
	}{
		{
			name:       "通常系_指定期間内の日付×指定ペア分作成",
			templateID: validTemplateID,
			from:       from,
			to:         to,
			week:       2,
			weekday:    time.Wednesday,
			pairingIDs: []uint{pairingID1, pairingID2},
			wantErr:    false,
			setup: func(meeting *repomock.MockMeetingRepository, pairing *repomock.MockPairingRepository, cap *meetingCreatorCaptures) {
				pairing.EXPECT().GetAll().Return([]entity.Pairing{
					*newTestPairing(pairingID1, validMenteeID, validMentorID),
					*newTestPairing(pairingID2, validMemberID, validMentorID),
				}, nil)
				var mux = sync.Mutex{}
				meeting.EXPECT().Create(gomock.Any()).DoAndReturn(func(m *entity.Meeting) (*entity.Meeting, error) {
					mux.Lock()
					cap.createdMeetings = append(cap.createdMeetings, *m)
					mux.Unlock()
					created := *m
					if m.PairingID == pairingID1 {
						created.ID = meetingID1
					} else {
						created.ID = meetingID2
					}
					return &created, nil
				}).Times(2)
			},
			assertFn: func(t *testing.T, got []outputmodel.MeetingOutput, cap *meetingCreatorCaptures) {
				assertMeetingOutputIDSet(t, []uint{meetingID1, meetingID2}, got)
				require.Len(t, cap.createdMeetings, 2)
				for _, m := range cap.createdMeetings {
					assert.Nil(t, m.ImplementedAt)
					assert.Equal(t, expectedImplementDate.Format("2006-01-02"), m.ScheduledAt.Format("2006-01-02"))
				}
			},
		},
		{
			name:        "異常系_ペア未指定",
			templateID:  validTemplateID,
			from:        from,
			to:          to,
			week:        2,
			weekday:     time.Wednesday,
			pairingIDs:  nil,
			wantErr:     true,
			errContains: "ペアが指定されていません",
		},
		{
			name:        "異常系_該当ペアなし",
			templateID:  validTemplateID,
			from:        from,
			to:          to,
			week:        2,
			weekday:     time.Wednesday,
			pairingIDs:  []uint{999},
			wantErr:     true,
			errContains: "ペアがありません",
			setup: func(_ *repomock.MockMeetingRepository, pairing *repomock.MockPairingRepository, _ *meetingCreatorCaptures) {
				pairing.EXPECT().GetAll().Return([]entity.Pairing{
					*newTestPairing(pairingID1, validMenteeID, validMentorID),
				}, nil)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			uc, meetingRepo, pairingRepo := newMeetingCreator(t)
			cap := &meetingCreatorCaptures{}
			if tt.setup != nil {
				tt.setup(meetingRepo, pairingRepo, cap)
			}

			got, gotErr := uc.CreateMeetingEveryMonthWeedayByPairings(
				tt.templateID,
				tt.from,
				tt.to,
				tt.week,
				tt.weekday,
				1,
				nil,
				tt.pairingIDs,
			)
			assertUsecaseErr(t, gotErr, tt.wantErr, tt.errContains, "CreateMeetingEveryMonthByPairings")
			if t.Failed() {
				return
			}
			if tt.assertFn != nil {
				tt.assertFn(t, got, cap)
			}
		})
	}
}
