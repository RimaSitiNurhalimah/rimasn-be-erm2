package tindakan

type TindakanNatsController interface {
	UpdateStatus(payload PayloadAdm)
}

type tindakanNatsController struct {
	service TindakanNatsService
}

func NewTindakanNatsController(service TindakanNatsService) TindakanNatsController {
	return &tindakanNatsController{
		service: service,
	}
}

func (controller *tindakanNatsController) UpdateStatus(payload PayloadAdm) {
	controller.service.UpdateStatus(payload)
}
