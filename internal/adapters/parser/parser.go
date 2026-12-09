// Package parser converts aoebuddy HTML pages into build orders.
package parser

import (
	"bytes"
	"fmt"
	"net/url"
	"path"
	"regexp"
	"strconv"
	"strings"

	"golang.org/x/net/html"

	"github.com/co0p/aoe2-trainer/internal/domain/buildorder"
)

// Parser converts aoebuddy HTML pages into build orders.
type Parser struct{}

// New returns a Parser.
func New() *Parser { return &Parser{} }

// Parse reads an HTML page and returns its build order.
func (p *Parser) Parse(page []byte, sourceURL string) (*buildorder.BuildOrder, error) {
	doc, err := html.Parse(bytes.NewReader(page))
	if err != nil {
		return nil, fmt.Errorf("parse html: %w", err)
	}
	source, err := url.Parse(sourceURL)
	if err != nil {
		return nil, fmt.Errorf("parse url: %w", err)
	}
	return parse(doc, source)
}

var (
	popPattern       = regexp.MustCompile(`(?i)(\d+)\s*pop`)
	villagerPattern  = regexp.MustCompile(`(?i)(\d+)\s*villagers?`)
	phaseCountSuffix = regexp.MustCompile(`(?i)\s*\d+\s+steps?$`)
)

func parse(doc *html.Node, source *url.URL) (*buildorder.BuildOrder, error) {
	id := path.Base(strings.TrimSuffix(source.Path, "/"))
	if id == "." || id == "/" || id == "" {
		return nil, fmt.Errorf("url has no build order id: %s", source)
	}

	order := &buildorder.BuildOrder{ID: id, SourceURL: source.String()}

	if h1 := find(doc, isTag("h1")); h1 != nil {
		order.Name = nodeText(h1)
	}
	if meta := find(doc, isMetaDescription); meta != nil {
		order.Summary = attr(meta, "content")
	}
	parseByline(doc, order)
	parseTarget(doc, order)

	var age string
	walk(doc, func(n *html.Node) bool {
		if n.Type != html.ElementNode {
			return true
		}
		if isTagWithClass("h3", "_phaseTitle")(n) {
			age = phaseName(nodeText(n))
			return true
		}
		if n.Data == "li" && attr(n, "data-step-index") != "" {
			order.Steps = append(order.Steps, parseStep(n, age))
			return false
		}
		return true
	})

	if order.Name == "" {
		return nil, fmt.Errorf("no build order name found")
	}
	if len(order.Steps) == 0 {
		return nil, fmt.Errorf("no build order steps found")
	}
	return order, nil
}

func parseByline(doc *html.Node, order *buildorder.BuildOrder) {
	byline := find(doc, isTagWithClass("p", "_byline"))
	if byline == nil {
		return
	}
	if strong := find(byline, isTag("strong")); strong != nil {
		order.Author = nodeText(strong)
	}
	if link := find(byline, isTag("a")); link != nil {
		order.GuideURL = attr(link, "href")
	}
}

func parseTarget(doc *html.Node, order *buildorder.BuildOrder) {
	dl := find(doc, isTag("dl"))
	if dl == nil {
		return
	}
	for child := dl.FirstChild; child != nil; child = child.NextSibling {
		if !isTag("div")(child) {
			continue
		}
		dt := find(child, isTag("dt"))
		if dt == nil {
			continue
		}
		values := textOfTag(child, "dd")
		switch nodeText(dt) {
		case "Target timing":
			for _, value := range values {
				if m := popPattern.FindStringSubmatch(value); m != nil {
					order.Target.Population, _ = strconv.Atoi(m[1])
				}
				if m := villagerPattern.FindStringSubmatch(value); m != nil {
					order.Target.Villagers, _ = strconv.Atoi(m[1])
				}
			}
		case "Feudal arrival":
			if len(values) > 0 {
				order.Target.FeudalTime = values[0]
			}
		}
	}
}

func parseStep(li *html.Node, age string) buildorder.Step {
	step := buildorder.Step{Age: age}

	if number := find(li, isTagWithClass("span", "_stepNumber")); number != nil {
		step.Number, _ = strconv.Atoi(nodeText(number))
	}

	if text := find(li, isTagWithClass("p", "_stepText")); text != nil {
		step.Text = nodeText(text)
	}

	if icon := find(li, isTag("img")); icon != nil {
		step.Icon = attr(icon, "title")
	}

	if villagers := find(li, isSpanWithTitle("Villagers")); villagers != nil {
		if value, ok := numberValue(villagers); ok {
			step.Villagers = &value
		}
	}

	split := buildorder.VillagerSplit{}
	var hasSplit bool
	fields := []struct {
		title string
		dst   *int
	}{
		{"Wood", &split.Wood},
		{"Food", &split.Food},
		{"Gold", &split.Gold},
		{"Stone", &split.Stone},
	}
	for _, field := range fields {
		span := find(li, isSpanWithTitle(field.title))
		if span == nil {
			continue
		}
		if value, ok := numberValue(span); ok {
			*field.dst = value
			hasSplit = true
		}
	}
	if hasSplit {
		step.VillagerSplit = &split
	}

	walk(li, func(n *html.Node) bool {
		if isTagWithClass("span", "_move")(n) {
			if move, ok := parseMove(attr(n, "aria-label")); ok {
				step.Moves = append(step.Moves, move)
			}
			return false
		}
		return true
	})

	return step
}

func parseMove(label string) (buildorder.Move, bool) {
	parts := strings.Split(label, "→")
	if len(parts) != 2 {
		return buildorder.Move{}, false
	}

	left := strings.TrimSpace(parts[0])
	to := strings.ToLower(strings.TrimSpace(parts[1]))
	if to == "" {
		return buildorder.Move{}, false
	}

	if strings.HasPrefix(left, "+") {
		amount, err := strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(left, "+")))
		if err != nil {
			return buildorder.Move{}, false
		}
		return buildorder.Move{Amount: amount, To: to}, true
	}

	fields := strings.Fields(left)
	if len(fields) < 2 {
		return buildorder.Move{}, false
	}
	amount, err := strconv.Atoi(fields[0])
	if err != nil {
		return buildorder.Move{}, false
	}
	return buildorder.Move{
		Amount: amount,
		From:   strings.ToLower(strings.Join(fields[1:], " ")),
		To:     to,
	}, true
}

func numberValue(n *html.Node) (int, bool) {
	text := nodeText(n)
	if text == "" {
		return 0, false
	}
	value, err := strconv.Atoi(text)
	if err != nil {
		return 0, false
	}
	return value, true
}

func phaseName(text string) string {
	return strings.TrimSpace(phaseCountSuffix.ReplaceAllString(text, ""))
}

func nodeText(n *html.Node) string {
	var b strings.Builder
	walk(n, func(c *html.Node) bool {
		if c.Type == html.TextNode {
			b.WriteString(c.Data)
			b.WriteByte(' ')
		}
		return true
	})
	return strings.Join(strings.Fields(b.String()), " ")
}

func textOfTag(n *html.Node, tag string) []string {
	var values []string
	walk(n, func(c *html.Node) bool {
		if isTag(tag)(c) {
			values = append(values, nodeText(c))
			return false
		}
		return true
	})
	return values
}

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func hasClassSuffix(n *html.Node, suffix string) bool {
	for _, class := range strings.Fields(attr(n, "class")) {
		if strings.HasSuffix(class, suffix) {
			return true
		}
	}
	return false
}

func isTag(tag string) func(*html.Node) bool {
	return func(n *html.Node) bool {
		return n.Type == html.ElementNode && n.Data == tag
	}
}

func isTagWithClass(tag, suffix string) func(*html.Node) bool {
	return func(n *html.Node) bool {
		return isTag(tag)(n) && hasClassSuffix(n, suffix)
	}
}

func isSpanWithTitle(title string) func(*html.Node) bool {
	return func(n *html.Node) bool {
		return isTag("span")(n) && attr(n, "title") == title
	}
}

func isMetaDescription(n *html.Node) bool {
	return n.Type == html.ElementNode && n.Data == "meta" && attr(n, "name") == "description"
}

func find(n *html.Node, match func(*html.Node) bool) *html.Node {
	var found *html.Node
	walk(n, func(c *html.Node) bool {
		if found != nil {
			return false
		}
		if match(c) {
			found = c
			return false
		}
		return true
	})
	return found
}

func walk(n *html.Node, fn func(*html.Node) bool) {
	if !fn(n) {
		return
	}
	for child := n.FirstChild; child != nil; child = child.NextSibling {
		walk(child, fn)
	}
}
