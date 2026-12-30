package analytics

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"time"
)

// metaConversionsURL is the Graph API's version this package was written
// against. Meta serves each one for at least two years.
const metaConversionsURL = "https://graph.facebook.com/v27.0/"

var (
	metaToken    = regexp.MustCompile(`^[A-Za-z0-9_|-]{40,512}$`)
	metaTestCode = regexp.MustCompile(`^TEST[A-Za-z0-9]{1,20}$`)
	// metaCookie is the format of _fbp and _fbc: fb.<index>.<ms>.<value>.
	metaCookie = regexp.MustCompile(`^fb\.[0-9]{1,2}\.[0-9]{10,16}\.[A-Za-z0-9_.-]{1,450}$`)
)

// metaConversions is Meta's Conversions API, told from the server.
var metaConversions = destination{
	tool: Tool{
		Key: "meta_conversions", Name: "API de Conversões da Meta", Category: Advertising,
		Company: "Meta Platforms, Inc.", Country: "Estados Unidos",
		Purpose:    "Confirmar à Meta, pelo nosso servidor, o cadastro, o contato ou a compra que um anúncio trouxe, mesmo quando o navegador não consegue.",
		Data:       "O evento, a página, o nome do navegador, os identificadores que o pixel da Meta gravou (_fbp e _fbc) e o valor quando é uma compra. Não enviamos nome, e-mail, telefone, CPF nem endereço IP.",
		PrivacyURL: "https://www.facebook.com/privacy/policy", Server: true,
	},
	on: func(c Config) bool { return c.MetaConversionsToken != "" },
	check: func(c Config) []error {
		var errs []error
		if c.MetaPixelID == "" {
			errs = append(errs, errors.New("MetaConversionsToken needs MetaPixelID: the API recognises the visitor by the pixel's own cookies"))
		}
		if !metaToken.MatchString(string(c.MetaConversionsToken)) {
			errs = append(errs, errors.New("MetaConversionsToken is not an access token"))
		}
		if c.MetaTestEventCode != "" && !metaTestCode.MatchString(c.MetaTestEventCode) {
			errs = append(errs, malformed("MetaTestEventCode", c.MetaTestEventCode, "a test code, such as TEST12345"))
		}
		return errs
	},
	server: &serverSide{event: metaEvent, request: metaRequest},
}

// metaUser is what Meta matches the visitor by. It is the least the API takes:
// an event with the browser's name alone is refused, and the IP address is
// optional and is not sent.
type metaUser struct {
	UserAgent string `json:"client_user_agent"`
	Browser   string `json:"fbp,omitempty"`
	Click     string `json:"fbc,omitempty"`
}

type metaServerEvent struct {
	Name   string         `json:"event_name"`
	Time   int64          `json:"event_time"`
	ID     string         `json:"event_id"`
	Source string         `json:"event_source_url"`
	Action string         `json:"action_source"`
	User   metaUser       `json:"user_data"`
	Custom map[string]any `json:"custom_data,omitempty"`
}

func metaEvent(_ Config, v Visitor, e Event, at time.Time) (any, error) {
	user := metaUser{UserAgent: v.UserAgent}
	if metaCookie.MatchString(v.MetaBrowser) {
		user.Browser = v.MetaBrowser
	}
	if metaCookie.MatchString(v.MetaClick) {
		user.Click = v.MetaClick
	}
	if user.UserAgent == "" || (user.Browser == "" && user.Click == "") {
		return nil, nil // nothing Meta could match, and it would refuse it
	}
	name := e.Name
	if standard, ok := map[string]string{SignUp: "CompleteRegistration", Contact: "Contact", Purchase: "Purchase"}[e.Name]; ok {
		name = standard
	}
	event := metaServerEvent{Name: name, Time: at.Unix(), ID: e.ID, Source: v.Page, Action: "website", User: user}
	if e.Currency != "" {
		event.Custom = map[string]any{"value": e.value(), "currency": e.Currency}
	}
	return event, nil
}

// metaRequest puts the token in the body, where Meta also takes it, and not in
// the address, which is what a proxy or a client error writes down.
func metaRequest(ctx context.Context, c Config, event json.RawMessage) (*http.Request, error) {
	body, err := json.Marshal(struct {
		Data     []json.RawMessage `json:"data"`
		Token    string            `json:"access_token"`
		TestCode string            `json:"test_event_code,omitempty"`
	}{[]json.RawMessage{event}, string(c.MetaConversionsToken), c.MetaTestEventCode})
	if err != nil {
		return nil, err
	}
	r, err := http.NewRequestWithContext(ctx, http.MethodPost, metaConversionsURL+c.MetaPixelID+"/events", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	r.Header.Set("Content-Type", "application/json")
	return r, nil
}
