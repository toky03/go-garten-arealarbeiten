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
	TitleAufforderung          string `yaml:"title_aufforderung"`
	TitleLetzteAufforderung    string `yaml:"title_letzte_aufforderung"`
	TitleKuendigung            string `yaml:"title_kuendigung"`
	Parzelle                   string `yaml:"parzelle"`
	ParagraphUnkraut           string `yaml:"paragraph_unkraut"`
	ParagraphUnordnung         string `yaml:"paragraph_unordnung"`
	ParagraphUnkrautAnpflanzen string `yaml:"paragraph_unkraut_anpflanzen"`
	ParagraphUnkrautUnordnung  string `yaml:"paragraph_unkraut_unordnung"`
	ParagraphAnpflanzen        string `yaml:"paragraph_anpflanzen"`
	SecondParagraph            string `yaml:"second_paragraph"`
	Wuensche                   string `yaml:"wuensche"`
	Gruesse                    string `yaml:"gruesse"`
	SekretaerFunction          string `yaml:"sekretaer_function"`
	AnredePlural               string `yaml:"anrede_p"`
	AnredeSingular             string `yaml:"anrede_s"`
	Herr                       string `yaml:"herr"`
	Frau                       string `yaml:"frau"`
	DamenUndHerren             string `yaml:"damen_und_herren"`
}
