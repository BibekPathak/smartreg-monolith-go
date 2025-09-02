package config

type SmartregProperties struct {
	Security Security `mapstructure:"security"`
	Storage  Storage  `mapstructure:"storage"`
	Services Services `mapstructure:"services"`
	Database Database `mapstructure:"database"`
	Cache    Cache    `mapstructure:"cacheProperties"`
}

type SecurityType string

const (
	JWT   SecurityType = "jwt"
	OAUTH SecurityType = "oauth"
	SAML  SecurityType = "saml"
)

type Security struct {
	Adapter SecurityType `mapstructure:"adapter"`
	Jwt     Jwt          `mapstructure:"jwt"`
}

type Jwt struct {
	ExpireLengthMillis int    `mapstructure:"jwtExpireLengthMillis"`
	SecretKey          string `mapstructure:"jwtSecretKey"`
}

type Storage struct {
	Adapter          string `mapstructure:"adapter"`
	LocalTempStorage string `mapstructure:"localTempStorage"`
	Minio            Minio  `mapstructure:"minio"`
	Local            Local  `mapstructure:"local"`
	Gcp              Gcp    `mapstrucure:"gcp"`
}

type Minio struct {
	ServiceUrl          string `mapstructure:"serviceUrl"`
	AccessKey           string `mapstructure:"accessKey"`
	SecretKey           string `mapstructure:"secretKey"`
	DataBucketName      string `mapstructure:"dataBucketName"`
	WorkBucketName      string `mapstructure:"workBucketName"`
	ArchiveBucketName   string `mapstructure:"archiveBucketName"`
	ExceptionBucketName string `mapstructure:"exceptionBucketName"`
	DqJobBucketName     string `mapstructure:"dqJobBucketName"`
	MonitorChanges      bool   `mapstructure:"monitorChanges"`
	StorageBucketName   string `mapstructure:"storageBucketName"`
}

type Local struct {
	DataPathBase           string `mapstructure:"dataPathBase"`
	JobOutputFolder        string `mapstructure:"jobOutputFolder"`
	MasterDataFolder       string `mapstructure:"masterDataFolder"`
	GlobalAdjustmentFolder string `mapstructure:"globalAdjustmentFolder"`
	DataFolder             string `mapstructure:"dataFolder"`
}

type Gcp struct {
	Credentials         string `mapstructure:"credentials"`
	GcpProjectId        string `mapstructure:"gcpProjectId"`
	DataBucketName      string `mapstructure:"dataBucketName"`
	WorkBucketName      string `mapstructure:"workBucketName"`
	ArchiveBucketName   string `mapstructure:"archiveBucketName"`
	ExceptionBucketName string `mapstructure:"exceptionBucketName"`
	DqJobBucketName     string `mapstructure:"dqJobBucketName"`
	StorageBucketName   string `mapstructure:"storageBucketName"`
}

type Services struct {
	StorageService ServiceConnection `mapstructure:"storageService"`
	CoreService    ServiceConnection `mapstructure:"coreService"`
}

type ServiceConnection struct {
	Host string `mapstructure:"host"`
	Port int    `mapstructure:"port"`
}

type Database struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Username string `mapstructure:"username"`
	Password string `mapstructure:"password"`
	DbName   string `mapstrucutre:"dbname"`
}

type Cache struct {
	Host                string `mapstructure:"host"`
	Port                int    `mapstructure:"port"`
	EnableCache         bool   `mapstructure:"enableCache"`
	DefaultTtl          int    `mapstructure:"defaultTtl"`
	LongRetentionTime   int    `mapstructure:"longRetentionTime"`
	MediumRetentionTime int    `mapstructure:"mediumRetentionTime"`
	ShortRetentionTime  int    `mapstructure:"shortRetentionTime"`
}
