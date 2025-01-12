package orderobatnonlist

type OrderObatNonListNatsController interface {
	UpdateStatus(payload PayloadFarmasi)
}

type orderObatNonListNatsController struct {
	service OrderObatNonListNatsService
}

func NewOrderObatNonListNatsController(service OrderObatNonListNatsService) OrderObatNonListNatsController {
	return &orderObatNonListNatsController{
		service: service,
	}
}

func (controller *orderObatNonListNatsController) UpdateStatus(payload PayloadFarmasi) {
	controller.service.UpdateStatus(payload)
}