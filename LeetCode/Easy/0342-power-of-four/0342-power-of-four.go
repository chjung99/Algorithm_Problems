func isPowerOfFour(n int) bool {
    const evenMask = 0x55555555
    if n <= 0 {
        return false
    }
    if n & (n-1) != 0 {
        return false
    }
    if n & evenMask == 0 {
        return false
    }
    return true
}