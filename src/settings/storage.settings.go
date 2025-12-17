package settings

type StorageSettings struct {
	Url       string `mapstructure:"Url"`
	Container string `mapstructure:"Container"`
}
