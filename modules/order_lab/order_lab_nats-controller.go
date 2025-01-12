package order_lab

type OrderObatLabNatsController interface {
	UpdateStatus(payload PayloadLab)
}

type orderObatLabNatsController struct {
	service OrderLabNatsService
}

func NewPasienIGDNatsController(service OrderLabNatsService) OrderObatLabNatsController {
	return &orderObatLabNatsController{
		service: service,
	}
}

func (controller *orderObatLabNatsController) UpdateStatus(payload PayloadLab) {
	controller.service.UpdateStatus(payload)
}
