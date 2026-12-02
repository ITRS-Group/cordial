/*
Copyright © 2022 ITRS Group

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.

You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package main

import "C"
import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	htmltemplate "html/template"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"text/template"
	"time"

	"github.com/wneessen/go-mail"
)

//go:embed text.gotmpl
var defTextTemplate string

//go:embed html.gotmpl
var defHTMLTemplate string

//go:embed css.gotmpl
var defCSSTemplate string

//go:embed textmsteams.gotmpl
var defMsTeamsTextTemplate string

//go:embed htmlmsteams.gotmpl
var defMsTeamsHTMLTemplate string

//go:embed css.gotmpl
var defMsTeamsCSSTemplate string

//go:embed logo.png
var logo []byte

const msTeamsMessageCard = "MessageCard"
const geneosThemecolor = "#46e1d7"

// DefaultMsTeamsTimeout TODO: Describe its purpose and intended use.
const DefaultMsTeamsTimeout = 2000

// webhookHostValidators are the patterns that the whole of the host of a
// webhook URL must match, one of
var webhookHostValidators = []*regexp.Regexp{
	regexp.MustCompile(`^(.+\.webhook|outlook)\.office(365)?\.com$`),
	regexp.MustCompile(`^.+\.azure\.com$`),
	// New Power Platform / Power Automate Workflow
	regexp.MustCompile(`^.+\.environment\.api\.powerplatform\.com$`),
}

// validWebhook returns true if s is the URL of a Microsoft Teams webhook
// or Workflow, which must be HTTPS, with a host that is entirely one of
// those that Microsoft use, and without credentials in the URL that can
// be used to make the host look like something else
func validWebhook(s string) bool {
	u, err := url.Parse(s)
	if err != nil || u.Scheme != "https" || u.User != nil {
		return false
	}
	if p := u.Port(); p != "" && p != "443" {
		return false
	}
	host := strings.ToLower(u.Hostname())
	return slices.ContainsFunc(webhookHostValidators, func(r *regexp.Regexp) bool { return r.MatchString(host) })
}

// webhookValid is the check of the URL of each webhook, which tests can
// replace to send to a server of their own
var webhookValid = validWebhook

// webhookClient returns the client to send to webhooks, which tests can
// replace
var webhookClient = func(timeout time.Duration) *http.Client {
	return &http.Client{Timeout: timeout}
}

// protect runs f, which is the body of an exported function, and returns
// its result, or 1 if it panics. Every exported function must use it, as
// a panic that crosses into C ends the program that has loaded the
// library, which is the Geneos Gateway. The panic is logged and the
// failure code returned instead.
func protect(name string, f func() int) (rc int) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("ERR: %s: unexpected failure: %v", name, r)
			rc = 1
		}
	}()
	return f()
}

type msTeamsBasicTextNotifPostData struct {
	Type       string `json:"@type"`
	Title      string `json:"title,omitempty"`
	Text       string `json:"text,omitempty"`
	ThemeColor string `json:"themeColor,omitempty"`
}

// SendMail tries to duplicate the exact behaviour of libemail.so's SendMail function
// but with the addition of more modern SMTP and TLS / authentication
//
// text only, using formats, either defaults or passed in

// for security all "meta" parameters to do with the SMTP configuration and other headers are removed
// unless _DEBUG is set to "true"

//export SendMail
func SendMail(n C.int, args **C.char) C.int {
	return C.int(protect("SendMail", func() int { return sendMail(parseArgs(goArgs(n, args))) }))
}

func sendMail(conf EMailConfig) int {
	d, err := dialServer(conf)
	if err != nil {
		log.Println(err)
		return 1
	}

	m, err := setupMail(conf)
	if err != nil {
		log.Println(err)
		return 1
	}

	// From doc:
	// "If an _ALERT parameter is present libemail assumes it is being called as part of a gateway alert
	// and will use the appropriate format depending on the value of _ALERT_TYPE (Alert, Clear, Suspend,
	// or Resume). If no _ALERT parameter is specified libemail assumes it is being called as part of an
	// action and uses _FORMAT."
	//
	// A user defined format will always override the default format. If the _FORMAT parameter is
	// specified by the user then this will override any default formats whether or not _ALERT is present.
	//
	// Subjects behave in the same way as formats."
	//
	// Note: "ThrottleSummary" is also mentioned later, but is the same as above
	var format, subject string

	subject = getWithDefault("_SUBJECT", conf, defaultSubject[_SUBJECT])

	if _, ok := conf["_FORMAT"]; ok {
		format = conf["_FORMAT"]
	} else if _, ok = conf["_ALERT"]; ok {
		switch conf["_ALERT_TYPE"] {
		case "Alert":
			format = getWithDefault("_ALERT_FORMAT", conf, defaultFormat[_ALERT_FORMAT])
			subject = getWithDefault("_ALERT_SUBJECT", conf, defaultSubject[_ALERT_SUBJECT])
		case "Clear":
			format = getWithDefault("_CLEAR_FORMAT", conf, defaultFormat[_CLEAR_FORMAT])
			subject = getWithDefault("_CLEAR_SUBJECT", conf, defaultSubject[_CLEAR_SUBJECT])
		case "Suspend":
			format = getWithDefault("_SUSPEND_FORMAT", conf, defaultFormat[_SUSPEND_FORMAT])
			subject = getWithDefault("_SUSPEND_SUBJECT", conf, defaultSubject[_SUSPEND_SUBJECT])
		case "Resume":
			format = getWithDefault("_RESUME_FORMAT", conf, defaultFormat[_RESUME_FORMAT])
			subject = getWithDefault("_RESUME_SUBJECT", conf, defaultSubject[_RESUME_SUBJECT])
		case "ThrottleSummary":
			format = getWithDefault("_SUMMARY_FORMAT", conf, defaultFormat[_SUMMARY_FORMAT])
			subject = getWithDefault("_SUMMARY_SUBJECT", conf, defaultSubject[_SUMMARY_SUBJECT])
		default:
			format = defaultFormat[_FORMAT]
		}
	} else {
		format = defaultFormat[_FORMAT]
	}

	if !debug(conf) {
		keys := []string{"_FORMAT", "_ALERT_FORMAT", "_CLEAR_FORMAT", "_SUSPEND_FORMAT", "_RESUME_FORMAT", "_SUMMARY_FORMAT",
			"_SUBJECT", "_ALERT_SUBJECT", "_CLEAR_SUBJECT", "_SUSPEND_SUBJECT", "_RESUME_SUBJECT", "_SUMMARY_SUBJECT",
		}
		for _, key := range keys {
			delete(conf, key)
		}
	}

	body := replArgs(format, conf)
	m.SetGenHeader(mail.HeaderSubject, replArgs(subject, conf))
	m.SetBodyString(mail.TypeTextPlain, body)

	if err = d.DialAndSend(m); err != nil {
		log.Println(err)
		return 1
	}
	return 0
}

var replArgsRE = regexp.MustCompile(`%\([^\)]*\)`)

// substitute placeholder of the form %(XXX) for the value of XXX or empty and
// return the result as a new string
func replArgs(format string, conf EMailConfig) string {
	result := replArgsRE.ReplaceAllStringFunc(format, func(key string) string {
		// strip containing "%(...)" - as we are here, the regexp must have matched OK
		// so no further check required. No match returns empty string.
		return conf[key[2:len(key)-1]]
	})

	return result
}

//export GoSendMail
func GoSendMail(n C.int, args **C.char) C.int {
	return C.int(protect("GoSendMail", func() int { return goSendMail(parseArgs(goArgs(n, args))) }))
}

func goSendMail(conf EMailConfig) int {
	d, err := dialServer(conf)
	if err != nil {
		log.Println(err)
		return 1
	}

	m, err := setupMail(conf)
	if err != nil {
		log.Println(err)
		return 1
	}

	// The subject follows the same rules as the original SendMail function
	subject := getWithDefault("_SUBJECT", conf, defaultSubject[_SUBJECT])

	// there is a default template that contains embedded tests for which type of
	// alert, if any. This can be overridden with a template file or a template string
	//
	// first grab a suitable Subject if this is an Alert, overridden below if
	// a template file or string is specified
	if _, ok := conf["_ALERT"]; ok {
		switch conf["_ALERT_TYPE"] {
		case "Alert":
			subject = getWithDefault("_ALERT_SUBJECT", conf, defaultSubject[_ALERT_SUBJECT])
		case "Clear":
			subject = getWithDefault("_CLEAR_SUBJECT", conf, defaultSubject[_CLEAR_SUBJECT])
		case "Suspend":
			subject = getWithDefault("_SUSPEND_SUBJECT", conf, defaultSubject[_SUSPEND_SUBJECT])
		case "Resume":
			subject = getWithDefault("_RESUME_SUBJECT", conf, defaultSubject[_RESUME_SUBJECT])
		case "ThrottleSummary":
			subject = getWithDefault("_SUMMARY_SUBJECT", conf, defaultSubject[_SUMMARY_SUBJECT])
		}
	}

	// run the subject through text template to allow variable subjects
	subjtmpl := template.New("subject")
	subjtmpl, err = subjtmpl.Parse(subject)
	if err == nil {
		var subjbuf bytes.Buffer
		err = subjtmpl.Execute(&subjbuf, conf)
		if err == nil {
			subject = subjbuf.String()
		}
	}

	m.SetGenHeader(mail.HeaderSubject, replArgs(subject, conf))

	tmpl := template.New("text")
	if _, ok := conf["_TEMPLATE_TEXT_FILE"]; ok {
		tmpl, err = tmpl.ParseFiles(conf["_TEMPLATE_TEXT_FILE"])
	} else if _, ok := conf["_TEMPLATE_TEXT"]; ok {
		tmpl, err = tmpl.Parse(conf["_TEMPLATE_TEXT"])
	} else {
		tmpl, err = tmpl.Parse(defTextTemplate)
	}

	if err != nil {
		log.Println(err)
		return 1
	}

	// save a text only flag now so we can delete the key
	textOnly := false
	_, textOnly = conf["_TEMPLATE_TEXT_ONLY"]

	var html *htmltemplate.Template

	// conditionally set-up non-text templates
	if !textOnly {
		html = htmltemplate.New("base")
		var contents string

		if _, ok := conf["_TEMPLATE_HTML_FILE"]; ok {
			contents, err = readFileString(conf["_TEMPLATE_HTML_FILE"])
			if err != nil {
				log.Println(err)
				return 1
			}
		} else if _, ok := conf["_TEMPLATE_HTML"]; ok {
			contents = conf["_TEMPLATE_HTML"]
		} else {
			contents = defHTMLTemplate
		}
		html, err = html.New("html").Parse(contents)
		if err != nil {
			log.Println(err)
			return 1
		}

		if _, ok := conf["_TEMPLATE_CSS_FILE"]; ok {
			contents, err = readFileString(conf["_TEMPLATE_CSS_FILE"])
			if err != nil {
				log.Println(err)
				return 1
			}
		} else if _, ok := conf["_TEMPLATE_CSS"]; ok {
			contents = conf["_TEMPLATE_CSS"]
		} else {
			contents = defCSSTemplate
		}
		html, err = html.New("css").Parse(contents)
		if err != nil {
			log.Println(err)
			return 1
		}

		// if _TEMPLATE_LOGO_FILE is defined, load that, else use embedded
		if logopath, ok := conf["_TEMPLATE_LOGO_FILE"]; ok {
			logofile, err := os.Open(logopath)
			if err != nil {
				log.Println(err)
				return 1
			}
			defer logofile.Close()
			if err := m.EmbedReader("logo.png", logofile); err != nil {
				log.Println(err)
				return 1
			}
		} else {
			m.EmbedReadSeeker("logo.png", bytes.NewReader(logo))
		}
	}

	if !debug(conf) {
		keys := []string{
			"_TEMPLATE_TEXT", "_TEMPLATE_TEXT_FILE",
			"_TEMPLATE_HTML", "_TEMPLATE_HTML_FILE",
			"_TEMPLATE_CSS", "_TEMPLATE_CSS_FILE",
			"_TEMPLATE_TEXT_ONLY", "_TEMPLATE_LOGO_FILE",
			"_SUBJECT", "_ALERT_SUBJECT", "_CLEAR_SUBJECT",
			"_SUSPEND_SUBJECT", "_RESUME_SUBJECT", "_SUMMARY_SUBJECT",
		}
		for _, key := range keys {
			delete(conf, key)
		}
	}

	// now that we've removed meta params, execute the templates and add the output to
	// the email

	var output bytes.Buffer
	err = tmpl.Execute(&output, conf)
	if err != nil {
		log.Println(err)
		return 1
	}
	m.SetBodyString(mail.TypeTextPlain, output.String())

	if !textOnly {
		var htmlBody bytes.Buffer
		err = html.ExecuteTemplate(&htmlBody, "html", conf)
		if err != nil {
			log.Println(err)
			return 1
		}
		m.AddAlternativeString(mail.TypeTextHTML, htmlBody.String())
	}

	err = d.DialAndSend(m)
	if err != nil {
		log.Println(err)
		return 1
	}
	return 0
}

type cardElement struct {
	Type   string `json:"type"`
	Text   string `json:"text,omitempty"`
	Weight string `json:"weight,omitempty"`
	Size   string `json:"size,omitempty"`
	Wrap   bool   `json:"wrap,omitempty"`
}

//export GoSendToMsTeamsWorkflow
func GoSendToMsTeamsWorkflow(n C.int, args **C.char) C.int {
	return C.int(protect("GoSendToMsTeamsWorkflow", func() int { return goSendToMsTeamsWorkflow(parseArgs(goArgs(n, args))) }))
}

func goSendToMsTeamsWorkflow(conf EMailConfig) int {
	if _, ok := conf["_TO"]; !ok || len(conf["_TO"]) == 0 {
		log.Println("ERR: No MsTeams Workflow URLs defined.")
		return 1
	}

	var webhooks []string
	for s := range strings.SplitSeq(conf["_TO"], "|") {
		trimmedAddr := strings.TrimSpace(s)
		if webhookValid(trimmedAddr) {
			if !slices.Contains(webhooks, trimmedAddr) {
				webhooks = append(webhooks, trimmedAddr)
			}
		} else {
			log.Printf("WARN: msTeams webhook (%s) is not valid. Ignoring it.", trimmedAddr)
		}
	}

	if len(webhooks) == 0 {
		log.Println("ERR: No valid msTeams webhooks defined in _TO. Abort GoSendToMsTeamsChannel()")
		return 1
	}

	var subject string
	subject = defaultMsTeamsSubject[_SUBJECT]
	if _, ok := conf["_SUBJECT"]; ok && len(conf["_SUBJECT"]) != 0 {
		subject = getWithDefault("_SUBJECT", conf, defaultMsTeamsSubject[_SUBJECT])
	} else if _, ok = conf["_ALERT"]; ok {
		switch conf["_ALERT_TYPE"] {
		case "Alert":
			subject = getWithDefault("_ALERT_SUBJECT", conf, defaultMsTeamsSubject[_ALERT_SUBJECT])
		case "Clear":
			subject = getWithDefault("_CLEAR_SUBJECT", conf, defaultMsTeamsSubject[_CLEAR_SUBJECT])
		case "Suspend":
			subject = getWithDefault("_SUSPEND_SUBJECT", conf, defaultMsTeamsSubject[_SUSPEND_SUBJECT])
		case "Resume":
			subject = getWithDefault("_RESUME_SUBJECT", conf, defaultMsTeamsSubject[_RESUME_SUBJECT])
		case "ThrottleSummary":
			subject = getWithDefault("_SUMMARY_SUBJECT", conf, defaultMsTeamsSubject[_SUMMARY_SUBJECT])
		default:
			subject = getWithDefault("_SUBJECT", conf, defaultMsTeamsSubject[_SUBJECT])
		}
	}

	subjtmpl := template.New("subject")
	if tmpl, err := subjtmpl.Parse(subject); err == nil {
		var subjbuf bytes.Buffer
		if err = tmpl.Execute(&subjbuf, conf); err == nil {
			subject = subjbuf.String()
		}
	}
	header := replArgs(subject, conf)

	var htmltmpl *htmltemplate.Template
	var texttmpl *template.Template
	var textOnly, useHtmlTmpl bool
	var htmlOutput, textOutput bytes.Buffer
	var contents string
	var body string
	var err error

	_, textOnly = conf["_TEMPLATE_TEXT_ONLY"]

	if val, ok := conf["_TEMPLATE_HTML_FILE"]; ok && len(val) != 0 {
		useHtmlTmpl = true
		contents, err = readFileString(val)
		if err == nil {
			htmltmpl, err = htmltemplate.New("html").Parse(contents)
		}
	} else if val, ok := conf["_TEMPLATE_HTML"]; ok && len(val) != 0 {
		useHtmlTmpl = true
		htmltmpl, err = htmltemplate.New("html").Parse(val)
	} else if val, ok := conf["_TEMPLATE_TEXT_FILE"]; ok && len(val) != 0 {
		useHtmlTmpl = false
		texttmpl, err = template.ParseFiles(val)
	} else if val, ok := conf["_TEMPLATE_TEXT"]; ok && len(val) != 0 {
		useHtmlTmpl = false
		texttmpl, err = template.New("text").Parse(val)
	} else if val, ok := conf["_FORMAT"]; ok && len(val) != 0 {
		if textOnly {
			useHtmlTmpl = false
			texttmpl, err = template.New("text").Parse(val)
		} else {
			useHtmlTmpl = true
			htmltmpl, err = htmltemplate.New("html").Parse(val)
		}
	} else if textOnly {
		useHtmlTmpl = false
		texttmpl, err = template.New("text").Parse(defMsTeamsTextTemplate)
	} else {
		useHtmlTmpl = true
		htmltmpl, err = htmltemplate.New("html").Parse(defMsTeamsHTMLTemplate)
	}

	if err != nil {
		log.Println("ERR: Template parsing failed. Abort.", err)
		return 1
	}

	if useHtmlTmpl {
		err = htmltmpl.ExecuteTemplate(&htmlOutput, "html", conf)
		body = replArgs(htmlOutput.String(), conf)
	} else {
		err = texttmpl.Execute(&textOutput, conf)
		body = replArgs(textOutput.String(), conf)
	}

	if err != nil {
		log.Println("ERR: Template execution failed. Abort.", err)
		return 1
	}

	type adaptiveCardPayload struct {
		Type        string `json:"type"`
		Attachments []struct {
			ContentType string `json:"contentType"`
			Content     struct {
				Schema  string           `json:"$schema"`
				Type    string           `json:"type"`
				Version string           `json:"version"`
				Body    []map[string]any `json:"body"`
			} `json:"content"`
		} `json:"attachments"`
	}

	payload := adaptiveCardPayload{Type: "message"}
	payload.Attachments = make([]struct {
		ContentType string `json:"contentType"`
		Content     struct {
			Schema  string           `json:"$schema"`
			Type    string           `json:"type"`
			Version string           `json:"version"`
			Body    []map[string]any `json:"body"`
		} `json:"content"`
	}, 1)

	payload.Attachments[0].ContentType = "application/vnd.microsoft.card.adaptive"
	payload.Attachments[0].Content.Schema = "http://adaptivecards.io/schemas/adaptive-card.json"
	payload.Attachments[0].Content.Type = "AdaptiveCard"
	payload.Attachments[0].Content.Version = "1.5"

	headerBlock := map[string]any{
		"type":   "TextBlock",
		"text":   header,
		"weight": "Bolder",
		"size":   "Medium",
		"wrap":   true,
	}

	var bodyBlocks []map[string]any
	trimmedBody := strings.TrimSpace(body)

	if strings.HasPrefix(trimmedBody, "[") && strings.HasSuffix(trimmedBody, "]") {
		err := json.Unmarshal([]byte(trimmedBody), &bodyBlocks)
		if err != nil {
			log.Printf("WARN: Template looked like JSON but failed to parse: %v. Using as plain text.", err)
			bodyBlocks = []map[string]any{
				{"type": "TextBlock", "text": body, "wrap": true},
			}
		}
	} else {
		bodyBlocks = []map[string]any{
			{"type": "TextBlock", "text": body, "wrap": true},
		}
	}

	payload.Attachments[0].Content.Body = append([]map[string]any{headerBlock}, bodyBlocks...)

	jsonValue, err := json.Marshal(payload)
	if err != nil {
		log.Println("ERR: Cannot generate JSON data for Workflow API.", err)
		return 1
	}

	timeoutStr := getWithDefault("_TIMEOUT", conf, strconv.Itoa(DefaultMsTeamsTimeout))
	timeout, err := strconv.Atoi(timeoutStr)
	if err != nil || timeout <= 0 {
		timeout = DefaultMsTeamsTimeout
	}

	if sent := postWebhooks(webhookClient(time.Duration(timeout)*time.Millisecond), webhooks, jsonValue); sent == 0 {
		log.Println("ERR: GoSendToMsTeamsWorkflow() failed to send to any Workflow.")
		return 1
	}
	log.Println("INFO: GoSendToMsTeamsChannel() (Workflow) completed.")
	return 0
}

// postClient returns a copy of client that does not follow a redirect
// that changes the POST to a GET, which the standard library does for a
// 301, 302 or 303 status. The message would not be delivered, but the
// GET could return a success status, so the redirecting response is
// returned instead, and is not accepted. A 307 or 308 redirect, which
// repeats the POST, is followed.
func postClient(client *http.Client) *http.Client {
	c := *client
	next := client.CheckRedirect
	c.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if req.Response != nil {
			switch req.Response.StatusCode {
			case http.StatusMovedPermanently, http.StatusFound, http.StatusSeeOther:
				return http.ErrUseLastResponse
			}
		}
		if next != nil {
			return next(req, via)
		}
		if len(via) >= 10 {
			return errors.New("stopped after 10 redirects")
		}
		return nil
	}
	return &c
}

// postWebhooks posts the JSON to each of the webhooks and returns how
// many accepted it, which is the number that returned a successful
// status
func postWebhooks(client *http.Client, webhooks []string, jsonValue []byte) (sent int) {
	client = postClient(client)
	for _, webhook := range webhooks {
		// each request has its own body
		request, err := http.NewRequestWithContext(context.Background(), http.MethodPost, webhook, bytes.NewReader(jsonValue))
		if err != nil {
			log.Printf("ERR: Request creation failed for %s: %v", webhook, err)
			continue
		}
		request.Header.Set("Content-Type", "application/json")
		resp, err := client.Do(request)
		if err != nil {
			log.Printf("ERR: HTTP POST to Workflow failed (target %s): %v", webhook, err)
			continue
		}
		_, _ = io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		if resp.StatusCode >= 300 && resp.StatusCode < 400 {
			log.Printf("ERR: Workflow (target %s) redirected the message to %q (status %d), which would not deliver it, so it was not sent", webhook, resp.Header.Get("Location"), resp.StatusCode)
			continue
		}
		if resp.StatusCode < 200 || resp.StatusCode > 299 {
			log.Printf("ERR: Workflow (target %s) did not accept the message, status %d", webhook, resp.StatusCode)
			continue
		}
		log.Printf("INFO: Message sent to Workflow %s, status %d\n", webhook, resp.StatusCode)
		sent++
	}
	return
}
