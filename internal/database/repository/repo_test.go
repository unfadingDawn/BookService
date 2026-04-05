package repository

import (
	"testing"
	"github.com/stretchr/testify/assert"
)

func TestRepositories_New(t *testing.T) {
	assert.NotNil(t, NewRoomRepository(nil))
	assert.NotNil(t, NewBookingRepository(nil))
	assert.NotNil(t, NewScheduleRepository(nil))
	assert.NotNil(t, NewSlotRepository(nil))
}
