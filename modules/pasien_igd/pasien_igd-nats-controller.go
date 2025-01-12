package pasienigd

type PasienIGDNatsController interface {
    CreateIGD(payload PayloadPasienIgd)
    CreatePasienTriase(payload PayloadPasienIgd)

}

type pasienIGDNatsController struct {
    service PasienIGDNatsService
}

func NewPasienIGDNatsController(service PasienIGDNatsService) PasienIGDNatsController {
    return &pasienIGDNatsController{
        service: service,
    }
}

func (controller *pasienIGDNatsController) CreateIGD(payload PayloadPasienIgd) {
    controller.service.CreateIGD(payload)
}

func (controller *pasienIGDNatsController) CreatePasienTriase(payload PayloadPasienIgd) {
    controller.service.CreatePasienTriase(payload)
}