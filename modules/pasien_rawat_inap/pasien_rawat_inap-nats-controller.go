package pasienrawatinap

type PasienRawatInapNatsController interface {
	CreateRawatInap(payload PayloadPasienRawatInap)
}

type controllerRawatInapNatsPasien struct {
	service PasienRawatInapNatsService
}

func NewPasienRawatInapNatsController(serviceRajal PasienRawatInapNatsService) PasienRawatInapNatsController {
	return &controllerRawatInapNatsPasien{
		service: serviceRajal,
	}
}

func (c *controllerRawatInapNatsPasien) CreateRawatInap(payload PayloadPasienRawatInap) {
	c.service.CreateRawatInap(payload)
}
