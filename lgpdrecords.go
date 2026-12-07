// Package lgpdrecords is the LGPD records of processing activities (art. 37) for Laravel for Go:
// the controller, the DPO (art. 41) and each processing activity, joined with the personal data
// declared on the laravel-go-lgpd models it processes. lgpd:ropa prints or exports them, and
// PrivacyPolicy renders a privacy policy page from them (English or Portuguese).
package lgpdrecords

import (
	"context"
	"encoding/json"
	"flag"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/schema"

	"github.com/jeffersongoncalves/laravel-go-lgpd"
	"github.com/jeffersongoncalves/laravel-go-privacy"
)

// Recipient is who the data is shared with. Role: processor, controller or public_authority.
type Recipient struct {
	Name string `json:"name"`
	Role string `json:"role,omitempty"`
}

// Transfer is a transfer abroad (art. 33). Mechanism: adequacy, standard_clauses,
// specific_clauses, binding_corporate_rules, seals_certificates or specific_consent.
type Transfer struct {
	Country   string `json:"country"`
	Mechanism string `json:"mechanism,omitempty"`
}

// ProcessingActivity is a stored processing activity.
type ProcessingActivity struct {
	ID                     int64
	Name                   string
	Purpose                string
	LegalBasis             *string
	DataSubjects           *db.JSON[[]string]
	DataCategories         *db.JSON[[]string]
	Models                 *db.JSON[[]string]
	Recipients             *db.JSON[[]Recipient]
	InternationalTransfers *db.JSON[[]Transfer]
	Retention              *string
	SecurityMeasures       *string
	CreatedAt              time.Time
	UpdatedAt              time.Time
}

func (ProcessingActivity) TableName() string { return "lgpd_processing_activities" }

// Activity is a processing activity to register.
type Activity struct {
	Name, Purpose  string
	LegalBasis     lgpd.LegalBasis
	DataSubjects   []string
	DataCategories []string
	// Models are privacy model names: their declared columns join the record.
	Models                 []string
	Recipients             []Recipient
	InternationalTransfers []Transfer
	Retention              string
	SecurityMeasures       string
}

// Controller is LGPD_CONTROLLER_NAME (default APP_NAME), LGPD_CONTROLLER_DOCUMENT and
// LGPD_CONTROLLER_CONTACT.
type Controller struct {
	Name     string `json:"name,omitempty"`
	Document string `json:"document,omitempty"`
	Contact  string `json:"contact,omitempty"`
}

// DPO is LGPD_DPO_NAME, LGPD_DPO_EMAIL and LGPD_DPO_PHONE (art. 41).
type DPO struct {
	Name  string `json:"name,omitempty"`
	Email string `json:"email,omitempty"`
	Phone string `json:"phone,omitempty"`
}

// Config is the controller and the DPO.
type Config struct {
	Controller Controller
	DPO        DPO
}

// Package registers the lgpd_processing_activities migration and lgpd:ropa.
type Package struct {
	configure []func(cfg *Config)
	config    Config
}

// New returns the package. configure runs after the env vars.
func New(configure ...func(cfg *Config)) *Package { return &Package{configure: configure} }

// Register reads LGPD_CONTROLLER_* and LGPD_DPO_*, adds the migration, the command and the service.
func (p *Package) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := Config{
		Controller: Controller{Name: env.String("LGPD_CONTROLLER_NAME", app.Config().App.Name),
			Document: env.String("LGPD_CONTROLLER_DOCUMENT", ""), Contact: env.String("LGPD_CONTROLLER_CONTACT", "")},
		DPO: DPO{Name: env.String("LGPD_DPO_NAME", ""), Email: env.String("LGPD_DPO_EMAIL", ""), Phone: env.String("LGPD_DPO_PHONE", "")},
	}
	for _, c := range p.configure {
		c(&cfg)
	}
	p.config = cfg
	app.Services(p)
	app.Migrations(Migrations...)
	app.Commands(&RopaCommand{})
	return nil
}

// From resolves the registered service.
func From(ctx context.Context) *Package { return laravel.ServicesOf[*Package](ctx) }

// DPO is the data protection officer.
func (p *Package) DPO() DPO { return p.config.DPO }

func jsonOf[T any](v T) *db.JSON[T] {
	j := db.NewJSON(v)
	return &j
}

func opt(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// Add stores a processing activity.
func (p *Package) Add(ctx context.Context, a Activity) (ProcessingActivity, error) {
	activity := ProcessingActivity{Name: a.Name, Purpose: a.Purpose, LegalBasis: opt(string(a.LegalBasis)),
		DataSubjects: jsonOf(a.DataSubjects), DataCategories: jsonOf(a.DataCategories), Models: jsonOf(a.Models),
		Recipients: jsonOf(a.Recipients), InternationalTransfers: jsonOf(a.InternationalTransfers),
		Retention: opt(a.Retention), SecurityMeasures: opt(a.SecurityMeasures)}
	err := model.Create(ctx, &activity)
	return activity, err
}

// PersonalData is one declared column an activity processes.
type PersonalData struct {
	Table     string `json:"table"`
	Column    string `json:"column"`
	Category  string `json:"category,omitempty"`
	Retention string `json:"retention,omitempty"`
}

// Record is an activity of the records.
type Record struct {
	Name                   string         `json:"name"`
	Purpose                string         `json:"purpose"`
	LegalBasis             string         `json:"legal_basis,omitempty"`
	DataSubjects           []string       `json:"data_subjects"`
	DataCategories         []string       `json:"data_categories"`
	PersonalData           []PersonalData `json:"personal_data"`
	Recipients             []Recipient    `json:"recipients"`
	InternationalTransfers []Transfer     `json:"international_transfers"`
	Retention              string         `json:"retention,omitempty"`
	SecurityMeasures       string         `json:"security_measures,omitempty"`
}

// Ropa is the records of processing activities.
type Ropa struct {
	Controller Controller `json:"controller"`
	DPO        DPO        `json:"dpo"`
	Activities []Record   `json:"activities"`
	// UpdatedAt is the latest change of an activity (zero without activities).
	UpdatedAt time.Time `json:"-"`
}

func list[T any](j *db.JSON[[]T]) []T {
	if j == nil || j.V == nil {
		return []T{}
	}
	return j.V
}

func text(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// Export returns the records: controller, DPO, and each activity (by name) with the declared
// personal data of the models it processes.
func (p *Package) Export(ctx context.Context) (Ropa, error) {
	activities, err := model.Query[ProcessingActivity]().OrderBy("name").Get(ctx)
	if err != nil {
		return Ropa{}, err
	}
	inventory := privacy.From(ctx).Inventory()
	ropa := Ropa{Controller: p.config.Controller, DPO: p.config.DPO, Activities: []Record{}}
	for _, a := range activities {
		if a.UpdatedAt.After(ropa.UpdatedAt) {
			ropa.UpdatedAt = a.UpdatedAt
		}
		personal := []PersonalData{}
		for _, m := range list(a.Models) {
			for _, row := range inventory {
				if row["model"] == m {
					personal = append(personal, PersonalData{row["table"], row["column"], row["category"], row["retention"]})
				}
			}
		}
		ropa.Activities = append(ropa.Activities, Record{Name: a.Name, Purpose: a.Purpose, LegalBasis: text(a.LegalBasis),
			DataSubjects: list(a.DataSubjects), DataCategories: list(a.DataCategories), PersonalData: personal,
			Recipients: list(a.Recipients), InternationalTransfers: list(a.InternationalTransfers),
			Retention: text(a.Retention), SecurityMeasures: text(a.SecurityMeasures)})
	}
	return ropa, nil
}

func joined(values []string) string {
	if len(values) == 0 {
		return "-"
	}
	return strings.Join(values, ", ")
}

func dash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

// RopaCommand is lgpd:ropa [--json].
type RopaCommand struct{ json bool }

func (*RopaCommand) Name() string { return "lgpd:ropa" }
func (*RopaCommand) Description() string {
	return "Print the LGPD records of processing activities (art. 37)"
}
func (c *RopaCommand) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&c.json, "json", false, "Print the full record as JSON")
}
func (c *RopaCommand) Run(ctx context.Context, out *console.Console) error {
	ropa, err := From(ctx).Export(ctx)
	if err != nil {
		return err
	}
	if c.json {
		b, err := json.MarshalIndent(ropa, "", "  ")
		if err != nil {
			return err
		}
		out.Line(string(b))
		return nil
	}
	out.Line("Activity | Legal basis | Personal data | Recipients | International | Retention")
	for _, a := range ropa.Activities {
		var columns, recipients, countries []string
		for _, d := range a.PersonalData {
			columns = append(columns, d.Table+"."+d.Column)
		}
		for _, r := range a.Recipients {
			recipients = append(recipients, r.Name)
		}
		for _, t := range a.InternationalTransfers {
			countries = append(countries, t.Country)
		}
		out.Linef("%s | %s | %s | %s | %s | %s", a.Name, dash(a.LegalBasis), joined(columns), joined(recipients),
			joined(countries), dash(a.Retention))
	}
	return nil
}

// Migrations creates lgpd_processing_activities; Register adds it.
var Migrations = []db.Migration{{Name: "2026_12_07_200000_create_lgpd_processing_activities_table", Run: func(ctx context.Context) error {
	return schema.Create(ctx, "lgpd_processing_activities", func(t *schema.Blueprint) {
		t.ID()
		t.String("name")
		t.Text("purpose")
		t.String("legal_basis").Length(30).Nullable()
		t.JSON("data_subjects").Nullable()
		t.JSON("data_categories").Nullable()
		// Privacy models processed by this activity: their declared columns join the record.
		t.JSON("models").Nullable()
		t.JSON("recipients").Nullable()
		t.JSON("international_transfers").Nullable()
		t.String("retention").Nullable()
		t.Text("security_measures").Nullable()
		t.Timestamps()
	})
}}}
