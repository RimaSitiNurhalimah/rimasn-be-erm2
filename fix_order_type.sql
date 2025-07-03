-- Query untuk memperbaiki data tipe order yang kosong
-- Menggunakan data dari farmasi yang sudah memiliki tipe order

-- 1. Query untuk melihat data yang perlu diperbaiki (preview)
SELECT 
    oo.id_billing,
    oo.nomor_resep,
    oo.no_registrasi,
    oo.tipe_order as tipe_order_sekarang,
    f.tipe_order as tipe_order_farmasi
FROM order_obat oo
LEFT JOIN farmasi f ON oo.nomor_resep = f.nomor_resep 
    AND oo.no_registrasi = f.no_registrasi
WHERE (oo.tipe_order IS NULL OR oo.tipe_order = '') 
    AND f.tipe_order IS NOT NULL 
    AND f.tipe_order != '';

-- 2. Query untuk update data tipe order yang kosong
UPDATE order_obat 
SET tipe_order = f.tipe_order,
    updated_at = CURRENT_TIMESTAMP
FROM farmasi f
WHERE order_obat.nomor_resep = f.nomor_resep 
    AND order_obat.no_registrasi = f.no_registrasi
    AND (order_obat.tipe_order IS NULL OR order_obat.tipe_order = '')
    AND f.tipe_order IS NOT NULL 
    AND f.tipe_order != '';

-- 3. Query untuk verifikasi hasil update
SELECT 
    id_billing,
    nomor_resep,
    no_registrasi,
    tipe_order,
    updated_at
FROM order_obat 
WHERE updated_at >= CURRENT_DATE
ORDER BY updated_at DESC;

-- 4. Query alternatif jika tabel farmasi memiliki nama yang berbeda
-- Ganti 'farmasi' dengan nama tabel yang sesuai di database Anda

-- Contoh jika tabel farmasi bernama 'order_obat_farmasi':
/*
UPDATE order_obat 
SET tipe_order = f.tipe_order,
    updated_at = CURRENT_TIMESTAMP
FROM order_obat_farmasi f
WHERE order_obat.nomor_resep = f.nomor_resep 
    AND order_obat.no_registrasi = f.no_registrasi
    AND (order_obat.tipe_order IS NULL OR order_obat.tipe_order = '')
    AND f.tipe_order IS NOT NULL 
    AND f.tipe_order != '';
*/

-- 5. Query untuk backup data sebelum update (opsional)
-- Buat backup dari data yang akan diupdate
CREATE TABLE order_obat_backup_YYYYMMDD AS
SELECT * FROM order_obat 
WHERE tipe_order IS NULL OR tipe_order = '';

-- 6. Query untuk rollback jika diperlukan
/*
UPDATE order_obat 
SET tipe_order = backup.tipe_order,
    updated_at = backup.updated_at
FROM order_obat_backup_YYYYMMDD backup
WHERE order_obat.id_billing = backup.id_billing 
    AND order_obat.no_registrasi = backup.no_registrasi;
*/ 