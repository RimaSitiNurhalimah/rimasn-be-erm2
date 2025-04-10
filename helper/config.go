package helper

import (
	"github.com/spf13/viper"
)

type Config struct {
	DB                                 string `mapstructure:"DB"`
	SCHEMA                             string `mapstructure:"SCHEMA"`
	GinMode                            string `mapstructure:"GIN_MODE"`
	Env                                string `mapstructure:"ENV"`
	LogFile                            string `mapstructure:"LOG_FILE"`
	AutoMigrate                        string `mapstructure:"AUTO_MIGRATE"`
	Port                               string `mapstructure:"PORT"`
	AllowOrigin                        string `mapstructure:"ALLOW_ORIGIN"`
	NatsURL                            string `mapstructure:"NATS_URL"`
	DbCluster                          string `mapstructure:"DB_CLUSTERS"`
	IsMigrate                          string `mapstructure:"IS_MIGRATE"`
	NatsServers                        string `mapstructure:"NATS_SERVERS"`
	MinioEndpoint                      string `mapstructure:"MINIO_ENDPOINT"`
	MinioAccessKey                     string `mapstructure:"MINIO_ACCESS_KEY"`
	MinioSecretKey                     string `mapstructure:"MINIO_SECRET_KEY"`
	MinioUseSSL                        bool   `mapstructure:"MINIO_USE_SSL"`
	MinioAPIVersion                    string `mapstructure:"MINIO_API_VERSION"`
	MinioPort                          string `mapstructure:"MINIO_PORT"`
	MinioConsolePort                   string `mapstructure:"MINIO_CONSOLE_PORT"`
	MinioBucketNameTriase              string `mapstructure:"MINIO_BUCKET_NAME_TRIASE"`
	MinioBucketNameKepalaDanLeher      string `mapstructure:"MINIO_BUCKET_NAME_KEPALA_DAN_LEHER"`
	MinioBucketNameThorax              string `mapstructure:"MINIO_BUCKET_NAME_THORAX"`
	MinioBucketNameAbdomen             string `mapstructure:"MINIO_BUCKET_NAME_ABDOMEN"`
	MinioBucketNameRefleksKiri         string `mapstructure:"MINIO_BUCKET_NAME_REFLEKS_KIRI"`
	MinioBucketNameRefleksKanan        string `mapstructure:"MINIO_BUCKET_NAME_REFLEKS_KANAN"`
	MinioBucketNameGenitalist          string `mapstructure:"MINIO_BUCKET_NAME_GENITALIST"`
	MinioBucketNameExtremitas          string `mapstructure:"MINIO_BUCKET_NAME_EXTREMITAS"`
	MinioBucketNameAnatomiTubuh        string `mapstructure:"MINIO_BUCKET_NAME_ANATOMI_TUBUH"`
	MinioBucketNameKepalaDanLeherBedah string `mapstructure:"MINIO_BUCKET_NAME_KEPALA_DAN_LEHER_BEDAH"`
	MinioBucketNameThoraxBedah         string `mapstructure:"MINIO_BUCKET_NAME_THORAX_BEDAH"`
	MinioBucketNameAbdomenBedah        string `mapstructure:"MINIO_BUCKET_NAME_ABDOMEN_BEDAH"`
	MinioBucketNameRefleksKiriBedah    string `mapstructure:"MINIO_BUCKET_NAME_REFLEKS_KIRI_BEDAH"`
	MinioBucketNameRefleksKananBedah   string `mapstructure:"MINIO_BUCKET_NAME_REFLEKS_KANAN_BEDAH"`
	MinioBucketNameGenitalistBedah     string `mapstructure:"MINIO_BUCKET_NAME_GENITALIST_BEDAH"`
	MinioBucketNameExtremitasBedah     string `mapstructure:"MINIO_BUCKET_NAME_EXTREMITAS_BEDAH"`
	MinioBucketNameFotoKepala          string `mapstructure:"MINIO_BUCKET_NAME_FOTO_KEPALA"`
	MinioBucketNameFotoBadan          string `mapstructure:"MINIO_BUCKET_NAME_FOTO_BADAN"`
	SimrsBaseUrl                       string `mapstructure:"SIMRS_BASE_URL"`
	MinioBucketNameBerkasDigital      string `mapstructure:"MINIO_BUCKET_NAME_BERKAS_DIGITAL"`
}

func LoadConfig(path string) (config Config, err error) {
	viper.SetConfigType("env")
	viper.AddConfigPath(path)
	viper.SetConfigName("app")

	viper.AutomaticEnv()
	err = viper.ReadInConfig()
	if err != nil {
		return
	}
	err = viper.Unmarshal(&config)
	return
}
