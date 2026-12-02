# Trim spare capacity with TrimCapacity

How do you replace a slice through a pointer when its capacity exceeds its length?

```go
func TrimCapacity(numbers *[]int)
```

## Requirements

- If the slice is non-empty and its capacity exceeds its length, replace it with a slice whose capacity equals its length and whose backing array is independent of the original.
- Preserve all elements and their order.
- If `numbers` is nil, the slice is empty, or capacity already equals length, return without making changes.

## Example

For a slice with values `[]int{3, 1, 8}`, length `3`, and capacity `9`, calling `TrimCapacity(&values)` preserves the three values and leaves both length and capacity equal to `3`.

## Solution

[Read the solution](solution/).
