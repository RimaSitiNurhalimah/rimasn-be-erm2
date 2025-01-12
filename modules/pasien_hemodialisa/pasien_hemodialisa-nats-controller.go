package pasienhemodialisa

type PasienHemodialisaNatsController interface {
    CreateHemodialisa(payload PayloadPasienHemodialisa)
}

type pasienHemodialisaNatsController struct {
    service PasienHemodialisaNatsService
}

func NewPasienHemodialisaNatsController(service PasienHemodialisaNatsService) PasienHemodialisaNatsController {
    return &pasienHemodialisaNatsController{
        service: service,
    }
}

func (controller *pasienHemodialisaNatsController) CreateHemodialisa(payload PayloadPasienHemodialisa) {
    controller.service.CreateHemodialisa(payload)
}
