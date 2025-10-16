package main
import ("fmt" ; "net/url")
// url ="https://www.google.com/search?sca_esv=53a9b0789629cd9b&rlz=1C5CHFA_enIN1152IN1152&q=krishi+devani&source=lnms&fbs=AIIjpHwdlVWI4oi2g38E8_BbusNm3pTf6ItdW8-u0JVVBgXow2SS4XfWu_GDEb99WFnlrQRvFr3eMHb1LywUKXZk83xhZkMRxkUEXyPmLX4RD904Pyisv1BT4-jBM6_9ipAxpipzLIrnIEqUKXtwehesT_WWje0gopurZjciGXq_eoD398hRBfs31g9uYeAuVMiDnH1AompsMeHzVd8z6cjZHs-kXfRKMq6FotU205DTlLxQ-Y-MAv8&sa=X&ved=2ahUKEwjskdP8rqOQAxXRSWwGHbYBGQUQ0pQJegQICRAB&biw=1680&bih=962&dpr=2" 

func urlInfo(url1 string){
	// parse a url 
	urlInfo,_:=url.Parse(url1)

	// accessing url info 
	fmt.Println("Url Schema:",urlInfo.Scheme)
	fmt.Println("Url Host :",urlInfo.Host)
	fmt.Println("Url path :",urlInfo.Path)
	fmt.Println("Url Port :",urlInfo.Port())
	fmt.Println("Url Rawquery:",urlInfo.RawQuery)
	fmt.Println("the query of url :",urlInfo.Query())

	// accessing query data from the url paramaters 
	queryData :=urlInfo.Query()
	for idx,val := range queryData{
		fmt.Printf("the index is %v value has %v\n",idx,val)
	}

	// constructing url 
	partsOfUrl := &url.URL{
		Scheme :"https",
		Host : "krishi-devani",
		Path : "serach",
		RawPath : "sca_esv=53a9b0789629cd9b&rlz",
	}
	fmt.Println("The part of url :",partsOfUrl)
	anotherUrl :=partsOfUrl.String()
	fmt.Println("another url data :",anotherUrl)
}