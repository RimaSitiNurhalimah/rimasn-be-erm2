package pasienmcu

type PasienMCUNatsController interface {
    CreateMCU(payload PayloadPasienMcu)
}

type pasienMCUNatsController struct {
    service PasienMCUNatsService
}

func NewPasienMCUNatsController(service PasienMCUNatsService) PasienMCUNatsController {
    return &pasienMCUNatsController{
        service: service,
    }
}

func (controller *pasienMCUNatsController) CreateMCU(payload PayloadPasienMcu) {
    controller.service.CreateMCU(payload)
}