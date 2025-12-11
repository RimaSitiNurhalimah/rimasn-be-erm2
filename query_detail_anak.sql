-- ============================================================================
-- QUERY DEBUGGING - Detail per no_registrasi unit layanan ANAK
-- ============================================================================
-- Query ini SAMA PERSIS dengan logika perhitungan di service
-- 
-- CARA PENGGUNAAN:
-- 1. GANTI semua parameter berikut sesuai bulan dan tahun yang ingin dicek:
--    - '%07-2025' -> GANTI dengan likeFilter (format: '%MM-YYYY', contoh: '%07-2025' untuk Juli 2025)
--    - '%06-2025' -> GANTI dengan likeFilterSebelumnya (bulan sebelumnya)
--    - '2025-07-01' -> GANTI dengan tanggal_awal_bulan (format: 'YYYY-MM-01')
--    - '2025-07-31' -> GANTI dengan tanggal_akhir_bulan (format: 'YYYY-MM-DD', sesuaikan dengan jumlah hari di bulan)
--
-- 2. Untuk Juli 2025, parameter yang digunakan di service:
--    - likeFilter = '%07-2025'
--    - tanggalAwalBulan = '2025-07-01'
--    - tanggalAkhirBulan = '2025-07-31'
--    - likeFilterSebelumnya = '%06-2025' (bulan sebelumnya)
--
-- 3. CATATAN PENTING:
--    - Format tanggal_registrasi di database: 'DD-MM-YYYY' (contoh: '15-07-2025')
--    - Format tanggal_pulang di database: 'YYYY-MM-DD' (contoh: '2025-07-20')
--    - Format likeFilter: '%MM-YYYY' (tanpa leading zero di depan tanggal, tapi dengan leading zero di bulan)
-- ============================================================================

SELECT 
    prj.no_registrasi,
    prj.jenis_kelamin,
    prj.tanggal_registrasi,
    prj.tanggal_pulang,
    prj.tanggal_meninggal,
    prj.unit_layanan,
    prj.kamar,
    prj.kelas,
    prj.kd_kamar,
    
    -- Lama dirawat (jumlah_lama_dirawat) - SAMA PERSIS dengan service
    CASE 
        WHEN prj.kd_kamar IS NOT NULL AND prj.kd_kamar not in (0,77,103,108,81,76,66,67)
             AND prj.tanggal_pulang IS NOT NULL AND prj.tanggal_pulang <> ''
        THEN GREATEST(0, 
            LEAST(
                TO_DATE(prj.tanggal_pulang, 'YYYY-MM-DD'),
                TO_DATE('2025-07-31', 'YYYY-MM-DD')  -- GANTI dengan tanggal_akhir_bulan
            ) - 
            GREATEST(
                TO_DATE(prj.tanggal_registrasi, 'DD-MM-YYYY'),
                TO_DATE('2025-07-01', 'YYYY-MM-DD')  -- GANTI dengan tanggal_awal_bulan
            ) + 1
        )
        ELSE 0
    END AS jumlah_lama_dirawat,
    
    -- Cara hitung lama dirawat
    CASE 
        WHEN prj.kd_kamar IS NOT NULL AND prj.kd_kamar not in (0,77,103,108,81,76,66,67)
             AND prj.tanggal_pulang IS NOT NULL AND prj.tanggal_pulang <> ''
        THEN 'Lama dirawat = LEAST(Tanggal Pulang/Akhir Bulan, Akhir Bulan) - GREATEST(Tanggal Registrasi, Awal Bulan) + 1 = ' ||
             'LEAST(' || TO_CHAR(TO_DATE(prj.tanggal_pulang, 'YYYY-MM-DD'), 'DD-MM-YYYY') || ', 31-07-2025) - ' ||
             'GREATEST(' || prj.tanggal_registrasi || ', 01-07-2025) + 1 = ' ||
             CAST(GREATEST(0, 
                LEAST(
                    TO_DATE(prj.tanggal_pulang, 'YYYY-MM-DD'),
                    TO_DATE('2025-07-31', 'YYYY-MM-DD')
                ) - 
                GREATEST(
                    TO_DATE(prj.tanggal_registrasi, 'DD-MM-YYYY'),
                    TO_DATE('2025-07-01', 'YYYY-MM-DD')
                ) + 1
             ) AS VARCHAR) || ' hari'
        ELSE CASE 
            WHEN prj.kd_kamar IS NULL OR prj.kd_kamar in (0,77,103,108,81,76,66,67)
            THEN 'kd_kamar tidak valid (0,77,103,108,81,76,66,67) - tidak dihitung'
            ELSE 'Belum pulang - tidak dihitung'
        END
    END AS cara_hitung_lama_dirawat,
    
    -- Hari Perawatan Kelas VVIP - SAMA PERSIS dengan service
    CASE 
        WHEN (upper(prj.kamar) like '%VVIP%')
        THEN GREATEST(0, 
            LEAST(
                COALESCE(TO_DATE(prj.tanggal_pulang, 'YYYY-MM-DD'), TO_DATE('2025-07-31', 'YYYY-MM-DD')),  -- GANTI dengan tanggal_akhir_bulan
                TO_DATE('2025-07-31', 'YYYY-MM-DD')  -- GANTI dengan tanggal_akhir_bulan
            ) - 
            GREATEST(
                TO_DATE(prj.tanggal_registrasi, 'DD-MM-YYYY'),
                TO_DATE('2025-07-01', 'YYYY-MM-DD')  -- GANTI dengan tanggal_awal_bulan
            ) + 1
        )
        ELSE 0
    END AS hari_perawatan_vvip,
    
    -- Hari Perawatan Kelas VIP - SAMA PERSIS dengan service
    CASE 
        WHEN (upper(prj.kamar) like 'VIP')
        THEN GREATEST(0, 
            LEAST(
                COALESCE(TO_DATE(prj.tanggal_pulang, 'YYYY-MM-DD'), TO_DATE('2025-07-31', 'YYYY-MM-DD')),  -- GANTI dengan tanggal_akhir_bulan
                TO_DATE('2025-07-31', 'YYYY-MM-DD')  -- GANTI dengan tanggal_akhir_bulan
            ) - 
            GREATEST(
                TO_DATE(prj.tanggal_registrasi, 'DD-MM-YYYY'),
                TO_DATE('2025-07-01', 'YYYY-MM-DD')  -- GANTI dengan tanggal_awal_bulan
            ) + 1
        )
        ELSE 0
    END AS hari_perawatan_vip,
    
    -- Hari Perawatan Kelas I - SAMA PERSIS dengan service
    CASE 
        WHEN (prj.kamar like 'I' or prj.kamar like 'kelas 1' or prj.kamar like 'bad 1')
        THEN GREATEST(0, 
            LEAST(
                COALESCE(TO_DATE(prj.tanggal_pulang, 'YYYY-MM-DD'), TO_DATE('2025-07-31', 'YYYY-MM-DD')),  -- GANTI dengan tanggal_akhir_bulan
                TO_DATE('2025-07-31', 'YYYY-MM-DD')  -- GANTI dengan tanggal_akhir_bulan
            ) - 
            GREATEST(
                TO_DATE(prj.tanggal_registrasi, 'DD-MM-YYYY'),
                TO_DATE('2025-07-01', 'YYYY-MM-DD')  -- GANTI dengan tanggal_awal_bulan
            ) + 1
        )
        ELSE 0
    END AS hari_perawatan_kelas_1,
    
    -- Hari Perawatan Kelas II - SAMA PERSIS dengan service
    CASE 
        WHEN (prj.kamar like 'II' or prj.kamar like 'kelas 2' or prj.kamar like 'II A')
        THEN GREATEST(0, 
            LEAST(
                COALESCE(TO_DATE(prj.tanggal_pulang, 'YYYY-MM-DD'), TO_DATE('2025-07-31', 'YYYY-MM-DD')),  -- GANTI dengan tanggal_akhir_bulan
                TO_DATE('2025-07-31', 'YYYY-MM-DD')  -- GANTI dengan tanggal_akhir_bulan
            ) - 
            GREATEST(
                TO_DATE(prj.tanggal_registrasi, 'DD-MM-YYYY'),
                TO_DATE('2025-07-01', 'YYYY-MM-DD')  -- GANTI dengan tanggal_awal_bulan
            ) + 1
        )
        ELSE 0
    END AS hari_perawatan_kelas_2,
    
    -- Hari Perawatan Kelas III - SAMA PERSIS dengan service
    CASE 
        WHEN (prj.kamar like 'III' or prj.kamar like 'Kelas 3')
        THEN GREATEST(0, 
            LEAST(
                COALESCE(TO_DATE(prj.tanggal_pulang, 'YYYY-MM-DD'), TO_DATE('2025-07-31', 'YYYY-MM-DD')),  -- GANTI dengan tanggal_akhir_bulan
                TO_DATE('2025-07-31', 'YYYY-MM-DD')  -- GANTI dengan tanggal_akhir_bulan
            ) - 
            GREATEST(
                TO_DATE(prj.tanggal_registrasi, 'DD-MM-YYYY'),
                TO_DATE('2025-07-01', 'YYYY-MM-DD')  -- GANTI dengan tanggal_awal_bulan
            ) + 1
        )
        ELSE 0
    END AS hari_perawatan_kelas_3,
    
    -- Hari Perawatan Kelas Khusus - SAMA PERSIS dengan service
    CASE 
        WHEN (prj.kamar like 'Khusus')
        THEN GREATEST(0, 
            LEAST(
                COALESCE(TO_DATE(prj.tanggal_pulang, 'YYYY-MM-DD'), TO_DATE('2025-07-31', 'YYYY-MM-DD')),  -- GANTI dengan tanggal_akhir_bulan
                TO_DATE('2025-07-31', 'YYYY-MM-DD')  -- GANTI dengan tanggal_akhir_bulan
            ) - 
            GREATEST(
                TO_DATE(prj.tanggal_registrasi, 'DD-MM-YYYY'),
                TO_DATE('2025-07-01', 'YYYY-MM-DD')  -- GANTI dengan tanggal_awal_bulan
            ) + 1
        )
        ELSE 0
    END AS hari_perawatan_kelas_khusus,
    
    -- Total Hari Perawatan - SAMA PERSIS dengan service (jumlah_hari_perawatan_total)
    CASE 
        WHEN prj.kd_kamar IS NOT NULL AND prj.kd_kamar NOT IN (0,77,103,108,81,76,66,67)
        THEN GREATEST(0, 
            LEAST(
                COALESCE(TO_DATE(prj.tanggal_pulang, 'YYYY-MM-DD'), TO_DATE('2025-07-31', 'YYYY-MM-DD')),  -- GANTI dengan tanggal_akhir_bulan
                TO_DATE('2025-07-31', 'YYYY-MM-DD')  -- GANTI dengan tanggal_akhir_bulan
            ) - 
            GREATEST(
                TO_DATE(prj.tanggal_registrasi, 'DD-MM-YYYY'),
                TO_DATE('2025-07-01', 'YYYY-MM-DD')  -- GANTI dengan tanggal_awal_bulan
            ) + 1
        )
        ELSE 0
    END AS total_hari_perawatan,
    
    -- Status masuk - SAMA PERSIS dengan service (likeFilter = '%07-2025', likeFilterSebelumnya = '%06-2025')
    CASE 
        WHEN prj.tanggal_registrasi LIKE '%07-2025' THEN 'Masuk Juli 2025 (bulan periode)'  -- GANTI dengan likeFilter
        WHEN prj.tanggal_registrasi LIKE '%06-2025' THEN 'Masuk Juni 2025 (sisa bulan sebelumnya, masih dirawat di Juli)'  -- GANTI dengan likeFilterSebelumnya
        ELSE 'Masuk bulan lain'
    END AS status_masuk,
    
    -- Status keluar
    CASE 
        WHEN prj.tanggal_meninggal IS NOT NULL AND prj.tanggal_meninggal <> ''
        THEN CASE 
            WHEN (TO_DATE(prj.tanggal_pulang, 'YYYY-MM-DD') - TO_DATE(prj.tanggal_registrasi, 'DD-MM-YYYY')) < 2
            THEN 'Mati < 48 jam (Lama dirawat: ' || 
                 CAST((TO_DATE(prj.tanggal_pulang, 'YYYY-MM-DD') - TO_DATE(prj.tanggal_registrasi, 'DD-MM-YYYY')) AS VARCHAR) || ' hari)'
            ELSE 'Mati >= 48 jam (Lama dirawat: ' || 
                 CAST((TO_DATE(prj.tanggal_pulang, 'YYYY-MM-DD') - TO_DATE(prj.tanggal_registrasi, 'DD-MM-YYYY')) AS VARCHAR) || ' hari)'
        END
        ELSE 'Hidup'
    END AS status_keluar,
    
    -- Status kd_kamar
    CASE 
        WHEN prj.kd_kamar IS NOT NULL AND prj.kd_kamar NOT IN (0,77,103,108,81,76,66,67)
        THEN 'Valid (kd_kamar: ' || CAST(prj.kd_kamar AS VARCHAR) || ')'
        ELSE 'Tidak Valid (kd_kamar: ' || COALESCE(CAST(prj.kd_kamar AS VARCHAR), 'NULL') || ' - tidak dihitung)'
    END AS status_kd_kamar

FROM erm.pasien_rawat_inap prj
WHERE prj.status_layanan <> 'batal'
  AND prj.status_kedatangan = true
  AND prj.unit_layanan = 'ANAK' 
  AND (
      -- Pasien yang registrasi di bulan periode - SAMA PERSIS dengan service
      prj.tanggal_registrasi LIKE '%07-2025'  -- GANTI dengan likeFilter (format: '%MM-YYYY')
      OR
      -- Pasien yang registrasi di bulan sebelumnya - SAMA PERSIS dengan service
      (prj.tanggal_registrasi LIKE '%06-2025'  -- GANTI dengan likeFilterSebelumnya (format: '%MM-YYYY')
       AND (
           -- Belum pulang sama sekali
           (prj.tanggal_pulang IS NULL OR prj.tanggal_pulang = '')
           OR
           -- Sudah pulang tapi di bulan periode - SAMA PERSIS dengan service
           (prj.tanggal_pulang IS NOT NULL 
            AND prj.tanggal_pulang <> ''
            AND TO_DATE(prj.tanggal_pulang, 'YYYY-MM-DD') >= TO_DATE('2025-07-01', 'YYYY-MM-DD')  -- GANTI dengan tanggal_awal_bulan
            AND TO_DATE(prj.tanggal_pulang, 'YYYY-MM-DD') <= TO_DATE('2025-07-31', 'YYYY-MM-DD'))  -- GANTI dengan tanggal_akhir_bulan
       ))
  )
ORDER BY prj.tanggal_registrasi, prj.no_registrasi;

-- Query untuk melihat summary/total (untuk validasi)
SELECT 
    COUNT(*) as total_pasien,
    SUM(
        CASE 
            WHEN prj.kd_kamar IS NOT NULL AND prj.kd_kamar not in (0,77,103,108,81,76,66,67)
                 AND prj.tanggal_pulang IS NOT NULL AND prj.tanggal_pulang <> ''
            THEN GREATEST(0, 
                LEAST(
                    TO_DATE(prj.tanggal_pulang, 'YYYY-MM-DD'),
                    TO_DATE('2025-07-31', 'YYYY-MM-DD')
                ) - 
                GREATEST(
                    TO_DATE(prj.tanggal_registrasi, 'DD-MM-YYYY'),
                    TO_DATE('2025-07-01', 'YYYY-MM-DD')
                ) + 1
            )
            ELSE 0
        END
    ) AS total_jumlah_lama_dirawat,
    SUM(
        CASE 
            WHEN (upper(prj.kamar) like '%VVIP%')
            THEN GREATEST(0, 
                LEAST(
                    COALESCE(TO_DATE(prj.tanggal_pulang, 'YYYY-MM-DD'), TO_DATE('2025-07-31', 'YYYY-MM-DD')),
                    TO_DATE('2025-07-31', 'YYYY-MM-DD')
                ) - 
                GREATEST(
                    TO_DATE(prj.tanggal_registrasi, 'DD-MM-YYYY'),
                    TO_DATE('2025-07-01', 'YYYY-MM-DD')
                ) + 1
            )
            ELSE 0
        END
    ) AS total_hari_perawatan_vvip,
    SUM(
        CASE 
            WHEN (upper(prj.kamar) like 'VIP')
            THEN GREATEST(0, 
                LEAST(
                    COALESCE(TO_DATE(prj.tanggal_pulang, 'YYYY-MM-DD'), TO_DATE('2025-07-31', 'YYYY-MM-DD')),
                    TO_DATE('2025-07-31', 'YYYY-MM-DD')
                ) - 
                GREATEST(
                    TO_DATE(prj.tanggal_registrasi, 'DD-MM-YYYY'),
                    TO_DATE('2025-07-01', 'YYYY-MM-DD')
                ) + 1
            )
            ELSE 0
        END
    ) AS total_hari_perawatan_vip,
    SUM(
        CASE 
            WHEN (prj.kamar like 'I' or prj.kamar like 'kelas 1' or prj.kamar like 'bad 1')
            THEN GREATEST(0, 
                LEAST(
                    COALESCE(TO_DATE(prj.tanggal_pulang, 'YYYY-MM-DD'), TO_DATE('2025-07-31', 'YYYY-MM-DD')),
                    TO_DATE('2025-07-31', 'YYYY-MM-DD')
                ) - 
                GREATEST(
                    TO_DATE(prj.tanggal_registrasi, 'DD-MM-YYYY'),
                    TO_DATE('2025-07-01', 'YYYY-MM-DD')
                ) + 1
            )
            ELSE 0
        END
    ) AS total_hari_perawatan_kelas_1,
    SUM(
        CASE 
            WHEN (prj.kamar like 'II' or prj.kamar like 'kelas 2' or prj.kamar like 'II A')
            THEN GREATEST(0, 
                LEAST(
                    COALESCE(TO_DATE(prj.tanggal_pulang, 'YYYY-MM-DD'), TO_DATE('2025-07-31', 'YYYY-MM-DD')),
                    TO_DATE('2025-07-31', 'YYYY-MM-DD')
                ) - 
                GREATEST(
                    TO_DATE(prj.tanggal_registrasi, 'DD-MM-YYYY'),
                    TO_DATE('2025-07-01', 'YYYY-MM-DD')
                ) + 1
            )
            ELSE 0
        END
    ) AS total_hari_perawatan_kelas_2,
    SUM(
        CASE 
            WHEN (prj.kamar like 'III' or prj.kamar like 'Kelas 3')
            THEN GREATEST(0, 
                LEAST(
                    COALESCE(TO_DATE(prj.tanggal_pulang, 'YYYY-MM-DD'), TO_DATE('2025-07-31', 'YYYY-MM-DD')),
                    TO_DATE('2025-07-31', 'YYYY-MM-DD')
                ) - 
                GREATEST(
                    TO_DATE(prj.tanggal_registrasi, 'DD-MM-YYYY'),
                    TO_DATE('2025-07-01', 'YYYY-MM-DD')
                ) + 1
            )
            ELSE 0
        END
    ) AS total_hari_perawatan_kelas_3,
    SUM(
        CASE 
            WHEN (prj.kamar like 'Khusus')
            THEN GREATEST(0, 
                LEAST(
                    COALESCE(TO_DATE(prj.tanggal_pulang, 'YYYY-MM-DD'), TO_DATE('2025-07-31', 'YYYY-MM-DD')),
                    TO_DATE('2025-07-31', 'YYYY-MM-DD')
                ) - 
                GREATEST(
                    TO_DATE(prj.tanggal_registrasi, 'DD-MM-YYYY'),
                    TO_DATE('2025-07-01', 'YYYY-MM-DD')
                ) + 1
            )
            ELSE 0
        END
    ) AS total_hari_perawatan_kelas_khusus,
    SUM(
        CASE 
            WHEN prj.kd_kamar IS NOT NULL AND prj.kd_kamar NOT IN (0,77,103,108,81,76,66,67)
            THEN GREATEST(0, 
                LEAST(
                    COALESCE(TO_DATE(prj.tanggal_pulang, 'YYYY-MM-DD'), TO_DATE('2025-07-31', 'YYYY-MM-DD')),
                    TO_DATE('2025-07-31', 'YYYY-MM-DD')
                ) - 
                GREATEST(
                    TO_DATE(prj.tanggal_registrasi, 'DD-MM-YYYY'),
                    TO_DATE('2025-07-01', 'YYYY-MM-DD')
                ) + 1
            )
            ELSE 0
        END
    ) AS total_hari_perawatan_total
FROM erm.pasien_rawat_inap prj
WHERE prj.status_layanan <> 'batal'
  AND prj.status_kedatangan = true
  AND prj.unit_layanan = 'ANAK' 
  AND (
      prj.tanggal_registrasi LIKE '%07-2025'  
      OR
      (prj.tanggal_registrasi LIKE '%06-2025'
       AND (
           (prj.tanggal_pulang IS NULL OR prj.tanggal_pulang = '')
           OR
           (prj.tanggal_pulang IS NOT NULL 
            AND prj.tanggal_pulang <> ''
            AND TO_DATE(prj.tanggal_pulang, 'YYYY-MM-DD') >= TO_DATE('2025-07-01', 'YYYY-MM-DD')
            AND TO_DATE(prj.tanggal_pulang, 'YYYY-MM-DD') <= TO_DATE('2025-07-31', 'YYYY-MM-DD'))
       ))
  );

