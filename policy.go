package lgpdrecords

import (
	"context"
	"fmt"
	"html"
	"slices"
	"strings"
)

// Locale is the language of the privacy policy.
type Locale string

const (
	En   Locale = "en"
	PtBR Locale = "pt_BR"
)

type texts struct {
	title, updatedAt, controller, controllerText, document, contact, dpo, processing, purpose,
	legalBasis, data, sensitive, dataSubjects, recipients, transfers, retention, none, rights,
	rightsIntro, rightsRequest, rightsContact, anpd string
	rightsList []string
	labels     map[string]string
}

var en = texts{
	title:          "Privacy policy",
	updatedAt:      "Last updated on :date.",
	controller:     "Who is responsible for your data",
	controllerText: ":name is the controller of the personal data described in this policy.",
	document:       "Registration number",
	contact:        "Contact",
	dpo:            "Data protection officer",
	processing:     "How we process your data",
	purpose:        "Purpose",
	legalBasis:     "Legal basis",
	data:           "Data",
	sensitive:      "sensitive",
	dataSubjects:   "Whose data",
	recipients:     "Shared with",
	transfers:      "International transfer",
	retention:      "Retention",
	none:           "No processing activities registered yet.",
	rights:         "Your rights",
	rightsIntro:    "Under the LGPD (art. 18) you can ask us, at any time and free of charge, for:",
	rightsList: []string{
		"Confirmation that we process your data",
		"Access to your data",
		"Correction of incomplete, inaccurate or outdated data",
		"Anonymization, blocking or deletion of unnecessary or excessive data, or data processed unlawfully",
		"Portability of your data to another provider",
		"Deletion of data processed with your consent",
		"Information about whom we share your data with",
		"Information about the possibility of not giving consent, and its consequences",
		"Revocation of your consent",
	},
	rightsRequest: "Make a request",
	rightsContact: "To exercise your rights, contact our data protection officer.",
	anpd:          "You can also file a complaint with the National Data Protection Authority (ANPD).",
	labels: map[string]string{
		"consent":                 "Consent (art. 7, I)",
		"legal_obligation":        "Compliance with a legal or regulatory obligation (art. 7, II)",
		"public_policy":           "Execution of public policies (art. 7, III)",
		"research":                "Studies by a research body (art. 7, IV)",
		"contract":                "Performance of a contract (art. 7, V)",
		"exercise_of_rights":      "Regular exercise of rights in legal proceedings (art. 7, VI)",
		"life_protection":         "Protection of life or physical safety (art. 7, VII)",
		"health_protection":       "Health protection (art. 7, VIII)",
		"legitimate_interest":     "Legitimate interest (art. 7, IX)",
		"credit_protection":       "Credit protection (art. 7, X)",
		"fraud_prevention":        "Fraud prevention and data subject safety (art. 11, II, g)",
		"processor":               "processor",
		"controller":              "controller",
		"public_authority":        "public authority",
		"adequacy":                "country with an adequate level of protection",
		"standard_clauses":        "standard contractual clauses",
		"specific_clauses":        "specific contractual clauses",
		"binding_corporate_rules": "binding corporate rules",
		"seals_certificates":      "seals, certificates and codes of conduct",
		"specific_consent":        "specific consent",
	},
}

var ptBR = texts{
	title:          "Política de privacidade",
	updatedAt:      "Última atualização em :date.",
	controller:     "Quem é responsável pelos seus dados",
	controllerText: ":name é o controlador dos dados pessoais descritos nesta política.",
	document:       "CNPJ/CPF",
	contact:        "Contato",
	dpo:            "Encarregado pelo tratamento de dados pessoais",
	processing:     "Como tratamos seus dados",
	purpose:        "Finalidade",
	legalBasis:     "Base legal",
	data:           "Dados",
	sensitive:      "sensível",
	dataSubjects:   "Titulares",
	recipients:     "Compartilhado com",
	transfers:      "Transferência internacional",
	retention:      "Retenção",
	none:           "Nenhuma atividade de tratamento registrada ainda.",
	rights:         "Seus direitos",
	rightsIntro:    "Pela LGPD (art. 18) você pode nos pedir, a qualquer momento e sem custo:",
	rightsList: []string{
		"Confirmação da existência de tratamento",
		"Acesso aos dados",
		"Correção de dados incompletos, inexatos ou desatualizados",
		"Anonimização, bloqueio ou eliminação de dados desnecessários, excessivos ou tratados em desconformidade com a LGPD",
		"Portabilidade dos dados a outro fornecedor",
		"Eliminação dos dados tratados com o seu consentimento",
		"Informação sobre com quem compartilhamos seus dados",
		"Informação sobre a possibilidade de não fornecer consentimento e sobre as consequências da negativa",
		"Revogação do consentimento",
	},
	rightsRequest: "Fazer uma solicitação",
	rightsContact: "Para exercer seus direitos, fale com o nosso encarregado.",
	anpd:          "Você também pode peticionar à Autoridade Nacional de Proteção de Dados (ANPD).",
	labels: map[string]string{
		"consent":                 "Consentimento (art. 7º, I)",
		"legal_obligation":        "Cumprimento de obrigação legal ou regulatória (art. 7º, II)",
		"public_policy":           "Execução de políticas públicas (art. 7º, III)",
		"research":                "Realização de estudos por órgão de pesquisa (art. 7º, IV)",
		"contract":                "Execução de contrato (art. 7º, V)",
		"exercise_of_rights":      "Exercício regular de direitos em processo (art. 7º, VI)",
		"life_protection":         "Proteção da vida ou da incolumidade física (art. 7º, VII)",
		"health_protection":       "Tutela da saúde (art. 7º, VIII)",
		"legitimate_interest":     "Legítimo interesse (art. 7º, IX)",
		"credit_protection":       "Proteção do crédito (art. 7º, X)",
		"fraud_prevention":        "Prevenção à fraude e segurança do titular (art. 11, II, g)",
		"processor":               "operador",
		"controller":              "controlador",
		"public_authority":        "autoridade pública",
		"adequacy":                "país com grau de proteção adequado",
		"standard_clauses":        "cláusulas-padrão contratuais",
		"specific_clauses":        "cláusulas contratuais específicas",
		"binding_corporate_rules": "normas corporativas globais",
		"seals_certificates":      "selos, certificados e códigos de conduta",
		"specific_consent":        "consentimento específico",
	},
}

func (t *texts) label(key string) string {
	if label, ok := t.labels[key]; ok {
		return label
	}
	return key
}

func (t *texts) named(name, key string) string {
	if key == "" {
		return name
	}
	return name + " (" + t.label(key) + ")"
}

var e = html.EscapeString

// PrivacyPolicy renders the privacy policy as an HTML <article class="lgpd-privacy-policy">,
// built from the records: controller and DPO, each activity, and the data subject rights
// (art. 18). rightsURL links to where requests are made; empty, the DPO is the contact.
func (p *Package) PrivacyPolicy(ctx context.Context, locale Locale, rightsURL string) (string, error) {
	t := &en
	if locale == PtBR {
		t = &ptBR
	}
	ropa, err := p.Export(ctx)
	if err != nil {
		return "", err
	}
	var out strings.Builder
	w := func(format string, args ...any) { fmt.Fprintf(&out, format, args...) }

	w(`<article class="lgpd-privacy-policy"><h2>%s</h2>`, e(t.title))
	if !ropa.UpdatedAt.IsZero() {
		w("<p>%s</p>", e(strings.ReplaceAll(t.updatedAt, ":date", ropa.UpdatedAt.Format("02/01/2006"))))
	}

	w("<section><h3>%s</h3>", e(t.controller))
	if name := ropa.Controller.Name; name != "" {
		w("<p>%s</p>", e(strings.ReplaceAll(t.controllerText, ":name", name)))
	}
	out.WriteString("<ul>")
	for _, item := range [][2]string{{t.document, ropa.Controller.Document}, {t.contact, ropa.Controller.Contact}} {
		if item[1] != "" {
			w("<li>%s: %s</li>", e(item[0]), e(item[1]))
		}
	}
	out.WriteString("</ul>")
	if dpo := ropa.DPO; dpo.Name != "" || dpo.Email != "" {
		w(`<address class="lgpd-dpo">%s:`, e(t.dpo))
		if dpo.Name != "" {
			w(" <span>%s</span>", e(dpo.Name))
		}
		if dpo.Email != "" {
			w(` &middot; <a href="mailto:%[1]s">%[1]s</a>`, e(dpo.Email))
		}
		if dpo.Phone != "" {
			digits := strings.Map(func(r rune) rune {
				if r == '+' || (r >= '0' && r <= '9') {
					return r
				}
				return -1
			}, dpo.Phone)
			w(` &middot; <a href="tel:%s">%s</a>`, digits, e(dpo.Phone))
		}
		out.WriteString("</address>")
	}
	out.WriteString("</section>")

	w("<section><h3>%s</h3>", e(t.processing))
	if len(ropa.Activities) == 0 {
		w("<p>%s</p>", e(t.none))
	}
	entry := func(term, value string) { w("<dt>%s</dt><dd>%s</dd>", e(term), e(value)) }
	for _, a := range ropa.Activities {
		w("<section><h4>%s</h4><dl>", e(a.Name))
		entry(t.purpose, a.Purpose)
		if a.LegalBasis != "" {
			entry(t.legalBasis, t.label(a.LegalBasis))
		}
		data := slices.Clone(a.DataCategories)
		for _, d := range a.PersonalData {
			column := strings.ReplaceAll(d.Column, "_", " ")
			if d.Category == "sensitive" {
				column += " (" + t.sensitive + ")"
			}
			if !slices.Contains(data, column) {
				data = append(data, column)
			}
		}
		if len(data) > 0 {
			entry(t.data, strings.Join(data, ", "))
		}
		if len(a.DataSubjects) > 0 {
			entry(t.dataSubjects, strings.Join(a.DataSubjects, ", "))
		}
		if len(a.Recipients) > 0 {
			var names []string
			for _, r := range a.Recipients {
				names = append(names, t.named(r.Name, r.Role))
			}
			entry(t.recipients, strings.Join(names, ", "))
		}
		if len(a.InternationalTransfers) > 0 {
			var names []string
			for _, tr := range a.InternationalTransfers {
				names = append(names, t.named(tr.Country, tr.Mechanism))
			}
			entry(t.transfers, strings.Join(names, ", "))
		}
		if a.Retention != "" {
			entry(t.retention, a.Retention)
		}
		out.WriteString("</dl></section>")
	}
	out.WriteString("</section>")

	w("<section><h3>%s</h3><p>%s</p><ul>", e(t.rights), e(t.rightsIntro))
	for _, right := range t.rightsList {
		w("<li>%s</li>", e(right))
	}
	out.WriteString("</ul>")
	if rightsURL != "" {
		w(`<p><a href="%s">%s</a></p>`, e(rightsURL), e(t.rightsRequest))
	} else {
		w("<p>%s</p>", e(t.rightsContact))
	}
	w("<p>%s</p></section></article>", e(t.anpd))
	return out.String(), nil
}
