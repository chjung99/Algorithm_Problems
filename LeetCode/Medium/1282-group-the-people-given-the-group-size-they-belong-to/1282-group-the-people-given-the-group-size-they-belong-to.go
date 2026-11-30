func groupThePeople(groupSizes []int) [][]int {
    n := len(groupSizes)
    visit := make([]bool, n)
    group := make([][]int, 0)

    for i, size := range groupSizes {
        if visit[i] {
            continue
        }
        grp := make([]int, 0)
        grp = append(grp, i)
        visit[i] = true

        for j := 0; j < n; j++ {
            if len(grp) == size {
                break
            }
            if visit[j] {
                continue
            }
            if size == groupSizes[j] {
                visit[j] = true
                grp = append(grp, j)
            }
        }
        group = append(group, grp)
    }
    return group
}