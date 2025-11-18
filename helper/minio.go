package helper

import (
	"context"
	"fmt"
	"io"
	"log"
	"mime/multipart"

	// "path/filepath"
	"time"

	// "github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

const (
	TRIASE                 = "triase"
	KEPALA_DAN_LEHER       = "kepala-dan-leher"
	THORAX                 = "thorax"
	ABDOMEN                = "abdomen"
	REFLEKS_KIRI           = "refleks-kiri"
	REFLEKS_KANAN          = "refleks-kanan"
	GENITALIST             = "genitalist"
	EKSTREMITAS            = "ekstremitas"
	ANATOMI_TUBUH          = "anatomi-tubuh"
	KEPALA_DAN_LEHER_BEDAH = "kepala-dan-leher-bedah"
	THORAX_BEDAH           = "thorax-bedah"
	ABDOMEN_BEDAH          = "abdomen-bedah"
	EKSTREMITAS_BEDAH      = "ekstremitas-bedah"
	GENITALIST_BEDAH       = "genitalist-bedah"
	REFLEKS_KANAN_BEDAH    = "refleks-kanan-bedah"
	REFLEKS_KIRI_BEDAH     = "refleks-kiri-bedah"
	FOTO_KEPALA            = "foto-kepala"
	FOTO_BADAN             = "foto-badan"
	BERKAS_DIGITAL         = "berkas-digital"
	TRAUMA                 = "trauma"
)

func UploadToMinio(file *multipart.FileHeader, jenis string) (string, error) {
	envConfig, err := LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config from file:", err)
	}

	apiBaseUrl := envConfig.SimrsBaseUrl
	schema := "erm"
	tipeBaseUrl := "be-erm2"

	configEnv, err := LoadConfigFromAPI(apiBaseUrl, schema, tipeBaseUrl, envConfig.Apig, envConfig.Token)
	if err != nil {
		log.Printf("Gagal memuat konfigurasi dari API: %v", err)
		// Fallback ke config dari file jika API gagal
		configEnv = envConfig
	} else {
		log.Println("Berhasil memuat konfigurasi dari API")
	}

	minioClient, err := minio.New(configEnv.MinioEndpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(configEnv.MinioAccessKey, configEnv.MinioSecretKey, ""),
		Secure: configEnv.MinioUseSSL,
	})
	if err != nil {
		return "", err
	}

	src, err := file.Open()
	if err != nil {
		return "", err
	}
	defer src.Close()

	filename := file.Filename
	objectName := fmt.Sprintf("%s/foto/%s", jenis, filename)

	var bucketName string
	switch jenis {
	case TRIASE:
		bucketName = envConfig.MinioBucketNameTriase
	case KEPALA_DAN_LEHER:
		bucketName = envConfig.MinioBucketNameKepalaDanLeher
	case THORAX:
		bucketName = envConfig.MinioBucketNameThorax
	case ABDOMEN:
		bucketName = envConfig.MinioBucketNameAbdomen
	case REFLEKS_KIRI:
		bucketName = envConfig.MinioBucketNameRefleksKiri
	case REFLEKS_KANAN:
		bucketName = envConfig.MinioBucketNameRefleksKanan
	case GENITALIST:
		bucketName = envConfig.MinioBucketNameGenitalist
	case EKSTREMITAS:
		bucketName = envConfig.MinioBucketNameExtremitas
	case ANATOMI_TUBUH:
		bucketName = envConfig.MinioBucketNameAnatomiTubuh
	case KEPALA_DAN_LEHER_BEDAH:
		bucketName = envConfig.MinioBucketNameKepalaDanLeherBedah
	case THORAX_BEDAH:
		bucketName = envConfig.MinioBucketNameThoraxBedah
	case ABDOMEN_BEDAH:
		bucketName = envConfig.MinioBucketNameAbdomenBedah
	case EKSTREMITAS_BEDAH:
		bucketName = envConfig.MinioBucketNameExtremitasBedah
	case GENITALIST_BEDAH:
		bucketName = envConfig.MinioBucketNameGenitalistBedah
	case REFLEKS_KANAN_BEDAH:
		bucketName = envConfig.MinioBucketNameRefleksKananBedah
	case REFLEKS_KIRI_BEDAH:
		bucketName = envConfig.MinioBucketNameRefleksKiriBedah
	case FOTO_KEPALA:
		bucketName = envConfig.MinioBucketNameFotoKepala
	case FOTO_BADAN:
		bucketName = envConfig.MinioBucketNameFotoBadan
	case BERKAS_DIGITAL:
		bucketName = envConfig.MinioBucketNameBerkasDigital
	case TRAUMA:
		bucketName = envConfig.MinioBucketNameTrauma
	default:
		return "", fmt.Errorf("jenis tidak valid: %s", jenis)
	}

	_, err = minioClient.PutObject(
		context.Background(),
		bucketName,
		objectName,
		src,
		file.Size,
		minio.PutObjectOptions{ContentType: file.Header.Get("Content-Type")},
	)
	if err != nil {
		return "", err
	}

	return filename, nil
}

func DeleteFromMinio(filename string, jenis string) error {
	envConfig, err := LoadConfig(".")
	if err != nil {
		return err
	}

	apiBaseUrl := envConfig.SimrsBaseUrl
	schema := "erm"
	tipeBaseUrl := "be-erm2"

	configEnv, err := LoadConfigFromAPI(apiBaseUrl, schema, tipeBaseUrl, envConfig.Apig, envConfig.Token)
	if err != nil {
		log.Printf("Gagal memuat konfigurasi dari API: %v", err)
		// Fallback ke config dari file jika API gagal
		configEnv = envConfig
	} else {
		log.Println("Berhasil memuat konfigurasi dari API")
	}

	minioClient, err := minio.New(configEnv.MinioEndpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(configEnv.MinioAccessKey, configEnv.MinioSecretKey, ""),
		Secure: configEnv.MinioUseSSL,
	})
	if err != nil {
		return err
	}

	var bucketName string
	switch jenis {
	case TRIASE:
		bucketName = envConfig.MinioBucketNameTriase
	case KEPALA_DAN_LEHER:
		bucketName = envConfig.MinioBucketNameKepalaDanLeher
	case THORAX:
		bucketName = envConfig.MinioBucketNameThorax
	case ABDOMEN:
		bucketName = envConfig.MinioBucketNameAbdomen
	case REFLEKS_KIRI:
		bucketName = envConfig.MinioBucketNameRefleksKiri
	case REFLEKS_KANAN:
		bucketName = envConfig.MinioBucketNameRefleksKanan
	case GENITALIST:
		bucketName = envConfig.MinioBucketNameGenitalist
	case EKSTREMITAS:
		bucketName = envConfig.MinioBucketNameExtremitas
	case ANATOMI_TUBUH:
		bucketName = envConfig.MinioBucketNameAnatomiTubuh
	case KEPALA_DAN_LEHER_BEDAH:
		bucketName = envConfig.MinioBucketNameKepalaDanLeherBedah
	case THORAX_BEDAH:
		bucketName = envConfig.MinioBucketNameThoraxBedah
	case ABDOMEN_BEDAH:
		bucketName = envConfig.MinioBucketNameAbdomenBedah
	case EKSTREMITAS_BEDAH:
		bucketName = envConfig.MinioBucketNameExtremitasBedah
	case GENITALIST_BEDAH:
		bucketName = envConfig.MinioBucketNameGenitalistBedah
	case REFLEKS_KANAN_BEDAH:
		bucketName = envConfig.MinioBucketNameRefleksKananBedah
	case REFLEKS_KIRI_BEDAH:
		bucketName = envConfig.MinioBucketNameRefleksKiriBedah
	case FOTO_KEPALA:
		bucketName = envConfig.MinioBucketNameFotoKepala
	case FOTO_BADAN:
		bucketName = envConfig.MinioBucketNameFotoBadan
	case BERKAS_DIGITAL:
		bucketName = envConfig.MinioBucketNameBerkasDigital
	case TRAUMA:
		bucketName = envConfig.MinioBucketNameTrauma
	default:
		return fmt.Errorf("jenis  tidak valid: %s", jenis)
	}

	objectName := fmt.Sprintf("%s/foto/%s", jenis, filename)

	log.Printf("Deleting object: %s from bucket: %s", objectName, bucketName)

	err = minioClient.RemoveObject(context.Background(),
		bucketName,
		objectName,
		minio.RemoveObjectOptions{},
	)

	if err != nil {
		log.Printf("Error deleting object: %v", err)
		return err
	}

	return nil
}

func GetFileFromMinio(filename string, jenis string) (io.Reader, error) {
	config, err := LoadConfig(".")
	if err != nil {
		return nil, err
	}

	apiBaseUrl := config.SimrsBaseUrl
	schema := "erm"
	tipeBaseUrl := "be-erm2"

	configEnv, err := LoadConfigFromAPI(apiBaseUrl, schema, tipeBaseUrl, config.Apig, config.Token)
	if err != nil {
		log.Printf("Gagal memuat konfigurasi dari API: %v", err)
		// Fallback ke config dari file jika API gagal
		configEnv = config
	} else {
		log.Println("Berhasil memuat konfigurasi dari API")
	}

	minioClient, err := minio.New(configEnv.MinioEndpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(configEnv.MinioAccessKey, configEnv.MinioSecretKey, ""),
		Secure: configEnv.MinioUseSSL,
	})
	if err != nil {
		return nil, err
	}

	// Tentukan bucket berdasarkan jenis dokter
	var bucketName string
	switch jenis {
	case TRIASE:
		bucketName = config.MinioBucketNameTriase
	case KEPALA_DAN_LEHER:
		bucketName = config.MinioBucketNameKepalaDanLeher
	case THORAX:
		bucketName = config.MinioBucketNameThorax
	case ABDOMEN:
		bucketName = config.MinioBucketNameAbdomen
	case REFLEKS_KIRI:
		bucketName = config.MinioBucketNameRefleksKiri
	case REFLEKS_KANAN:
		bucketName = config.MinioBucketNameRefleksKanan
	case GENITALIST:
		bucketName = config.MinioBucketNameGenitalist
	case EKSTREMITAS:
		bucketName = config.MinioBucketNameExtremitas
	case ANATOMI_TUBUH:
		bucketName = config.MinioBucketNameAnatomiTubuh
	case KEPALA_DAN_LEHER_BEDAH:
		bucketName = config.MinioBucketNameKepalaDanLeherBedah
	case THORAX_BEDAH:
		bucketName = config.MinioBucketNameThoraxBedah
	case ABDOMEN_BEDAH:
		bucketName = config.MinioBucketNameAbdomenBedah
	case EKSTREMITAS_BEDAH:
		bucketName = config.MinioBucketNameExtremitasBedah
	case GENITALIST_BEDAH:
		bucketName = config.MinioBucketNameGenitalistBedah
	case REFLEKS_KANAN_BEDAH:
		bucketName = config.MinioBucketNameRefleksKananBedah
	case REFLEKS_KIRI_BEDAH:
		bucketName = config.MinioBucketNameRefleksKiriBedah
	case FOTO_KEPALA:
		bucketName = config.MinioBucketNameFotoKepala
	case FOTO_BADAN:
		bucketName = config.MinioBucketNameFotoBadan
	case BERKAS_DIGITAL:
		bucketName = config.MinioBucketNameBerkasDigital
	case TRAUMA:
		bucketName = config.MinioBucketNameTrauma
	default:
		return nil, fmt.Errorf("jenis  tidak valid: %s", jenis)
	}

	objectName := fmt.Sprintf("%s/foto/%s", jenis, filename)

	obj, err := minioClient.GetObject(context.Background(),
		bucketName,
		objectName,
		minio.GetObjectOptions{},
	)
	if err != nil {
		return nil, err
	}

	return obj, nil
}

func GetMinioURL(filename string, jenis string) (string, error) {
	config, err := LoadConfig(".")
	if err != nil {
		log.Printf("Error loading config: %v", err)
		return "", err
	}

	apiBaseUrl := config.SimrsBaseUrl
	schema := "erm"
	tipeBaseUrl := "be-erm2"

	configEnv, err := LoadConfigFromAPI(apiBaseUrl, schema, tipeBaseUrl, config.Apig, config.Token)
	if err != nil {
		log.Printf("Gagal memuat konfigurasi dari API: %v", err)
		// Fallback ke config dari file jika API gagal
		configEnv = config
	} else {
		log.Println("Berhasil memuat konfigurasi dari API")
	}

	minioClient, err := minio.New(configEnv.MinioEndpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(config.MinioAccessKey, config.MinioSecretKey, ""),
		Secure: config.MinioUseSSL,
	})
	if err != nil {
		log.Printf("Error initializing Minio client: %v", err)
		return "", err
	}

	var bucketName string
	switch jenis {
	case TRIASE:
		bucketName = config.MinioBucketNameTriase
	case KEPALA_DAN_LEHER:
		bucketName = config.MinioBucketNameKepalaDanLeher
	case THORAX:
		bucketName = config.MinioBucketNameThorax
	case ABDOMEN:
		bucketName = config.MinioBucketNameAbdomen
	case REFLEKS_KIRI:
		bucketName = config.MinioBucketNameRefleksKiri
	case REFLEKS_KANAN:
		bucketName = config.MinioBucketNameRefleksKanan
	case GENITALIST:
		bucketName = config.MinioBucketNameGenitalist
	case EKSTREMITAS:
		bucketName = config.MinioBucketNameExtremitas
	case ANATOMI_TUBUH:
		bucketName = config.MinioBucketNameAnatomiTubuh
	case KEPALA_DAN_LEHER_BEDAH:
		bucketName = config.MinioBucketNameKepalaDanLeherBedah
	case THORAX_BEDAH:
		bucketName = config.MinioBucketNameThoraxBedah
	case ABDOMEN_BEDAH:
		bucketName = config.MinioBucketNameAbdomenBedah
	case EKSTREMITAS_BEDAH:
		bucketName = config.MinioBucketNameExtremitasBedah
	case GENITALIST_BEDAH:
		bucketName = config.MinioBucketNameGenitalistBedah
	case REFLEKS_KANAN_BEDAH:
		bucketName = config.MinioBucketNameRefleksKananBedah
	case REFLEKS_KIRI_BEDAH:
		bucketName = config.MinioBucketNameRefleksKiriBedah
	case FOTO_KEPALA:
		bucketName = config.MinioBucketNameFotoKepala
	case FOTO_BADAN:
		bucketName = config.MinioBucketNameFotoBadan
	case BERKAS_DIGITAL:
		bucketName = config.MinioBucketNameBerkasDigital
	case TRAUMA:
		bucketName = config.MinioBucketNameTrauma
	default:
		return "", fmt.Errorf("jenis tidak valid: %s", jenis)
	}

	objectName := fmt.Sprintf("%s/foto/%s", jenis, filename)
	log.Printf("Getting URL for object: %s in bucket: %s", objectName, bucketName)

	presignedURL, err := minioClient.PresignedGetObject(context.Background(),
		bucketName,
		objectName,
		time.Hour*24*7,
		nil,
	)
	if err != nil {
		log.Printf("Error generating presigned URL: %v", err)
		return "", err
	}

	relativeURL := fmt.Sprintf("/%s/%s/foto/%s", jenis, jenis, filename) + "?" + presignedURL.Query().Encode() // Menghasilkan URL lengkap tanpa domain
	log.Printf("Generated URL: %s", relativeURL)
	return relativeURL, nil
}

func UploadToMinioTriase(file *multipart.FileHeader, jenis string, envConfig *Config) (string, error) {
	minioClient, err := minio.New(envConfig.MinioEndpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(envConfig.MinioAccessKey, envConfig.MinioSecretKey, ""),
		Secure: envConfig.MinioUseSSL,
	})
	if err != nil {
		return "", err
	}

	src, err := file.Open()
	if err != nil {
		return "", err
	}
	defer src.Close()

	filename := file.Filename
	objectName := fmt.Sprintf("%s/foto/%s", jenis, filename)

	var bucketName string
	switch jenis {
	case TRIASE:
		bucketName = envConfig.MinioBucketNameTriase
	case KEPALA_DAN_LEHER:
		bucketName = envConfig.MinioBucketNameKepalaDanLeher
	case THORAX:
		bucketName = envConfig.MinioBucketNameThorax
	case ABDOMEN:
		bucketName = envConfig.MinioBucketNameAbdomen
	case REFLEKS_KIRI:
		bucketName = envConfig.MinioBucketNameRefleksKiri
	case REFLEKS_KANAN:
		bucketName = envConfig.MinioBucketNameRefleksKanan
	case GENITALIST:
		bucketName = envConfig.MinioBucketNameGenitalist
	case EKSTREMITAS:
		bucketName = envConfig.MinioBucketNameExtremitas
	case ANATOMI_TUBUH:
		bucketName = envConfig.MinioBucketNameAnatomiTubuh
	case KEPALA_DAN_LEHER_BEDAH:
		bucketName = envConfig.MinioBucketNameKepalaDanLeherBedah
	case THORAX_BEDAH:
		bucketName = envConfig.MinioBucketNameThoraxBedah
	case ABDOMEN_BEDAH:
		bucketName = envConfig.MinioBucketNameAbdomenBedah
	case EKSTREMITAS_BEDAH:
		bucketName = envConfig.MinioBucketNameExtremitasBedah
	case GENITALIST_BEDAH:
		bucketName = envConfig.MinioBucketNameGenitalistBedah
	case REFLEKS_KANAN_BEDAH:
		bucketName = envConfig.MinioBucketNameRefleksKananBedah
	case REFLEKS_KIRI_BEDAH:
		bucketName = envConfig.MinioBucketNameRefleksKiriBedah
	case FOTO_KEPALA:
		bucketName = envConfig.MinioBucketNameFotoKepala
	case FOTO_BADAN:
		bucketName = envConfig.MinioBucketNameFotoBadan
	case BERKAS_DIGITAL:
		bucketName = envConfig.MinioBucketNameBerkasDigital
	case TRAUMA:
		bucketName = envConfig.MinioBucketNameTrauma
	default:
		return "", fmt.Errorf("jenis tidak valid: %s", jenis)
	}

	_, err = minioClient.PutObject(
		context.Background(),
		bucketName,
		objectName,
		src,
		file.Size,
		minio.PutObjectOptions{ContentType: file.Header.Get("Content-Type")},
	)
	if err != nil {
		return "", err
	}

	return filename, nil
}

func DeleteFromMinioTriase(filename string, jenis string, envConfig *Config) error {
	minioClient, err := minio.New(envConfig.MinioEndpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(envConfig.MinioAccessKey, envConfig.MinioSecretKey, ""),
		Secure: envConfig.MinioUseSSL,
	})
	if err != nil {
		return err
	}

	var bucketName string
	switch jenis {
	case TRIASE:
		bucketName = envConfig.MinioBucketNameTriase
	case KEPALA_DAN_LEHER:
		bucketName = envConfig.MinioBucketNameKepalaDanLeher
	case THORAX:
		bucketName = envConfig.MinioBucketNameThorax
	case ABDOMEN:
		bucketName = envConfig.MinioBucketNameAbdomen
	case REFLEKS_KIRI:
		bucketName = envConfig.MinioBucketNameRefleksKiri
	case REFLEKS_KANAN:
		bucketName = envConfig.MinioBucketNameRefleksKanan
	case GENITALIST:
		bucketName = envConfig.MinioBucketNameGenitalist
	case EKSTREMITAS:
		bucketName = envConfig.MinioBucketNameExtremitas
	case ANATOMI_TUBUH:
		bucketName = envConfig.MinioBucketNameAnatomiTubuh
	case KEPALA_DAN_LEHER_BEDAH:
		bucketName = envConfig.MinioBucketNameKepalaDanLeherBedah
	case THORAX_BEDAH:
		bucketName = envConfig.MinioBucketNameThoraxBedah
	case ABDOMEN_BEDAH:
		bucketName = envConfig.MinioBucketNameAbdomenBedah
	case EKSTREMITAS_BEDAH:
		bucketName = envConfig.MinioBucketNameExtremitasBedah
	case GENITALIST_BEDAH:
		bucketName = envConfig.MinioBucketNameGenitalistBedah
	case REFLEKS_KANAN_BEDAH:
		bucketName = envConfig.MinioBucketNameRefleksKananBedah
	case REFLEKS_KIRI_BEDAH:
		bucketName = envConfig.MinioBucketNameRefleksKiriBedah
	case FOTO_KEPALA:
		bucketName = envConfig.MinioBucketNameFotoKepala
	case FOTO_BADAN:
		bucketName = envConfig.MinioBucketNameFotoBadan
	case BERKAS_DIGITAL:
		bucketName = envConfig.MinioBucketNameBerkasDigital
	case TRAUMA:	
		bucketName = envConfig.MinioBucketNameTrauma
	default:
		return fmt.Errorf("jenis  tidak valid: %s", jenis)
	}

	objectName := fmt.Sprintf("%s/foto/%s", jenis, filename)

	log.Printf("Deleting object: %s from bucket: %s", objectName, bucketName)

	err = minioClient.RemoveObject(context.Background(),
		bucketName,
		objectName,
		minio.RemoveObjectOptions{},
	)

	if err != nil {
		log.Printf("Error deleting object: %v", err)
		return err
	}

	return nil
}

func GetFileFromMinioTriase(filename string, jenis string, config *Config) (io.Reader, error) {
	minioClient, err := minio.New(config.MinioEndpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(config.MinioAccessKey, config.MinioSecretKey, ""),
		Secure: config.MinioUseSSL,
	})
	if err != nil {
		return nil, err
	}

	// Tentukan bucket berdasarkan jenis dokter
	var bucketName string
	switch jenis {
	case TRIASE:
		bucketName = config.MinioBucketNameTriase
	case KEPALA_DAN_LEHER:
		bucketName = config.MinioBucketNameKepalaDanLeher
	case THORAX:
		bucketName = config.MinioBucketNameThorax
	case ABDOMEN:
		bucketName = config.MinioBucketNameAbdomen
	case REFLEKS_KIRI:
		bucketName = config.MinioBucketNameRefleksKiri
	case REFLEKS_KANAN:
		bucketName = config.MinioBucketNameRefleksKanan
	case GENITALIST:
		bucketName = config.MinioBucketNameGenitalist
	case EKSTREMITAS:
		bucketName = config.MinioBucketNameExtremitas
	case ANATOMI_TUBUH:
		bucketName = config.MinioBucketNameAnatomiTubuh
	case KEPALA_DAN_LEHER_BEDAH:
		bucketName = config.MinioBucketNameKepalaDanLeherBedah
	case THORAX_BEDAH:
		bucketName = config.MinioBucketNameThoraxBedah
	case ABDOMEN_BEDAH:
		bucketName = config.MinioBucketNameAbdomenBedah
	case EKSTREMITAS_BEDAH:
		bucketName = config.MinioBucketNameExtremitasBedah
	case GENITALIST_BEDAH:
		bucketName = config.MinioBucketNameGenitalistBedah
	case REFLEKS_KANAN_BEDAH:
		bucketName = config.MinioBucketNameRefleksKananBedah
	case REFLEKS_KIRI_BEDAH:
		bucketName = config.MinioBucketNameRefleksKiriBedah
	case FOTO_KEPALA:
		bucketName = config.MinioBucketNameFotoKepala
	case FOTO_BADAN:
		bucketName = config.MinioBucketNameFotoBadan
	case BERKAS_DIGITAL:
		bucketName = config.MinioBucketNameBerkasDigital
	case TRAUMA:
		bucketName = config.MinioBucketNameTrauma
	default:
		return nil, fmt.Errorf("jenis  tidak valid: %s", jenis)
	}

	objectName := fmt.Sprintf("%s/foto/%s", jenis, filename)

	obj, err := minioClient.GetObject(context.Background(),
		bucketName,
		objectName,
		minio.GetObjectOptions{},
	)
	if err != nil {
		return nil, err
	}

	return obj, nil
}

func GetMinioURLTriase(filename string, jenis string, config *Config) (string, error) {
	minioClient, err := minio.New(config.MinioEndpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(config.MinioAccessKey, config.MinioSecretKey, ""),
		Secure: config.MinioUseSSL,
	})
	if err != nil {
		log.Printf("Error initializing Minio client: %v", err)
		return "", err
	}

	var bucketName string
	switch jenis {
	case TRIASE:
		bucketName = config.MinioBucketNameTriase
	case KEPALA_DAN_LEHER:
		bucketName = config.MinioBucketNameKepalaDanLeher
	case THORAX:
		bucketName = config.MinioBucketNameThorax
	case ABDOMEN:
		bucketName = config.MinioBucketNameAbdomen
	case REFLEKS_KIRI:
		bucketName = config.MinioBucketNameRefleksKiri
	case REFLEKS_KANAN:
		bucketName = config.MinioBucketNameRefleksKanan
	case GENITALIST:
		bucketName = config.MinioBucketNameGenitalist
	case EKSTREMITAS:
		bucketName = config.MinioBucketNameExtremitas
	case ANATOMI_TUBUH:
		bucketName = config.MinioBucketNameAnatomiTubuh
	case KEPALA_DAN_LEHER_BEDAH:
		bucketName = config.MinioBucketNameKepalaDanLeherBedah
	case THORAX_BEDAH:
		bucketName = config.MinioBucketNameThoraxBedah
	case ABDOMEN_BEDAH:
		bucketName = config.MinioBucketNameAbdomenBedah
	case EKSTREMITAS_BEDAH:
		bucketName = config.MinioBucketNameExtremitasBedah
	case GENITALIST_BEDAH:
		bucketName = config.MinioBucketNameGenitalistBedah
	case REFLEKS_KANAN_BEDAH:
		bucketName = config.MinioBucketNameRefleksKananBedah
	case REFLEKS_KIRI_BEDAH:
		bucketName = config.MinioBucketNameRefleksKiriBedah
	case FOTO_KEPALA:
		bucketName = config.MinioBucketNameFotoKepala
	case FOTO_BADAN:
		bucketName = config.MinioBucketNameFotoBadan
	case BERKAS_DIGITAL:
		bucketName = config.MinioBucketNameBerkasDigital
	case TRAUMA:
		bucketName = config.MinioBucketNameTrauma
	default:
		return "", fmt.Errorf("jenis tidak valid: %s", jenis)
	}

	objectName := fmt.Sprintf("%s/foto/%s", jenis, filename)
	log.Printf("Getting URL for object: %s in bucket: %s", objectName, bucketName)

	presignedURL, err := minioClient.PresignedGetObject(context.Background(),
		bucketName,
		objectName,
		time.Hour*24*7,
		nil,
	)
	if err != nil {
		log.Printf("Error generating presigned URL: %v", err)
		return "", err
	}

	relativeURL := fmt.Sprintf("/%s/%s/foto/%s", jenis, jenis, filename) + "?" + presignedURL.Query().Encode() // Menghasilkan URL lengkap tanpa domain
	log.Printf("Generated URL: %s", relativeURL)
	return relativeURL, nil
}
