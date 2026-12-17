func isPerfectSquare(num int) bool {
    l := 0
    r := num + 1
    v := make(map[int]bool)

    for l < r {
        m := (l + r) / 2
        s := m * m

        if !v[m] {
            v[m] = true
        } else {
            break
        }

        if s == num {
            return true
        } else if s < num {
            l = m
        } else {
            r = m
        }

    }
    return false
}