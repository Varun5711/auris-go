// Package page takes the words out of a page's elements.
package page

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"golang.org/x/net/html"
)

// Hidden is whether an element's text isn't for reading. The parser keeps what's in noscript and iframe as text.
func Hidden(n *html.Node) bool {
	if n.Type != html.ElementNode {
		return false
	}
	switch n.Data {
	case "script", "style", "template", "noscript", "iframe":
		return true
	}
	return false
}

// Texts is an element's visible text as written, one piece for each text inside it.
func Texts(s *goquery.Selection) []string {
	var out []string
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.TextNode {
			out = append(out, n.Data)
			return
		}
		if Hidden(n) {
			return
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	for _, n := range s.Nodes {
		walk(n)
	}
	return out
}

// Lines is Texts with its spaces tidied and the empty ones left out.
func Lines(s *goquery.Selection) []string {
	var out []string
	for _, t := range Texts(s) {
		if t = strings.Join(strings.Fields(t), " "); t != "" {
			out = append(out, t)
		}
	}
	return out
}
