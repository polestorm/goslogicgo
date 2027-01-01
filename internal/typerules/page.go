package typerules

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

var words = regexp.MustCompile(`[\pL\d_]+|\s+|[^\pL\d_\s]+`)

// mathForm writes a form: its parts in italics and the words of the language in a typewriter face.
func mathForm(text string, parts [][2]string) string {
	var b strings.Builder
	for _, w := range words.FindAllString(text, -1) {
		switch {
		case strings.TrimSpace(w) == "":
			b.WriteString(`\ `)
		case slices.ContainsFunc(parts, func(p [2]string) bool { return p[0] == w }):
			b.WriteString(w)
		default:
			b.WriteString(`\mathtt{` + strings.NewReplacer("{", `\{`, "}", `\}`, "_", `\_`).Replace(w) + "}")
		}
	}
	return b.String()
}

func mathTerm(t string) string {
	if isVar(t) {
		return t
	}
	return `\text{` + t + `}`
}

// math writes the relation with these types in its places: by its sign when it has one, otherwise by its words.
func (c *Relation) math(terms []string) string {
	shape := c.Sign
	if shape == "" {
		for _, w := range c.Shape {
			if w == "" {
				shape += " # "
			} else {
				shape += `\ \text{` + w + `}\ `
			}
		}
		shape = strings.TrimSpace(shape)
	}
	for _, t := range terms {
		shape = strings.Replace(shape, "#", mathTerm(t), 1)
	}
	return shape
}

func (r *Rules) mathRule(u *Rule) string {
	var above, below []string
	for _, c := range u.Conds {
		switch c.Kind {
		case "type":
			above = append(above, `\Gamma \vdash `+c.Part+` : `+mathTerm(c.Terms[0]))
		case "relation":
			above = append(above, c.Rel.math(c.Terms))
		case "known":
			above = append(above, `(`+c.Part+` : `+mathTerm(c.Terms[0])+`) \in \Gamma`)
		case "new":
			above = append(above, c.Part+` \notin \Gamma_{\text{block}}`)
		case "check":
			above = append(above, `\Gamma \vdash `+c.Part)
		}
	}
	for _, f := range u.Forms {
		s := `\Gamma \vdash ` + mathForm(f, u.Parts)
		if u.Type != "" {
			s += ` : ` + mathTerm(u.Type)
		}
		if u.Add != nil {
			s += ` \;\Rightarrow\; \Gamma,\ ` + u.Add[0] + ` : ` + mathTerm(u.Add[1])
		}
		below = append(below, s)
	}
	var notes []string
	for _, p := range u.Parts {
		if len(u.Conds) == 0 {
			notes = append(notes, p[0]+`\text{ is `+p[1]+`}`)
		}
	}
	above = append(above, notes...)
	return `\dfrac{` + strings.Join(above, ` \qquad `) + `}{` + strings.Join(below, ` \qquad `) + `}`
}

// Page writes the rules as a Markdown page in the notation of mathematics, under the given beginning.
func (r *Rules) Page(intro string) string {
	var b strings.Builder
	b.WriteString(strings.TrimSpace(intro) + "\n\n## Types\n\n")
	fmt.Fprintf(&b, "The types are %s.\n\n| Group | Types |\n|---|---|\n", strings.Join(r.Types, ", "))
	for _, g := range r.Groups {
		fmt.Fprintf(&b, "| %s | %s |\n", g.Name, strings.Join(g.Types, ", "))
	}
	b.WriteString("\n## Relations\n")
	for _, rel := range r.Relations {
		name := ""
		letters := []string{"S", "T", "U", "V"}
		var vars []string
		for _, w := range rel.Shape {
			if w == "" {
				w = letters[len(vars)]
				vars = append(vars, w)
			}
			name += " " + w
		}
		fmt.Fprintf(&b, "\n### %s\n\n```math\n\\begin{gathered}\n%s \\\\[1ex]\n", strings.TrimSpace(name), rel.math(vars)+` \quad \text{when one of these holds:}`)
		for _, f := range rel.Holds {
			line := rel.math(f.Terms)
			for _, c := range f.If {
				line += ` \quad (` + c[0] + ` \in ` + mathTerm(c[1]) + `)`
			}
			b.WriteString(line + ` \\` + "\n")
		}
		b.WriteString("\\end{gathered}\n```\n")
	}
	b.WriteString("\n## Rules\n")
	for _, u := range r.Rules {
		fmt.Fprintf(&b, "\n### %s\n\n```math\n%s\n```\n", u.Name, r.mathRule(u))
	}
	return b.String()
}
