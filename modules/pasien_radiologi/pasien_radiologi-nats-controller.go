package pasienradiologi

type PasienRadiologiNatsController interface {
    CreateRadiologi(payload PayloadPasienRadiologi)
}

type pasienRadiologiNatsController struct {
    service PasienRadiologiNatsService
}

func NewPasienRadiologiNatsController(service PasienRadiologiNatsService) PasienRadiologiNatsController {
    return &pasienRadiologiNatsController{
        service: service,
    }
}

func (controller *pasienRadiologiNatsController) CreateRadiologi(payload PayloadPasienRadiologi) {
    controller.service.CreateRadiologi(payload)
}



