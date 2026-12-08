package parser

// TreeSitterNodeKind is the enum type used
// insted of raw strings (i don't like hardcoded strings everywhere)
type TreeSitterNodeKind int

const (
	Unknown                 TreeSitterNodeKind = iota
	VarDeclaration                             // var_declaration
	ConstDeclaration                           // const_declaration
	FunctionDeclaration                        // function_declaration
	TypeDeclaration                            // type_declaration
	BuiltinType                                // builtin_type
	PointerType                                // pointer_type
	Identifier                                 // identifier
	IntegerLiteral                             // integer_literal
	FloatLiteral                               // float_literal
	BoolLiteral                                // bool_literal
	ReturnStatement                            // return_statement
	FunctionCallExpression                     // function_call_expression, function_call_statement
	BinaryExpression                           // binary_expression
	ParenthesizedExpression                    // parenthesized_expression
	UnaryExpression                            // unary_expression
	AssignmentStatement                        // assignment_statement
	Annotation                                 // annotation
	AnnotationArgument                         // annotation_argument
	FunctionType                               // function_type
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
	case "type_declaration":
		return TypeDeclaration
	case "builtin_type":
		return BuiltinType
	case "pointer_type":
		return PointerType
	case "identifier":
		return Identifier
	case "integer_literal":
		return IntegerLiteral
	case "float_literal":
		return FloatLiteral
	case "bool_literal":
		return BoolLiteral
	case "return_statement":
		return ReturnStatement
	case "function_call_expression", "function_call_statement":
		return FunctionCallExpression
	case "binary_expression":
		return BinaryExpression
	case "parenthesized_expression":
		return ParenthesizedExpression
	case "unary_expression":
		return UnaryExpression
	case "assignment_statement":
		return AssignmentStatement
	case "annotation":
		return Annotation
	case "annotation_argument":
		return AnnotationArgument
	case "function_type":
		return FunctionType
	}
	return Unknown
}
