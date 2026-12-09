func sortSentence(s string) string {
    words := strings.Split(s, " ")
    out := ""

    slices.SortFunc(words, func(a, b string) int {
        return cmp.Compare(a[len(a)-1], b[len(b)-1])
    })

    for _, word := range words {
        if len(out) != 0 {
            out += " "
        }
        out += word[:len(word)-1]
    }

    return out
}