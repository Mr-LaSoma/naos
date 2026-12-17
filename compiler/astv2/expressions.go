package astv2

// +-------------------------+
// | Zero values expressions |
// +-------------------------+

// ZeroValueExpression is the AST [Expression] used to handle
// non specified initial expressions to a variable declaration,
// so the compiler should create an expression with their zero value.
type ZeroValueExpression struct{ embeddedNode }

func (zve *ZeroValueExpression) Expression()    {}
func (zve *ZeroValueExpression) TSName() string { return "<none>" }
func (zve *ZeroValueExpression) String() string { return "@zero" }
