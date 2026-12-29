package site

import (
	"fmt"
	"math"
	"net/url"
	"path"
	"strconv"
	"strings"
)

// Paid tiers. Plans are rows (table plans), edited by admins at /admin/pelan.
// BCL payments become subscriptions in bcl.go. The questions they bought are
// answered on askjea.com now; this site only records the payments.

const minBCLKey = 32 // shortest BCL_WEBHOOK_KEY

// Plan is one row of the plans table.
type Plan struct {
	ID               int64
	Name             string
	PriceSen         int
	MonthlyQuestions int // 0 = unlimited
	Days             int
	BCLLink          string
	Active           bool
	Sort             int
}

// Price is "RM29" or "RM29.50".
func (p Plan) Price() string { return formatRM(p.PriceSen) }

// PriceInput is the price as the admin form edits it: "29" or "29.50", no "RM".
func (p Plan) PriceInput() string { return strings.TrimPrefix(formatRM(p.PriceSen), "RM") }

// Quota is the questions-per-month line of a plan card.
func (p Plan) Quota() string {
	if p.MonthlyQuestions == 0 {
		return "Soalan tanpa had setiap bulan"
	}
	return fmt.Sprintf("%d soalan sebulan", p.MonthlyQuestions)
}

// Duration is the length of one purchase.
func (p Plan) Duration() string { return fmt.Sprintf("%d hari", p.Days) }

func formatRM(sen int) string {
	if sen%100 == 0 {
		return fmt.Sprintf("RM%d", sen/100)
	}
	return fmt.Sprintf("RM%d.%02d", sen/100, sen%100)
}

// parseRM reads "29", "29.5" or "29.50" as sen. ok is false for anything else
// (signs, thousands separators, more than two decimals).
func parseRM(s string) (sen int, ok bool) {
	whole, frac, dotted := strings.Cut(strings.TrimSpace(s), ".")
	if whole == "" || len(frac) > 2 || dotted && frac == "" || strings.Trim(whole+frac, "0123456789") != "" {
		return 0, false
	}
	frac += strings.Repeat("0", 2-len(frac))
	n, err := strconv.Atoi(whole + frac)
	return n, err == nil && n <= math.MaxInt32
}

// bclSlug is the last path part of a BCL form address, lowercased, with a
// query string and trailing slash ignored; BCL's form list names forms by it.
func bclSlug(link string) string {
	u, err := url.Parse(strings.TrimSpace(link))
	if err != nil {
		return ""
	}
	p := strings.Trim(u.Path, "/")
	if p == "" {
		return ""
	}
	return strings.ToLower(path.Base(p))
}

// validBCLLink accepts only https://bcl.my or https://<merchant>.bcl.my form addresses.
func validBCLLink(link string) bool {
	u, err := url.Parse(link)
	if err != nil || u.Scheme != "https" || u.User != nil || bclSlug(link) == "" {
		return false
	}
	h := strings.ToLower(u.Hostname())
	return h == "bcl.my" || strings.HasSuffix(h, ".bcl.my")
}

const planCols = `id, name, price_sen, monthly_questions, days, bcl_link, active, sort`

// plans lists every plan, by sort then id.
func (s *Server) plans() ([]Plan, error) {
	rows, err := s.db.Query(`SELECT ` + planCols + ` FROM plans ORDER BY sort, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Plan
	for rows.Next() {
		var p Plan
		if err := rows.Scan(&p.ID, &p.Name, &p.PriceSen, &p.MonthlyQuestions, &p.Days, &p.BCLLink, &p.Active, &p.Sort); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}
