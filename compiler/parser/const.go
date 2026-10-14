package parser

// TreeSitterNodeKind is the enum type used
// insted of raw strings (i don't like hardcoded strings everywhere)
type TreeSitterNodeKind int

const (
	Unknown             TreeSitterNodeKind = iota
	VarDeclaration                         // var_declaration
	ConstDeclaration                       // const_declaration
	FunctionDeclaration                    // function_declaration
)

// stringToKind return the corrisponding TreeSitterNodeKind
// of a certain string
func stringToKind(s string) TreeSitterNodeKind {
	switch s {
	case "var_declaration":
		return VarDeclaration
	case "const_declaration":
		return ConstDeclaration
	case "function_declaration":
		return FunctionDeclaration
	}
	return Unknown
}
