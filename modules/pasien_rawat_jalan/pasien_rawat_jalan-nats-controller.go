package pasien_rawat_jalan

type PasienRajalNatsController interface {
	CreateAntrian(payload PayloadPasienRawatJalan)
}

type controllerRajalNatsPasien struct {
	service PasienRajalNatsService
}

func NewPasienRajalNatsController(serviceRajal PasienRajalNatsService) PasienRajalNatsController {
	return &controllerRajalNatsPasien{
		service: serviceRajal,
	}
}

func (c *controllerRajalNatsPasien) CreateAntrian(payload PayloadPasienRawatJalan) {
	c.service.CreateAntrian(payload)
}
