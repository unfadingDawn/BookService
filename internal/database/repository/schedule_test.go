package repository

import (
	"testing"
	"time"
	"github.com/stretchr/testify/assert"
)

func TestCalculateSlots(t *testing.T) {
	startDate := time.Date(2024, 6, 10, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name          string
		daysOfWeek    []int
		startTime     string
		endTime       string
		daysAhead     int
		expectedCount int
		expectErr     bool
		verify        func(t *testing.T, res []SlotInterval)
	}{
		{
			name:          "Standard 1 hour - 2 slots",
			daysOfWeek:    []int{1}, 
			startTime:     "09:00",
			endTime:       "10:00",
			daysAhead:     1,
			expectedCount: 2,
			expectErr:     false,
			verify: func(t *testing.T, res []SlotInterval) {
				assert.Equal(t, "09:00", res[0].Start.Format("15:04"))
				assert.Equal(t, "09:30", res[0].End.Format("15:04"))
				assert.Equal(t, "09:30", res[1].Start.Format("15:04"))
				assert.Equal(t, "10:00", res[1].End.Format("15:04"))
			},
		},
		{
			name:          "Odd duration (45 mins) - 1 slot",
			daysOfWeek:    []int{1},
			startTime:     "09:00",
			endTime:       "09:45",
			daysAhead:     1,
			expectedCount: 1, 
			expectErr:     false,
		},
		{
			name:          "Day not in schedule - 0 slots",
			daysOfWeek:    []int{2}, 
			startTime:     "09:00",
			endTime:       "10:00",
			daysAhead:     1, 
			expectedCount: 0,
			expectErr:     false,
		},
		{
			name:          "Exactly 30 mins - 1 slot",
			daysOfWeek:    []int{1},
			startTime:     "09:00",
			endTime:       "09:30",
			daysAhead:     1,
			expectedCount: 1,
			expectErr:     false,
		},
		{
			name:          "Multiple days - 4 slots",
			daysOfWeek:    []int{1, 2},
			startTime:     "09:00",
			endTime:       "10:00",
			daysAhead:     2,
			expectedCount: 4, 
			expectErr:     false,
		},
		{
			name: "Invalid Start Time",
			daysOfWeek: []int{1},
			startTime: "99:99", 
			endTime: "10:00",
			daysAhead: 1,
			expectedCount: 0,
			expectErr:     true,

		},
		{
			name:          "Invalid End Time",
			daysOfWeek:    []int{1},
			startTime:     "09:00",
			endTime:       "wrong", 
			daysAhead:     1,
			expectedCount: 0,
			expectErr:     true, 
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			res, err := CalculateSlots(tc.daysOfWeek, tc.startTime, tc.endTime, startDate, tc.daysAhead)
			
			if tc.expectErr {
				assert.Error(t, err) 
				return              
			}

			assert.NoError(t, err)
			assert.Len(t, res, tc.expectedCount)
			if tc.verify != nil {
				tc.verify(t, res)
			}
		})
	}
}

func TestCalculateSlots_ExtraErrors(t *testing.T) {
    startDate := time.Now()
    
    t.Run("Invalid Start Time Format", func(t *testing.T) {
        _, err := CalculateSlots([]int{1}, "invalid", "10:00", startDate, 1)
        assert.Error(t, err)
    })

    t.Run("Invalid End Time Format", func(t *testing.T) {
        _, err := CalculateSlots([]int{1}, "09:00", "bad", startDate, 1)
        assert.Error(t, err)
    })
}

