package settings

type CacheSettings struct {
	Url     string `mapstructure:"Url"`
	Timeout int16  `mapstructure:"Timeout"`
}
