package typechecker

import (
	"fmt"

	"github.com/Mr-LaSoma/naos-scuola/ast"
)

// AnnotationSpec describes a known annotation: which shape of function
// it accepts and which arguments it allows.
//
// The three body-related fields are mutually informative:
//
//   - RequiresBody:   the function must have a body.
//   - ForbidsBody:    the function must be bodyless ("---").
//   - AllowsBodyless: the function may be bodyless. It skips the
//     default "function has no body" check, but does not force
//     bodyless-ness (a body, if present, is compiled normally).
type AnnotationSpec struct {
	Name           string
	RequiresBody   bool
	ForbidsBody    bool
	AllowsBodyless bool
	RequiredArgs   []string
	OptionalArgs   []string
	Excludes       []string
}

// knownAnnotations is the registry of every annotation the typechecker
// understands. Populate it with RegisterAnnotation (typically from
// init functions); the grammar already accepts any @name, the
// typechecker is the only gatekeeper.
var knownAnnotations = map[string]*AnnotationSpec{}

// RegisterAnnotation adds spec to the registry. It panics on a
// duplicate name, so two packages cannot silently fight over the same
// annotation.
//
// To add a new annotation:
//  1. call RegisterAnnotation here (or from a new init) with its spec
//  2. if the annotation needs argument-level type checking, extend
//     checkAnnotationArgs (rare; most annotations only need the
//     declarative fields above)
//  3. if the annotation changes codegen, teach codegen to look it up
//     via FindAnnotation(fd, "<name>")
func RegisterAnnotation(spec *AnnotationSpec) {
	if spec == nil || spec.Name == "" {
		panic("typechecker: RegisterAnnotation called with nil or unnamed spec")
	}
	if _, exists := knownAnnotations[spec.Name]; exists {
		panic(fmt.Sprintf("typechecker: annotation @%s is already registered", spec.Name))
	}
	knownAnnotations[spec.Name] = spec
}

// init registers every annotation built into the compiler.
func init() {
	RegisterAnnotation(&AnnotationSpec{
		Name:         "inline",
		RequiresBody: true,
		Excludes:     []string{"noinline"},
	})
	RegisterAnnotation(&AnnotationSpec{
		Name:         "noinline",
		RequiresBody: true,
		Excludes:     []string{"inline"},
	})
	RegisterAnnotation(&AnnotationSpec{
		Name:         "extern",
		ForbidsBody:  true,
		RequiredArgs: []string{"file"},
		OptionalArgs: []string{"name"},
	})
	// @builtin: a function whose implementation is provided by the
	// runtime / linker, not by the Naos source. A bodyless @builtin is
	// declared in LLVM and resolved at link time; a @builtin WITH a
	// body is compiled like a normal function (useful for builtins
	// that need a Naos fallback).
	RegisterAnnotation(&AnnotationSpec{
		Name:           "builtin",
		AllowsBodyless: true,
		Excludes:       []string{"inline", "noinline", "extern"},
	})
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
// it was set.
func AnnotationArg(ann *ast.Annotation, key string) (string, bool) {
	if ann == nil {
		return "", false
	}
	v, ok := ann.Args[key]
	return v, ok
}
