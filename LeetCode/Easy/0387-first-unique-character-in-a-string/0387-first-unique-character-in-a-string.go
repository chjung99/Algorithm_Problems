func firstUniqChar(s string) int {
    m := make(map[rune]int)
    idx := -1
    for _, ch := range s {
        m[ch] += 1
    }

    for i, ch := range s {
        if m[ch] == 1 {
            idx = i
            break
        }
    }
    return idx
}