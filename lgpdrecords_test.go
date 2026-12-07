package lgpdrecords_test

import (
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"

	"github.com/jeffersongoncalves/laravel-go-lgpd"
	"github.com/jeffersongoncalves/laravel-go-lgpd-records"
	"github.com/jeffersongoncalves/laravel-go-privacy"
)

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

func TestExportsTheRecordsAndRendersThePolicy(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{
		Drivers: []db.Driver{sqlite.Driver},
		Packages: []laravel.Package{
			lgpd.New(func(cfg *privacy.Config) {
				cfg.Models = []privacy.Model{{Name: "Customer", Table: "customers", Fields: []privacy.Field{
					{Column: "email"},
					lgpd.Describe(privacy.Field{Column: "health_notes"}, lgpd.Sensitive, "", ""),
				}}}
			}),
			lgpdrecords.New(),
		},
	}, laraveltest.Env(map[string]string{
		"APP_KEY":                  "base64:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=",
		"APP_NAME":                 "Acme",
		"LGPD_CONTROLLER_DOCUMENT": "00.000.000/0001-00",
		"LGPD_DPO_NAME":            "Bia",
		"LGPD_DPO_EMAIL":           "dpo@acme.test",
		"DATABASE_URL":             "sqlite::memory:",
	}), laraveltest.RefreshDatabase)
	ctx := client.Context()
	records := lgpdrecords.From(ctx)

	if empty := must(records.PrivacyPolicy(ctx, lgpdrecords.En, "")); !strings.Contains(empty, "No processing activities registered yet.") {
		t.Error(empty)
	}

	must(records.Add(ctx, lgpdrecords.Activity{
		Name: "Customer support", Purpose: "Answer <tickets>", LegalBasis: lgpd.Contract,
		DataSubjects: []string{"Customers"}, Models: []string{"Customer"},
		Recipients:             []lgpdrecords.Recipient{{Name: "Zendesk", Role: "processor"}},
		InternationalTransfers: []lgpdrecords.Transfer{{Country: "United States", Mechanism: "standard_clauses"}},
		Retention:              "5 years",
	}))

	ropa := must(records.Export(ctx))
	if ropa.Controller.Name != "Acme" || ropa.DPO.Email != "dpo@acme.test" {
		t.Errorf("ropa = %+v", ropa)
	}
	a := ropa.Activities[0]
	if a.LegalBasis != "contract" || a.PersonalData[1].Column != "health_notes" || a.PersonalData[1].Category != "sensitive" {
		t.Errorf("activity = %+v", a)
	}
	client.Command("lgpd:ropa").AssertSuccessful().AssertOutputContains("Customer support | contract | customers.email, customers.health_notes | Zendesk | United States | 5 years")
	client.Command("lgpd:ropa --json").AssertSuccessful().AssertOutputContains(`"legal_basis": "contract"`)

	policy := must(records.PrivacyPolicy(ctx, lgpdrecords.En, "/privacy/requests"))
	for _, want := range []string{
		"Acme is the controller", "Answer &lt;tickets&gt;", "Performance of a contract (art. 7, V)",
		"email, health notes (sensitive)", "Zendesk (processor)", "United States (standard contractual clauses)",
		`href="mailto:dpo@acme.test"`, `href="/privacy/requests"`,
	} {
		if !strings.Contains(policy, want) {
			t.Errorf("policy misses %q", want)
		}
	}

	pt := must(records.PrivacyPolicy(ctx, lgpdrecords.PtBR, ""))
	for _, want := range []string{"Execução de contrato (art. 7º, V)", "Zendesk (operador)", "fale com o nosso encarregado"} {
		if !strings.Contains(pt, want) {
			t.Errorf("pt_BR misses %q", want)
		}
	}
}
