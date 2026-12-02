# Find the minimum with FindMin

How do you read a slice through a pointer and return its smallest integer?

```go
func FindMin(numbers *[]int) int
```

## Requirements

- Return the smallest element without modifying the slice.
- Return `0` if `numbers` is nil or the slice is empty.

## Example

For `values := []int{6, -4, 9, -2}`, `FindMin(&values)` returns `-4`.

## Solution

[Read the solution](solution/).
