pub type String <= struct {
    priv data [*]const char,
    priv size: uint

    fn new(s cstr) -> String {
        ...
    }

    fn is_empty(a self) -> bool 
};