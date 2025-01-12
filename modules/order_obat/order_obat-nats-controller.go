package orderobat

type OrderObatNonRacikanNatsController interface {
	UpdateStatus(payload PayloadFarmasi)
}

type orderObatNonRacikanNatsController struct {
	service OrderObatNonRacikanService
}

func NewPasienIGDNatsController(service OrderObatNonRacikanService) OrderObatNonRacikanNatsController {
	return &orderObatNonRacikanNatsController{
		service: service,
	}
}

func (controller *orderObatNonRacikanNatsController) UpdateStatus(payload PayloadFarmasi) {
	controller.service.UpdateStatus(payload)
}
