package supabase

type Product struct {
	ID         string  `json:"id"`
	Nama       string  `json:"nama"`
	Kategori   string  `json:"kategori"`
	Merek      string  `json:"merek"`
	Tipe       string  `json:"tipe"`
	HargaModal int64   `json:"harga_modal"`
	HargaTukar int64   `json:"harga_tukar"`
	HargaJual  int64   `json:"harga_jual"`
	Stok       int     `json:"stok"`
	Garansi    *string `json:"garansi"`
	Gambar     *string `json:"gambar"`
	Kondisi    string  `json:"kondisi"`
	CreatedAt  string  `json:"created_at"`
	UpdatedAt  string  `json:"updated_at"`
}

type Specification struct {
	ID           int64    `json:"id"`
	ProductID    string   `json:"product_id"`
	Kapasitas    string   `json:"kapasitas"`
	Voltase      string   `json:"voltase"`
	Panjang      *int     `json:"panjang"`
	Lebar        *int     `json:"lebar"`
	Tinggi       *int     `json:"tinggi"`
	SatuanUkuran string   `json:"satuan_ukuran"`
	Berat        *float64 `json:"berat"`
	Polaritas    *string  `json:"polaritas"`
}

type Application struct {
	ID        int64  `json:"id"`
	ProductID string `json:"product_id"`
	NamaMobil string `json:"nama_mobil"`
}

type ProductDetail struct {
	Product
	Specifications []Specification `json:"specifications,omitempty"`
	Applications   []Application   `json:"applications,omitempty"`
}
