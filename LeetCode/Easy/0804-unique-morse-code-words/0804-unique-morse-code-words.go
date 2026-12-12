func uniqueMorseRepresentations(words []string) int {
    mos := []string{".-","-...","-.-.","-..",".","..-.","--.","....","..",".---","-.-",".-..","--","-.","---",".--.","--.-",".-.","...","-","..-","...-",".--","-..-","-.--","--.."}
    
    m := make(map[string]bool)
    cnt := 0

    for _, word := range words {
        rep := ""
        for _, ch := range word {
            rep += mos[int(ch-'a')]
        }
        exist, _ := m[rep]
        if !exist {
            m[rep] = true
            cnt++
        }
    }
    return cnt
}