type MinStack struct {
	v []interface{}

}

func Constructor() MinStack {
	return MinStack{
		v:[]interface{}{},
	}

}

func (t *MinStack) Push(val int) {
	t.v =append(t.v,val)


}

func (t *MinStack) Pop() {
	t.v=t.v[:len(t.v)-1]


}

func (t *MinStack) Top() int {
	lastV:=t.v[len(t.v)-1]
	return lastV.(int)

}

func (t *MinStack) GetMin() int {
	minV:=t.v[0].(int)
	for _,v:=range t.v{
		val:=v.(int)
		if val<minV{
			minV =val
		}
	}
	return minV

}
