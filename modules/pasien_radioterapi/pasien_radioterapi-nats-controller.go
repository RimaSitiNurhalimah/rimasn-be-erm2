package pasienradioterapi

type PasienRadioterapiNatsController interface {
    CreateRadioterapi(payload PayloadPasienRadioterapi)
}

type pasienRadioterapiNatsController struct {
    service PasienRadioterapiNatsService
}

func NewPasienRadioterapiNatsController(service PasienRadioterapiNatsService) PasienRadioterapiNatsController {
    return &pasienRadioterapiNatsController{
        service: service,
    }
}

func (controller *pasienRadioterapiNatsController) CreateRadioterapi(payload PayloadPasienRadioterapi) {
    controller.service.CreateRadioterapi(payload)
}
