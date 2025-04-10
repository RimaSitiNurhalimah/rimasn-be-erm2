package berkasdigital

import "time"

type BerkasDigital struct {
	ID         string       `json:"id"`
	Judul      string    `json:"judul"`
	Keterangan string    `json:"keterangan"`
	File       string    `json:"file"`
	UrlFile    string    `json:"url_file"`
	NoRm       string    `json:"no_rm"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type BerkasDigitalCreate struct {
	Judul      string `json:"judul"`
	Keterangan string `json:"keterangan"`
	NoRm       string `json:"no_rm"`
}

type BerkasDigitalUpdate struct {
	ID         string    `json:"id"`
	Judul      string `json:"judul"`
	Keterangan string `json:"keterangan"`
}
