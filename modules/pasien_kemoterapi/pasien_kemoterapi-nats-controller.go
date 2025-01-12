package pasienkemoterapi

type PasienKemoterapiNatsController interface {
    CreateKemoterapi(payload PayloadPasienKemoterapi)
}

type pasienKemoterapiNatsController struct {
    service PasienKemoterapiNatsService
}

func NewPasienKemoterapiNatsController(service PasienKemoterapiNatsService) PasienKemoterapiNatsController {
    return &pasienKemoterapiNatsController{
        service: service,
    }
}

func (controller *pasienKemoterapiNatsController) CreateKemoterapi(payload PayloadPasienKemoterapi) {
    controller.service.CreateKemoterapi(payload)
}
