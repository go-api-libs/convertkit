package convertkit

func (e *Error) Error() string { return e.Err + ": " + e.Message }
