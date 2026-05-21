package http

import (
	"net/http"
	"smart-parking-system/internal/domain"
)

func mapInfoInUserRes(res domain.ReservationInfo) UserReservationHttp {
	r := UserReservationHttp{
		ID:           res.ID,
		UserID:       res.UserID,
		SpotID:       res.SpotID,
		SpotLabel:    res.SpotLabel,
		CarID:        res.CarID,
		Status:       res.Status,
		Type:         res.Type,
		PlannedStart: res.PlannedStart,
		PlannedEnd:   res.PlannedEnd,
		ActualStart:  res.ActualStart,
		ActualEnd:    res.ActualEnd,
		CreatedAt:    res.CreatedAt,
	}
	return r
}

func mapToClientSpot(s domain.ParkingSpot) ClientSpotResponse {
	resp := ClientSpotResponse{
		ID:               s.ID,
		CenterId:         s.CenterID,
		Floor:            s.Floor,
		Label:            s.Label,
		Status:           string(s.Status),
		RestrictionGroup: string(s.RestrictionGroup),
		X:                s.X,
		Y:                s.Y,
		W:                s.W,
		H:                s.H,
	}

	return resp
}

func mapToAdminSpot(s domain.ParkingSpot) AdminSpotResponse {
	resp := AdminSpotResponse{
		ID:               s.ID,
		CenterId:         s.CenterID,
		Floor:            s.Floor,
		Label:            s.Label,
		Status:           string(s.Status),
		RestrictionGroup: string(s.RestrictionGroup),
		X:                s.X,
		Y:                s.Y,
		W:                s.W,
		H:                s.H,
	}

	if s.OccupiedBy != nil {
		resp.User = &UserHttp{
			ID:          s.OccupiedBy.ID,
			FirstName:   s.OccupiedBy.FirstName,
			LastName:    s.OccupiedBy.LastName,
			Email:       s.OccupiedBy.Email,
			PhoneNumber: s.OccupiedBy.PhoneNumber,
			Category:    string(s.OccupiedBy.Category),
			HasRemote:   s.OccupiedBy.HasRemote,
		}

		resp.Car = &CarHttp{
			ID:          s.OccupiedByCar.ID,
			PlateNumber: s.OccupiedByCar.PlateNumber,
			Brand:       s.OccupiedByCar.Brand,
			Model:       s.OccupiedByCar.Model,
			Color:       s.OccupiedByCar.Color,
		}
	}

	if s.CurrentReservation != nil {
		resp.Reservation = &AdminReservationResponse{
			ReservationID: s.CurrentReservation.ID,
			Status:        string(s.CurrentReservation.Status),
			PlannedStart:  s.CurrentReservation.PlannedStart,
			PlannedEnd:    s.CurrentReservation.PlannedEnd,
			ActualStart:   s.CurrentReservation.ActualStart,
		}
	}

	return resp
}

func getAuthInfo(req *http.Request) (*domain.AuthContext, bool) {
	auth, ok := req.Context().Value(authKey).(domain.AuthContext)
	return &auth, ok
}

func mapUpdateCarToDomain(car UpdateCarRequest) *domain.CarUpdateDTO {
	updateCar := &domain.CarUpdateDTO{
		PlateNumber: car.PlateNumber,
		Brand:       car.Brand,
		Model:       car.Model,
		Color:       car.Color,
	}
	return updateCar
}

func mapUpdateUserToDomain(user UpdateUserRequest) *domain.UserUpdateDTO {
	updateUser := &domain.UserUpdateDTO{
		PhoneNumber: user.PhoneNumber,
		Email:       user.Email,
		HasRemote:   user.HasRemote,
	}
	return updateUser
}

func mapUserToResponse(user *domain.User) *UserHttp {
	response := &UserHttp{
		ID:          user.ID,
		Login:       user.Login,
		FirstName:   user.FirstName,
		LastName:    user.LastName,
		Email:       user.Email,
		PhoneNumber: user.PhoneNumber,
		Category:    string(user.Category),
		HasRemote:   user.HasRemote,
	}
	return response
}

func mapBCtoResponse(bc *domain.BusinessCenter) BusinessCenterHttp {
	response := BusinessCenterHttp{
		ID:       bc.ID,
		Name:     bc.Name,
		Address:  bc.Address,
		TimeZone: bc.TimeZone,
	}
	return response
}

func mapToUserProfile(user domain.User, cars []domain.Car) UserProfileResponse {
	resp := UserProfileResponse{
		User: UserHttp{
			ID:          user.ID,
			Login:       user.Login,
			FirstName:   user.FirstName,
			LastName:    user.LastName,
			Email:       user.Email,
			PhoneNumber: user.PhoneNumber,
			Role:        user.Role,
			CenterID:    user.CenterID,
			Category:    string(user.Category),
			HasRemote:   user.HasRemote,
		},
		Cars: make([]CarHttp, len(cars)),
	}

	for i, c := range cars {
		isDefault := (user.DefaultCarID != nil && *user.DefaultCarID == c.ID)

		resp.Cars[i] = CarHttp{
			ID:          c.ID,
			PlateNumber: c.PlateNumber,
			Brand:       c.Brand,
			Model:       c.Model,
			Color:       c.Color,
			IsDefault:   &isDefault,
		}
	}

	return resp
}
