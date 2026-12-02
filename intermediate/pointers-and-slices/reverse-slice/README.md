# Reverse the elements with ReverseSlice

How do you reverse a slice in place through a pointer?

```go
func ReverseSlice(numbers *[]int)
```

## Requirements

- Reverse the order of the elements in the existing backing array.
- If `numbers` is nil, return without making changes. Empty and single-element slices remain unchanged.

## Example

Starting with `values := []int{2, 8, 4, 9}`, calling `ReverseSlice(&values)` leaves `values` equal to `[]int{9, 4, 8, 2}`.

## Solution

[Read the solution](solution/).
