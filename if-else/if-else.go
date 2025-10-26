package main

import "fmt"

func main() {
	if 7%2 == 0 {
		fmt.Println("7 သည် စုံ ဂဏန်းဖြစ်ပါတယ်")
	} else {
		fmt.Println("7 သည် မ ဂဏန်းဖြစ်ပါတယ်")
	}

	if 8%4 == 0 {
		fmt.Println("8 ကို 4 နှင့်စားနိုင်ပါတယ်")
	}

	if num := 9; num < 0 {
		fmt.Println(num, "က အနှုတ်တစ်ခု ဖြစ်ပါတယ်")
	} else if num < 10 {
		fmt.Println(num, "က ဂဏန်းတစ်ခုဘဲရှိပါတယ်")
	} else {
		fmt.Println(num, "က ဂဏန်းအများကြီးရှိပါတယ်")
	}
}
