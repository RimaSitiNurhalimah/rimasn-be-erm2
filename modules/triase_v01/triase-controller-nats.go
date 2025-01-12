package triase_v01

type TriaseNatsController interface {
	CreateTriase(payload PayloadTriase)
}

type controllerTriaseNats struct {
	service TriaseNatsService
}

func NewTriaseNatsController(serviceTriaseNats TriaseNatsService) TriaseNatsController {
	return &controllerTriaseNats{
		service: serviceTriaseNats,
	}
}

func (c *controllerTriaseNats) CreateTriase(payload PayloadTriase) {
	c.service.CreateTriase(payload)
}
