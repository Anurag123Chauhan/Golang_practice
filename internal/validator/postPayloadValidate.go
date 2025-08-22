package validator

import "fmt"

func ValidatePostPayload(v *Validator, title, content string, tags []string) {
	v.Check(title != "", "title", "must be provided")                              // required
	v.Check(len(title) <= 50, "title", "must not be more than 50 characters long") //length check

	v.Check(content != "", "content", "must be provided")                                // required
	v.Check(len(content) <= 500, "content", "must not be more than 500 characters long") //length check

	v.Check(len(tags) > 0, "tags", "must be provided")
	for i, tag := range tags {
		field := fmt.Sprintf("tags[%d]", i)
		v.Check(tag != "", field, "must not be empty") // required
	}
}
