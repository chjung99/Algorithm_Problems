func onesMinusZeros(grid [][]int) [][]int {
    m := len(grid)
    n := len(grid[0])

    diff := make([][]int, m)
    for i := 0; i < m; i++ {
        diff[i] = make([]int, n)
    }

    onesRow := make([]int, m)
    zerosRow := make([]int, m)

    onesCol := make([]int, n)
    zerosCol := make([]int, n)

    for i := 0; i < m; i++ {
        ones := 0
        zeros := 0
        for j := 0; j < n; j++ {
            if grid[i][j] == 0 {
                zeros++
            }
            if grid[i][j] == 1 {
                ones++
            }
        }
        onesRow[i] = ones
        zerosRow[i] = zeros
    }

    for i := 0; i < n; i++ {
        ones := 0
        zeros := 0
        for j := 0; j < m; j++ {
            if grid[j][i] == 0 {
                zeros++
            }
            if grid[j][i] == 1 {
                ones++
            }
        }
        onesCol[i] = ones
        zerosCol[i] = zeros
    }

    for i := 0; i < m; i++ {
        for j := 0; j < n; j ++ {
            diff[i][j] = onesRow[i] + onesCol[j] - zerosRow[i] - zerosCol[j]
        }
    }
    return diff
}