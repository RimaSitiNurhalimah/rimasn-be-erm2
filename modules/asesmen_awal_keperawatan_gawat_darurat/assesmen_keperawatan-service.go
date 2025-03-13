package asesmen_keperawatan

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

type AsesmenAwalKeperawatanGawatDaruratService interface {
	Create(data *AsesmenAwalKeperawatanGawatDaruratCreate) (*AsesmenAwalKeperawatanGawatDarurat, error)
	Update(id string, data *AsesmenAwalKeperawatanGawatDaruratUpdate) (*AsesmenAwalKeperawatanGawatDarurat, error)
	Delete(id string) error
	GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]AsesmenAwalKeperawatanGawatDarurat, int64, error)
}

type asesmenAwalKeperawatanGawatDaruratService struct {
	db *gorm.DB
}

func NewAsesmenAwalKeperawatanGawatDaruratService(db *gorm.DB) AsesmenAwalKeperawatanGawatDaruratService {
	return &asesmenAwalKeperawatanGawatDaruratService{
		db: db,
	}
}

func (s *asesmenAwalKeperawatanGawatDaruratService) Create(input *AsesmenAwalKeperawatanGawatDaruratCreate) (*AsesmenAwalKeperawatanGawatDarurat, error) {
	now := time.Now()
	asesmen := &AsesmenAwalKeperawatanGawatDarurat{
		ID:                                     now.Format("20060102150405"),
		NoRegistrasi:                           input.NoRegistrasi,
		NoRm:                                   input.NoRm,
		DibawaKeIGDOleh:                        input.DibawaKeIGDOleh,
		DibawaKeIGDOlehLainnya:                 input.DibawaKeIGDOlehLainnya,
		Tanggal:                                input.Tanggal,
		JamMasukIGD:                            input.JamMasukIGD,
		JamDilakukanAnamnesa:                   input.JamDilakukanAnamnesa,
		CaraAnamnesa:                           input.CaraAnamnesa,
		KeluhanUtama:                           input.KeluhanUtama,
		Psikologis:                             input.Psikologis,
		KondisiPasien:                          input.KondisiPasien,
		StatusPerkawinan:                       input.StatusPerkawinan,
		Pekerjaan:                              input.Pekerjaan,
		Ethnis:                                 input.Ethnis,
		Agama:                                  input.Agama,
		RiwayatAlergi:                          input.RiwayatAlergi,
		KategoriTriase:                         input.KategoriTriase,
		RiwayatPenyakitDahulu:                  input.RiwayatPenyakitDahulu,
		RiwayatPenyakitKeluarga:                input.RiwayatPenyakitKeluarga,
		RiwayatPenggunaObat:                    input.RiwayatPenggunaObat,
		SkriningNyeri:                          input.SkriningNyeri,
		SkalaNyeri:                             input.SkalaNyeri,
		ToolsSkriningResikoJatuh:               input.ToolsSkriningResikoJatuh,
		ResikoJatuh:                            input.ResikoJatuh,
		KebutuhanFungsional:                    input.KebutuhanFungsional,
		AlatSkriningResikoNutrisional:          input.AlatSkriningResikoNutrisional,
		ResikoNutrisional:                      input.ResikoNutrisional,
		ImtBB:                                  input.ImtBB,
		ImtTB:                                  input.ImtTB,
		PemeriksaanFisik:                       input.PemeriksaanFisik,
		MasalahKeperawatanGawatDarurat:         input.MasalahKeperawatanGawatDarurat,
		PasienTinggalDengan:                    input.PasienTinggalDengan,
		PasienTinggalDenganLainnya:             input.PasienTinggalDenganLainnya,
		LetakKamarPasien:                       input.LetakKamarPasien,
		KebutuhanDasarPasien:                   input.KebutuhanDasarPasien,
		KebutuhanDasarPasienLainnya:            input.KebutuhanDasarPasienLainnya,
		PasienMembutuhkanAlatBantu:             input.PasienMembutuhkanAlatBantu,
		PasienMembutuhkanAlatBantuLainnya:      input.PasienMembutuhkanAlatBantuLainnya,
		RencanaTindakanKeperawatanGawatDarurat: input.RencanaTindakanKeperawatanGawatDarurat,
	}

	if err := s.db.Create(asesmen).Error; err != nil {
		return nil, err
	}

	return asesmen, nil
}

func (s *asesmenAwalKeperawatanGawatDaruratService) Update(id string, input *AsesmenAwalKeperawatanGawatDaruratUpdate) (*AsesmenAwalKeperawatanGawatDarurat, error) {
	var asesmen AsesmenAwalKeperawatanGawatDarurat

	if err := s.db.First(&asesmen, "id = ?", id).Error; err != nil {
		return nil, fmt.Errorf("data dengan ID %s tidak ditemukan: %w", id, err)
	}

	asesmen.DibawaKeIGDOleh = input.DibawaKeIGDOleh
	asesmen.DibawaKeIGDOlehLainnya = input.DibawaKeIGDOlehLainnya
	asesmen.Tanggal = input.Tanggal
	asesmen.JamMasukIGD = input.JamMasukIGD
	asesmen.JamDilakukanAnamnesa = input.JamDilakukanAnamnesa
	asesmen.CaraAnamnesa = input.CaraAnamnesa
	asesmen.KeluhanUtama = input.KeluhanUtama
	asesmen.Psikologis = input.Psikologis
	asesmen.KondisiPasien = input.KondisiPasien
	asesmen.StatusPerkawinan = input.StatusPerkawinan
	asesmen.Pekerjaan = input.Pekerjaan
	asesmen.Ethnis = input.Ethnis
	asesmen.Agama = input.Agama
	asesmen.RiwayatAlergi = input.RiwayatAlergi
	asesmen.KategoriTriase = input.KategoriTriase
	asesmen.RiwayatPenyakitDahulu = input.RiwayatPenyakitDahulu
	asesmen.RiwayatPenyakitKeluarga = input.RiwayatPenyakitKeluarga
	asesmen.RiwayatPenggunaObat = input.RiwayatPenggunaObat
	asesmen.SkriningNyeri = input.SkriningNyeri
	asesmen.SkalaNyeri = input.SkalaNyeri
	asesmen.ToolsSkriningResikoJatuh = input.ToolsSkriningResikoJatuh
	asesmen.ResikoJatuh = input.ResikoJatuh
	asesmen.KebutuhanFungsional = input.KebutuhanFungsional
	asesmen.AlatSkriningResikoNutrisional = input.AlatSkriningResikoNutrisional
	asesmen.ResikoNutrisional = input.ResikoNutrisional
	asesmen.ImtBB = input.ImtBB
	asesmen.ImtTB = input.ImtTB
	asesmen.PemeriksaanFisik = input.PemeriksaanFisik
	asesmen.MasalahKeperawatanGawatDarurat = input.MasalahKeperawatanGawatDarurat
	asesmen.PasienTinggalDengan = input.PasienTinggalDengan
	asesmen.PasienTinggalDenganLainnya = input.PasienTinggalDenganLainnya
	asesmen.LetakKamarPasien = input.LetakKamarPasien
	asesmen.KebutuhanDasarPasien = input.KebutuhanDasarPasien
	asesmen.KebutuhanDasarPasienLainnya = input.KebutuhanDasarPasienLainnya
	asesmen.PasienMembutuhkanAlatBantu = input.PasienMembutuhkanAlatBantu
	asesmen.PasienMembutuhkanAlatBantuLainnya = input.PasienMembutuhkanAlatBantuLainnya
	asesmen.RencanaTindakanKeperawatanGawatDarurat = input.RencanaTindakanKeperawatanGawatDarurat

	if err := s.db.Save(&asesmen).Error; err != nil {
		return nil, fmt.Errorf("gagal menyimpan perubahan untuk ID %s: %w", id, err)
	}

	return &asesmen, nil
}

func (s *asesmenAwalKeperawatanGawatDaruratService) Delete(id string) error {
	if err := s.db.Delete(&AsesmenAwalKeperawatanGawatDarurat{}, "id = ?", id).Error; err != nil {
		return fmt.Errorf("gagal menghapus data dengan ID %s: %w", id, err)
	}
	return nil
}

func (s *asesmenAwalKeperawatanGawatDaruratService) GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]AsesmenAwalKeperawatanGawatDarurat, int64, error) {
	var asesmenList []AsesmenAwalKeperawatanGawatDarurat
	var totalRow int64

	query := s.db.Model(&AsesmenAwalKeperawatanGawatDarurat{})

	if noRm != "" && noRegistrasi == "" {
		return nil, 0, errors.New("no registrasi tidak boleh kosong")
	}

	if noRm != "" && noRegistrasi != "" {
		query = query.Where("no_rm = ? AND no_registrasi <> ?", noRm, noRegistrasi)
	} else if noRegistrasi != "" {
		query = query.Where("no_registrasi = ?", noRegistrasi)
	}

	if search != "" {
		query = query.Where("LOWER(no_registrasi) LIKE ? OR LOWER(nama_pasien) LIKE ?", "%"+strings.ToLower(search)+"%", "%"+strings.ToLower(search)+"%")
	}

	if err := query.Count(&totalRow).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal menghitung total data: %w", err)
	}

	if limit <= 0 {
		limit = 10
	}

	if page > 0 {
		offset = (page-1)*limit + offset
	}

	if err := query.Order("id desc").Limit(limit).Offset(offset).Find(&asesmenList).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil data: %w", err)
	}

	return asesmenList, totalRow, nil
}
