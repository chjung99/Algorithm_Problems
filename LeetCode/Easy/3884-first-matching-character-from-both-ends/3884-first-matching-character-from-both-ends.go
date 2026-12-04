func firstMatchingIndex(s string) int {
    idx := -1
    n := len(s)
    for i := 0; i < n; i++ {
        if s[i] == s[n-i-1] {
            return i
        }
    }

    return idx
}