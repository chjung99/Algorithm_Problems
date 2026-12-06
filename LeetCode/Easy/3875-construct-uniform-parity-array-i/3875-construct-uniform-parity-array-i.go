func uniformArray(nums1 []int) bool {
    n := len(nums1)
    
    even := true
    odd := true
    
    for i := 0; i < n; i++ {
        if nums1[i] % 2 == 0 {
            continue
        } else {
            flag := false
            for j := 0; j < n; j++ {
                if i == j {
                    continue
                }
                if (nums1[i] - nums1[j]) % 2 == 0 {
                    flag = true
                    break
                }
            }
            if flag {
                continue
            }
        }
        even = false
        break
    }

    for i := 0; i < n; i++ {
        if nums1[i] % 2 != 0 {
            continue
        } else {
            flag := false
            for j := 0; j < n; j++ {
                if i == j {
                    continue
                }
                if (nums1[i] - nums1[j]) % 2 != 0 {
                    flag = true
                    break
                }
            }
            if flag {
                continue
            }
        }
        odd = false
        break
    }
    return even || odd
}