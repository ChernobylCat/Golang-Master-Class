package util

import "github.com/spf13/viper"

// Config Stores All Configuration of The Application.
// The Values Are Read by Viper From a Config File or Environment Variables.
type Config struct {
	DBDriver      string `mapstructure:"DB_DRIVER"`
	DBSource      string `mapstructure:"DB_SOURCE"`
	ServerAddress string `mapstructure:"SERVER_ADDRESS"`
}

// LoadConfig Reads Configuration From File or Environment Variables.
func LoadConfig(path string) (config Config, err error) {
	viper.AddConfigPath(path)
	viper.SetConfigName("app")
	viper.SetConfigType("env") // json, xml

	// So we call viper.AutomaticEnv() to tell viper to automatically override values
	// that it has read from config file
	// with the values of the corresponding environment variables if they exist.
	viper.AutomaticEnv()
	err = viper.ReadInConfig()
	if err != nil {
		return
	}

	err = viper.Unmarshal(&config)
	return
}
