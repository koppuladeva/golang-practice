package main

type Person struct {
	Name string
	Age int
	Study string
}



func (p *Person) NameIs() string{
	name := "DEV!"
	return name
}

func (p Person) NameIsA(name string) string {
	//p.Name = name
	return  name
}

func main()  {
	person := Person{"s", 20, "l"}
	
	d := person.NameIs()
	println(person.NameIsA(d), person.Age, person.Study)
}
