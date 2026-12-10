func minEatingSpeed(piles []int, h int) int {
    left := 1
    
    // Find maximum pile to set maximum possible speed
    right := 0
    for _, pile := range piles {
        if pile > right {
            right = pile
        }
    }

    for left < right {
        m := left + (right-left)/2
        
        totalHours := 0 
        for _, pile := range piles {
            totalHours += (pile + m - 1) / m
        }
        
        if totalHours <= h {
            right = m 
        } else {
            left = m + 1
        }
    }

    return left
}