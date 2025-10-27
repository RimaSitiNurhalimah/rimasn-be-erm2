package tindakanbrakhiterapiintrakaviter

import (
    "time"
)

type TindakanBrakhiterapiIntrakaviter struct {
    ID                        string    `json:"id" gorm:"primary_key;type:varchar(50)"`
    NoRm                      string    `json:"no_rm" gorm:"type:varchar(20)"`
    NoRegistrasi              string    `json:"no_registrasi" gorm:"type:varchar(20)"`
    NamaPasien                string    `json:"nama_pasien" gorm:"type:varchar(255)"`
    TanggalLahir              string    `json:"tanggal_lahir" gorm:"type:varchar(255)"`
    JenisKelamin              string    `json:"jenis_kelamin" gorm:"type:varchar(255)"`
    KdJenisKelamin            int64     `json:"kd_jenis_kelamin" gorm:"type:int"`
    Diagnosis                 string    `json:"diagnosis" gorm:"type:varchar(255)"`
    TanggalPelaksanaan        string    `json:"tanggal_pelaksanaan" gorm:"type:varchar(50)"`
    JenisBrakhterapi          string    `json:"jenis_brakhterapi" gorm:"type:varchar(255)"`
    TindakanKe                string    `json:"tindakan_ke" gorm:"type:varchar(255)"`
    DokterPelaksana           string    `json:"dokter_pelaksana" gorm:"type:varchar(100)"`
    KdDokterPelaksana         int64     `json:"kd_dokter_pelaksana" gorm:"type:int"`
    Asisten                   string    `json:"asisten" gorm:"type:varchar(100)"`
    DokterAnestesi            string    `json:"dokter_anestesi" gorm:"type:varchar(100)"`
    KdDokterAnestesi          int64     `json:"kd_dokter_anestesi" gorm:"type:int"`
    FisikaMedis               string    `json:"fisika_medis" gorm:"type:varchar(100)"`
    Radiografer               string    `json:"radiografer" gorm:"type:varchar(100)"`
    Uraian1                   string    `json:"uraian_1" gorm:"type:text"`
    Uraian2                   string    `json:"uraian_2" gorm:"type:text"`
    Uraian3                   string    `json:"uraian_3" gorm:"type:text"`
    Uraian4                   string    `json:"uraian_4" gorm:"type:text"`
    Inspeksi                  string    `json:"inspeksi" gorm:"type:text"`
    Inspekulo                 string    `json:"inspekulo" gorm:"type:text"`
    VT                        string    `json:"vt" gorm:"type:text"`
    SondeMasuk                string    `json:"sonde_masuk" gorm:"type:text"`
    PosisiUterus              string    `json:"posisi_uterus" gorm:"type:text"`
    PemasanganAplikator       string    `json:"pemasangan_aplikator" gorm:"type:varchar(255)"`
    Intrakaviter              string    `json:"intrakaviter" gorm:"type:varchar(255)"`
    PasangTamponVagina        string    `json:"pasang_tampon_vagina" gorm:"type:varchar(255)"`
    PasangKateterRectum       string    `json:"pasang_kateter_rectum" gorm:"type:varchar(255)"`
    PasangMarkerRectum        string    `json:"pasang_marker_rectum" gorm:"type:varchar(255)"`
    DilakukanFiksasiAplikator string    `json:"dilakukan_fiksasi_aplikator" gorm:"type:text"`
    SimulasiDenganCArm        string    `json:"simulasi_dengan_c_arm" gorm:"type:text"`
    PlanningTPS               string    `json:"planning_tps" gorm:"type:varchar(255)"`
    DilakukanRadiasi           string    `json:"dilakukan_radiasi" gorm:"type:varchar(255)"`
    GayaPadaTitikAcuan        string    `json:"gaya_pada_titik_acuan" gorm:"type:varchar(255)"`
    HdrKe                     string    `json:"hdr_ke" gorm:"type:varchar(255)"`
    LepasAplikator             string    `json:"lepas_aplikator" gorm:"type:varchar(255)"`
    TindakanSelesai            string    `json:"tindakan_selesai" gorm:"type:varchar(255)"`
    JumlahPerdarahan           string    `json:"jumlah_perdarahan" gorm:"type:varchar(255)"`
    InstruksiPascaTindakan1    string    `json:"instruksi_pasca_tindakan_1" gorm:"type:text"`
    InstruksiPascaTindakan2    string    `json:"instruksi_pasca_tindakan_2" gorm:"type:text"`
    InstruksiPascaTindakan3    string    `json:"instruksi_pasca_tindakan_3" gorm:"type:text"`
    CreatedAt                  time.Time `json:"-" gorm:"autoCreateTime"`
    UpdatedAt                  time.Time `json:"-" gorm:"autoUpdateTime"`
}

type TindakanBrakhiterapiIntrakaviterCreate struct {
    ID                        string `json:"id"`
    NoRm                      string `json:"no_rm"`
    NoRegistrasi              string `json:"no_registrasi"`
    NamaPasien                string `json:"nama_pasien"`
    TanggalLahir              string `json:"tanggal_lahir"`
    JenisKelamin              string `json:"jenis_kelamin"`
    KdJenisKelamin            int64  `json:"kd_jenis_kelamin"`
    Diagnosis                 string `json:"diagnosis"`
    TanggalPelaksanaan        string `json:"tanggal_pelaksanaan"`
    JenisBrakhterapi          string `json:"jenis_brakhterapi"`
    TindakanKe                string `json:"tindakan_ke"`
    DokterPelaksana           string `json:"dokter_pelaksana"`
    KdDokterPelaksana         int64  `json:"kd_dokter_pelaksana"`
    Asisten                   string `json:"asisten"`
    DokterAnestesi            string `json:"dokter_anestesi"`
    KdDokterAnestesi          int64  `json:"kd_dokter_anestesi"`
    FisikaMedis               string `json:"fisika_medis"`
    Radiografer               string `json:"radiografer"`
    Uraian1                   string `json:"uraian_1"`
    Uraian2                   string `json:"uraian_2"`
    Uraian3                   string `json:"uraian_3"`
    Uraian4                   string `json:"uraian_4"`
    Inspeksi                  string `json:"inspeksi"`
    Inspekulo                 string `json:"inspekulo"`
    VT                        string `json:"vt"`
    SondeMasuk                string `json:"sonde_masuk"`
    PosisiUterus              string `json:"posisi_uterus"`
    PemasanganAplikator       string `json:"pemasangan_aplikator"`
    Intrakaviter              string `json:"intrakaviter"`
    PasangTamponVagina        string `json:"pasang_tampon_vagina"`
    PasangKateterRectum       string `json:"pasang_kateter_rectum"`
    PasangMarkerRectum        string `json:"pasang_marker_rectum"`
    DilakukanFiksasiAplikator string `json:"dilakukan_fiksasi_aplikator"`
    SimulasiDenganCArm        string `json:"simulasi_dengan_c_arm"`
    PlanningTPS               string `json:"planning_tps"`
    DilakukanRadiasi           string `json:"dilakukan_radiasi"`
    GayaPadaTitikAcuan        string `json:"gaya_pada_titik_acuan"`
    HdrKe                     string `json:"hdr_ke"`
    LepasAplikator             string `json:"lepas_aplikator"`
    TindakanSelesai            string `json:"tindakan_selesai"`
    JumlahPerdarahan           string `json:"jumlah_perdarahan"`
    InstruksiPascaTindakan1    string `json:"instruksi_pasca_tindakan_1"`
    InstruksiPascaTindakan2    string `json:"instruksi_pasca_tindakan_2"`
    InstruksiPascaTindakan3    string `json:"instruksi_pasca_tindakan_3"`
}

type TindakanBrakhiterapiIntrakaviterUpdate struct {
    ID                        string `json:"id" binding:"required"`
    NoRm                      string `json:"no_rm"`
    NoRegistrasi              string `json:"no_registrasi"`
    NamaPasien                string `json:"nama_pasien"`
    TanggalLahir              string `json:"tanggal_lahir"`
    JenisKelamin              string `json:"jenis_kelamin"`
    KdJenisKelamin            int64  `json:"kd_jenis_kelamin"`
    Diagnosis                 string `json:"diagnosis"`
    TanggalPelaksanaan        string `json:"tanggal_pelaksanaan"`
    JenisBrakhterapi          string `json:"jenis_brakhterapi"`
    TindakanKe                string `json:"tindakan_ke"`
    DokterPelaksana           string `json:"dokter_pelaksana"`
    KdDokterPelaksana         int64  `json:"kd_dokter_pelaksana"`
    Asisten                   string `json:"asisten"`
    DokterAnestesi            string `json:"dokter_anestesi"`
    KdDokterAnestesi          int64  `json:"kd_dokter_anestesi"`
    FisikaMedis               string `json:"fisika_medis"`
    Radiografer               string `json:"radiografer"`
    Uraian1                   string `json:"uraian_1"`
    Uraian2                   string `json:"uraian_2"`
    Uraian3                   string `json:"uraian_3"`
    Uraian4                   string `json:"uraian_4"`
    Inspeksi                  string `json:"inspeksi"`
    Inspekulo                 string `json:"inspekulo"`
    VT                        string `json:"vt"`
    SondeMasuk                string `json:"sonde_masuk"`
    PosisiUterus              string `json:"posisi_uterus"`
    PemasanganAplikator       string `json:"pemasangan_aplikator"`
    Intrakaviter              string `json:"intrakaviter"`
    PasangTamponVagina        string `json:"pasang_tampon_vagina"`
    PasangKateterRectum       string `json:"pasang_kateter_rectum"`
    PasangMarkerRectum        string `json:"pasang_marker_rectum"`
    DilakukanFiksasiAplikator string `json:"dilakukan_fiksasi_aplikator"`
    SimulasiDenganCArm        string `json:"simulasi_dengan_c_arm"`
    PlanningTPS               string `json:"planning_tps"`
    DilakukanRadiasi          string `json:"dilakukan_radiasi"`
    GayaPadaTitikAcuan        string `json:"gaya_pada_titik_acuan"`
    HdrKe                     string `json:"hdr_ke"`
    LepasAplikator            string `json:"lepas_aplikator"`
    TindakanSelesai           string `json:"tindakan_selesai"`
    JumlahPerdarahan          string `json:"jumlah_perdarahan"`
    InstruksiPascaTindakan1   string `json:"instruksi_pasca_tindakan_1"`
    InstruksiPascaTindakan2   string `json:"instruksi_pasca_tindakan_2"`
    InstruksiPascaTindakan    string `json:"instruksi_pasca_tindakan_3"`
}
