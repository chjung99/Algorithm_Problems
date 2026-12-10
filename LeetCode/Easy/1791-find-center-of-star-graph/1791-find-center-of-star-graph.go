func findCenter(edges [][]int) int {
    m := make(map[int]int)

    for _, edge := range edges {
        x, y := edge[0], edge[1]
        m[x]++
        m[y]++
    }

    maxCnt := -1
    maxKey := -1
    for k, v := range m {
        if maxKey == -1 {
            maxCnt = v
            maxKey = k
            continue
        }

        if maxCnt < v {
            maxKey = k
            maxCnt = v
        }
    }
    return maxKey
}