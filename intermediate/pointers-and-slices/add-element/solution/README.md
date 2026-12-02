# AddElement solution

See [the Go implementation](add_element.go).

After checking the pointer, assign the result of `append` back through it so the caller sees the new length and any change to the backing array. When the slice has spare capacity, `append` reuses that array. A non-nil pointer to a nil slice can be used to append the first element.
