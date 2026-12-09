func maxProfit(p []int) int {

	if len(p)==0{
		return 0
	}
	minPrice:=p[0]
	maxProfit :=0

  for i:=1; i<len(p) ;i++ {

     if p[i] < minPrice {
        minPrice = p[i]
	 }
     sellPrice := p[i]-minPrice
     
	 if sellPrice > maxProfit {
		maxProfit =sellPrice
	 }


  }
 return maxProfit



}
