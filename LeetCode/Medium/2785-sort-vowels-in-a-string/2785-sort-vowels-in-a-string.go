func sortVowels(s string) string {

    vIdx := make([]int, 0)
    v := make([]rune, 0)
    runes := []rune(s)

    for i, ch := range s {
        if isVowel(ch) {
            vIdx = append(vIdx, i)
            v = append(v, ch)
        }
    }
    slices.Sort(v)
    cnt := 0

    for _, ch := range v {
        vPos := vIdx[cnt]
        runes[vPos] = ch
        cnt ++
    }
    
    return string(runes)
}

func isVowel(ch rune) bool {
    return ch == 'a' || ch == 'e' || ch == 'i' || ch == 'o' || ch == 'u' ||
    ch == 'A' || ch == 'E' || ch == 'I' || ch == 'O' || ch == 'U'
}