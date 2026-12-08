package typechecker

import "github.com/Mr-LaSoma/naos-scuola/ast"

// AnnotationSpec describes a known annotation: which form of function
// it accepts and which arguments it allows.
type AnnotationSpec struct {
	Name         string
	RequiresBody bool // must have a body
	ForbidsBody  bool // must be bodyless ("---")
	RequiredArgs []string
	OptionalArgs []string
	Excludes     []string
}

// knownAnnotations is the registry of every annotation the typechecker
// understands. Add to this map to introduce a new annotation; the
// grammar already accepts any @name, the typechecker is the only
// gatekeeper.
var knownAnnotations = map[string]*AnnotationSpec{
	"inline": {
		Name:         "inline",
		RequiresBody: true,
		Excludes:     []string{"noinline"},
	},
	"noinline": {
		Name:         "noinline",
		RequiresBody: true,
		Excludes:     []string{"inline"},
	},
	"extern": {
		Name:         "extern",
		ForbidsBody:  true,
		RequiredArgs: []string{"file"},
		OptionalArgs: []string{"name"},
	},
}

func (c *Checker) checkAnnotations(fd *ast.FunctionDeclaration) {
	seen := map[string]bool{}
	reported := map[string]bool{} // "a|b" with a<b, to report each conflict once

	for _, ann := range fd.Annotations {
		if seen[ann.Name] {
			c.errorf(ann.Span(), "duplicate annotation @%s", ann.Name)
			continue
		}
		seen[ann.Name] = true

		spec, ok := knownAnnotations[ann.Name]
		if !ok {
			c.errorf(ann.Span(), "unknown annotation @%s", ann.Name)
			continue
		}

		if spec.RequiresBody && fd.Body == nil {
			c.errorf(ann.Span(), "@%s requires a function with a body", ann.Name)
		}
		if spec.ForbidsBody && fd.Body != nil {
			c.errorf(ann.Span(), "@%s requires a bodyless function (end it with '---' instead of '{ ... }')", ann.Name)
		}

		c.checkAnnotationArgs(ann, spec)
		c.checkAnnotationExcludes(fd, ann, spec, reported)
	}

	if HasAnnotation(fd, "extern") {
		for _, p := range fd.Parameters {
			if p.IsConst {
				c.errorf(p.Span(), "@extern functions cannot have const parameters")
			}
		}
	}
}

// checkAnnotationExcludes reports a conflict when ann declares an
// exclusion toward another annotation that is also present on fd.
//
// The pair is keyed by sorted names so that @inline+@noinline produces
// exactly one diagnostic, not one per side.
func (c *Checker) checkAnnotationExcludes(
	fd *ast.FunctionDeclaration,
	ann *ast.Annotation,
	spec *AnnotationSpec,
	reported map[string]bool,
) {
	for _, other := range spec.Excludes {
		// If the excluded name is not a known annotation, its own
		// diagnostic ("unknown annotation @x") is the right one;
		// reporting a conflict here would just confuse the user.
		if _, known := knownAnnotations[other]; !known {
			continue
		}
		if FindAnnotation(fd, other) == nil {
			continue
		}

		a, b := ann.Name, other
		if a > b {
			a, b = b, a
		}
		key := a + "|" + b
		if reported[key] {
			continue
		}
		reported[key] = true

		c.errorf(ann.Span(), "@%s cannot be used together with @%s", ann.Name, other)
	}
}

func (c *Checker) checkAnnotationArgs(ann *ast.Annotation, spec *AnnotationSpec) {
	required := make(map[string]bool, len(spec.RequiredArgs))
	for _, k := range spec.RequiredArgs {
		required[k] = true
	}
	optional := make(map[string]bool, len(spec.OptionalArgs))
	for _, k := range spec.OptionalArgs {
		optional[k] = true
	}

	for k := range ann.Args {
		if !required[k] && !optional[k] {
			c.errorf(ann.Span(), "@%s does not accept argument %q", ann.Name, k)
		}
	}
	for k := range required {
		if _, ok := ann.Args[k]; !ok {
			c.errorf(ann.Span(), "@%s requires argument %q", ann.Name, k)
		}
	}
}

// HasAnnotation reports whether fd carries the annotation with the given name.
func HasAnnotation(fd *ast.FunctionDeclaration, name string) bool {
	return FindAnnotation(fd, name) != nil
}

// FindAnnotation returns the annotation with the given name, or nil.
func FindAnnotation(fd *ast.FunctionDeclaration, name string) *ast.Annotation {
	for _, a := range fd.Annotations {
		if a.Name == name {
			return a
		}
	}
	return nil
}

// AnnotationArg returns the value of an argument of ann, and whether
// it was set. Builtin annotations without arguments return ("", false).
func AnnotationArg(ann *ast.Annotation, key string) (string, bool) {
	if ann == nil {
		return "", false
	}
	v, ok := ann.Args[key]
	return v, ok
}
