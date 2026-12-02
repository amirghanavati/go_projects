# Keep first occurrences with RemoveDuplicates

How do you remove repeated values in place and shorten the caller's slice?

```go
func RemoveDuplicates(numbers *[]int)
```

## Requirements

- Keep the first occurrence of each value in its original relative order.
- Store the retained values in the existing backing array and update the caller's slice length to the number of unique values.
- If `numbers` is nil, return without making changes.

## Example

Starting with `values := []int{4, 1, 4, 7, 1}`, calling `RemoveDuplicates(&values)` leaves `values` equal to `[]int{4, 1, 7}` with length `3`.

## Solution

[Read the solution](solution/).
