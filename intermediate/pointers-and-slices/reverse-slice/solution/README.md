# ReverseSlice solution

See [the Go implementation](reverse_slice.go).

After checking the pointer, swap elements from opposite ends of the slice and move both indices toward the middle. Reading the slice through the pointer preserves access to the caller's backing array. The reversal takes O(n) time and O(1) extra space.
