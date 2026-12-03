func maxCoins(piles []int) int {
    coins := 0
    n := len(piles)
    slices.Sort(piles)
    slices.Reverse(piles)

    fmt.Println(piles)
    cnt := 0

    for i := 0; i < n-cnt; i = i+2 {
        fmt.Println(piles[i+1])
        coins += piles[i+1]
        cnt += 1
    }
    return coins
}