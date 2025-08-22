package validator

type Validator struct {
	Error map[string][]string
}

func New() *Validator {
	return &Validator{
		Error: make(map[string][]string),
	}
}

func (v *Validator) Check(ok bool, title, message string) {
	if !ok {
		v.Error[title] = append(v.Error[title], message)
	}
}

func (v *Validator) Valid() bool {
	return len(v.Error) == 0
}
