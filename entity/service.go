package entity

type Unit struct {
	After       string            `yaml:"after"`
	Before      string            `yaml:"before"`
	BindsTo     string            `yaml:"binds_to"`
	Desc        string            `yaml:"desc"`
	Environment map[string]string `yaml:"env"`
	Exec        string            `yaml:"exec"`
	Options     map[string]string `yaml:"options"`
	Type        string            `yaml:"type"`
	WantedBy    string            `yaml:"wanted_by"`
	Wants       string            `yaml:"wants"`
}

type Timer struct {
	Calendar        string `yaml:"calendar"`
	Desc            string `yaml:"desc"`
	RandomizedDelay string `yaml:"randomized_delay"`
}

type Service struct {
	DontEnable   bool   `yaml:"dont_enable"`
	DontStart    bool   `yaml:"dont_start"`
	DontTemplate bool   `yaml:"dont_template"`
	Disable      bool   `yaml:"disable"`
	Type         string `yaml:"kind"`
	Name         string `yaml:"name"`
	System       bool   `yaml:"system"`
	Stop         bool   `yaml:"stop"`
	Unit         *Unit  `yaml:"unit,omitempty"`
	Timer        *Timer `yaml:"timer,omitempty"`
	When         string `yaml:"when"`
}

func (s Service) RunWhen() string {
	return s.When
}
