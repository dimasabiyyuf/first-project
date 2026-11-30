package main

import "fmt"

func main (){
	var n, i, commit int
	
	jumlah := 0
	streak := 0
	panjangStreak := 0
	
	fmt.Scan(&n)
	
	for i = 1; i <= n; i++ {
		fmt.Scan(&commit)
		jumlah = jumlah + commit
		
		if commit != 0 {
			streak = panjangStreak + 1
		}
		
	}
	fmt.Println(jumlah, streak)
}