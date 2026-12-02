# Swap two elements with SwapElements

How do you safely exchange the elements at two indices through a slice pointer?

```go
func SwapElements(numbers *[]int, i, j int)
```

## Requirements

- Swap the elements at `i` and `j` in the existing backing array.
- Leave the slice unchanged if `numbers` is nil or either index is negative or at least the slice's length.

## Example

Starting with `values := []int{7, 2, 6}`, calling `SwapElements(&values, 0, 2)` leaves `values` equal to `[]int{6, 2, 7}`. Calling `SwapElements(&values, 0, 3)` leaves it unchanged.

## Solution

[Read the solution](solution/).
