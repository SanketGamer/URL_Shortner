package main

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

type URL struct {
	ID           string    `json:"id"`
	OriginalURL  string    `json:"original_url"`
	ShortURL     string    `json:"short_url"`
	CreationDate time.Time `json:"creation_date"`
}

var urlDB = make(map[string]URL)


func generateSortUrl(OriginalURL string)string{
     //now we are use hashing algo to big url to give me small url hashing formate
	 hasher:=md5.New()
	 hasher.Write([]byte(OriginalURL))  //it converts originalUrl string to a byte slice
	 fmt.Println("hasher: ",hasher)
	 data:=hasher.Sum(nil)
	 fmt.Println("Hasher Data: ",data)
	 //hex what do jitne bhi slice me jo data hey unko encode kar dega string mee
	 hash:=hex.EncodeToString(data)
	 fmt.Println("EncodeToString: ",hash)
	 fmt.Println("finalString: ",hash[:8]) //1st 8 character will print
	 return hash[:8]
}

func createUrl(originalURL string)string{
	shortUrl:= generateSortUrl(originalURL)
	id:=shortUrl //use the shorturl as the id for simplisity and connect in database
	urlDB[id]=URL{
		ID:id,
		OriginalURL: originalURL,
		ShortURL: shortUrl,
		CreationDate: time.Now(),
	}
	return shortUrl
}

func getUrl(id string) (URL,error){
	url,ok:=urlDB[id]
	if !ok{
		return URL{},errors.New("URL not found")
	}
	return url,nil
}

func handler(w http.ResponseWriter, r *http.Request){
	fmt.Fprint(w,"Get method")
}

func ShortURLHandler(w http.ResponseWriter, r *http.Request){
    var data struct{
		URL string `json:"url"`
	}
	err:=json.NewDecoder(r.Body).Decode(&data)
	if err!=nil{
		http.Error(w, "Invalid request body",http.StatusBadRequest)
		return
	}
	shortURL:=createUrl(data.URL)
	//fmt.Fprintf(w,shortURL)
	response:=struct{
		ShortURL string `json:"short_url"`
	}{ShortURL: shortURL}
	w.Header().Set("Content-Type","application/json")
	error:=json.NewEncoder(w).Encode(response)
	if error!=nil{
		fmt.Println("Invalid response",error)
		return
	}
}

func redirectURLHandler(w http.ResponseWriter, r *http.Request){
	id:=r.URL.Path[len("/redirect/"):]  //what this asign after "localhost:3000/redirect"
	url,err:=getUrl(id)
	if err!=nil{
		http.Error(w,"Invalid Request",http.StatusNotFound)
		return
	}
	http.Redirect(w,r,url.OriginalURL,http.StatusFound)
}
func main() {
	//fmt.Println("Starting my 1st Go_lang project")
	//originalURL:="https://github.com/SanketGamer/"
	//generateSortUrl(originalURL)

	//handle function to handle all req to root url ("/")
	http.HandleFunc("/",handler)
	http.HandleFunc("/shorten",ShortURLHandler)
	http.HandleFunc("/redirect/",redirectURLHandler)

	//Start the http server
	fmt.Println("Server start running port no 3000")
	//this return 2 things string,handler
	err:=http.ListenAndServe(":3000",nil)
	if err!=nil{
		fmt.Println("Error on starting server: ",err)
	}
}


