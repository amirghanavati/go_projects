# RemoveDuplicates solution

See [the Go implementation](remove_duplicates.go).

Scan left to right and use a map as a set of values already seen. Each first occurrence goes into the next write position in the original backing array. That position never gets ahead of the element being read, so later input remains available. Reslice through the pointer to update the caller's length.

The scan takes expected O(n) time and O(k) extra space for k distinct values. Nil pointers and slices shorter than two elements return before creating the map.
