package asesmenawalmedisdpjp

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

type AsesmenAwalMedisDpjpService interface {
	Create(data *AsesmenAwalMedisDpjpCreate) (*AsesmenAwalMedisDpjp, error)
	Update(id string, data *AsesmenAwalMedisDpjpUpdate) (*AsesmenAwalMedisDpjp, error)
	Delete(id string) error
	GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]AsesmenAwalMedisDpjp, int64, error)
	GetListDpjp(noRegistrasi string) ([]AsesmenAwalMedisDpjp, error)
}

type asesmenAwalMedisDpjpService struct {
	db *gorm.DB
}

func NewAsesmenAwalMedisDpjpService(db *gorm.DB) AsesmenAwalMedisDpjpService {
	return &asesmenAwalMedisDpjpService{
		db: db,
	}
}

func (s *asesmenAwalMedisDpjpService) Create(input *AsesmenAwalMedisDpjpCreate) (*AsesmenAwalMedisDpjp, error) {
	asesmen := &AsesmenAwalMedisDpjp{
		ID:                                  time.Now().Format("20060102150405"),
		NoRm:                                input.NoRm,
		Nama:                                input.Nama,
		NoRegistrasi:                        input.NoRegistrasi,
		TglLahir:                            input.TglLahir,
		JenisKelamin:                        input.JenisKelamin,
		KeluhanUtama:                        input.KeluhanUtama,
		KeadaanUmum:                         input.KeadaanUmum,
		RiwayatPekerjaan:                    input.RiwayatPekerjaan,
		RiwayatPenyakitDalamKeluarga:        input.RiwayatPenyakitDalamKeluarga,
		RiwayatPenyakitDalamKeluargaLainnya: input.RiwayatPenyakitDalamKeluargaLainnya,
		RiwayatPenyakitDahulu:               input.RiwayatPenyakitDahulu,
		RiwayatPenyakitSekarang:             input.RiwayatPenyakitSekarang,
		Kesadaran:                           input.Kesadaran,
		Tb:                                  input.Tb,
		Bb:                                  input.Bb,
		Imt:                                 input.Imt,
		tekanan_darah:                       input.tekanan_darah,
		suhu_tubuh:                          input.suhu_tubuh,
		Nadi:                                input.Nadi,
		NadiLainnya:                         input.NadiLainnya,
		Pernafasan:                          input.Pernafasan,
		PernafasanLainnya:                   input.PernafasanLainnya,
		PeriksaLuar:                         input.PeriksaLuar,
		Inspekulo:                           input.Inspekulo,
		PeriksaDalam:                        input.PeriksaDalam,
		Porsio:                              input.Porsio,
		Pendaftaran:                         input.Pendaftaran,
		Pembukaan:                           input.Pembukaan,
		Ketuban:                             input.Ketuban,
		Terbawah:                            input.Terbawah,
		Penurunan:                           input.Penurunan,
		Petunjuk:                            input.Petunjuk,
		PemeriksaanPenunjang:                input.PemeriksaanPenunjang,
		DiagnosaKerja:                       input.DiagnosaKerja,
		Terapi:                              input.Terapi,
		RencanaEdukasi:                      input.RencanaEdukasi,
		Prognosis:                           input.Prognosis,
		KdPetugasMedis:                      input.KdPetugasMedis,
		NamaPetugasMedis:                    input.NamaPetugasMedis,
		TipePetugasMedis:                    input.TipePetugasMedis,
		Tanggal:                             input.Tanggal,
		Jam:                                 input.Jam,
		CreatedAt:                           time.Now(),
		UpdatedAt:                           time.Now(),
	}

	if err := s.db.Create(asesmen).Error; err != nil {
		return nil, err
	}

	return asesmen, nil
}

func (s *asesmenAwalMedisDpjpService) Update(id string, input *AsesmenAwalMedisDpjpUpdate) (*AsesmenAwalMedisDpjp, error) {
	var asesmen AsesmenAwalMedisDpjp

	if err := s.db.First(&asesmen, "id = ?", id).Error; err != nil {
		return nil, fmt.Errorf("data dengan ID %s tidak ditemukan: %w", id, err)
	}

	asesmen.Nama = input.Nama
	asesmen.NoRm = input.NoRm
	asesmen.NoRegistrasi = input.NoRegistrasi
	asesmen.TglLahir = input.TglLahir
	asesmen.JenisKelamin = input.JenisKelamin
	asesmen.KeluhanUtama = input.KeluhanUtama
	asesmen.KeadaanUmum = input.KeadaanUmum
	asesmen.RiwayatPekerjaan = input.RiwayatPekerjaan
	asesmen.RiwayatPenyakitDalamKeluarga = input.RiwayatPenyakitDalamKeluarga
	asesmen.RiwayatPenyakitDalamKeluargaLainnya = input.RiwayatPenyakitDalamKeluargaLainnya
	asesmen.RiwayatPenyakitDahulu = input.RiwayatPenyakitDahulu
	asesmen.RiwayatPenyakitSekarang = input.RiwayatPenyakitSekarang
	asesmen.Kesadaran = input.Kesadaran
	asesmen.Tb = input.Tb
	asesmen.Bb = input.Bb
	asesmen.Imt = input.Imt
	asesmen.tekanan_darah = input.tekanan_darah
	asesmen.suhu_tubuh = input.suhu_tubuh
	asesmen.Nadi = input.Nadi
	asesmen.NadiLainnya = input.NadiLainnya
	asesmen.Pernafasan = input.Pernafasan
	asesmen.PernafasanLainnya = input.PernafasanLainnya
	asesmen.PeriksaLuar = input.PeriksaLuar
	asesmen.Inspekulo = input.Inspekulo
	asesmen.PeriksaDalam = input.PeriksaDalam
	asesmen.Porsio = input.Porsio
	asesmen.Pendaftaran = input.Pendaftaran
	asesmen.Pembukaan = input.Pembukaan
	asesmen.Ketuban = input.Ketuban
	asesmen.Terbawah = input.Terbawah
	asesmen.Penurunan = input.Penurunan
	asesmen.Petunjuk = input.Petunjuk
	asesmen.PemeriksaanPenunjang = input.PemeriksaanPenunjang
	asesmen.DiagnosaKerja = input.DiagnosaKerja
	asesmen.Terapi = input.Terapi
	asesmen.RencanaEdukasi = input.RencanaEdukasi
	asesmen.Prognosis = input.Prognosis
	asesmen.KdPetugasMedis = input.KdPetugasMedis
	asesmen.NamaPetugasMedis = input.NamaPetugasMedis
	asesmen.TipePetugasMedis = input.TipePetugasMedis
	asesmen.Tanggal = input.Tanggal
	asesmen.Jam = input.Jam

	asesmen.UpdatedAt = time.Now()

	if err := s.db.Save(&asesmen).Error; err != nil {
		return nil, fmt.Errorf("gagal menyimpan perubahan untuk ID %s: %w", id, err)
	}

	return &asesmen, nil
}

func (s *asesmenAwalMedisDpjpService) Delete(id string) error {
	var asesmen AsesmenAwalMedisDpjp

	if err := s.db.First(&asesmen, "id = ?", id).Error; err != nil {
		return fmt.Errorf("data dengan ID %s tidak ditemukan: %w", id, err)
	}

	if err := s.db.Delete(&asesmen).Error; err != nil {
		return fmt.Errorf("gagal menghapus data dengan ID %s: %w", id, err)
	}
	return nil
}

func (s *asesmenAwalMedisDpjpService) GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]AsesmenAwalMedisDpjp, int64, error) {
	var asesmenList []AsesmenAwalMedisDpjp
	var totalRow int64

	query := s.db.Model(&AsesmenAwalMedisDpjp{})

	if noRm != "" && noRegistrasi == "" {
		return nil, 0, errors.New("no registrasi tidak boleh kosong")
	}

	if noRm != "" && noRegistrasi != "" {
		query = query.Where("no_rm = ? AND no_registrasi <> ?", noRm, noRegistrasi)
	} else if noRegistrasi != "" {
		query = query.Where("no_registrasi = ?", noRegistrasi)
	}

	if search != "" {
		query = query.Where("LOWER(no_registrasi) LIKE ? OR LOWER(no_rm) LIKE ?",
			"%"+strings.ToLower(search)+"%",
			"%"+strings.ToLower(search)+"%")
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

func (s *asesmenAwalMedisDpjpService) GetListDpjp(noRegistrasi string) ([]AsesmenAwalMedisDpjp, error) {
	var asesmenList []AsesmenAwalMedisDpjp

	if err := s.db.Where("no_registrasi = ?", noRegistrasi).Find(&asesmenList).Error; err != nil {
		return nil, err
	}

	return asesmenList, nil

}
