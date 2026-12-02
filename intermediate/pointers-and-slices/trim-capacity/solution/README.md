# TrimCapacity solution

See [the Go implementation](trim_capacity.go).

When a non-empty slice has spare capacity, allocate a new slice with capacity equal to its current length and copy the elements into it. Assign the new slice through the pointer. The resulting backing array is independent, so changes through aliases of the old slice cannot affect it.

The copy takes O(n) time and O(n) space. A nil pointer, an empty slice, or a slice with no spare capacity returns without allocating.
