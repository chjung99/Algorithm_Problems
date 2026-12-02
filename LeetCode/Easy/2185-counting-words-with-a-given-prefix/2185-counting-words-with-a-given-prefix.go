func prefixCount(words []string, pref string) int {
    cnt := 0

    for _, word := range words {
        match := true
        if len(word) < len(pref) {
            continue
        }
        for i := 0; i < len(pref); i++ {
            if word[i] != pref[i] {
                match = false
            }
        }
        if match {
            cnt++
        }
    }
    return cnt
}