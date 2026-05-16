package http

import (
	"encoding/json"
	"net/http"
	"smart-parking-system/internal/core/ports"
)

type AdminHandler struct {
	bcService ports.BusinessCenterService
}

func NewAdminHandler(bcService ports.BusinessCenterService) *AdminHandler {
	return &AdminHandler{
		bcService: bcService,
	}
}

// @Summary Returns all business centers
// @Tags Admin - Business Centers
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {array} BusinessCenterHttp "Business centers"
// @Failure 403 {object} ErrorResponse "Forbidden"
// @Failure 500 {object} ErrorResponse "Internal server error"
// @Router /admin/business-centers [get]
func (handler *AdminHandler) GetAllBC(w http.ResponseWriter, req *http.Request) {
	businessCenters, err := handler.bcService.GetAll(req.Context())
	if err != nil {
		handleDetailedError(w, req, err)
		return
	}

	response := make([]BusinessCenterHttp, len(businessCenters))

	for i, bc := range businessCenters {
		response[i] = mapBCtoResponse(&bc)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(&response)

}
