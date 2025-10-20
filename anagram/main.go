package main

import (
	"fmt"
	"strings"
)

type Person struct {
	Name string
	Age  int
}
func (p Person) String() string {
	return fmt.Sprintf("Person(Name: %s, Age: %d)", p.Name, p.Age)
}
func (p Person) greet() string {
	return fmt.Sprintf("Hello, my name is %s and I am %d years old.", p.Name, p.Age)
}

func isAnagram(s1, s2 string) bool {

	s1 = strings.ToLower(s1); s2 = strings.ToLower(s2)
	s1 = strings.ReplaceAll(s1, " ", ""); s2 = strings.ReplaceAll(s2, " ", "")

	if len(s1) != len(s2) {
		return false
	}

	anagramMap := make(map[string]int)
	//traverse string s1 and increse character frecuency
	for i := 0; i < len(s1); i++ {
		anagramMap[string(s1[i])]++
	}

	for i := 0; i < len(s2); i++ {
		anagramMap[string(s2[i])]--
	}

	for _, item := range anagramMap {
		if item != 0 {
			return false
		}
	}

	return true
}

func main() {
	fmt.Println(isAnagram("silent", "lisent"))
	fmt.Println(isAnagram("Tom Marvolo Riddle", "I am Lord Voldemort"))
	person := Person{Name: "Alice", Age: 30}
	fmt.Println(person);fmt.Println(person.greet())

}
