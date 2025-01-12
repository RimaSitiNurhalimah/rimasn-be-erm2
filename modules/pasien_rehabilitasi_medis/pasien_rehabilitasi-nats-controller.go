package pasienrehabilitasimedis

type PasienRehabilitasiMedisNatsController interface {
    CreateRehabilitasiMedis(payload PayloadPasienRehabilitasiMedis)
}

type pasienRehabilitasiMedisNatsController struct {
    service PasienRehabilitasiMedisNatsService
}

func NewPasienRehabilitasiMedisNatsController(service PasienRehabilitasiMedisNatsService) PasienRehabilitasiMedisNatsController {
    return &pasienRehabilitasiMedisNatsController{
        service: service,
    }
}

func (controller *pasienRehabilitasiMedisNatsController) CreateRehabilitasiMedis(payload PayloadPasienRehabilitasiMedis) {
    controller.service.CreateRehabilitasiMedis(payload)
}
