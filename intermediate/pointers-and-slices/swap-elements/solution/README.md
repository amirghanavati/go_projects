# SwapElements solution

See [the Go implementation](swap_elements.go).

Check the pointer, then check both indices against the slice length before accessing either element. A simultaneous assignment exchanges the values in the existing backing array in O(1) time.
