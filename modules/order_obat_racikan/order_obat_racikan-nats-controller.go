package orderobatracikan

type OrderObatRacikanNatsController interface {
	UpdateStatus(payload PayloadFarmasi)
}

type orderObatRacikanNatsController struct {
	service OrderObatRacikanNatsService
}

func NewPasienIGDNatsController(service OrderObatRacikanNatsService) OrderObatRacikanNatsController {
	return &orderObatRacikanNatsController{
		service: service,
	}
}

func (controller *orderObatRacikanNatsController) UpdateStatus(payload PayloadFarmasi) {
	controller.service.UpdateStatus(payload)
}
