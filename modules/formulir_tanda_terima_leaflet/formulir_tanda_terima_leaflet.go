package formulirtandaterimaleaflet

import "time"

type FormulirTandaTerimaLeaflet struct {
    ID           string    `json:"id" gorm:"primaryKey;type:varchar(50)"`
    NoRM         string    `json:"no_rm" gorm:"type:varchar(20)"`
    NoRegistrasi string    `json:"no_registrasi" gorm:"type:varchar(20)"`
    Nama         string    `json:"nama" gorm:"type:varchar(200)"`
    Petugas      string    `json:"petugas" gorm:"type:varchar(200)"`
    YangMenerima string    `json:"yang_menerima" gorm:"type:text"`
    TglMenerima  string    `json:"tgl_menerima" gorm:"type:varchar(100)"`
    CreatedAt    time.Time `json:"created_at" gorm:"autoCreateTime"`
    UpdatedAt    time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

type FormulirTandaTerimaLeafletCreate struct {
    NoRM         string    `json:"no_rm"` 
    NoRegistrasi string    `json:"no_registrasi"`
    Nama         string    `json:"nama"` 
    Petugas      string    `json:"petugas"` 
    YangMenerima string    `json:"yang_menerima"`
    TglMenerima  string    `json:"tgl_menerima"` 
}

type FormulirTandaTerimaLeafletUpdate struct {
    ID           string    `gorm:"primaryKey"`
    NoRM         string    `json:"no_rm"` 
    NoRegistrasi string    `json:"no_registrasi"`
    Nama         string    `json:"nama"` 
    Petugas      string    `json:"petugas"` 
    YangMenerima string    `json:"yang_menerima"`
    TglMenerima  string    `json:"tgl_menerima"`
}