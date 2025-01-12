package order_radiologi

type OrderObatRadiologiNatsController interface {
	UpdateStatus(payload PayloadRadiologi)
}

type orderObatRadiologiNatsController struct {
	service OrderRadiologiNatsService
}

func NewPasienIGDNatsController(service OrderRadiologiNatsService) OrderObatRadiologiNatsController {
	return &orderObatRadiologiNatsController{
		service: service,
	}
}

func (controller *orderObatRadiologiNatsController) UpdateStatus(payload PayloadRadiologi) {
	controller.service.UpdateStatus(payload)
}
