package resp

// todo: что это вообще?
func formSingleLine(s string) string {
	var clean bool
	for i := 0; i < len(s); i++ {
		if s[i] < ' ' {
			clean = true
			break
		}
	}
	if !clean {
		return s
	}
	b := []byte(s)
	for i := 0; i < len(b); i++ {
		if b[i] < ' ' {
			b[i] = ' '
		}
	}
	return string(b)
}
