package aggregates

type ActivationResponse struct {
	Question  string             `json:"question"`
	Window    string             `json:"window"`
	Plan      string             `json:"plan,omitempty"`
	Total     ActivationTotal    `json:"total"`
	Plans     []ActivationRow    `json:"plans"`
	Templates []TemplateRow      `json:"templates"`
	Days      []ActivationDayRow `json:"days"`
}

type ActivationDayRow struct {
	Day       string          `json:"day"`
	Accounts  int64           `json:"accounts"`
	Activated int64           `json:"activated"`
	Rate      float64         `json:"rate"`
	Plans     []ActivationRow `json:"plans"`
	Templates []TemplateRow   `json:"templates"`
}

type ActivationTotal struct {
	Accounts  int64   `json:"accounts"`
	Activated int64   `json:"activated"`
	Rate      float64 `json:"rate"`
}

type ActivationRow struct {
	Plan      string  `json:"plan"`
	Accounts  int64   `json:"accounts"`
	Activated int64   `json:"activated"`
	Rate      float64 `json:"rate"`
}

type TemplateRow struct {
	TemplateID string  `json:"template_id"`
	Accounts   int64   `json:"accounts"`
	Activated  int64   `json:"activated"`
	Rate       float64 `json:"rate"`
}

type AdoptionResponse struct {
	Question string        `json:"question"`
	Window   string        `json:"window"`
	Plan     string        `json:"plan,omitempty"`
	Total    CountTotal    `json:"total"`
	Plans    []AdoptionRow `json:"plans"`
}

type CountTotal struct {
	Accounts int64 `json:"accounts"`
}

type AdoptionRow struct {
	Plan     string `json:"plan"`
	Accounts int64  `json:"accounts"`
}

type GenerationResponse struct {
	Question string              `json:"question"`
	Window   string              `json:"window"`
	Total    GenerationTotal     `json:"total"`
	Errors   []GenerationFailure `json:"errors"`
	Days     []GenerationDayRow  `json:"days"`
}

type GenerationDayRow struct {
	Day       string              `json:"day"`
	Succeeded int64               `json:"succeeded"`
	Failed    int64               `json:"failed"`
	Rate      float64             `json:"rate"`
	Errors    []GenerationFailure `json:"errors"`
}

type GenerationTotal struct {
	Succeeded int64   `json:"succeeded"`
	Failed    int64   `json:"failed"`
	Rate      float64 `json:"rate"`
}

type GenerationFailure struct {
	ErrorCode string  `json:"error_code"`
	Failed    int64   `json:"failed"`
	Accounts  int64   `json:"accounts"`
	Rate      float64 `json:"rate"`
}

type QuotaResponse struct {
	Question string        `json:"question"`
	Window   string        `json:"window"`
	Plan     string        `json:"plan,omitempty"`
	Total    QuotaTotal    `json:"total"`
	Days     []QuotaDayRow `json:"days"`
}

type QuotaTotal struct {
	Accounts           int64   `json:"accounts"`
	GenerationAccounts int64   `json:"generation_accounts"`
	Rate               float64 `json:"rate"`
}

type QuotaDayRow struct {
	Day      string  `json:"day"`
	Plan     string  `json:"plan"`
	Accounts int64   `json:"accounts"`
	Rate     float64 `json:"rate"`
}

type RetentionResponse struct {
	Question string            `json:"question"`
	Window   string            `json:"window"`
	Cohorts  []RetentionCohort `json:"cohorts"`
}

type RetentionCohort struct {
	Week     string  `json:"week"`
	Accounts int64   `json:"accounts"`
	D1       float64 `json:"d1"`
	D7       float64 `json:"d7"`
	D28      float64 `json:"d28"`
}

type CampaignResponse struct {
	Question string         `json:"question"`
	Window   string         `json:"window"`
	Total    CampaignTotal  `json:"total"`
	Weeks    []CampaignWeek `json:"weeks"`
}

type CampaignTotal struct {
	CampaignAccounts int64    `json:"campaign_accounts"`
	ChatAccounts     int64    `json:"chat_accounts"`
	Rate             *float64 `json:"rate,omitempty"`
}

type CampaignWeek struct {
	Week             string   `json:"week"`
	CampaignAccounts *int64   `json:"campaign_accounts,omitempty"`
	ChatAccounts     *int64   `json:"chat_accounts,omitempty"`
	Rate             *float64 `json:"rate,omitempty"`
}
