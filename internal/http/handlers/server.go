package handlers

import(
	"booking-service/internal/http/api"
	"net/http"
)

type Server struct{
	Auth *AuthHandler
	Room *RoomHandler
	Schedule *ScheduleHandler
	Slot *SlotHandler
	Booking *BookingHandler
	api.Unimplemented
}

func (s *Server) PostDummyLogin(w http.ResponseWriter, r *http.Request) {
	s.Auth.PostDummyLogin(w, r)
}

func (s *Server) PostRoomsCreate(w http.ResponseWriter, r *http.Request){
	s.Room.PostRoomsCreate(w, r)
}

func (s *Server) GetRoomsList(w http.ResponseWriter, r *http.Request){
	s.Room.GetRoomsList(w, r)
}

func (s *Server) PostRoomsRoomIdScheduleCreate(w http.ResponseWriter, r *http.Request, roomId api.RoomIdPath) {
	s.Schedule.PostRoomsRoomIdScheduleCreate(w, r, roomId)
}

func (s *Server) GetRoomsRoomIdSlotsList(w http.ResponseWriter, r *http.Request, roomId api.RoomIdPath, params api.GetRoomsRoomIdSlotsListParams) {
	s.Slot.GetRoomsRoomIdSlotsList(w, r, roomId, params)
}

func (s *Server) PostBookingsCreate(w http.ResponseWriter, r *http.Request) {
	s.Booking.PostBookingsCreate(w, r)
}

func (s *Server) GetBookingsList(w http.ResponseWriter, r *http.Request, params api.GetBookingsListParams) {
	s.Booking.GetBookingsList(w, r, params)
}

func (s *Server) GetBookingsMy(w http.ResponseWriter, r *http.Request) {
	s.Booking.GetBookingsMy(w, r)
}

func (s *Server) PostBookingsBookingIdCancel(w http.ResponseWriter, r *http.Request, bookingId api.BookingIdPath) {
	s.Booking.PostBookingsBookingIdCancel(w, r, bookingId)
}

func (s *Server) PostRegister(w http.ResponseWriter, r *http.Request) {
	s.Auth.PostRegister(w, r)
}

func (s *Server) PostLogin(w http.ResponseWriter, r *http.Request) {
	s.Auth.PostLogin(w, r)
}


