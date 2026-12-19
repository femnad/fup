package entity

type KnownHost struct {
	Name       string `yaml:"name"`
	PreferIPv4 bool   `yaml:"prefer_ipv4"`
}
