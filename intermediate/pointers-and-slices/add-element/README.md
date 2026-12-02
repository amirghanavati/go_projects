# Append an element with AddElement

How do you append an integer and update the caller's slice through a pointer?

```go
func AddElement(numbers *[]int, element int)
```

## Requirements

- Append `element` to the end and preserve the order of the existing elements.
- Reuse the backing array when it has room. If the slice is at capacity, appending may allocate a larger backing array.
- If `numbers` is nil, return without making changes. A non-nil pointer to a nil slice is a valid input.

## Example

Starting with `values := []int{8, 3}`, calling `AddElement(&values, 5)` leaves `values` equal to `[]int{8, 3, 5}`.

## Solution

[Read the solution](solution/).
