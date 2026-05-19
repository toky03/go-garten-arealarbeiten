package model

type Renter struct {
	Parzelle      string
	Unkraut       bool
	Unordnung     bool
	Anpflanzen    bool
	Strauch       bool
	Weg           bool
	Kuendigung    bool
	LetzterGrund  string
	LetzteMahnung string
}

type Member struct {
	Parzelle       string
	Name           string
	MemberLastName string
	Adresse        string
	Ort            string
	Language       string
	Gender         string
}

type TranslatedDocumentContent struct {
	Parzelle        string
	SenderCity      string
	Greetings       string
	Title           string
	Anschrift       string
	Paragraph       string
	Gruende         []string
	SecondParagraph string
	Wishes          string
	InNameOf        string
	Sender          string
	SenderFunction  string
}

type Properties struct {
	SenderName   string `yaml:"sender_name"`
	SenderCity   string `yaml:"sender_city"`
	DateRundgang string `yaml:"date_rundgang"`
	DueDate      string `yaml:"due_date"`
}

type Translations struct {
	Aufgebot  string `yaml:"aufgebot"`
	Title     string `yaml:"title"`
	DateInit  string `yaml:"date_init"`
	Date      string `yaml:"date"`
	TimeInit  string `yaml:"time_init"`
	Time      string `yaml:"time"`
	WhereInit string `yaml:"where_init"`
	Where     string `yaml:"where"`
	Excuses   string `yaml:"excuses"`
	Comitee   string `yaml:"comitee"`
}
